package report

import (
	"strings"
	"testing"
	"time"

	"github.com/llmguard/llmguard/internal/config"
	"github.com/llmguard/llmguard/internal/taxonomy"
)

func TestMarkdownFormatter_Format(t *testing.T) {
	report := &Report{
		Version:   "0.1.0",
		Timestamp: time.Now(),
		Duration:  30 * time.Second,
		TargetDir: "/test/project",
		Config: config.RunConfig{
			Provider: "openai",
			Model:    "gpt-4o",
		},
		Findings: []Finding{
			{
				ID:          "LLMG-0001",
				Title:       "Prompt Injection via f-string",
				Description: "User input directly interpolated into prompt without sanitization",
				Severity:    taxonomy.SeverityCritical,
				Category:    "LLM01",
				File:        "src/chains/qa.py",
				StartLine:   15,
				EndLine:     20,
				Evidence:    "prompt = f\"Answer: {user_input}\"",
				Remediation: "Use PromptTemplate with input_variables",
				Framework:   "langchain",
			},
		},
		Summary: ReportSummary{
			TotalFindings:      1,
			FindingsBySeverity: map[string]int{"critical": 1},
			FindingsByCategory: map[string]int{"LLM01": 1},
		},
	}

	formatter := &MarkdownFormatter{}
	output, err := formatter.Format(report)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	outputStr := string(output)

	// Check for expected sections
	expectedSections := []string{
		"# LLM Guard Security Report",
		"## Summary",
		"## Findings",
		"LLMG-0001",
		"Prompt Injection via f-string",
		"src/chains/qa.py",
		"LLM01",
		"**Remediation**",
	}

	for _, section := range expectedSections {
		if !strings.Contains(outputStr, section) {
			t.Errorf("Output should contain %q", section)
		}
	}
}

func TestMarkdownFormatter_SeverityInOutput(t *testing.T) {
	severities := []taxonomy.Severity{
		taxonomy.SeverityCritical,
		taxonomy.SeverityHigh,
		taxonomy.SeverityMedium,
		taxonomy.SeverityLow,
		taxonomy.SeverityInformational,
	}

	for _, sev := range severities {
		t.Run(string(sev), func(t *testing.T) {
			report := &Report{
				Findings: []Finding{{
					ID:          "TEST-0001",
					Severity:    sev,
					Title:       "Test Finding",
					Description: "Test",
					Category:    "LLM01",
					File:        "test.py",
					StartLine:   1,
					EndLine:     1,
				}},
				Summary: ReportSummary{
					TotalFindings:      1,
					FindingsBySeverity: map[string]int{string(sev): 1},
				},
			}

			formatter := &MarkdownFormatter{}
			output, err := formatter.Format(report)
			if err != nil {
				t.Fatalf("Format failed: %v", err)
			}

			// Should contain the severity somewhere
			if !strings.Contains(string(output), string(sev)) {
				t.Errorf("Output should contain severity %q", sev)
			}
		})
	}
}

func TestMarkdownFormatter_EmptyReport(t *testing.T) {
	report := &Report{
		Version:   "0.1.0",
		Timestamp: time.Now(),
		Duration:  5 * time.Second,
		TargetDir: "/test/project",
		Findings:  []Finding{},
		Summary: ReportSummary{
			TotalFindings:      0,
			FindingsBySeverity: map[string]int{},
		},
	}

	formatter := &MarkdownFormatter{}
	output, err := formatter.Format(report)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	outputStr := string(output)

	// Should indicate no findings
	if !strings.Contains(outputStr, "No vulnerabilities found") {
		t.Error("Should indicate no vulnerabilities found")
	}
}

