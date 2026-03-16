package agent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// FingerprintResult holds the detected language, frameworks, and code metrics
// for a target directory. Used to select relevant security skills.
type FingerprintResult struct {
	Language       string
	Frameworks     []FrameworkMatch
	DependencyFile string
	FileCount      int
	TotalLines     int
}

type FrameworkMatch struct {
	Name       string
	Version    string
	Confidence float64
	Evidence   string
	SkillName  string
}

var pythonFrameworkImports = map[string]string{
	"langchain":   "langchain",
	"crewai":      "crewai",
	"llama_index": "llamaindex",
	"openai":      "openai-sdk",
	"anthropic":   "anthropic-sdk",
	"haystack":    "haystack",
	"fastapi":     "fastapi-llm",
	"mcp":         "mcp-server",
	"autogen":     "autogen",
}

var tsFrameworkImports = map[string]string{
	"@langchain/":            "langchain-js",
	"openai":                 "openai-sdk",
	"@anthropic-ai/":         "anthropic-sdk",
	"ai":                     "vercel-ai-sdk",
	"@modelcontextprotocol/": "mcp-server",
}

// Fingerprint analyzes a directory to detect programming languages, LLM frameworks,
// and dependency files. No LLM calls are made; detection is purely heuristic.
func Fingerprint(targetDir string) (*FingerprintResult, error) {
	result := &FingerprintResult{
		Frameworks: make([]FrameworkMatch, 0),
	}

	if err := fingerprintDependencies(targetDir, result); err != nil {
		return nil, err
	}

	if err := fingerprintImports(targetDir, result); err != nil {
		return nil, err
	}

	if err := fingerprintStructure(targetDir, result); err != nil {
		return nil, err
	}

	if err := countFiles(targetDir, result); err != nil {
		return nil, err
	}

	result.Frameworks = deduplicateFrameworks(result.Frameworks)

	return result, nil
}

func fingerprintDependencies(targetDir string, result *FingerprintResult) error {
	depFiles := []struct {
		path     string
		language string
		parser   func(string, *FingerprintResult) error
	}{
		{"requirements.txt", "python", parseRequirementsTxt},
		{"pyproject.toml", "python", parsePyprojectToml},
		{"setup.py", "python", parseSetupPy},
		{"package.json", "typescript", parsePackageJSON},
		{"go.mod", "go", parseGoMod},
	}

	for _, df := range depFiles {
		path := filepath.Join(targetDir, df.path)
		if _, err := os.Stat(path); err == nil {
			result.DependencyFile = df.path
			result.Language = df.language
			if err := df.parser(path, result); err != nil {
				continue
			}
		}
	}

	return nil
}

func parseRequirementsTxt(path string, result *FingerprintResult) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := regexp.MustCompile(`[<>=!~]`).Split(line, 2)
		pkg := strings.TrimSpace(parts[0])
		version := ""
		if len(parts) > 1 {
			version = strings.TrimLeft(parts[1], "<>=!~")
		}

		if skill, ok := pythonFrameworkImports[pkg]; ok {
			result.Frameworks = append(result.Frameworks, FrameworkMatch{
				Name:       pkg,
				Version:    version,
				Confidence: 1.0,
				Evidence:   fmt.Sprintf("found in %s", filepath.Base(path)),
				SkillName:  skill,
			})
		}
	}

	return nil
}

func parsePyprojectToml(path string, result *FingerprintResult) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	for pkg, skill := range pythonFrameworkImports {
		if strings.Contains(string(content), pkg) {
			result.Frameworks = append(result.Frameworks, FrameworkMatch{
				Name:       pkg,
				Confidence: 0.9,
				Evidence:   "found in pyproject.toml",
				SkillName:  skill,
			})
		}
	}

	return nil
}

func parseSetupPy(path string, result *FingerprintResult) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	for pkg, skill := range pythonFrameworkImports {
		if strings.Contains(string(content), pkg) {
			result.Frameworks = append(result.Frameworks, FrameworkMatch{
				Name:       pkg,
				Confidence: 0.8,
				Evidence:   "found in setup.py",
				SkillName:  skill,
			})
		}
	}

	return nil
}

func parsePackageJSON(path string, result *FingerprintResult) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(content, &pkg); err != nil {
		return err
	}

	allDeps := make(map[string]string)
	for k, v := range pkg.Dependencies {
		allDeps[k] = v
	}
	for k, v := range pkg.DevDependencies {
		allDeps[k] = v
	}

	for depName, version := range allDeps {
		for importPattern, skill := range tsFrameworkImports {
			if strings.HasPrefix(depName, importPattern) || depName == importPattern {
				result.Frameworks = append(result.Frameworks, FrameworkMatch{
					Name:       depName,
					Version:    version,
					Confidence: 1.0,
					Evidence:   "found in package.json",
					SkillName:  skill,
				})
			}
		}
	}

	return nil
}

