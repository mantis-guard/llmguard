package tools

import (
	"context"
	"testing"

	"github.com/llmguard/llmguard/internal/report"
)

func TestCreateFindingTool_Execute(t *testing.T) {
	tests := []struct {
		name        string
		args        map[string]any
		expectError bool
		checkResult func(t *testing.T, result string, findings []report.Finding)
	}{
		{
			name: "valid finding",
			args: map[string]any{
				"title":       "Prompt Injection via f-string",
				"description": "User input directly interpolated into prompt",
				"severity":    "critical",
				"category":    "LLM01",
				"file":        "src/chains/qa.py",
				"start_line":  float64(15),
				"end_line":    float64(20),
				"evidence":    "prompt = f\"Answer: {user_input}\"",
				"remediation": "Use PromptTemplate with input variables",
				"framework":   "langchain",
			},
			expectError: false,
			checkResult: func(t *testing.T, result string, findings []report.Finding) {
				if len(findings) != 1 {
					t.Errorf("Expected 1 finding, got %d", len(findings))
					return
				}
				f := findings[0]
				if f.Title != "Prompt Injection via f-string" {
					t.Errorf("Wrong title: %s", f.Title)
				}
				if f.Severity != "critical" {
					t.Errorf("Wrong severity: %s", f.Severity)
				}
				if f.Category != "LLM01" {
					t.Errorf("Wrong category: %s", f.Category)
				}
				if f.StartLine != 15 || f.EndLine != 20 {
					t.Errorf("Wrong line numbers: %d-%d", f.StartLine, f.EndLine)
				}
				if f.ID == "" {
					t.Errorf("Finding should have an ID")
				}
			},
		},
		{
			name: "all severity levels",
			args: map[string]any{
				"title":       "Test Finding",
				"description": "Description",
				"severity":    "high",
				"category":    "LLM02",
				"file":        "test.py",
				"start_line":  float64(1),
				"end_line":    float64(1),
				"evidence":    "code",
				"remediation": "fix it",
			},
			expectError: false,
			checkResult: func(t *testing.T, result string, findings []report.Finding) {
				if len(findings) != 1 {
					t.Errorf("Expected 1 finding, got %d", len(findings))
					return
				}
				if findings[0].Severity != "high" {
					t.Errorf("Wrong severity: %s", findings[0].Severity)
				}
			},
		},
		{
			name: "missing required field - title",
			args: map[string]any{
				"description": "Description",
				"severity":    "high",
				"category":    "LLM01",
				"file":        "test.py",
				"start_line":  float64(1),
				"end_line":    float64(1),
				"evidence":    "code",
				"remediation": "fix it",
			},
			expectError: true,
		},
		{
			name: "missing required field - evidence",
			args: map[string]any{
				"title":       "Test",
				"description": "Description",
				"severity":    "high",
				"category":    "LLM01",
				"file":        "test.py",
				"start_line":  float64(1),
				"end_line":    float64(1),
				"remediation": "fix it",
			},
			expectError: true,
		},
		{
			name: "invalid OWASP category",
			args: map[string]any{
				"title":       "Test",
				"description": "Description",
				"severity":    "high",
				"category":    "INVALID",
				"file":        "test.py",
				"start_line":  float64(1),
				"end_line":    float64(1),
				"evidence":    "code",
				"remediation": "fix it",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := make([]report.Finding, 0)
			collector := &FindingCollector{Findings: &findings}

			tool := NewCreateFindingTool()
			tool.collector = collector

			result, err := tool.Execute(context.Background(), tt.args)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none. Result: %s", result)
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, result, findings)
			}
		})
	}
}

func TestCreateFindingTool_GeneratesUniqueIDs(t *testing.T) {
	findings := make([]report.Finding, 0)
	collector := &FindingCollector{Findings: &findings}

	tool := NewCreateFindingTool()
	tool.collector = collector

	baseArgs := map[string]any{
		"title":       "Test Finding",
		"description": "Description",
		"severity":    "medium",
		"category":    "LLM01",
		"file":        "test.py",
		"start_line":  float64(1),
		"end_line":    float64(1),
		"evidence":    "code",
		"remediation": "fix it",
	}

	// Create multiple findings
	for i := 0; i < 5; i++ {
		_, err := tool.Execute(context.Background(), baseArgs)
		if err != nil {
			t.Fatalf("Failed to create finding: %v", err)
		}
	}

	if len(findings) != 5 {
		t.Fatalf("Expected 5 findings, got %d", len(findings))
	}

	// Check all IDs are unique
	ids := make(map[string]bool)
	for _, f := range findings {
		if ids[f.ID] {
			t.Errorf("Duplicate ID found: %s", f.ID)
		}
		ids[f.ID] = true
	}

	// Check IDs follow expected pattern
	expectedIDs := []string{"LLMG-0001", "LLMG-0002", "LLMG-0003", "LLMG-0004", "LLMG-0005"}
	for i, f := range findings {
		if f.ID != expectedIDs[i] {
			t.Errorf("Expected ID %s, got %s", expectedIDs[i], f.ID)
		}
	}
}
