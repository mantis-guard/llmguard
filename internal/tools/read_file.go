package tools

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ReadFileTool struct {
	targetDir   string
	maxFileSize int
}

func NewReadFileTool(targetDir string, maxFileSizeKB int) *ReadFileTool {
	return &ReadFileTool{
		targetDir:   targetDir,
		maxFileSize: maxFileSizeKB * 1024,
	}
}

func (t *ReadFileTool) Name() string {
	return "read_file"
}

func (t *ReadFileTool) Description() string {
	return `Read the contents of a file in the target codebase.
For large files, use start_line and end_line to read a specific range.`
}

func (t *ReadFileTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "Relative path from the project root",
			},
			"start_line": map[string]any{
				"type":        "integer",
				"description": "First line to read (1-indexed). Default: 1",
			},
			"end_line": map[string]any{
				"type":        "integer",
				"description": "Last line to read (inclusive). Default: end of file",
			},
		},
		"required": []string{"path"},
	}
}

func (t *ReadFileTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	relPath, ok := args["path"].(string)
	if !ok || relPath == "" {
		return "", fmt.Errorf("path is required")
	}

	if strings.Contains(relPath, "..") {
		return "", fmt.Errorf("path traversal not allowed")
	}

	fullPath := filepath.Join(t.targetDir, relPath)

	info, err := os.Stat(fullPath)
	if err != nil {
		return "", fmt.Errorf("cannot access file: %w", err)
	}

	if info.IsDir() {
		return "", fmt.Errorf("path is a directory, not a file")
	}

	file, err := os.Open(fullPath)
	if err != nil {
		return "", fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	totalLines := len(lines)
	language := detectLanguage(fullPath)

	startLine := 1
	if s, ok := args["start_line"].(float64); ok {
		startLine = int(s)
	}

	endLine := totalLines
	if e, ok := args["end_line"].(float64); ok {
		endLine = int(e)
	}

	if startLine < 1 {
		startLine = 1
	}
	if endLine > totalLines {
		endLine = totalLines
	}
	if startLine > endLine {
		startLine = endLine
	}

	if info.Size() > int64(t.maxFileSize) && startLine == 1 && endLine == totalLines {
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("File: %s (%d lines, %s) [TRUNCATED - file too large]\n\n",
			relPath, totalLines, language))

		sb.WriteString("First 100 lines:\n")
		for i := 0; i < 100 && i < len(lines); i++ {
			sb.WriteString(fmt.Sprintf("%5d | %s\n", i+1, lines[i]))
		}

		sb.WriteString("\n... [truncated] ...\n\n")
		sb.WriteString("Last 20 lines:\n")
		start := len(lines) - 20
		if start < 100 {
			start = 100
		}
		for i := start; i < len(lines); i++ {
			sb.WriteString(fmt.Sprintf("%5d | %s\n", i+1, lines[i]))
		}

		return sb.String(), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("File: %s (%d lines, %s)\n", relPath, totalLines, language))
	if startLine != 1 || endLine != totalLines {
		sb.WriteString(fmt.Sprintf("Showing lines %d-%d:\n", startLine, endLine))
	}
	sb.WriteString("\n")

	for i := startLine - 1; i < endLine; i++ {
		sb.WriteString(fmt.Sprintf("%5d | %s\n", i+1, lines[i]))
	}

	return sb.String(), nil
}
