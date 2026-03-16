package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/llmguard/llmguard/internal/taxonomy"
)

func TestSARIFFormatter_Format(t *testing.T) {
	report := &Report{
		Version:   "0.1.0",
		TargetDir: "/test/project",
		Findings: []Finding{
			{
				ID:          "LLMG-0001",
				Title:       "Prompt Injection",
				Description: "User input directly in prompt",
				Severity:    taxonomy.SeverityCritical,
				Category:    "LLM01",
				File:        "src/chains/qa.py",
				StartLine:   15,
				EndLine:     20,
				Evidence:    "f\"Answer: {user_input}\"",
				Remediation: "Use PromptTemplate",
			},
			{
				ID:          "LLMG-0002",
				Title:       "Sensitive Data Exposure",
				Description: "API key in system prompt",
				Severity:    taxonomy.SeverityHigh,
				Category:    "LLM06",
				File:        "src/config.py",
				StartLine:   5,
				EndLine:     5,
				Evidence:    "api_key = 'sk-...'",
				Remediation: "Use environment variables",
			},
		},
	}

	formatter := &SARIFFormatter{}
	output, err := formatter.Format(report)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	// Verify it's valid JSON
	var sarif map[string]interface{}
	if err := json.Unmarshal(output, &sarif); err != nil {
		t.Fatalf("Output is not valid JSON: %v", err)
	}

	// Check SARIF structure
	if sarif["$schema"] == nil {
		t.Error("SARIF should have $schema")
	}
	if sarif["version"] != "2.1.0" {
		t.Errorf("SARIF version should be '2.1.0', got %v", sarif["version"])
	}

	runs := sarif["runs"].([]interface{})
	if len(runs) != 1 {
		t.Fatalf("Expected 1 run, got %d", len(runs))
	}

	run := runs[0].(map[string]interface{})
	results := run["results"].([]interface{})
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}
}

func TestSARIFFormatter_SeverityMapping(t *testing.T) {
	tests := []struct {
		severity   taxonomy.Severity
		sarifLevel string
	}{
		{taxonomy.SeverityCritical, "error"},
		{taxonomy.SeverityHigh, "error"},
		{taxonomy.SeverityMedium, "warning"},
		{taxonomy.SeverityLow, "note"},
		{taxonomy.SeverityInformational, "note"},
	}

	for _, tt := range tests {
		t.Run(string(tt.severity), func(t *testing.T) {
			report := &Report{
				Findings: []Finding{{
					ID:          "TEST-0001",
					Severity:    tt.severity,
					Title:       "Test",
					Description: "Test",
					Category:    "LLM01",
					File:        "test.py",
					StartLine:   1,
					EndLine:     1,
				}},
			}

			formatter := &SARIFFormatter{}
			output, err := formatter.Format(report)
			if err != nil {
				t.Fatalf("Format failed: %v", err)
			}

			if !strings.Contains(string(output), tt.sarifLevel) {
				t.Errorf("Output should contain SARIF level %q for severity %q", tt.sarifLevel, tt.severity)
			}
		})
	}
}

func TestSARIFFormatter_EmptyReport(t *testing.T) {
	report := &Report{
		Version:  "0.1.0",
		Findings: []Finding{},
	}

	formatter := &SARIFFormatter{}
	output, err := formatter.Format(report)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	var sarif map[string]interface{}
	if err := json.Unmarshal(output, &sarif); err != nil {
		t.Fatalf("Output is not valid JSON: %v", err)
	}

	runs := sarif["runs"].([]interface{})
	run := runs[0].(map[string]interface{})
	results := run["results"].([]interface{})
	if len(results) != 0 {
		t.Errorf("Expected 0 results for empty report, got %d", len(results))
	}
}

func TestSARIFFormatter_ValidLineNumbers(t *testing.T) {
	report := &Report{
		Findings: []Finding{{
			ID:        "TEST-0001",
			Severity:  taxonomy.SeverityHigh,
			Title:     "Test",
			File:      "src/main.py",
			StartLine: 10,
			EndLine:   15,
			Category:  "LLM01",
		}},
	}

	formatter := &SARIFFormatter{}
	output, err := formatter.Format(report)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	var sarif map[string]interface{}
	json.Unmarshal(output, &sarif)

	runs := sarif["runs"].([]interface{})
	run := runs[0].(map[string]interface{})
	results := run["results"].([]interface{})
	result := results[0].(map[string]interface{})
	locations := result["locations"].([]interface{})
	location := locations[0].(map[string]interface{})
	physicalLocation := location["physicalLocation"].(map[string]interface{})
	region := physicalLocation["region"].(map[string]interface{})

	if region["startLine"].(float64) != 10 {
		t.Errorf("startLine should be 10, got %v", region["startLine"])
	}
	if region["endLine"].(float64) != 15 {
		t.Errorf("endLine should be 15, got %v", region["endLine"])
	}
}

func TestSARIFFormatter_Filename(t *testing.T) {
	report := &Report{}
	// Timestamp defaults to zero time, which is fine for filename generation

	formatter := &SARIFFormatter{}
	filename := formatter.Filename(report)

	if !strings.HasPrefix(filename, "llmguard-report-") {
		t.Errorf("Filename should start with 'llmguard-report-', got %q", filename)
	}
	if !strings.HasSuffix(filename, ".sarif") {
		t.Errorf("Filename should end with '.sarif', got %q", filename)
	}
}
