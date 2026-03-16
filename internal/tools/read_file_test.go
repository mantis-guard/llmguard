package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFileTool_Execute(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a test file with known content
	testContent := `line 1
line 2
line 3
line 4
line 5
line 6
line 7
line 8
line 9
line 10`
	testFile := filepath.Join(tmpDir, "test.py")
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	tool := NewReadFileTool(tmpDir, 500)

	tests := []struct {
		name             string
		args             map[string]any
		shouldContain    []string
		shouldNotContain []string
		expectError      bool
	}{
		{
			name: "read entire file",
			args: map[string]any{
				"path": "test.py",
			},
			shouldContain: []string{"line 1", "line 5", "line 10"},
		},
		{
			name: "read with start line",
			args: map[string]any{
				"path":       "test.py",
				"start_line": float64(3),
			},
			shouldContain:    []string{"line 3", "line 10"},
			shouldNotContain: []string{"    1 |", "    2 |"},
		},
		{
			name: "read with end line",
			args: map[string]any{
				"path":     "test.py",
				"end_line": float64(5),
			},
			shouldContain:    []string{"line 1", "line 5"},
			shouldNotContain: []string{"line 6", "line 10"},
		},
		{
			name: "read line range",
			args: map[string]any{
				"path":       "test.py",
				"start_line": float64(3),
				"end_line":   float64(7),
			},
			shouldContain:    []string{"line 3", "line 7"},
			shouldNotContain: []string{"line 1", "line 2", "line 8", "line 10"},
		},
		{
			name: "file not found",
			args: map[string]any{
				"path": "nonexistent.py",
			},
			expectError: true,
		},
		{
			name: "path traversal blocked",
			args: map[string]any{
				"path": "../../../etc/passwd",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

func TestReadFileTool_LineNumbers(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	testContent := "first\nsecond\nthird\n"
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	tool := NewReadFileTool(tmpDir, 500)
	result, err := tool.Execute(context.Background(), map[string]any{
		"path": "test.txt",
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Check that line numbers are present
	if !strings.Contains(result, "1 |") {
		t.Errorf("Line 1 should have line number. Result:\n%s", result)
	}
	if !strings.Contains(result, "2 |") {
		t.Errorf("Line 2 should have line number. Result:\n%s", result)
	}
	if !strings.Contains(result, "3 |") {
		t.Errorf("Line 3 should have line number. Result:\n%s", result)
	}
}

func TestReadFileTool_DetectsLanguage(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	files := map[string]string{
		"test.py": "Python",
		"test.ts": "TypeScript",
		"test.go": "Go",
		"test.js": "JavaScript",
	}

	tool := NewReadFileTool(tmpDir, 500)

	for filename, expectedLang := range files {
		testFile := filepath.Join(tmpDir, filename)
		if err := os.WriteFile(testFile, []byte("content"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		result, err := tool.Execute(context.Background(), map[string]any{
			"path": filename,
		})
		if err != nil {
			t.Fatalf("Execute failed for %s: %v", filename, err)
		}

		if !strings.Contains(result, expectedLang) {
			t.Errorf("Result for %s should contain language %q. Result:\n%s", filename, expectedLang, result)
		}
	}
}

func TestReadFileTool_DirectoryRejected(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	subDir := filepath.Join(tmpDir, "subdir")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}

	tool := NewReadFileTool(tmpDir, 500)
	_, err = tool.Execute(context.Background(), map[string]any{
		"path": "subdir",
	})

	if err == nil {
		t.Errorf("Expected error when trying to read a directory")
	}
}
