package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// SimpleProvider implements the Provider interface for OpenAI-compatible and
// Anthropic APIs using direct HTTP calls.
type SimpleProvider struct {
	name    string
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewSimpleProvider creates a provider for the given LLM vendor name.
// Supported providers: openai, anthropic, mistral, deepseek, groq, ollama.
func NewSimpleProvider(name, baseURL string) (*SimpleProvider, error) {
	var apiKey string
	var defaultBaseURL string

	switch name {
	case "openai":
		apiKey = os.Getenv("OPENAI_API_KEY")
		defaultBaseURL = "https://api.openai.com/v1"
	case "anthropic":
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
		defaultBaseURL = "https://api.anthropic.com/v1"
	case "mistral":
		apiKey = os.Getenv("MISTRAL_API_KEY")
		defaultBaseURL = "https://api.mistral.ai/v1"
	case "deepseek":
		apiKey = os.Getenv("DEEPSEEK_API_KEY")
		defaultBaseURL = "https://api.deepseek.com/v1"
	case "groq":
		apiKey = os.Getenv("GROQ_API_KEY")
		defaultBaseURL = "https://api.groq.com/openai/v1"
	case "ollama":
		defaultBaseURL = "http://localhost:11434/v1"
	default:
		return nil, fmt.Errorf("unsupported provider: %s", name)
	}

	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	if apiKey == "" && name != "ollama" {
		return nil, fmt.Errorf("API key not found for provider %s. Set the appropriate environment variable", name)
	}

	return &SimpleProvider{
		name:    name,
		baseURL: baseURL,
		apiKey:  apiKey,
		client:  &http.Client{},
	}, nil
}

func (p *SimpleProvider) Completion(ctx context.Context, params CompletionParams) (*CompletionResponse, error) {
	if p.name == "anthropic" {
		return p.anthropicCompletion(ctx, params)
	}
	return p.openaiCompletion(ctx, params)
}

func (p *SimpleProvider) openaiCompletion(ctx context.Context, params CompletionParams) (*CompletionResponse, error) {
	messages := make([]map[string]any, 0, len(params.Messages))
	for _, m := range params.Messages {
		msg := map[string]any{
			"role":    m.Role,
			"content": m.Content,
		}
		if m.ToolCallID != "" {
			msg["tool_call_id"] = m.ToolCallID
		}
		if len(m.ToolCalls) > 0 {
			toolCalls := make([]map[string]any, len(m.ToolCalls))
			for i, tc := range m.ToolCalls {
				args, err := json.Marshal(tc.Function.Arguments)
				if err != nil {
					return nil, fmt.Errorf("failed to marshal tool call arguments: %w", err)
				}
				toolCalls[i] = map[string]any{
					"id":   tc.ID,
					"type": "function",
					"function": map[string]any{
						"name":      tc.Function.Name,
						"arguments": string(args),
					},
				}
			}
			msg["tool_calls"] = toolCalls
		}
		messages = append(messages, msg)
	}

	toolDefs := make([]map[string]any, 0, len(params.Tools))
	for _, t := range params.Tools {
		toolDefs = append(toolDefs, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"parameters":  t.Parameters,
			},
		})
	}

	body := map[string]any{
		"model":    params.Model,
		"messages": messages,
	}
	if len(toolDefs) > 0 {
		body["tools"] = toolDefs
		body["tool_choice"] = params.ToolChoice
	}
	if params.Temperature != nil {
		body["temperature"] = *params.Temperature
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				ToolCalls []struct {
					ID       string `json:"id"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	choice := result.Choices[0]
	toolCalls := make([]ToolCall, len(choice.Message.ToolCalls))
	for i, tc := range choice.Message.ToolCalls {
		var args map[string]any
		if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
			return nil, fmt.Errorf("failed to parse tool call arguments: %w", err)
		}
		toolCalls[i] = ToolCall{
			ID: tc.ID,
			Function: ToolFunction{
				Name:      tc.Function.Name,
				Arguments: args,
			},
		}
	}

	return &CompletionResponse{
		Content:   choice.Message.Content,
		ToolCalls: toolCalls,
		Usage: Usage{
			PromptTokens:     result.Usage.PromptTokens,
			CompletionTokens: result.Usage.CompletionTokens,
			TotalTokens:      result.Usage.TotalTokens,
		},
	}, nil
}

func (p *SimpleProvider) anthropicCompletion(ctx context.Context, params CompletionParams) (*CompletionResponse, error) {
	messages := make([]map[string]any, 0)
	var systemPrompt string

	for _, m := range params.Messages {
		if m.Role == "system" {
			systemPrompt = m.Content
			continue
		}
		role := m.Role
		if role == "tool" {
			role = "user"
		}
		messages = append(messages, map[string]any{
			"role":    role,
			"content": m.Content,
		})
	}

	toolDefs := make([]map[string]any, 0, len(params.Tools))
	for _, t := range params.Tools {
		toolDefs = append(toolDefs, map[string]any{
			"name":         t.Name,
			"description":  t.Description,
			"input_schema": t.Parameters,
		})
	}

	body := map[string]any{
		"model":      params.Model,
		"messages":   messages,
		"max_tokens": 4096,
	}
	if systemPrompt != "" {
		body["system"] = systemPrompt
	}
	if len(toolDefs) > 0 {
		body["tools"] = toolDefs
	}
	if params.Temperature != nil {
		body["temperature"] = *params.Temperature
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/messages", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Content []struct {
			Type  string `json:"type"`
			Text  string `json:"text"`
			ID    string `json:"id"`
			Name  string `json:"name"`
			Input any    `json:"input"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	var content string
	var toolCalls []ToolCall

	for _, c := range result.Content {
		if c.Type == "text" {
			content = c.Text
		} else if c.Type == "tool_use" {
			args, _ := c.Input.(map[string]any)
			toolCalls = append(toolCalls, ToolCall{
				ID: c.ID,
				Function: ToolFunction{
					Name:      c.Name,
					Arguments: args,
				},
			})
		}
	}

	return &CompletionResponse{
		Content:   content,
		ToolCalls: toolCalls,
		Usage: Usage{
			PromptTokens:     result.Usage.InputTokens,
			CompletionTokens: result.Usage.OutputTokens,
			TotalTokens:      result.Usage.InputTokens + result.Usage.OutputTokens,
		},
	}, nil
}
