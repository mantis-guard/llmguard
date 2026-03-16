package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewLoader(t *testing.T) {
	loader := NewLoader("")

	// Should have built-in skills
	available := loader.Available()
	if available == "" {
		t.Error("Loader should have built-in skills available")
	}
}

func TestLoader_GetBuiltIn(t *testing.T) {
	loader := NewLoader("")

	embeddedSkills := []string{
		"langchain",
		"openai-sdk",
		"anthropic-sdk",
		"mcp-server",
		"general-llm",
	}

	for _, name := range embeddedSkills {
		t.Run(name, func(t *testing.T) {
			content, err := loader.Get(name)
			if err != nil {
				t.Fatalf("Failed to get embedded skill %q: %v", name, err)
			}

			if content == "" {
				t.Errorf("Skill content should not be empty")
			}
		})
	}
}

func TestLoader_GetNotFound(t *testing.T) {
	loader := NewLoader("")

	_, err := loader.Get("nonexistent-skill")
	if err == nil {
		t.Error("Expected error for non-existent skill")
	}
}

func TestLoader_CustomSkills(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-skills-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	skillContent := `# Custom Skill: My Framework

## Overview
This is a custom skill for testing.

## Vulnerability Patterns
- Pattern 1: Direct user input in prompts
- Pattern 2: Unvalidated tool output

## Remediation
Always validate and sanitize.
`
	skillPath := filepath.Join(tmpDir, "my-framework.md")
	if err := os.WriteFile(skillPath, []byte(skillContent), 0644); err != nil {
		t.Fatalf("Failed to write skill file: %v", err)
	}

	loader := NewLoader(tmpDir)

	content, err := loader.Get("my-framework")
	if err != nil {
		t.Fatalf("Failed to get custom skill: %v", err)
	}

	if !strings.Contains(content, "Custom Skill: My Framework") {
		t.Errorf("Skill content should contain title")
	}
}

func TestLoader_CustomOverridesBuiltIn(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-skills-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	customContent := `# Custom Override for LangChain

This is a custom override.
`
	skillPath := filepath.Join(tmpDir, "langchain.md")
	if err := os.WriteFile(skillPath, []byte(customContent), 0644); err != nil {
		t.Fatalf("Failed to write skill file: %v", err)
	}

	loader := NewLoader(tmpDir)

	content, err := loader.Get("langchain")
	if err != nil {
		t.Fatalf("Failed to get skill: %v", err)
	}

	// Custom should take precedence
	if !strings.Contains(content, "Custom Override") {
		t.Errorf("Custom skill should override built-in")
	}
}

func TestLoader_Entries(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-skills-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create custom skills
	for _, name := range []string{"custom1", "custom2"} {
		content := "# " + name + "\n\nDescription for " + name
		path := filepath.Join(tmpDir, name+".md")
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write skill: %v", err)
		}
	}

	loader := NewLoader(tmpDir)
	entries := loader.Entries()

	if len(entries) < 2 {
		t.Errorf("Expected at least 2 entries, got %d", len(entries))
	}

	// Verify custom skills have IsCustom flag
	customCount := 0
	for _, entry := range entries {
		if entry.IsCustom {
			customCount++
		}
	}

	if customCount != 2 {
		t.Errorf("Expected 2 custom skills, got %d", customCount)
	}
}

func TestLoader_Available(t *testing.T) {
	loader := NewLoader("")
	available := loader.Available()

	expectedSkills := []string{"langchain", "openai-sdk"}
	for _, skill := range expectedSkills {
		if !strings.Contains(available, skill) {
			t.Errorf("Available should contain %q, got %q", skill, available)
		}
	}
}

func TestLoader_Manifest(t *testing.T) {
	loader := NewLoader("")
	manifest := loader.Manifest()

	if !strings.Contains(manifest, "-") {
		t.Error("Manifest should contain bullet points")
	}
	if !strings.Contains(manifest, "langchain") {
		t.Error("Manifest should contain langchain skill")
	}
}

func TestSkillEntry(t *testing.T) {
	entry := SkillEntry{
		Name:        "test-skill",
		Description: "A test skill",
		Frameworks:  "langchain, openai",
		IsCustom:    true,
	}

	if entry.Name != "test-skill" {
		t.Errorf("Name mismatch")
	}
	if entry.Description != "A test skill" {
		t.Errorf("Description mismatch")
	}
	if !entry.IsCustom {
		t.Errorf("IsCustom should be true")
	}
}
