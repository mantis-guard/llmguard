package tools

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ListFilesTool struct {
	targetDir string
	exclude   []string
}

func NewListFilesTool(targetDir string, exclude []string) *ListFilesTool {
	return &ListFilesTool{
		targetDir: targetDir,
		exclude:   exclude,
	}
}

func (t *ListFilesTool) Name() string {
	return "list_files"
}

func (t *ListFilesTool) Description() string {
	return `List files and directories in the target codebase. Returns file paths,
sizes, and detected languages. Use glob patterns to filter.`
}

func (t *ListFilesTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"pattern": map[string]any{
				"type":        "string",
				"description": "Glob pattern to filter files. Default: '**/*'",
			},
			"max_depth": map[string]any{
				"type":        "integer",
				"description": "Maximum directory depth. Default: 10",
			},
		},
	}
}

func (t *ListFilesTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	pattern := "**/*"
	if p, ok := args["pattern"].(string); ok && p != "" {
		pattern = p
	}

	maxDepth := 10
	if d, ok := args["max_depth"].(float64); ok {
		maxDepth = int(d)
	}

	type fileInfo struct {
		path     string
		lines    int
		language string
	}

	var files []fileInfo
	baseDepth := strings.Count(t.targetDir, string(os.PathSeparator))

	err := filepath.Walk(t.targetDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		relPath, _ := filepath.Rel(t.targetDir, path)
		currentDepth := strings.Count(path, string(os.PathSeparator)) - baseDepth

		if info.IsDir() {
			if t.shouldExclude(relPath) || currentDepth > maxDepth {
				return filepath.SkipDir
			}
			return nil
		}

		if t.shouldExclude(relPath) {
			return nil
		}

		if !matchPattern(relPath, pattern) {
			return nil
		}

		lines := countLines(path)
		lang := detectLanguage(path)

		files = append(files, fileInfo{
			path:     relPath,
			lines:    lines,
			language: lang,
		})

		return nil
	})

	if err != nil {
		return "", err
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].path < files[j].path
	})

	const maxFiles = 200
	truncated := false
	if len(files) > maxFiles {
		truncated = true
		files = files[:maxFiles]
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d files matching %q:\n", len(files), pattern))

	for _, f := range files {
		sb.WriteString(fmt.Sprintf("  %s (%d lines, %s)\n", f.path, f.lines, f.language))
	}

	if truncated {
		sb.WriteString(fmt.Sprintf("\n(Truncated to %d files. Use a more specific pattern to see more.)\n", maxFiles))
	}

	return sb.String(), nil
}

func (t *ListFilesTool) shouldExclude(path string) bool {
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

func matchPattern(path, pattern string) bool {
	// Handle "**/*" as "match everything"
	if pattern == "**/*" || pattern == "*" {
		return true
	}

	// Handle "**/*.ext" patterns - match by extension
	if strings.HasPrefix(pattern, "**/") {
		suffix := strings.TrimPrefix(pattern, "**/")
		// If it's like "**/*.py", check if the file matches the suffix
		if strings.HasPrefix(suffix, "*") {
			ext := strings.TrimPrefix(suffix, "*")
			return strings.HasSuffix(path, ext)
		}
		// If it's like "**/node_modules/**", check if path contains it
		suffix = strings.TrimSuffix(suffix, "/**")
		return strings.Contains(path, suffix)
	}

	// Handle patterns like "src/**/*.py"
	if strings.Contains(pattern, "**") {
		parts := strings.Split(pattern, "**")
		if len(parts) == 2 {
			prefix := strings.TrimSuffix(parts[0], "/")
			suffix := strings.TrimPrefix(parts[1], "/")
			hasPrefix := prefix == "" || strings.HasPrefix(path, prefix)
			hasSuffix := suffix == "" || suffix == "*"
			if !hasSuffix && strings.HasPrefix(suffix, "*") {
				ext := strings.TrimPrefix(suffix, "*")
				hasSuffix = strings.HasSuffix(path, ext)
			}
			return hasPrefix && hasSuffix
		}
	}

	// Standard glob matching
	matched, _ := filepath.Match(pattern, path)
	if matched {
		return true
	}

	matched, _ = filepath.Match(pattern, filepath.Base(path))
	return matched
}

func countLines(path string) int {
	file, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := 0
	for scanner.Scan() {
		lines++
	}
	return lines
}

func detectLanguage(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".py":
		return "Python"
	case ".ts", ".tsx":
		return "TypeScript"
	case ".js", ".jsx", ".mjs":
		return "JavaScript"
	case ".go":
		return "Go"
	case ".java":
		return "Java"
	case ".rs":
		return "Rust"
	case ".rb":
		return "Ruby"
	case ".php":
		return "PHP"
	case ".c", ".h":
		return "C"
	case ".cpp", ".hpp", ".cc":
		return "C++"
	case ".cs":
		return "C#"
	case ".md":
		return "Markdown"
	case ".yaml", ".yml":
		return "YAML"
	case ".json":
		return "JSON"
	case ".toml":
		return "TOML"
	case ".txt":
		return "Text"
	default:
		return "Unknown"
	}
}
