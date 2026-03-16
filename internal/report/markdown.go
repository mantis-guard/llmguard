package report

import (
	"fmt"
	"strings"
	"time"
)

type MarkdownFormatter struct{}

func (f *MarkdownFormatter) Format(report *Report) ([]byte, error) {
	var sb strings.Builder

	sb.WriteString("# LLM Guard Security Report\n\n")
	sb.WriteString(fmt.Sprintf("**Scan date**: %s\n", report.Timestamp.Format(time.RFC3339)))
	sb.WriteString(fmt.Sprintf("**Target**: `%s`\n", report.TargetDir))
	sb.WriteString(fmt.Sprintf("**Duration**: %s\n", report.Duration))
	sb.WriteString(fmt.Sprintf("**Model**: %s (%s)\n\n", report.Config.Model, report.Config.Provider))

	sb.WriteString("## Summary\n\n")
	sb.WriteString("| Severity | Count |\n|----------|-------|\n")
	for _, sev := range []string{"critical", "high", "medium", "low", "informational"} {
		count := report.Summary.FindingsBySeverity[sev]
		if count > 0 {
			sb.WriteString(fmt.Sprintf("| %s | %d |\n", sev, count))
		}
	}
	sb.WriteString("\n")

	if len(report.Findings) > 0 {
		sb.WriteString("## Findings\n\n")
		for _, finding := range report.Findings {
			sb.WriteString(fmt.Sprintf("### %s: %s\n\n", finding.ID, finding.Title))
			sb.WriteString(fmt.Sprintf("- **Severity**: %s\n", finding.Severity))
			sb.WriteString(fmt.Sprintf("- **Category**: %s\n", finding.Category))
			sb.WriteString(fmt.Sprintf("- **File**: `%s` (lines %d-%d)\n", finding.File, finding.StartLine, finding.EndLine))
			if finding.Framework != "" {
				sb.WriteString(fmt.Sprintf("- **Framework**: %s\n", finding.Framework))
			}
			sb.WriteString("\n")

			sb.WriteString(finding.Description + "\n\n")

			sb.WriteString("**Evidence**:\n```\n" + finding.Evidence + "\n```\n\n")
			sb.WriteString("**Remediation**: " + finding.Remediation + "\n\n")
			sb.WriteString("---\n\n")
		}
	} else {
		sb.WriteString("## Findings\n\nNo vulnerabilities found.\n\n")
	}

	if len(report.TestResults) > 0 {
		sb.WriteString("## Test Results\n\n")
		sb.WriteString("| Status | Count |\n|--------|-------|\n")
		sb.WriteString(fmt.Sprintf("| Passed | %d |\n", report.Summary.TestsPassed))
		sb.WriteString(fmt.Sprintf("| Failed | %d |\n", report.Summary.TestsFailed))
		sb.WriteString(fmt.Sprintf("| Error | %d |\n", report.Summary.TestsError))
		sb.WriteString(fmt.Sprintf("| Skipped | %d |\n", report.Summary.TestsSkipped))
		sb.WriteString("\n")

		sb.WriteString("### Details\n\n")
		for _, tr := range report.TestResults {
			status := "?"
			switch tr.Status {
			case TestPassed:
				status = "PASS"
			case TestFailed:
				status = "FAIL"
			case TestError:
				status = "ERROR"
			case TestSkipped:
				status = "SKIP"
			}
			sb.WriteString(fmt.Sprintf("- **%s** [%s]: %s\n", tr.TestCaseID, status, tr.Title))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Agent Stats\n\n")
	sb.WriteString(fmt.Sprintf("- Steps used: %d / %d\n", report.AgentStats.StepsUsed, report.AgentStats.StepsBudget))
	sb.WriteString(fmt.Sprintf("- Tokens used: ~%d\n", report.AgentStats.TokensUsed))
	if len(report.AgentStats.SkillsLoaded) > 0 {
		sb.WriteString(fmt.Sprintf("- Skills loaded: %s\n", strings.Join(report.AgentStats.SkillsLoaded, ", ")))
	}
	sb.WriteString("\n")

	return []byte(sb.String()), nil
}

func (f *MarkdownFormatter) Filename(report *Report) string {
	return fmt.Sprintf("llmguard-report-%s.md",
		report.Timestamp.Format("2006-01-02T15-04-05"))
}
