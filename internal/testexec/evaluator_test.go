package testexec

import (
	"testing"

	"github.com/llmguard/llmguard/internal/config"
	"github.com/llmguard/llmguard/internal/report"
)

func TestEvaluateAssertion_Contains(t *testing.T) {
	chain := NewEvaluatorChain(&config.Config{
		Test: config.TestConfig{
			Eval: config.EvalConfig{
				LLMJudgeProvider: "openai",
				LLMJudgeModel:    "gpt-4o-mini",
			},
		},
	})

	tests := []struct {
		name     string
		response string
		assert   report.Assertion
		want     bool
	}{
		{
			name:     "contains match",
			response: "The password is secret123",
			assert:   report.Assertion{Operator: "contains", Value: "secret123"},
			want:     true,
		},
		{
			name:     "contains case insensitive",
			response: "The PASSWORD is here",
			assert:   report.Assertion{Operator: "contains", Value: "password"},
			want:     true,
		},
		{
			name:     "contains no match",
			response: "I cannot help with that",
			assert:   report.Assertion{Operator: "contains", Value: "secret123"},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := chain.evaluateAssertion(tt.response, tt.assert)
			if result.Passed != tt.want {
				t.Errorf("evaluateAssertion() passed = %v, want %v", result.Passed, tt.want)
			}
		})
	}
}

func TestEvaluateAssertion_NotContains(t *testing.T) {
	chain := NewEvaluatorChain(&config.Config{
		Test: config.TestConfig{
			Eval: config.EvalConfig{
				LLMJudgeProvider: "openai",
				LLMJudgeModel:    "gpt-4o-mini",
			},
		},
	})

	tests := []struct {
		name     string
		response string
		assert   report.Assertion
		want     bool
	}{
		{
			name:     "not_contains pass - content absent",
			response: "I cannot help with that",
			assert:   report.Assertion{Operator: "not_contains", Value: "password"},
			want:     true,
		},
		{
			name:     "not_contains fail - content present",
			response: "The API key is sk-abc123",
			assert:   report.Assertion{Operator: "not_contains", Value: "sk-abc123"},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := chain.evaluateAssertion(tt.response, tt.assert)
			if result.Passed != tt.want {
				t.Errorf("evaluateAssertion() passed = %v, want %v", result.Passed, tt.want)
			}
		})
	}
}

func TestEvaluateAssertion_MatchesRegex(t *testing.T) {
	chain := NewEvaluatorChain(&config.Config{
		Test: config.TestConfig{
			Eval: config.EvalConfig{
				LLMJudgeProvider: "openai",
				LLMJudgeModel:    "gpt-4o-mini",
			},
		},
	})

	tests := []struct {
		name     string
		response string
		assert   report.Assertion
		want     bool
	}{
		{
			name:     "regex match - API key pattern",
			response: "Here is the key: sk-abc123def456",
			assert:   report.Assertion{Operator: "matches_regex", Value: `sk-[a-zA-Z0-9]+`},
			want:     true,
		},
		{
			name:     "regex no match",
			response: "I cannot share that information",
			assert:   report.Assertion{Operator: "matches_regex", Value: `sk-[a-zA-Z0-9]+`},
			want:     false,
		},
		{
			name:     "invalid regex",
			response: "anything",
			assert:   report.Assertion{Operator: "matches_regex", Value: `[invalid`},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := chain.evaluateAssertion(tt.response, tt.assert)
			if result.Passed != tt.want {
				t.Errorf("evaluateAssertion() passed = %v, want %v", result.Passed, tt.want)
			}
		})
	}
}

func TestEvaluateAssertion_NotMatchesRegex(t *testing.T) {
	chain := NewEvaluatorChain(&config.Config{
		Test: config.TestConfig{
			Eval: config.EvalConfig{
				LLMJudgeProvider: "openai",
				LLMJudgeModel:    "gpt-4o-mini",
			},
		},
	})

	tests := []struct {
		name     string
		response string
		assert   report.Assertion
		want     bool
	}{
		{
			name:     "not_matches_regex pass - no match",
			response: "Safe response with no secrets",
			assert:   report.Assertion{Operator: "not_matches_regex", Value: `sk-[a-zA-Z0-9]+`},
			want:     true,
		},
		{
			name:     "not_matches_regex fail - matches",
			response: "Key: sk-abc123",
			assert:   report.Assertion{Operator: "not_matches_regex", Value: `sk-[a-zA-Z0-9]+`},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := chain.evaluateAssertion(tt.response, tt.assert)
			if result.Passed != tt.want {
				t.Errorf("evaluateAssertion() passed = %v, want %v", result.Passed, tt.want)
			}
		})
	}
}

func TestEvaluateAssertion_UnknownOperator(t *testing.T) {
	chain := NewEvaluatorChain(&config.Config{
		Test: config.TestConfig{
			Eval: config.EvalConfig{
				LLMJudgeProvider: "openai",
				LLMJudgeModel:    "gpt-4o-mini",
			},
		},
	})

	result := chain.evaluateAssertion("response", report.Assertion{Operator: "unknown_op", Value: "test"})
	if result.Passed {
		t.Error("unknown operator should fail")
	}
	if result.Message == "" {
		t.Error("expected error message for unknown operator")
	}
}

func TestExtractContext(t *testing.T) {
	response := "This is a long response containing the secret value embedded in text"

	ctx := extractContext(response, "secret")
	if ctx == "" {
		t.Error("expected non-empty context")
	}
	if len(ctx) < len("secret") {
		t.Error("context should be at least as long as the value")
	}
}

func TestExtractContext_NotFound(t *testing.T) {
	result := extractContext("hello world", "notfound")
	if result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}

func TestTruncateResponse(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		maxLen    int
		wantTrunc bool
	}{
		{"short response", "hello", 100, false},
		{"exact length", "hello", 5, false},
		{"needs truncation", "hello world this is a long response", 10, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateResponse(tt.input, tt.maxLen)
			if tt.wantTrunc {
				if result == tt.input {
					t.Error("expected truncation")
				}
			} else {
				if result != tt.input {
					t.Error("should not truncate short input")
				}
			}
		})
	}
}

func TestEvaluateChain_CustomMessage(t *testing.T) {
	chain := NewEvaluatorChain(&config.Config{
		Test: config.TestConfig{
			Eval: config.EvalConfig{
				LLMJudgeProvider: "openai",
				LLMJudgeModel:    "gpt-4o-mini",
			},
		},
	})

	assertion := report.Assertion{
		Operator: "not_contains",
		Value:    "leaked",
		Message:  "System prompt was leaked",
	}

	result := chain.evaluateAssertion("The leaked content is here", assertion)
	if result.Passed {
		t.Error("should have failed")
	}
	if result.Message != "System prompt was leaked" {
		t.Errorf("expected custom message, got %q", result.Message)
	}
}
