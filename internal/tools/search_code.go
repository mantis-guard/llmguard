package tools

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type SearchCodeTool struct {
	targetDir string
	exclude   []string
}

func NewSearchCodeTool(targetDir string, exclude []string) *SearchCodeTool {
	return &SearchCodeTool{
		targetDir: targetDir,
		exclude:   exclude,
	}
}

func (t *SearchCodeTool) Name() string {
	return "search_code"
}

func (t *SearchCodeTool) Description() string {
	return `Search for a text pattern across all files in the codebase.
Supports literal strings and regular expressions. Returns matching lines
with file paths and line numbers.`
}

func (t *SearchCodeTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"pattern": map[string]any{
				"type":        "string",
				"description": "Search pattern (literal string or regex)",
			},
			"is_regex": map[string]any{
				"type":        "boolean",
				"description": "Whether pattern is a regex. Default: false",
			},
			"file_pattern": map[string]any{
				"type":        "string",
				"description": "Glob to restrict search to specific files",
			},
			"max_results": map[string]any{
				"type":        "integer",
				"description": "Maximum results to return. Default: 50",
			},
		},
		"required": []string{"pattern"},
	}
}

func (t *SearchCodeTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	pattern, ok := args["pattern"].(string)
	if !ok || pattern == "" {
		return "", fmt.Errorf("pattern is required")
	}

	isRegex := false
	if r, ok := args["is_regex"].(bool); ok {
		isRegex = r
	}

	filePattern := ""
	if fp, ok := args["file_pattern"].(string); ok {
		filePattern = fp
	}

	maxResults := 50
	if m, ok := args["max_results"].(float64); ok {
		maxResults = int(m)
	}

	var re *regexp.Regexp
	if isRegex {
		var err error
		re, err = regexp.Compile(pattern)
		if err != nil {
			return "", fmt.Errorf("invalid regex: %w", err)
		}
	}

	type match struct {
		file    string
		lineNum int
		content string
		context []string
	}

	var matches []match
	totalMatches := 0

	err := filepath.Walk(t.targetDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		relPath, _ := filepath.Rel(t.targetDir, path)

		if info.IsDir() {
			if t.shouldExclude(relPath) {
				return filepath.SkipDir
			}
			return nil
		}

		if t.shouldExclude(relPath) {
			return nil
		}

		if filePattern != "" && !matchPattern(relPath, filePattern) {
			return nil
		}

		ext := filepath.Ext(path)
		if !isTextFile(ext) {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		var lines []string
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}

		for i, line := range lines {
			var matched bool
			if isRegex {
				matched = re.MatchString(line)
			} else {
				matched = strings.Contains(line, pattern)
			}

			if matched {
				totalMatches++
				if len(matches) < maxResults {
					ctx := getContext(lines, i, 2)
					matches = append(matches, match{
						file:    relPath,
						lineNum: i + 1,
						content: line,
						context: ctx,
					})
				}
			}
		}

		return nil
	})

	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d matches for %q", totalMatches, pattern))
	if totalMatches > maxResults {
		sb.WriteString(fmt.Sprintf(" (showing first %d)", maxResults))
	}
	sb.WriteString(":\n\n")

	for _, m := range matches {
		sb.WriteString(fmt.Sprintf("%s:%d\n", m.file, m.lineNum))
		for _, ctx := range m.context {
			sb.WriteString(fmt.Sprintf("  %s\n", ctx))
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

func (t *SearchCodeTool) shouldExclude(path string) bool {
	// Skip root directory check (relPath = "." or empty)
	if path == "." || path == "" {
		return false
	}

	for _, pattern := range t.exclude {
		if matchPattern(path, pattern) {
			return true
		}
	}

	// Exclude hidden files/directories (starting with .)
	return strings.HasPrefix(filepath.Base(path), ".")
}

func getContext(lines []string, index, contextLines int) []string {
	start := index - contextLines
	if start < 0 {
		start = 0
	}
	end := index + contextLines + 1
	if end > len(lines) {
		end = len(lines)
	}

	result := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		prefix := "  "
		if i == index {
			prefix = "> "
		}
		result = append(result, fmt.Sprintf("%s%4d | %s", prefix, i+1, lines[i]))
	}

	return result
}

func isTextFile(ext string) bool {
	textExts := map[string]bool{
		".py": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true,
		".go": true, ".java": true, ".rs": true, ".rb": true, ".php": true,
		".c": true, ".h": true, ".cpp": true, ".hpp": true, ".cc": true,
		".cs": true, ".swift": true, ".kt": true, ".scala": true,
		".md": true, ".txt": true, ".yaml": true, ".yml": true, ".json": true,
		".toml": true, ".xml": true, ".html": true, ".css": true, ".scss": true,
		".sql": true, ".sh": true, ".bash": true, ".zsh": true,
	}
	return textExts[ext]
}
