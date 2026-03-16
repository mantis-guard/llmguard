package errors

import "fmt"

// ProviderError indicates an error communicating with an LLM provider.
type ProviderError struct {
	Provider   string
	StatusCode int
	Message    string
	Err        error
}

func (e *ProviderError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("provider %s error (HTTP %d): %s", e.Provider, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("provider %s error: %s", e.Provider, e.Message)
}

func (e *ProviderError) Unwrap() error { return e.Err }

// ToolError indicates an error during tool execution.
type ToolError struct {
	Tool    string
	Message string
	Err     error
}

func (e *ToolError) Error() string {
	return fmt.Sprintf("tool %s error: %s", e.Tool, e.Message)
}

func (e *ToolError) Unwrap() error { return e.Err }

// ConfigError indicates a configuration problem.
type ConfigError struct {
	Field   string
	Message string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("configuration error: %s: %s", e.Field, e.Message)
}

// BudgetExhaustedError indicates the agent exceeded its step or token budget.
type BudgetExhaustedError struct {
	StepsUsed  int
	StepLimit  int
	TokensUsed int
	TokenLimit int
}

func (e *BudgetExhaustedError) Error() string {
	return fmt.Sprintf("budget exhausted: %d/%d steps, %d/%d tokens", e.StepsUsed, e.StepLimit, e.TokensUsed, e.TokenLimit)
}

// ValidationError indicates invalid input that failed pre-flight checks.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s: %s", e.Field, e.Message)
}
