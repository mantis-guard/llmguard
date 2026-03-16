package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		pattern  string
		expected bool
	}{
		// Universal match patterns
		{"match all with **/*", "src/main.py", "**/*", true},
		{"match all nested with **/*", "deep/nested/path/file.ts", "**/*", true},
		{"match all root file with **/*", "file.go", "**/*", true},
		{"match all with *", "file.py", "*", true},

		// Extension patterns
		{"match py extension", "src/main.py", "**/*.py", true},
		{"match py in nested dir", "a/b/c/d/file.py", "**/*.py", true},
		{"no match wrong extension", "src/main.go", "**/*.py", false},
		{"match ts extension", "components/Button.tsx", "**/*.tsx", true},
		{"match js extension", "utils/helper.js", "**/*.js", true},

		// Directory patterns
		{"match node_modules", "node_modules/package/index.js", "**/node_modules/**", true},
		{"match nested node_modules", "frontend/node_modules/react/index.js", "**/node_modules/**", true},
		{"no match without node_modules", "src/components/index.js", "**/node_modules/**", false},
		{"match venv", ".venv/lib/python/site.py", "**/.venv/**", true},
		{"match pycache", "__pycache__/module.pyc", "**/__pycache__/**", true},

		// Prefix patterns
		{"match src prefix", "src/main.py", "src/**/*.py", true},
		{"match src nested", "src/utils/helper.py", "src/**/*.py", true},
		{"no match different prefix", "lib/main.py", "src/**/*.py", false},

		// Simple glob patterns
		{"simple glob match", "test_main.py", "test_*.py", true},
		{"simple glob no match", "main_test.py", "test_*.py", false},
		{"glob with extension", "config.yaml", "*.yaml", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchPattern(tt.path, tt.pattern)
			if result != tt.expected {
				t.Errorf("matchPattern(%q, %q) = %v, want %v", tt.path, tt.pattern, result, tt.expected)
			}
		})
	}
}

func TestListFilesTool_Execute(t *testing.T) {
	// Create a temporary directory structure for testing
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test file structure
	testFiles := []string{
		"main.py",
		"src/app.py",
		"src/utils/helper.py",
		"src/utils/constants.py",
		"tests/test_app.py",
		"frontend/index.ts",
		"frontend/components/Button.tsx",
		"config.yaml",
		"README.md",
	}

	for _, f := range testFiles {
		fullPath := filepath.Join(tmpDir, f)
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("Failed to create dir %s: %v", dir, err)
		}
		content := "# " + f + "\nline 2\nline 3\n"
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", f, err)
		}
	}

	tests := []struct {
		name          string
		pattern       string
		exclude       []string
		minFiles      int
		maxFiles      int
		shouldContain []string
		shouldExclude []string
	}{
		{
			name:          "list all files",
			pattern:       "**/*",
			exclude:       []string{},
			minFiles:      9,
			maxFiles:      9,
			shouldContain: []string{"main.py", "src/app.py", "frontend/index.ts"},
		},
		{
			name:          "list only python files",
			pattern:       "**/*.py",
			exclude:       []string{},
			minFiles:      5,
			maxFiles:      5,
			shouldContain: []string{"main.py", "src/app.py"},
			shouldExclude: []string{"frontend/index.ts", "config.yaml"},
		},
		{
			name:          "exclude tests",
			pattern:       "**/*",
			exclude:       []string{"**/tests/**", "**/test_*.py"},
			minFiles:      7,
			maxFiles:      8,
			shouldExclude: []string{"tests/test_app.py"},
		},
		{
			name:          "list typescript files",
			pattern:       "**/*.ts",
			exclude:       []string{},
			minFiles:      1,
			maxFiles:      1,
			shouldContain: []string{"frontend/index.ts"},
		},
		{
			name:          "list tsx files",
			pattern:       "**/*.tsx",
			exclude:       []string{},
			minFiles:      1,
			maxFiles:      1,
			shouldContain: []string{"frontend/components/Button.tsx"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := NewListFilesTool(tmpDir, tt.exclude)
			result, err := tool.Execute(context.Background(), map[string]any{
				"pattern": tt.pattern,
			})
			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			// Count files in result
			lines := 0
			for _, line := range splitLines(result) {
				if len(line) > 2 && line[:2] == "  " {
					lines++
				}
			}

			if lines < tt.minFiles {
				t.Errorf("Expected at least %d files, got %d. Result:\n%s", tt.minFiles, lines, result)
			}
			if lines > tt.maxFiles {
				t.Errorf("Expected at most %d files, got %d. Result:\n%s", tt.maxFiles, lines, result)
			}

			for _, shouldContain := range tt.shouldContain {
				if !containsString(result, shouldContain) {
					t.Errorf("Result should contain %q but doesn't. Result:\n%s", shouldContain, result)
				}
			}

			for _, shouldExclude := range tt.shouldExclude {
				if containsString(result, shouldExclude) {
					t.Errorf("Result should not contain %q but does. Result:\n%s", shouldExclude, result)
				}
			}
		})
	}
}

func TestListFilesTool_ExcludesDotFiles(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create files including hidden ones
	testFiles := []string{
		"main.py",
		".env",
		".gitignore",
		".hidden/secret.py",
	}

	for _, f := range testFiles {
		fullPath := filepath.Join(tmpDir, f)
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("Failed to create dir: %v", err)
		}
		if err := os.WriteFile(fullPath, []byte("content"), 0644); err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}
	}

	tool := NewListFilesTool(tmpDir, []string{})
	result, err := tool.Execute(context.Background(), map[string]any{})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Should only find main.py, not hidden files
	if !containsString(result, "main.py") {
		t.Errorf("Should contain main.py")
	}
	if containsString(result, ".env") {
		t.Errorf("Should not contain .env (hidden file)")
	}
	if containsString(result, ".gitignore") {
		t.Errorf("Should not contain .gitignore (hidden file)")
	}
	if containsString(result, "secret.py") {
		t.Errorf("Should not contain files in hidden directories")
	}
}

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"main.py", "Python"},
		{"app.ts", "TypeScript"},
		{"component.tsx", "TypeScript"},
		{"index.js", "JavaScript"},
		{"Button.jsx", "JavaScript"},
		{"main.go", "Go"},
		{"App.java", "Java"},
		{"lib.rs", "Rust"},
		{"config.yaml", "YAML"},
		{"config.yml", "YAML"},
		{"data.json", "JSON"},
		{"README.md", "Markdown"},
		{"unknown.xyz", "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := detectLanguage(tt.path)
			if result != tt.expected {
				t.Errorf("detectLanguage(%q) = %q, want %q", tt.path, result, tt.expected)
			}
		})
	}
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