func parseGoMod(path string, result *FingerprintResult) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "openai") {
			result.Frameworks = append(result.Frameworks, FrameworkMatch{
				Name:       "openai-go",
				Confidence: 0.9,
				Evidence:   "found in go.mod",
				SkillName:  "openai-sdk",
			})
		}
		if strings.Contains(line, "anthropic") {
			result.Frameworks = append(result.Frameworks, FrameworkMatch{
				Name:       "anthropic-go",
				Confidence: 0.9,
				Evidence:   "found in go.mod",
				SkillName:  "anthropic-sdk",
			})
		}
	}

	return nil
}

func fingerprintImports(targetDir string, result *FingerprintResult) error {
	importCounts := make(map[string]int)

	err := filepath.Walk(targetDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") || info.Name() == "node_modules" ||
				info.Name() == "__pycache__" || info.Name() == ".venv" {
				return filepath.SkipDir
			}
			return nil
		}

		ext := filepath.Ext(path)
		if ext != ".py" && ext != ".ts" && ext != ".js" && ext != ".tsx" && ext != ".jsx" {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		var frameworks map[string]string
		if ext == ".py" {
			frameworks = pythonFrameworkImports
		} else {
			frameworks = tsFrameworkImports
		}

		for pattern := range frameworks {
			if strings.Contains(string(content), pattern) {
				importCounts[pattern]++
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	for pattern, count := range importCounts {
		var skill string
		if s, ok := pythonFrameworkImports[pattern]; ok {
			skill = s
		} else if s, ok := tsFrameworkImports[pattern]; ok {
			skill = s
		}

		if count > 0 {
			result.Frameworks = append(result.Frameworks, FrameworkMatch{
				Name:       pattern,
				Confidence: 0.7,
				Evidence:   fmt.Sprintf("found in %d import statements", count),
				SkillName:  skill,
			})
		}
	}

	return nil
}

func fingerprintStructure(targetDir string, result *FingerprintResult) error {
	structurePatterns := []struct {
		path       string
		framework  string
		skill      string
		confidence float64
	}{
		{"mcp.json", "MCP Server", "mcp-server", 0.9},
		{"mcp_server", "MCP Server", "mcp-server", 0.9},
		{"crew.py", "CrewAI", "crewai", 0.8},
		{"agents.yaml", "CrewAI", "crewai", 0.8},
	}

	for _, sp := range structurePatterns {
		path := filepath.Join(targetDir, sp.path)
		if _, err := os.Stat(path); err == nil {
			result.Frameworks = append(result.Frameworks, FrameworkMatch{
				Name:       sp.framework,
				Confidence: sp.confidence,
				Evidence:   fmt.Sprintf("found %s", sp.path),
				SkillName:  sp.skill,
			})
		}
	}

	return nil
}

func countFiles(targetDir string, result *FingerprintResult) error {
	err := filepath.Walk(targetDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") || info.Name() == "node_modules" ||
				info.Name() == "__pycache__" || info.Name() == ".venv" {
				return filepath.SkipDir
			}
			return nil
		}

		ext := filepath.Ext(path)
		if ext == ".py" || ext == ".ts" || ext == ".js" || ext == ".tsx" ||
			ext == ".jsx" || ext == ".go" {
			result.FileCount++

			content, err := os.ReadFile(path)
			if err == nil {
				result.TotalLines += strings.Count(string(content), "\n") + 1
			}
		}

		return nil
	})

	return err
}

func deduplicateFrameworks(frameworks []FrameworkMatch) []FrameworkMatch {
	seen := make(map[string]FrameworkMatch)

	for _, fw := range frameworks {
		key := fw.SkillName
		if existing, ok := seen[key]; ok {
			if fw.Confidence > existing.Confidence {
				seen[key] = fw
			}
		} else {
			seen[key] = fw
		}
	}

	result := make([]FrameworkMatch, 0, len(seen))
	for _, fw := range seen {
		result = append(result, fw)
	}

	return result
}

func (f *FingerprintResult) Summary() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Language: %s\n", f.Language))
	sb.WriteString(fmt.Sprintf("Files: %d (%d lines)\n", f.FileCount, f.TotalLines))
	if f.DependencyFile != "" {
		sb.WriteString(fmt.Sprintf("Dependency file: %s\n", f.DependencyFile))
	}
	sb.WriteString("\nDetected frameworks:\n")
	if len(f.Frameworks) == 0 {
		sb.WriteString("  (None detected)\n")
	} else {
		for _, fw := range f.Frameworks {
			version := fw.Version
			if version == "" {
				version = "unknown"
			}
			sb.WriteString(fmt.Sprintf("  - %s %s (confidence: %.0f%%, skill: %s)\n",
				fw.Name, version, fw.Confidence*100, fw.SkillName))
		}
	}
	return sb.String()
}

func (f *FingerprintResult) FrameworkNames() []string {
	names := make([]string, 0, len(f.Frameworks))
	for _, fw := range f.Frameworks {
		names = append(names, fw.Name)
	}
	return names
}
