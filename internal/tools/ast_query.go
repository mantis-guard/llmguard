package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/llmguard/llmguard/internal/ast"
	"github.com/llmguard/llmguard/internal/ast/queries"
)

type ASTQueryTool struct {
	targetDir  string
	parserPool *ast.ParserPool
	templates  *queries.TemplateRegistry
}

func NewASTQueryTool(targetDir string) *ASTQueryTool {
	return &ASTQueryTool{
		targetDir:  targetDir,
		parserPool: ast.NewParserPool(),
		templates:  queries.NewTemplateRegistry(),
	}
}

func (t *ASTQueryTool) Name() string {
	return "ast_query"
}

func (t *ASTQueryTool) Description() string {
	return `Run a structural code query against a file using AST analysis.
Use named query templates to find specific code patterns like function calls,
class definitions, imports, and more. Much more precise than text search.

Available templates:
  Universal: imports, string_literals, function_definitions, class_definitions, comments
  Python: function_calls, function_parameters, decorator_usage, f_string_expressions,
          dict_literals, with_statements, try_except, variable_assignments, class_methods
  TypeScript: function_calls, arrow_functions, object_properties, template_literals,
              type_annotations, jsx_elements
  Go: function_calls, struct_definitions, interface_implementations, http_handlers`
}

func (t *ASTQueryTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"file": map[string]any{
				"type":        "string",
				"description": "Path to the file to query",
			},
			"template": map[string]any{
				"type":        "string",
				"description": "Query template name",
			},
			"params": map[string]any{
				"type":        "object",
				"description": "Template parameters (varies by template)",
			},
		},
		"required": []string{"file", "template"},
	}
}

func (t *ASTQueryTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	filePath, ok := args["file"].(string)
	if !ok || filePath == "" {
		return "", fmt.Errorf("file is required")
	}

	templateName, ok := args["template"].(string)
	if !ok || templateName == "" {
		return "", fmt.Errorf("template is required")
	}

	params := make(map[string]string)
	if p, ok := args["params"].(map[string]any); ok {
		for k, v := range p {
			if s, ok := v.(string); ok {
				params[k] = s
			}
		}
	}

	fullPath := filepath.Join(t.targetDir, filePath)
	source, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("cannot read file: %w", err)
	}

	lang, ok := ast.DetectLanguage(filePath)
	if !ok {
		return "", fmt.Errorf("unsupported file type: %s", filepath.Ext(filePath))
	}

	matches, err := t.templates.Execute(templateName, params, lang, source)
	if err != nil {
		return "", err
	}

	if len(matches) == 0 {
		return fmt.Sprintf("No matches found for template %q in %s", templateName, filePath), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d matches in %s:\n\n", len(matches), filePath))

	for _, m := range matches {
		if m.StartLine == m.EndLine {
			sb.WriteString(fmt.Sprintf("[Line %d] %s\n", m.StartLine, m.Text))
		} else {
			sb.WriteString(fmt.Sprintf("[Lines %d-%d]\n%s\n", m.StartLine, m.EndLine, m.Text))
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}
