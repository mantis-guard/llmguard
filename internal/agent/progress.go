package agent

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type ProgressReporter struct {
	out       io.Writer
	quiet     bool
	verbose   bool
	startTime time.Time
	spinner   int
	lastLine  string
}

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func NewProgressReporter(quiet, verbose bool) *ProgressReporter {
	return &ProgressReporter{
		out:       os.Stderr,
		quiet:     quiet,
		verbose:   verbose,
		startTime: time.Now(),
	}
}

func (p *ProgressReporter) Start(targetDir string) {
	if p.quiet {
		return
	}
	p.clearLine()
	fmt.Fprintf(p.out, "🔍 Starting scan of %s\n", targetDir)
}

func (p *ProgressReporter) Fingerprinting() {
	if p.quiet {
		return
	}
	p.printStep("Detecting frameworks...")
}

func (p *ProgressReporter) Fingerprinted(result *FingerprintResult) {
	if p.quiet {
		return
	}
	p.clearLine()

	if len(result.Frameworks) > 0 {
		names := make([]string, 0, len(result.Frameworks))
		for _, fw := range result.Frameworks {
			names = append(names, fw.Name)
		}
		fmt.Fprintf(p.out, "📦 Detected: %s (%d files)\n", strings.Join(names, ", "), result.FileCount)
	} else {
		fmt.Fprintf(p.out, "📦 No specific frameworks detected (%d files)\n", result.FileCount)
	}
}

func (p *ProgressReporter) AgentThinking(step, maxSteps int) {
	if p.quiet {
		return
	}
	p.spinner = (p.spinner + 1) % len(spinnerFrames)
	elapsed := time.Since(p.startTime).Round(time.Second)
	p.printSpinner(fmt.Sprintf("Agent analyzing... [step %d/%d] (%s)", step, maxSteps, elapsed))
}

func (p *ProgressReporter) ToolCall(name string, args map[string]any) {
	if p.quiet {
		return
	}

	p.clearLine()

	// Format tool call nicely
	icon := p.toolIcon(name)
	detail := p.toolDetail(name, args)

	if p.verbose {
		fmt.Fprintf(p.out, "%s %s: %s\n", icon, name, detail)
	} else {
		p.printSpinner(fmt.Sprintf("%s %s", icon, detail))
	}
}

func (p *ProgressReporter) ToolResult(name string, resultPreview string) {
	if p.quiet || !p.verbose {
		return
	}

	// Truncate long results
	if len(resultPreview) > 100 {
		resultPreview = resultPreview[:100] + "..."
	}
	resultPreview = strings.ReplaceAll(resultPreview, "\n", " ")

	fmt.Fprintf(p.out, "   └─ %s\n", resultPreview)
}

func (p *ProgressReporter) FindingCreated(title, severity string, count int) {
	if p.quiet {
		return
	}
	p.clearLine()

	var icon string
	switch severity {
	case "critical":
		icon = "🔴"
	case "high":
		icon = "🟠"
	case "medium":
		icon = "🟡"
	case "low":
		icon = "🔵"
	default:
		icon = "⚪"
	}

	fmt.Fprintf(p.out, "%s Finding #%d [%s]: %s\n", icon, count, strings.ToUpper(severity), title)
}

func (p *ProgressReporter) SkillLoaded(name string) {
	if p.quiet {
		return
	}
	p.clearLine()
	fmt.Fprintf(p.out, "📚 Loaded skill: %s\n", name)
}

func (p *ProgressReporter) Complete(findings, testCases, steps, tokens int) {
	if p.quiet {
		return
	}
	p.clearLine()

	elapsed := time.Since(p.startTime).Round(time.Second)
	fmt.Fprintf(p.out, "\n✅ Scan complete in %s\n", elapsed)
	fmt.Fprintf(p.out, "   Steps: %d | Tokens: ~%d | Findings: %d | Test cases: %d\n",
		steps, tokens, findings, testCases)
}

func (p *ProgressReporter) Error(err error) {
	if p.quiet {
		return
	}
	p.clearLine()
	fmt.Fprintf(p.out, "❌ Error: %s\n", err)
}

func (p *ProgressReporter) toolIcon(name string) string {
	icons := map[string]string{
		"list_files":       "📂",
		"read_file":        "📄",
		"search_code":      "🔎",
		"ast_query":        "🌳",
		"load_skill":       "📚",
		"create_finding":   "⚠️",
		"create_test_case": "🧪",
	}
	if icon, ok := icons[name]; ok {
		return icon
	}
	return "🔧"
}

func (p *ProgressReporter) toolDetail(name string, args map[string]any) string {
	switch name {
	case "list_files":
		pattern, _ := args["pattern"].(string)
		if pattern == "" {
			pattern = "**/*"
		}
		return fmt.Sprintf("Listing files matching %q", pattern)
	case "read_file":
		path, _ := args["path"].(string)
		return fmt.Sprintf("Reading %s", path)
	case "search_code":
		pattern, _ := args["pattern"].(string)
		return fmt.Sprintf("Searching for %q", pattern)
	case "ast_query":
		pattern, _ := args["pattern"].(string)
		return fmt.Sprintf("AST query: %s", pattern)
	case "load_skill":
		skillName, _ := args["name"].(string)
		return fmt.Sprintf("Loading skill %q", skillName)
	case "create_finding":
		title, _ := args["title"].(string)
		return fmt.Sprintf("Creating finding: %s", truncate(title, 50))
	case "create_test_case":
		title, _ := args["title"].(string)
		return fmt.Sprintf("Creating test: %s", truncate(title, 50))
	default:
		return name
	}
}

func (p *ProgressReporter) printStep(msg string) {
	elapsed := time.Since(p.startTime).Round(time.Second)
	fmt.Fprintf(p.out, "⏳ %s (%s)\n", msg, elapsed)
}

func (p *ProgressReporter) printSpinner(msg string) {
	frame := spinnerFrames[p.spinner]
	line := fmt.Sprintf("\r%s %s", frame, msg)

	// Pad with spaces to clear previous longer lines
	if len(line) < len(p.lastLine) {
		line += strings.Repeat(" ", len(p.lastLine)-len(line))
	}
	p.lastLine = line

	fmt.Fprint(p.out, line)
}

func (p *ProgressReporter) clearLine() {
	if p.lastLine != "" {
		fmt.Fprint(p.out, "\r"+strings.Repeat(" ", len(p.lastLine))+"\r")
		p.lastLine = ""
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
