package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/llmguard/llmguard/internal/agent"
	"github.com/llmguard/llmguard/internal/config"
	"github.com/llmguard/llmguard/internal/report"
	"github.com/llmguard/llmguard/internal/skills"
	"github.com/llmguard/llmguard/internal/taxonomy"
	"github.com/llmguard/llmguard/internal/testexec"
)

const (
	ExitSuccess     = 0
	ExitFindings    = 1
	ExitTestFailure = 2
	ExitError       = 3
)

var (
	Version   = "0.1.0"
	cfgFile   string
	verbose   bool
	debug     bool
	quiet     bool
	provider  string
	model     string
	budget    int
	maxTokens int
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(ExitError)
	}
}

var rootCmd = &cobra.Command{
	Use:   "llmguard",
	Short: "LLM Guard - Security scanner for LLM applications",
	Long: `LLM Guard is an agent-powered security scanner for LLM-powered applications.
It analyzes codebases to find vulnerabilities specific to AI/LLM usage patterns,
generates test cases, and produces detailed security reports.`,
}

var scanCmd = &cobra.Command{
	Use:   "scan <directory>",
	Short: "Scan a codebase for LLM security vulnerabilities",
	Args:  cobra.ExactArgs(1),
	RunE:  runScan,
}

var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Execute generated test cases against configured targets",
	RunE:  runTest,
}

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate or send reports from the last scan",
	RunE:  runReport,
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Generate a .llmguard.yaml configuration file",
	RunE:  runInit,
}

var skillsCmd = &cobra.Command{
	Use:   "skills",
	Short: "Manage security knowledge skills",
}

var skillsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available skills",
	RunE:  runSkillsList,
}

var skillsShowCmd = &cobra.Command{
	Use:   "show <name>",
	Short: "Show a skill's content",
	Args:  cobra.ExactArgs(1),
	RunE:  runSkillsShow,
}

var fingerprintCmd = &cobra.Command{
	Use:   "fingerprint <directory>",
	Short: "Detect frameworks in a codebase (no LLM needed)",
	Args:  cobra.ExactArgs(1),
	RunE:  runFingerprint,
}

var taxonomyCmd = &cobra.Command{
	Use:   "taxonomy",
	Short: "Print the vulnerability taxonomy",
	RunE:  runTaxonomy,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("llmguard version %s\n", Version)
	},
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is .llmguard.yaml)")
	rootCmd.PersistentFlags().StringVar(&provider, "provider", "", "LLM provider override")
	rootCmd.PersistentFlags().StringVar(&model, "model", "", "model override")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "debug output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "quiet output")
	rootCmd.PersistentFlags().IntVar(&budget, "budget", 0, "override max agent steps (use 0 for default, -1 for unlimited)")
	rootCmd.PersistentFlags().IntVar(&maxTokens, "max-tokens", 0, "override max tokens (use 0 for default, -1 for unlimited)")

	scanCmd.Flags().String("min-severity", "low", "minimum severity to report")
	testCmd.Flags().Bool("approve-all", false, "approve all test cases without prompting")
	testCmd.Flags().String("min-severity", "low", "only run tests for findings at or above this severity")
	testCmd.Flags().StringSlice("ids", nil, "specific test case IDs to run")
	reportCmd.Flags().StringSlice("format", []string{"json"}, "output formats (json, sarif, markdown)")
	reportCmd.Flags().String("output", "", "output file path")
	reportCmd.Flags().Bool("slack", false, "send to Slack")
	reportCmd.Flags().Bool("webhook", false, "send to configured webhook")

	skillsCmd.AddCommand(skillsListCmd)
	skillsCmd.AddCommand(skillsShowCmd)

	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(testCmd)
	rootCmd.AddCommand(reportCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(skillsCmd)
	rootCmd.AddCommand(fingerprintCmd)
	rootCmd.AddCommand(taxonomyCmd)
	rootCmd.AddCommand(versionCmd)
}

func initConfig() {
	config.InitConfig(cfgFile, provider, model, budget, maxTokens, verbose, debug, quiet)
}

func runScan(cmd *cobra.Command, args []string) error {
	targetDir := args[0]
	minSeverity, _ := cmd.Flags().GetString("min-severity")

	cfg := config.Get()

	if err := config.ValidateForScan(cfg, targetDir); err != nil {
		return err
	}

	if !quiet {
		fmt.Printf("Scanning %s...\n", targetDir)
	}

	ag, err := agent.NewAgent(cfg)
	if err != nil {
		return fmt.Errorf("failed to create agent: %w", err)
	}

	result, err := ag.Run(cmd.Context(), targetDir)
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	rpt := report.NewReport(result, targetDir, cfg)
	if err := rpt.Save(cfg.Report.OutputDir); err != nil {
		return fmt.Errorf("failed to save report: %w", err)
	}

	filteredCount := 0
	for _, f := range result.Findings {
		if taxonomy.SeverityAtLeast(f.Severity, taxonomy.ParseSeverity(minSeverity)) {
			filteredCount++
		}
	}

	if !quiet {
		fmt.Printf("Found %d findings (%d at or above %s severity)\n",
			len(result.Findings), filteredCount, minSeverity)
		fmt.Printf("Generated %d test cases\n", len(result.TestCases))
		fmt.Printf("Report saved to %s\n", cfg.Report.OutputDir)
	}

	if filteredCount > 0 {
		return &ExitCodeError{Code: ExitFindings}
	}
	return nil
}

