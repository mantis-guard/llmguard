package tools

import (
	"context"
	"fmt"

	"github.com/llmguard/llmguard/internal/report"
	"github.com/llmguard/llmguard/internal/taxonomy"
)

type CreateFindingTool struct {
	collector *FindingCollector
}

func NewCreateFindingTool() *CreateFindingTool {
	return &CreateFindingTool{}
}

func (t *CreateFindingTool) Name() string {
	return "create_finding"
}

func (t *CreateFindingTool) Description() string {
	return `Record a security finding. Call this for each vulnerability you discover.
Every finding must reference a specific file and line range with evidence.

Severity levels: critical, high, medium, low, informational
Categories: LLM01 through LLM10 (OWASP LLM Top 10)`
}

func (t *CreateFindingTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title": map[string]any{
				"type":        "string",
				"description": "Short title of the vulnerability",
			},
			"description": map[string]any{
				"type":        "string",
				"description": "Detailed description of the vulnerability and its impact",
			},
			"severity": map[string]any{
				"type":        "string",
				"enum":        []string{"critical", "high", "medium", "low", "informational"},
				"description": "Severity level",
			},
			"category": map[string]any{
				"type":        "string",
				"description": "OWASP LLM Top 10 category ID (e.g., LLM01)",
			},
			"file": map[string]any{
				"type":        "string",
				"description": "File path where the vulnerability exists",
			},
			"start_line": map[string]any{
				"type":        "integer",
				"description": "First line of the vulnerable code",
			},
			"end_line": map[string]any{
				"type":        "integer",
				"description": "Last line of the vulnerable code",
			},
			"evidence": map[string]any{
				"type":        "string",
				"description": "The specific code snippet or pattern that is vulnerable",
			},
			"remediation": map[string]any{
				"type":        "string",
				"description": "How to fix the vulnerability",
			},
			"framework": map[string]any{
				"type":        "string",
				"description": "The framework involved (optional)",
			},
		},
		"required": []string{"title", "description", "severity", "category", "file", "start_line", "end_line", "evidence", "remediation"},
	}
}

func (t *CreateFindingTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	title, _ := args["title"].(string)
	description, _ := args["description"].(string)
	severityStr, _ := args["severity"].(string)
	category, _ := args["category"].(string)
	file, _ := args["file"].(string)
	startLine := int(args["start_line"].(float64))
	endLine := int(args["end_line"].(float64))
	evidence, _ := args["evidence"].(string)
	remediation, _ := args["remediation"].(string)
	framework, _ := args["framework"].(string)

	if title == "" || description == "" || severityStr == "" || category == "" ||
		file == "" || evidence == "" || remediation == "" {
		return "", fmt.Errorf("missing required fields")
	}

	severity := taxonomy.ParseSeverity(severityStr)
	if !taxonomy.IsValidCategory(category) {
		return "", fmt.Errorf("invalid OWASP category: %s", category)
	}

	finding := report.Finding{
		Title:       title,
		Description: description,
		Severity:    severity,
		Category:    category,
		File:        file,
		StartLine:   startLine,
		EndLine:     endLine,
		Evidence:    evidence,
		Remediation: remediation,
		Framework:   framework,
	}

	if t.collector == nil {
		return "", fmt.Errorf("finding collector not initialized")
	}

	id := t.collector.Add(finding)
	return fmt.Sprintf("Finding %s recorded: %s (severity: %s)", id, title, severityStr), nil
}
