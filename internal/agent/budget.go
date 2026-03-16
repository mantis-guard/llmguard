package agent

const budgetExhaustedMessage = `You have reached the maximum number of analysis steps.
Please finalize your analysis now:
1. Call create_finding() for any remaining vulnerabilities you've identified.
2. Call create_test_case() for any remaining test scenarios.
3. Provide a brief summary of your analysis.
Do NOT make any more exploratory tool calls (list_files, read_file, ast_query).`

// Budget tracks the agent's resource consumption against configured limits
// for both steps (LLM calls) and tokens.
type Budget struct {
	MaxSteps         int
	MaxTokens        int
	CurrentSteps     int
	EstimatedTokens  int
	FinalMessageSent bool
}

func NewBudget(maxSteps, maxTokens int) *Budget {
	return &Budget{
		MaxSteps:  maxSteps,
		MaxTokens: maxTokens,
	}
}

func (b *Budget) Exhausted() bool {
	return b.CurrentSteps >= b.MaxSteps || b.EstimatedTokens >= b.MaxTokens
}

func (b *Budget) AddStep() {
	b.CurrentSteps++
}

func (b *Budget) AddTokens(tokens int) {
	b.EstimatedTokens += tokens
}

func (b *Budget) Remaining() int {
	return b.MaxSteps - b.CurrentSteps
}

func (b *Budget) TokensRemaining() int {
	return b.MaxTokens - b.EstimatedTokens
}