func runTest(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	approveAll, _ := cmd.Flags().GetBool("approve-all")
	minSeverity, _ := cmd.Flags().GetString("min-severity")
	ids, _ := cmd.Flags().GetStringSlice("ids")

	if err := config.ValidateForTest(cfg); err != nil {
		return err
	}

	runner, err := testexec.NewRunner(cfg)
	if err != nil {
		return fmt.Errorf("failed to create test runner: %w", err)
	}

	results, err := runner.Run(cmd.Context(), testexec.RunOptions{
		ApproveAll:  approveAll,
		MinSeverity: minSeverity,
		IDs:         ids,
	})
	if err != nil {
		return fmt.Errorf("test execution failed: %w", err)
	}

	failed := 0
	for _, r := range results {
		if r.Status == testexec.TestFailed {
			failed++
		}
	}

	if !quiet {
		fmt.Printf("Tests: %d run, %d passed, %d failed\n",
			len(results),
			len(results)-failed,
			failed)
	}

	if failed > 0 {
		return &ExitCodeError{Code: ExitTestFailure}
	}
	return nil
}

func runReport(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	formats, _ := cmd.Flags().GetStringSlice("format")
	output, _ := cmd.Flags().GetString("output")
	sendSlack, _ := cmd.Flags().GetBool("slack")
	sendWebhook, _ := cmd.Flags().GetBool("webhook")

	rpt, err := report.LoadLatest(cfg.Report.OutputDir)
	if err != nil {
		return fmt.Errorf("failed to load report: %w", err)
	}

	for _, format := range formats {
		formatter, err := report.GetFormatter(format)
		if err != nil {
			return fmt.Errorf("unsupported format: %s", format)
		}

		data, err := formatter.Format(rpt)
		if err != nil {
			return fmt.Errorf("failed to format report: %w", err)
		}

		if output != "" {
			if err := os.WriteFile(output, data, 0644); err != nil {
				return fmt.Errorf("failed to write report: %w", err)
			}
			if !quiet {
				fmt.Printf("Report written to %s\n", output)
			}
		} else {
			fmt.Println(string(data))
		}
	}

	if sendSlack {
		if err := report.SendSlack(cmd.Context(), rpt, cfg); err != nil {
			return fmt.Errorf("failed to send to Slack: %w", err)
		}
		if !quiet {
			fmt.Println("Report sent to Slack")
		}
	}

	if sendWebhook {
		if err := report.SendWebhook(cmd.Context(), rpt, cfg); err != nil {
			return fmt.Errorf("failed to send to webhook: %w", err)
		}
		if !quiet {
			fmt.Println("Report sent to webhook")
		}
	}

	return nil
}

func runInit(cmd *cobra.Command, args []string) error {
	if err := config.WriteDefault(".llmguard.yaml"); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}
	fmt.Println("Created .llmguard.yaml")
	return nil
}

func runSkillsList(cmd *cobra.Command, args []string) error {
	loader := skills.NewLoader("")
	for _, entry := range loader.Entries() {
		fmt.Printf("  - %s: %s\n", entry.Name, entry.Description)
	}
	return nil
}

func runSkillsShow(cmd *cobra.Command, args []string) error {
	loader := skills.NewLoader("")
	content, err := loader.Get(args[0])
	if err != nil {
		return fmt.Errorf("skill not found: %s", args[0])
	}
	fmt.Println(content)
	return nil
}

func runFingerprint(cmd *cobra.Command, args []string) error {
	targetDir := args[0]

	fp, err := agent.Fingerprint(targetDir)
	if err != nil {
		return fmt.Errorf("fingerprinting failed: %w", err)
	}

	fmt.Println(fp.Summary())
	return nil
}

func runTaxonomy(cmd *cobra.Command, args []string) error {
	fmt.Println("OWASP Top 10 for LLM Applications (2025)")
	fmt.Println("=========================================")
	for _, cat := range taxonomy.OWASPLLMTop10 {
		fmt.Printf("\n%s: %s\n", cat.ID, cat.Name)
		fmt.Printf("  %s\n", cat.Description)
	}
	return nil
}

type ExitCodeError struct {
	Code int
}

func (e *ExitCodeError) Error() string {
	return fmt.Sprintf("exit code %d", e.Code)
}
