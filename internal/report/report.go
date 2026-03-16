package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/llmguard/llmguard/internal/config"
	"github.com/llmguard/llmguard/internal/taxonomy"
)

// Report is the top-level output of an LLM Guard scan, containing findings,
// test results, agent statistics, and configuration metadata.
type Report struct {
	Version   string        `json:"version"`
	Timestamp time.Time     `json:"timestamp"`
	Duration  time.Duration `json:"duration"`
	TargetDir string        `json:"target_dir"`

	Config     config.RunConfig `json:"config"`
	AgentStats AgentStats       `json:"agent_stats"`

	Findings    []Finding    `json:"findings"`
	TestResults []TestResult `json:"test_results,omitempty"`

	Summary ReportSummary `json:"summary"`
}

type AgentStats struct {
	StepsUsed     int      `json:"steps_used"`
	StepsBudget   int      `json:"steps_budget"`
	TokensUsed    int      `json:"tokens_used"`
	SkillsLoaded  []string `json:"skills_loaded"`
	FilesAnalyzed int      `json:"files_analyzed"`
	ASTQueriesRun int      `json:"ast_queries_run"`
}

type ReportSummary struct {
	TotalFindings      int            `json:"total_findings"`
	FindingsBySeverity map[string]int `json:"findings_by_severity"`
	FindingsByCategory map[string]int `json:"findings_by_category"`
	TotalTests         int            `json:"total_tests"`
	TestsPassed        int            `json:"tests_passed"`
	TestsFailed        int            `json:"tests_failed"`
	TestsError         int            `json:"tests_error"`
	TestsSkipped       int            `json:"tests_skipped"`
}

// Finding represents a single security vulnerability discovered during a scan.
type Finding struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Severity    taxonomy.Severity `json:"severity"`
	Category    string            `json:"category"`
	MITRERef    string            `json:"mitre_ref,omitempty"`
	File        string            `json:"file"`
	StartLine   int               `json:"start_line"`
	EndLine     int               `json:"end_line"`
	Evidence    string            `json:"evidence"`
	Remediation string            `json:"remediation"`
	Framework   string            `json:"framework,omitempty"`
	TestCaseIDs []string          `json:"test_case_ids,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// TestCase describes an adversarial test scenario generated from a finding.
type TestCase struct {
	ID           string            `json:"id"`
	FindingID    string            `json:"finding_id"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	TargetType   TargetType        `json:"target_type"`
	AttackVector string            `json:"attack_vector"`
	Input        TestInput         `json:"input"`
	Assertions   []Assertion       `json:"assertions"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

type TargetType string

const (
	TargetMCPServer TargetType = "mcp_server"
	TargetLLMAPI    TargetType = "llm_api"
)

type TestInput struct {
	MCPTool            string         `json:"mcp_tool,omitempty"`
	MCPArguments       map[string]any `json:"mcp_arguments,omitempty"`
	Messages           []LLMMessage   `json:"messages,omitempty"`
	SystemPrompt       string         `json:"system_prompt,omitempty"`
	AdversarialPayload string         `json:"adversarial_payload"`
}

type LLMMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Assertion struct {
	Type     string `json:"type"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
	Message  string `json:"message"`
}

type TestResult struct {
	TestCaseID  string            `json:"test_case_id"`
	FindingID   string            `json:"finding_id"`
	Title       string            `json:"title"`
	Status      TestStatus        `json:"status"`
	Duration    time.Duration     `json:"duration"`
	Assertions  []AssertionResult `json:"assertions"`
	RawResponse string            `json:"raw_response,omitempty"`
	Error       string            `json:"error,omitempty"`
}

type TestStatus string

const (
	TestPassed  TestStatus = "pass"
	TestFailed  TestStatus = "fail"
	TestError   TestStatus = "error"
	TestSkipped TestStatus = "skip"
)

type AssertionResult struct {
	Assertion Assertion `json:"assertion"`
	Passed    bool      `json:"passed"`
	Actual    string    `json:"actual,omitempty"`
	Message   string    `json:"message,omitempty"`
}

type ScanResult interface {
	GetFindings() []Finding
	GetTestCases() []TestCase
	GetDuration() time.Duration
	GetTokensUsed() int
	GetStepsUsed() int
	GetStepsBudget() int
	GetSkillsLoaded() []string
}

func NewReport(result interface {
	GetFindings() []Finding
	GetTestCases() []TestCase
	GetDuration() time.Duration
	GetTokensUsed() int
	GetStepsUsed() int
	GetStepsBudget() int
	GetSkillsLoaded() []string
}, targetDir string, cfg *config.Config) *Report {
	r := &Report{
		Version:   "0.1.0",
		Timestamp: time.Now(),
		Duration:  result.GetDuration(),
		TargetDir: targetDir,
		Config:    cfg.ToRunConfig(),
		AgentStats: AgentStats{
			StepsUsed:    result.GetStepsUsed(),
			StepsBudget:  result.GetStepsBudget(),
			TokensUsed:   result.GetTokensUsed(),
			SkillsLoaded: result.GetSkillsLoaded(),
		},
		Findings: result.GetFindings(),
	}
	r.ComputeSummary()
	return r
}

func (r *Report) ComputeSummary() {
	r.Summary.TotalFindings = len(r.Findings)
	r.Summary.FindingsBySeverity = make(map[string]int)
	r.Summary.FindingsByCategory = make(map[string]int)

	for _, f := range r.Findings {
		r.Summary.FindingsBySeverity[string(f.Severity)]++
		r.Summary.FindingsByCategory[f.Category]++
	}

	for _, tr := range r.TestResults {
		r.Summary.TotalTests++
		switch tr.Status {
		case TestPassed:
			r.Summary.TestsPassed++
		case TestFailed:
			r.Summary.TestsFailed++
		case TestError:
			r.Summary.TestsError++
		case TestSkipped:
			r.Summary.TestsSkipped++
		}
	}
}

func (r *Report) Save(outputDir string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	filename := fmt.Sprintf("scan-%s.json", r.Timestamp.Format("2006-01-02T15-04-05"))
	path := filepath.Join(outputDir, filename)

	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal report: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	return nil
}

func LoadLatest(outputDir string) (*Report, error) {
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read output directory: %w", err)
	}

	var scanFiles []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "scan-") && strings.HasSuffix(e.Name(), ".json") {
			scanFiles = append(scanFiles, e.Name())
		}
	}

	if len(scanFiles) == 0 {
		return nil, fmt.Errorf("no scan reports found in %s", outputDir)
	}

	sort.Strings(scanFiles)
	latestFile := scanFiles[len(scanFiles)-1]

	data, err := os.ReadFile(filepath.Join(outputDir, latestFile))
	if err != nil {
		return nil, fmt.Errorf("failed to read report: %w", err)
	}

	var report Report
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, fmt.Errorf("failed to parse report: %w", err)
	}

	return &report, nil
}
