package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFingerprint_EmptyDir(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-fingerprint-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	result, err := Fingerprint(tmpDir)
	if err != nil {
		t.Fatalf("Fingerprint failed: %v", err)
	}

	if len(result.Frameworks) != 0 {
		t.Errorf("Expected 0 frameworks for empty dir, got %d", len(result.Frameworks))
	}
}

func TestFingerprint_RequirementsTxt(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-fingerprint-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	requirements := `langchain>=0.1.0
anthropic>=0.25.0
openai>=1.0.0
crewai>=0.1.0
`
	if err := os.WriteFile(filepath.Join(tmpDir, "requirements.txt"), []byte(requirements), 0644); err != nil {
		t.Fatalf("Failed to write requirements.txt: %v", err)
	}

	result, err := Fingerprint(tmpDir)
	if err != nil {
		t.Fatalf("Fingerprint failed: %v", err)
	}

	if result.Language != "python" {
		t.Errorf("Expected language 'python', got %q", result.Language)
	}

	expectedSkills := map[string]bool{
		"langchain":     false,
		"openai-sdk":    false,
		"anthropic-sdk": false,
		"crewai":        false,
	}

	for _, fw := range result.Frameworks {
		if _, ok := expectedSkills[fw.SkillName]; ok {
			expectedSkills[fw.SkillName] = true
		}
	}

	for skill, found := range expectedSkills {
		if !found {
			t.Errorf("Should detect skill %s from requirements.txt", skill)
		}
	}
}

func TestFingerprint_PackageJSON(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-fingerprint-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	packageJSON := `{
  "name": "my-ai-app",
  "dependencies": {
    "ai": "^3.0.0",
    "openai": "^4.0.0"
  }
}`
	if err := os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(packageJSON), 0644); err != nil {
		t.Fatalf("Failed to write package.json: %v", err)
	}

	result, err := Fingerprint(tmpDir)
	if err != nil {
		t.Fatalf("Fingerprint failed: %v", err)
	}

	if result.Language != "typescript" {
		t.Errorf("Expected language 'typescript', got %q", result.Language)
	}

	foundVercelAI := false
	foundOpenAI := false
	for _, fw := range result.Frameworks {
		if fw.SkillName == "vercel-ai-sdk" {
			foundVercelAI = true
		}
		if fw.SkillName == "openai-sdk" {
			foundOpenAI = true
		}
	}

	if !foundVercelAI {
		t.Error("Should detect vercel-ai-sdk from package.json")
	}
	if !foundOpenAI {
		t.Error("Should detect openai-sdk from package.json")
	}
}

func TestFingerprint_ImportScanning(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-fingerprint-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	pythonCode := `from langchain.chains import LLMChain
from openai import OpenAI

chain = LLMChain(llm=llm, prompt=prompt)
`
	if err := os.WriteFile(filepath.Join(tmpDir, "app.py"), []byte(pythonCode), 0644); err != nil {
		t.Fatalf("Failed to write app.py: %v", err)
	}

	result, err := Fingerprint(tmpDir)
	if err != nil {
		t.Fatalf("Fingerprint failed: %v", err)
	}

	foundLangchain := false
	foundOpenAI := false
	for _, fw := range result.Frameworks {
		if fw.SkillName == "langchain" {
			foundLangchain = true
		}
		if fw.SkillName == "openai-sdk" {
			foundOpenAI = true
		}
	}

	if !foundLangchain {
		t.Error("Should detect langchain from imports")
	}
	if !foundOpenAI {
		t.Error("Should detect openai from imports")
	}
}

func TestFingerprint_MCPStructure(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-fingerprint-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create mcp.json file
	if err := os.WriteFile(filepath.Join(tmpDir, "mcp.json"), []byte(`{}`), 0644); err != nil {
		t.Fatalf("Failed to write mcp.json: %v", err)
	}

	result, err := Fingerprint(tmpDir)
	if err != nil {
		t.Fatalf("Fingerprint failed: %v", err)
	}

	foundMCP := false
	for _, fw := range result.Frameworks {
		if fw.SkillName == "mcp-server" {
			foundMCP = true
			break
		}
	}

	if !foundMCP {
		t.Error("Should detect MCP from mcp.json structure")
	}
}

func TestFingerprint_FileCount(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-fingerprint-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	files := []string{"main.py", "utils.py", "helpers.py"}
	for _, f := range files {
		content := "# Python file\nprint('hello')\n"
		if err := os.WriteFile(filepath.Join(tmpDir, f), []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}
	}

	result, err := Fingerprint(tmpDir)
	if err != nil {
		t.Fatalf("Fingerprint failed: %v", err)
	}

	if result.FileCount != 3 {
		t.Errorf("Expected 3 files, got %d", result.FileCount)
	}
	if result.TotalLines < 6 {
		t.Errorf("Expected at least 6 lines, got %d", result.TotalLines)
	}
}

func TestFingerprintResult_Summary(t *testing.T) {
	result := &FingerprintResult{
		Language:       "python",
		DependencyFile: "requirements.txt",
		FileCount:      10,
		TotalLines:     500,
		Frameworks: []FrameworkMatch{
			{Name: "langchain", Version: "0.1.0", Confidence: 1.0, SkillName: "langchain"},
		},
	}

	summary := result.Summary()

	if !strings.Contains(summary, "python") {
		t.Error("Summary should contain language")
	}
	if !strings.Contains(summary, "10") {
		t.Error("Summary should contain file count")
	}
	if !strings.Contains(summary, "langchain") {
		t.Error("Summary should contain framework names")
	}
}

func TestFingerprintResult_FrameworkNames(t *testing.T) {
	result := &FingerprintResult{
		Frameworks: []FrameworkMatch{
			{Name: "langchain", SkillName: "langchain"},
			{Name: "openai", SkillName: "openai-sdk"},
		},
	}

	names := result.FrameworkNames()
	if len(names) != 2 {
		t.Errorf("Expected 2 framework names, got %d", len(names))
	}
}

func TestFrameworkMatch(t *testing.T) {
	match := FrameworkMatch{
		Name:       "langchain",
		Version:    "0.1.0",
		Confidence: 0.9,
		Evidence:   "found in requirements.txt",
		SkillName:  "langchain",
	}

	if match.Name != "langchain" {
		t.Error("Name mismatch")
	}
	if match.Confidence != 0.9 {
		t.Error("Confidence mismatch")
	}
	if match.SkillName != "langchain" {
		t.Error("SkillName mismatch")
	}
}
