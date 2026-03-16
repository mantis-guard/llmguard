package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchCodeTool_Execute(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test files with searchable content
	files := map[string]string{
		"main.py": `from langchain import LLMChain
def create_chain():
    chain = LLMChain(llm=llm, prompt=prompt)
    return chain.invoke(user_input)
`,
		"utils/helper.py": `import openai
def call_openai(prompt):
    return openai.ChatCompletion.create(
        model="gpt-4",
        messages=[{"role": "user", "content": prompt}]
    )
`,
		"config.yaml": `provider: openai
model: gpt-4o
api_key: sk-secret-key
`,
		"app.ts": `import { OpenAI } from 'openai';
const client = new OpenAI();
const response = await client.chat.completions.create({
    model: "gpt-4",
    messages: [{ role: "user", content: userInput }]
});
`,
	}

	for path, content := range files {
		fullPath := filepath.Join(tmpDir, path)
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("Failed to create dir: %v", err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}
	}

	tool := NewSearchCodeTool(tmpDir, []string{})

	tests := []struct {
		name             string
		args             map[string]any
		shouldContain    []string
		shouldNotContain []string
		minMatches       int
	}{
		{
			name: "search literal string",
			args: map[string]any{
				"pattern": "langchain",
			},
			shouldContain: []string{"main.py", "langchain"},
			minMatches:    1,
		},
		{
			name: "search openai across files",
			args: map[string]any{
				"pattern": "openai",
			},
			shouldContain: []string{"utils/helper.py", "config.yaml", "app.ts"},
			minMatches:    3,
		},
		{
			name: "search with regex",
			args: map[string]any{
				"pattern":  "gpt-4[o]?",
				"is_regex": true,
			},
			shouldContain: []string{"gpt-4"},
			minMatches:    2,
		},
		{
			name: "search with file pattern filter",
			args: map[string]any{
				"pattern":      "openai",
				"file_pattern": "**/*.py",
			},
			shouldContain:    []string{"helper.py"},
			shouldNotContain: []string{"app.ts", "config.yaml"},
		},
		{
			name: "search for potential secret",
			args: map[string]any{
				"pattern": "sk-",
			},
			shouldContain: []string{"config.yaml", "sk-secret-key"},
			minMatches:    1,
		},
		{
			name: "search case insensitive by default",
			args: map[string]any{
				"pattern": "LLMChain",
			},
			shouldContain: []string{"main.py"},
			minMatches:    1,
		},
		{
			name: "no matches returns empty",
			args: map[string]any{
				"pattern": "nonexistent_pattern_xyz",
			},
			shouldContain: []string{"Found 0 matches"},
			minMatches:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tool.Execute(context.Background(), tt.args)
			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			for _, s := range tt.shouldContain {
				if !strings.Contains(result, s) {
					t.Errorf("Result should contain %q. Result:\n%s", s, result)
				}
			}

			for _, s := range tt.shouldNotContain {
				if strings.Contains(result, s) {
					t.Errorf("Result should not contain %q. Result:\n%s", s, result)
				}
			}
		})
	}
}

func TestSearchCodeTool_MaxResults(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a file with many matches
	var content strings.Builder
	for i := 0; i < 100; i++ {
		content.WriteString("match_pattern_here\n")
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "many_matches.txt"), []byte(content.String()), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	tool := NewSearchCodeTool(tmpDir, []string{})
	result, err := tool.Execute(context.Background(), map[string]any{
		"pattern":     "match_pattern_here",
		"max_results": float64(10),
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Should indicate truncation by showing "showing first 10" in output
	if !strings.Contains(result, "showing first 10") {
		t.Errorf("Should indicate results are truncated. Result:\n%s", result)
	}

	// Should report 100 total matches but show only 10
	if !strings.Contains(result, "100 matches") {
		t.Errorf("Should report 100 total matches. Result header:\n%s", result[:min(200, len(result))])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestSearchCodeTool_InvalidRegex(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := os.WriteFile(filepath.Join(tmpDir, "test.txt"), []byte("content"), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	tool := NewSearchCodeTool(tmpDir, []string{})
	_, err = tool.Execute(context.Background(), map[string]any{
		"pattern":  "[invalid(regex",
		"is_regex": true,
	})

	if err == nil {
		t.Errorf("Expected error for invalid regex")
	}
}

func TestSearchCodeTool_ContextLines(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	content := `line 1
line 2
line 3 FINDME
line 4
line 5`
	if err := os.WriteFile(filepath.Join(tmpDir, "test.txt"), []byte(content), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	tool := NewSearchCodeTool(tmpDir, []string{})
	result, err := tool.Execute(context.Background(), map[string]any{
		"pattern": "FINDME",
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Should include context lines
	if !strings.Contains(result, "line 2") {
		t.Errorf("Should include context line before match. Result:\n%s", result)
	}
	if !strings.Contains(result, "line 4") {
		t.Errorf("Should include context line after match. Result:\n%s", result)
	}
}
