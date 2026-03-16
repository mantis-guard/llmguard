package report

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/llmguard/llmguard/internal/config"
	"github.com/llmguard/llmguard/internal/taxonomy"
)

type mockScanResult struct {
	findings    []Finding
	testCases   []TestCase
	duration    time.Duration
	tokensUsed  int
	stepsUsed   int
	stepsBudget int
	skills      []string
}

func (m *mockScanResult) GetFindings() []Finding     { return m.findings }
func (m *mockScanResult) GetTestCases() []TestCase   { return m.testCases }
func (m *mockScanResult) GetDuration() time.Duration { return m.duration }
func (m *mockScanResult) GetTokensUsed() int         { return m.tokensUsed }
func (m *mockScanResult) GetStepsUsed() int          { return m.stepsUsed }
func (m *mockScanResult) GetStepsBudget() int        { return m.stepsBudget }
func (m *mockScanResult) GetSkillsLoaded() []string  { return m.skills }

func TestNewReport(t *testing.T) {
	result := &mockScanResult{
		findings: []Finding{
			{
				ID:       "LLMG-0001",
				Title:    "Test Finding",
				Severity: taxonomy.SeverityHigh,
				Category: "LLM01",
			},
		},
		duration:    5 * time.Second,
		tokensUsed:  1000,
		stepsUsed:   10,
		stepsBudget: 100,
		skills:      []string{"langchain", "openai-sdk"},
	}

	config.InitConfig("", "", "", 0, 0, false, false, false)
	cfg := config.Get()
	report := NewReport(result, "/test/target", cfg)

	if report.Version != "0.1.0" {
		t.Errorf("Expected version 0.1.0, got %s", report.Version)
	}
	if report.TargetDir != "/test/target" {
		t.Errorf("Expected target dir /test/target, got %s", report.TargetDir)
	}
	if len(report.Findings) != 1 {
		t.Errorf("Expected 1 finding, got %d", len(report.Findings))
	}
	if report.AgentStats.StepsUsed != 10 {
		t.Errorf("Expected 10 steps used, got %d", report.AgentStats.StepsUsed)
	}
	if report.AgentStats.TokensUsed != 1000 {
		t.Errorf("Expected 1000 tokens used, got %d", report.AgentStats.TokensUsed)
	}
}

func TestComputeSummary(t *testing.T) {
	report := &Report{
		Findings: []Finding{
			{Severity: taxonomy.SeverityCritical, Category: "LLM01"},
			{Severity: taxonomy.SeverityCritical, Category: "LLM01"},
			{Severity: taxonomy.SeverityHigh, Category: "LLM02"},
			{Severity: taxonomy.SeverityMedium, Category: "LLM01"},
			{Severity: taxonomy.SeverityLow, Category: "LLM06"},
		},
		TestResults: []TestResult{
			{Status: TestPassed},
			{Status: TestPassed},
			{Status: TestFailed},
			{Status: TestError},
			{Status: TestSkipped},
		},
	}

	report.ComputeSummary()

	if report.Summary.TotalFindings != 5 {
		t.Errorf("Expected 5 findings, got %d", report.Summary.TotalFindings)
	}
	if report.Summary.FindingsBySeverity["critical"] != 2 {
		t.Errorf("Expected 2 critical findings, got %d", report.Summary.FindingsBySeverity["critical"])
	}
	if report.Summary.FindingsBySeverity["high"] != 1 {
		t.Errorf("Expected 1 high finding, got %d", report.Summary.FindingsBySeverity["high"])
	}
	if report.Summary.FindingsByCategory["LLM01"] != 3 {
		t.Errorf("Expected 3 LLM01 findings, got %d", report.Summary.FindingsByCategory["LLM01"])
	}
	if report.Summary.TotalTests != 5 {
		t.Errorf("Expected 5 tests, got %d", report.Summary.TotalTests)
	}
	if report.Summary.TestsPassed != 2 {
		t.Errorf("Expected 2 passed tests, got %d", report.Summary.TestsPassed)
	}
	if report.Summary.TestsFailed != 1 {
		t.Errorf("Expected 1 failed test, got %d", report.Summary.TestsFailed)
	}
}

func TestSaveAndLoadReport(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-report-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	report := &Report{
		Version:   "0.1.0",
		Timestamp: time.Now(),
		Duration:  10 * time.Second,
		TargetDir: "/test/target",
		Findings: []Finding{
			{
				ID:          "LLMG-0001",
				Title:       "Test Finding",
				Description: "A test vulnerability",
				Severity:    taxonomy.SeverityHigh,
				Category:    "LLM01",
				File:        "test.py",
				StartLine:   10,
				EndLine:     15,
				Evidence:    "user_input in prompt",
				Remediation: "Sanitize input",
			},
		},
		Summary: ReportSummary{
			TotalFindings:      1,
			FindingsBySeverity: map[string]int{"high": 1},
			FindingsByCategory: map[string]int{"LLM01": 1},
		},
	}

	if err := report.Save(tmpDir); err != nil {
		t.Fatalf("Failed to save report: %v", err)
	}

	// Verify file was created
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to read dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("Expected 1 file in output dir, got %d", len(entries))
	}

	// Load the report back
	loaded, err := LoadLatest(tmpDir)
	if err != nil {
		t.Fatalf("Failed to load report: %v", err)
	}

	if loaded.Version != "0.1.0" {
		t.Errorf("Loaded version mismatch: %s", loaded.Version)
	}
	if len(loaded.Findings) != 1 {
		t.Errorf("Expected 1 finding, got %d", len(loaded.Findings))
	}
	if loaded.Findings[0].Title != "Test Finding" {
		t.Errorf("Finding title mismatch: %s", loaded.Findings[0].Title)
	}
}

func TestLoadLatest_MultipleReports(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-report-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create multiple reports with different timestamps
	timestamps := []string{
		"2024-01-01T10-00-00",
		"2024-01-02T10-00-00",
		"2024-01-03T10-00-00",
	}

	for i, ts := range timestamps {
		content := []byte(`{"version":"0.1.0","findings":[{"title":"Report ` + string(rune('A'+i)) + `"}]}`)
		filename := filepath.Join(tmpDir, "scan-"+ts+".json")
		if err := os.WriteFile(filename, content, 0644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}
	}

	loaded, err := LoadLatest(tmpDir)
	if err != nil {
		t.Fatalf("Failed to load latest: %v", err)
	}

	// Should load the latest (2024-01-03)
	if len(loaded.Findings) != 1 || loaded.Findings[0].Title != "Report C" {
		t.Errorf("Should load the latest report, got findings: %+v", loaded.Findings)
	}
}

func TestLoadLatest_NoReports(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-report-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	_, err = LoadLatest(tmpDir)
	if err == nil {
		t.Error("Expected error when no reports exist")
	}
}

func TestTestStatus(t *testing.T) {
	statuses := map[TestStatus]string{
		TestPassed:  "pass",
		TestFailed:  "fail",
		TestError:   "error",
		TestSkipped: "skip",
	}

	for status, expected := range statuses {
		if string(status) != expected {
			t.Errorf("TestStatus %v should be %q", status, expected)
		}
	}
}

func TestTargetType(t *testing.T) {
	if TargetMCPServer != "mcp_server" {
		t.Errorf("TargetMCPServer should be 'mcp_server'")
	}
	if TargetLLMAPI != "llm_api" {
		t.Errorf("TargetLLMAPI should be 'llm_api'")
	}
}
