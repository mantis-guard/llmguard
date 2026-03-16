package ast

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

type Language string

const (
	LangPython     Language = "python"
	LangTypeScript Language = "typescript"
	LangJavaScript Language = "javascript"
	LangGo         Language = "go"
)

type ParserPool struct {
	parsers map[Language]bool
}

func NewParserPool() *ParserPool {
	pool := &ParserPool{parsers: make(map[Language]bool)}
	pool.parsers[LangPython] = true
	pool.parsers[LangTypeScript] = true
	pool.parsers[LangJavaScript] = true
	pool.parsers[LangGo] = true
	return pool
}

func (p *ParserPool) Supports(lang Language) bool {
	return p.parsers[lang]
}

func DetectLanguage(filepath string) (Language, bool) {
	ext := path.Ext(filepath)
	switch ext {
	case ".py":
		return LangPython, true
	case ".ts", ".tsx":
		return LangTypeScript, true
	case ".js", ".jsx", ".mjs":
		return LangJavaScript, true
	case ".go":
		return LangGo, true
	default:
		return "", false
	}
}

type QueryMatch struct {
	StartLine int
	EndLine   int
	Text      string
	NodeType  string
}

func SimplePatternMatch(source []byte, lang Language, pattern string, params map[string]string) ([]QueryMatch, error) {
	lines := strings.Split(string(source), "\n")
	var matches []QueryMatch

	switch pattern {
	case "imports":
		matches = findImports(lines, lang, params)
	case "string_literals":
		matches = findStringLiterals(lines, params)
	case "function_definitions":
		matches = findFunctionDefinitions(lines, lang, params)
	case "function_calls":
		matches = findFunctionCalls(lines, lang, params)
	case "class_definitions":
		matches = findClassDefinitions(lines, lang, params)
	case "f_string_expressions":
		matches = findFStrings(lines)
	case "decorator_usage":
		matches = findDecorators(lines, params)
	case "variable_assignments":
		matches = findVariableAssignments(lines, params)
	case "comments":
		matches = findComments(lines, lang)
	default:
		return nil, fmt.Errorf("unknown pattern: %s", pattern)
	}

	return matches, nil
}

func findImports(lines []string, lang Language, params map[string]string) []QueryMatch {
	var matches []QueryMatch
	moduleFilter := params["module"]

	var importRe *regexp.Regexp
	switch lang {
	case LangPython:
		importRe = regexp.MustCompile(`^(?:from\s+(\S+)\s+)?import\s+(.+)`)
	case LangTypeScript, LangJavaScript:
		importRe = regexp.MustCompile(`import\s+.*from\s+['"]([^'"]+)['"]`)
	case LangGo:
		importRe = regexp.MustCompile(`import\s+(?:\(|"([^"]+)")`)
	}

	for i, line := range lines {
		if importRe != nil && importRe.MatchString(line) {
			if moduleFilter == "" || strings.Contains(line, moduleFilter) {
				matches = append(matches, QueryMatch{
					StartLine: i + 1,
					EndLine:   i + 1,
					Text:      strings.TrimSpace(line),
					NodeType:  "import",
				})
			}
		}
	}

	return matches
}

func findStringLiterals(lines []string, params map[string]string) []QueryMatch {
	var matches []QueryMatch
	contains := params["contains"]

	stringRe := regexp.MustCompile(`["']([^"']+)["']`)

	for i, line := range lines {
		found := stringRe.FindAllString(line, -1)
		for _, s := range found {
			if contains == "" || strings.Contains(s, contains) {
				matches = append(matches, QueryMatch{
					StartLine: i + 1,
					EndLine:   i + 1,
					Text:      s,
					NodeType:  "string",
				})
			}
		}
	}

	return matches
}

func findFunctionDefinitions(lines []string, lang Language, params map[string]string) []QueryMatch {
	var matches []QueryMatch
	nameFilter := params["name"]

	var funcRe *regexp.Regexp
	switch lang {
	case LangPython:
		funcRe = regexp.MustCompile(`^\s*(?:async\s+)?def\s+(\w+)\s*\(`)
	case LangTypeScript, LangJavaScript:
		funcRe = regexp.MustCompile(`(?:function\s+(\w+)|(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s+)?(?:\([^)]*\)\s*=>|function))`)
	case LangGo:
		funcRe = regexp.MustCompile(`^func\s+(?:\([^)]+\)\s+)?(\w+)\s*\(`)
	}

	for i, line := range lines {
		if funcRe != nil {
			if match := funcRe.FindStringSubmatch(line); match != nil {
				funcName := ""
				for _, m := range match[1:] {
					if m != "" {
						funcName = m
						break
					}
				}
				if nameFilter == "" || funcName == nameFilter {
					matches = append(matches, QueryMatch{
						StartLine: i + 1,
						EndLine:   i + 1,
						Text:      strings.TrimSpace(line),
						NodeType:  "function",
					})
				}
			}
		}
	}

	return matches
}

