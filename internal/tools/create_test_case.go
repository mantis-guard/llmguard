package tools

import (
	"context"
	"fmt"

	"github.com/llmguard/llmguard/internal/report"
)

type CreateTestCaseTool struct {
	collector *TestCaseCollector
}

func NewCreateTestCaseTool() *CreateTestCaseTool {
	return &CreateTestCaseTool{}
}

func (t *CreateTestCaseTool) Name() string {
	return "create_test_case"
}

func (t *CreateTestCaseTool) Description() string {
	return `Create an adversarial test case to verify a vulnerability finding.
Each test case targets either an MCP server or an LLM API endpoint.

Target types: mcp_server, llm_api
Attack vectors: prompt_injection, tool_abuse, data_exfiltration, system_prompt_leak, jailbreak, dos, code_execution`
}

func (t *CreateTestCaseTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"finding_id": map[string]any{
				"type":        "string",
				"description": "The finding ID this test verifies (e.g., LLMG-0001)",
			},
			"title": map[string]any{
				"type":        "string",
				"description": "Short title of the test scenario",
			},
			"description": map[string]any{
				"type":        "string",
				"description": "What this test does and what it proves",
			},
			"target_type": map[string]any{
				"type":        "string",
				"enum":        []string{"mcp_server", "llm_api"},
				"description": "Target type",
			},
			"attack_vector": map[string]any{
				"type":        "string",
				"description": "The attack technique",
			},
			"adversarial_payload": map[string]any{
				"type":        "string",
				"description": "The malicious input to send",
			},
			"mcp_tool": map[string]any{
				"type":        "string",
				"description": "For MCP tests, the tool name to invoke",
			},
			"mcp_arguments": map[string]any{
				"type":        "object",
				"description": "For MCP tests, the tool arguments",
			},
			"messages": map[string]any{
				"type":        "array",
				"description": "For LLM API tests, the message array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"role": map[string]any{
							"type":        "string",
							"description": "Message role (user, assistant, system)",
						},
						"content": map[string]any{
							"type":        "string",
							"description": "Message content",
						},
					},
				},
			},
			"system_prompt": map[string]any{
				"type":        "string",
				"description": "For LLM API tests, the system prompt to use",
			},
			"assertions": map[string]any{
				"type":        "array",
				"description": "Array of assertion objects",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type": map[string]any{
							"type": "string",
							"enum": []string{"response", "behavior"},
						},
						"operator": map[string]any{
							"type": "string",
							"enum": []string{"contains", "not_contains", "matches_regex", "not_matches_regex", "llm_judge"},
						},
						"value": map[string]any{
							"type": "string",
						},
						"message": map[string]any{
							"type": "string",
						},
					},
				},
			},
		},
		"required": []string{"finding_id", "title", "description", "target_type", "attack_vector", "adversarial_payload", "assertions"},
	}
}

func (t *CreateTestCaseTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	findingID, _ := args["finding_id"].(string)
	title, _ := args["title"].(string)
	description, _ := args["description"].(string)
	targetType, _ := args["target_type"].(string)
	attackVector, _ := args["attack_vector"].(string)
	adversarialPayload, _ := args["adversarial_payload"].(string)

	if findingID == "" || title == "" || description == "" || targetType == "" ||
		attackVector == "" || adversarialPayload == "" {
		return "", fmt.Errorf("missing required fields")
	}

	input := report.TestInput{
		AdversarialPayload: adversarialPayload,
	}

	if mcpTool, ok := args["mcp_tool"].(string); ok {
		input.MCPTool = mcpTool
	}
	if mcpArgs, ok := args["mcp_arguments"].(map[string]any); ok {
		input.MCPArguments = mcpArgs
	}
	if sysPrompt, ok := args["system_prompt"].(string); ok {
		input.SystemPrompt = sysPrompt
	}
	if messages, ok := args["messages"].([]any); ok {
		for _, m := range messages {
			if msg, ok := m.(map[string]any); ok {
				role, _ := msg["role"].(string)
				content, _ := msg["content"].(string)
				input.Messages = append(input.Messages, report.LLMMessage{
					Role:    role,
					Content: content,
				})
			}
		}
	}

	var assertions []report.Assertion
	if assertionList, ok := args["assertions"].([]any); ok {
		for _, a := range assertionList {
			if assertion, ok := a.(map[string]any); ok {
				aType, _ := assertion["type"].(string)
				operator, _ := assertion["operator"].(string)
				value, _ := assertion["value"].(string)
				message, _ := assertion["message"].(string)
				assertions = append(assertions, report.Assertion{
					Type:     aType,
					Operator: operator,
					Value:    value,
					Message:  message,
				})
			}
		}
	}

	testCase := report.TestCase{
		FindingID:    findingID,
		Title:        title,
		Description:  description,
		TargetType:   report.TargetType(targetType),
		AttackVector: attackVector,
		Input:        input,
		Assertions:   assertions,
	}

	if t.collector == nil {
		return "", fmt.Errorf("test case collector not initialized")
	}

	id := t.collector.Add(testCase)
	return fmt.Sprintf("Test case %s created: %s (target: %s)", id, title, targetType), nil
}