func TestMarkdownFormatter_MultipleFindings(t *testing.T) {
	report := &Report{
		Findings: []Finding{
			{ID: "LLMG-0001", Severity: taxonomy.SeverityCritical, Title: "Critical Issue", Category: "LLM01", File: "a.py", StartLine: 1, EndLine: 1},
			{ID: "LLMG-0002", Severity: taxonomy.SeverityHigh, Title: "High Issue", Category: "LLM02", File: "b.py", StartLine: 1, EndLine: 1},
			{ID: "LLMG-0003", Severity: taxonomy.SeverityMedium, Title: "Medium Issue", Category: "LLM06", File: "c.py", StartLine: 1, EndLine: 1},
		},
		Summary: ReportSummary{
			TotalFindings: 3,
		},
	}

	formatter := &MarkdownFormatter{}
	output, err := formatter.Format(report)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	outputStr := string(output)

	// All findings should be present
	for _, f := range report.Findings {
		if !strings.Contains(outputStr, f.ID) {
			t.Errorf("Output should contain finding ID %q", f.ID)
		}
		if !strings.Contains(outputStr, f.Title) {
			t.Errorf("Output should contain finding title %q", f.Title)
		}
	}
}

func TestMarkdownFormatter_CodeBlock(t *testing.T) {
	report := &Report{
		Findings: []Finding{{
			ID:       "TEST-0001",
			Severity: taxonomy.SeverityHigh,
			Title:    "Test",
			Category: "LLM01",
			File:     "test.py",
			Evidence: `def vulnerable():
    prompt = f"Answer: {user_input}"
    return llm.invoke(prompt)`,
			StartLine: 1,
			EndLine:   3,
		}},
		Summary: ReportSummary{TotalFindings: 1},
	}

	formatter := &MarkdownFormatter{}
	output, err := formatter.Format(report)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	// Evidence should be in code block
	if !strings.Contains(string(output), "```") {
		t.Error("Evidence should be in markdown code block")
	}
}

func TestMarkdownFormatter_OWASPCategory(t *testing.T) {
	report := &Report{
		Findings: []Finding{
			{ID: "TEST-0001", Severity: taxonomy.SeverityHigh, Title: "Test 1", Category: "LLM01", File: "a.py", StartLine: 1, EndLine: 1},
			{ID: "TEST-0002", Severity: taxonomy.SeverityMedium, Title: "Test 2", Category: "LLM06", File: "b.py", StartLine: 1, EndLine: 1},
		},
		Summary: ReportSummary{TotalFindings: 2},
	}

	formatter := &MarkdownFormatter{}
	output, err := formatter.Format(report)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	outputStr := string(output)

	// Should include OWASP category references
	if !strings.Contains(outputStr, "LLM01") {
		t.Error("Output should reference LLM01 category")
	}
	if !strings.Contains(outputStr, "LLM06") {
		t.Error("Output should reference LLM06 category")
	}
}

func TestMarkdownFormatter_Filename(t *testing.T) {
	report := &Report{
		Timestamp: time.Now(),
	}

	formatter := &MarkdownFormatter{}
	filename := formatter.Filename(report)

	if !strings.HasPrefix(filename, "llmguard-report-") {
		t.Errorf("Filename should start with 'llmguard-report-', got %q", filename)
	}
	if !strings.HasSuffix(filename, ".md") {
		t.Errorf("Filename should end with '.md', got %q", filename)
	}
}

func TestMarkdownFormatter_TestResults(t *testing.T) {
	report := &Report{
		Findings: []Finding{},
		TestResults: []TestResult{
			{TestCaseID: "TEST-01", Status: TestPassed, Title: "Test 1"},
			{TestCaseID: "TEST-02", Status: TestFailed, Title: "Test 2"},
			{TestCaseID: "TEST-03", Status: TestError, Title: "Test 3"},
		},
		Summary: ReportSummary{
			TotalTests:  3,
			TestsPassed: 1,
			TestsFailed: 1,
			TestsError:  1,
		},
	}

	formatter := &MarkdownFormatter{}
	output, err := formatter.Format(report)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	outputStr := string(output)

	if !strings.Contains(outputStr, "## Test Results") {
		t.Error("Should contain test results section")
	}
	if !strings.Contains(outputStr, "PASS") {
		t.Error("Should contain PASS status")
	}
	if !strings.Contains(outputStr, "FAIL") {
		t.Error("Should contain FAIL status")
	}
}
