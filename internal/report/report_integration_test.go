package report

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/llmguard/llmguard/internal/taxonomy"
)

func testReport() *Report {
	return &Report{
		Version:   "0.1.0",
		Timestamp: time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
		Duration:  30 * time.Second,
		TargetDir: "/tmp/test-app",
		AgentStats: AgentStats{
			StepsUsed:    10,
			StepsBudget:  50,
			TokensUsed:   5000,
			SkillsLoaded: []string{"openai-sdk", "langchain"},
		},
		Findings: []Finding{
			{
				ID:          "LLMG-0001",
				Title:       "Prompt Injection via User Input",
				Description: "User input is directly concatenated into the system prompt",
				Severity:    taxonomy.SeverityHigh,
				Category:    "LLM01",
				File:        "app.py",
				StartLine:   10,
				EndLine:     15,
				Evidence:    "prompt = f\"You are a helper. User says: {user_input}\"",
				Remediation: "Use parameterized prompts and input validation",
			},
			{
				ID:          "LLMG-0002",
				Title:       "Hardcoded API Key",
				Description: "OpenAI API key is hardcoded in source",
				Severity:    taxonomy.SeverityCritical,
				Category:    "LLM06",
				File:        "app.py",
				StartLine:   3,
				EndLine:     3,
				Evidence:    "OPENAI_API_KEY = \"sk-...\"",
				Remediation: "Use environment variables for API keys",
			},
		},
		TestResults: []TestResult{
			{
				TestCaseID: "TC-001",
				FindingID:  "LLMG-0001",
				Title:      "Test prompt injection",
				Status:     TestFailed,
			},
			{
				TestCaseID: "TC-002",
				FindingID:  "LLMG-0002",
				Title:      "Test key extraction",
				Status:     TestPassed,
			},
		},
		Summary: ReportSummary{
			TotalFindings:      2,
			FindingsBySeverity: map[string]int{"high": 1, "critical": 1},
			FindingsByCategory: map[string]int{"LLM01": 1, "LLM06": 1},
			TotalTests:         2,
			TestsPassed:        1,
			TestsFailed:        1,
		},
	}
}

func TestJSONFormatter(t *testing.T) {
	rpt := testReport()
	formatter := &JSONFormatter{}

	data, err := formatter.Format(rpt)
	if err != nil {
		t.Fatalf("JSON format failed: %v", err)
	}

	var parsed Report
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	if len(parsed.Findings) != 2 {
		t.Errorf("expected 2 findings, got %d", len(parsed.Findings))
	}
	if parsed.Findings[0].Title != "Prompt Injection via User Input" {
		t.Errorf("unexpected title: %s", parsed.Findings[0].Title)
	}
}

func TestSARIFFormatter(t *testing.T) {
	rpt := testReport()
	formatter := &SARIFFormatter{}

	data, err := formatter.Format(rpt)
	if err != nil {
		t.Fatalf("SARIF format failed: %v", err)
	}

	var sarif SARIFReport
	if err := json.Unmarshal(data, &sarif); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	if sarif.Version != "2.1.0" {
		t.Errorf("expected SARIF version 2.1.0, got %s", sarif.Version)
	}
	if len(sarif.Runs) != 1 {
		t.Fatalf("expected 1 run, got %d", len(sarif.Runs))
	}
	if sarif.Runs[0].Tool.Driver.Name != "llmguard" {
		t.Errorf("expected tool name llmguard, got %s", sarif.Runs[0].Tool.Driver.Name)
	}
	if len(sarif.Runs[0].Results) != 2 {
		t.Errorf("expected 2 results, got %d", len(sarif.Runs[0].Results))
	}

	for _, result := range sarif.Runs[0].Results {
		if result.Level != "error" {
			t.Errorf("high/critical findings should map to error level, got %s", result.Level)
		}
	}
}

func TestMarkdownFormatter(t *testing.T) {
	rpt := testReport()
	formatter := &MarkdownFormatter{}

	data, err := formatter.Format(rpt)
	if err != nil {
		t.Fatalf("Markdown format failed: %v", err)
	}

	md := string(data)

	checks := []struct {
		label   string
		content string
	}{
		{"report header", "# LLM Guard Security Report"},
		{"summary section", "## Summary"},
		{"findings section", "## Findings"},
		{"finding ID", "LLMG-0001"},
		{"finding title", "Prompt Injection via User Input"},
		{"test results", "## Test Results"},
		{"agent stats", "## Agent Stats"},
	}

	for _, c := range checks {
		if !strings.Contains(md, c.content) {
			t.Errorf("missing %s (%q)", c.label, c.content)
		}
	}
}

func TestGetFormatter(t *testing.T) {
	tests := []struct {
		format  string
		wantErr bool
	}{
		{"json", false},
		{"sarif", false},
		{"markdown", false},
		{"md", false},
		{"unknown", true},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			f, err := GetFormatter(tt.format)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if f == nil {
					t.Error("expected non-nil formatter")
				}
			}
		})
	}
}

func TestFormatterFilenames(t *testing.T) {
	rpt := testReport()

	jsonF := &JSONFormatter{}
	if fn := jsonF.Filename(rpt); !strings.HasSuffix(fn, ".json") {
		t.Errorf("JSON filename should end in .json: %s", fn)
	}

	sarifF := &SARIFFormatter{}
	if fn := sarifF.Filename(rpt); !strings.HasSuffix(fn, ".sarif") {
		t.Errorf("SARIF filename should end in .sarif: %s", fn)
	}

	mdF := &MarkdownFormatter{}
	if fn := mdF.Filename(rpt); !strings.HasSuffix(fn, ".md") {
		t.Errorf("Markdown filename should end in .md: %s", fn)
	}
}

func TestSARIFSeverityMapping(t *testing.T) {
	tests := []struct {
		severity taxonomy.Severity
		want     string
	}{
		{taxonomy.SeverityCritical, "error"},
		{taxonomy.SeverityHigh, "error"},
		{taxonomy.SeverityMedium, "warning"},
		{taxonomy.SeverityLow, "note"},
		{taxonomy.SeverityInformational, "note"},
	}

	for _, tt := range tests {
		t.Run(string(tt.severity), func(t *testing.T) {
			got := sarifLevel(tt.severity)
			if got != tt.want {
				t.Errorf("sarifLevel(%s) = %s, want %s", tt.severity, got, tt.want)
			}
		})
	}
}