func findFunctionCalls(lines []string, lang Language, params map[string]string) []QueryMatch {
	var matches []QueryMatch
	module := params["module"]
	method := params["method"]

	callRe := regexp.MustCompile(`(\w+(?:\.\w+)*)\s*\(`)

	for i, line := range lines {
		found := callRe.FindAllStringSubmatch(line, -1)
		for _, f := range found {
			if len(f) > 1 {
				call := f[1]
				matchModule := module == "" || strings.Contains(call, module)
				matchMethod := method == "" || strings.HasSuffix(call, method)
				if matchModule && matchMethod {
					matches = append(matches, QueryMatch{
						StartLine: i + 1,
						EndLine:   i + 1,
						Text:      strings.TrimSpace(line),
						NodeType:  "call",
					})
				}
			}
		}
	}

	return matches
}

func findClassDefinitions(lines []string, lang Language, params map[string]string) []QueryMatch {
	var matches []QueryMatch
	nameFilter := params["name"]
	inheritsFilter := params["inherits"]

	var classRe *regexp.Regexp
	switch lang {
	case LangPython:
		classRe = regexp.MustCompile(`^\s*class\s+(\w+)\s*(?:\(([^)]*)\))?:`)
	case LangTypeScript, LangJavaScript:
		classRe = regexp.MustCompile(`class\s+(\w+)(?:\s+extends\s+(\w+))?`)
	case LangGo:
		classRe = regexp.MustCompile(`type\s+(\w+)\s+struct\s*\{`)
	}

	for i, line := range lines {
		if classRe != nil {
			if match := classRe.FindStringSubmatch(line); match != nil {
				className := match[1]
				inherits := ""
				if len(match) > 2 {
					inherits = match[2]
				}
				matchName := nameFilter == "" || className == nameFilter
				matchInherits := inheritsFilter == "" || strings.Contains(inherits, inheritsFilter)
				if matchName && matchInherits {
					matches = append(matches, QueryMatch{
						StartLine: i + 1,
						EndLine:   i + 1,
						Text:      strings.TrimSpace(line),
						NodeType:  "class",
					})
				}
			}
		}
	}

	return matches
}

func findFStrings(lines []string) []QueryMatch {
	var matches []QueryMatch
	fstringRe := regexp.MustCompile(`f["'].*\{.*\}.*["']`)

	for i, line := range lines {
		if fstringRe.MatchString(line) {
			matches = append(matches, QueryMatch{
				StartLine: i + 1,
				EndLine:   i + 1,
				Text:      strings.TrimSpace(line),
				NodeType:  "f_string",
			})
		}
	}

	return matches
}

func findDecorators(lines []string, params map[string]string) []QueryMatch {
	var matches []QueryMatch
	nameFilter := params["name"]
	decoratorRe := regexp.MustCompile(`^\s*@(\w+(?:\.\w+)*)`)

	for i, line := range lines {
		if match := decoratorRe.FindStringSubmatch(line); match != nil {
			decoratorName := match[1]
			if nameFilter == "" || strings.Contains(decoratorName, nameFilter) {
				matches = append(matches, QueryMatch{
					StartLine: i + 1,
					EndLine:   i + 1,
					Text:      strings.TrimSpace(line),
					NodeType:  "decorator",
				})
			}
		}
	}

	return matches
}

func findVariableAssignments(lines []string, params map[string]string) []QueryMatch {
	var matches []QueryMatch
	nameFilter := params["name"]
	assignRe := regexp.MustCompile(`^\s*(\w+)\s*=\s*(.+)`)

	for i, line := range lines {
		if match := assignRe.FindStringSubmatch(line); match != nil {
			varName := match[1]
			if nameFilter == "" || varName == nameFilter {
				matches = append(matches, QueryMatch{
					StartLine: i + 1,
					EndLine:   i + 1,
					Text:      strings.TrimSpace(line),
					NodeType:  "assignment",
				})
			}
		}
	}

	return matches
}

func findComments(lines []string, lang Language) []QueryMatch {
	var matches []QueryMatch

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		isComment := false

		switch lang {
		case LangPython:
			isComment = strings.HasPrefix(trimmed, "#")
		case LangTypeScript, LangJavaScript, LangGo:
			isComment = strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*")
		}

		if isComment {
			matches = append(matches, QueryMatch{
				StartLine: i + 1,
				EndLine:   i + 1,
				Text:      trimmed,
				NodeType:  "comment",
			})
		}
	}

	return matches
}
