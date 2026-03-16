package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/llmguard/llmguard/internal/config"
	"github.com/llmguard/llmguard/internal/logging"
	"github.com/llmguard/llmguard/internal/report"
	"github.com/llmguard/llmguard/internal/skills"
	"github.com/llmguard/llmguard/internal/tools"
)

// Agent orchestrates an LLM-powered security scan by driving a conversation
// loop between the LLM provider and a set of analysis tools.
type Agent struct {
	provider    Provider
	model       string
	tools       *tools.Registry
	skills      *skills.Loader
	budget      *Budget
	logger      *logging.AuditLogger
	config      *config.Config
	targetDir   string
	fingerprint *FingerprintResult
	progress    *ProgressReporter
}

// Provider abstracts LLM API calls so the agent is not coupled to a specific vendor.
type Provider interface {
	Completion(ctx context.Context, params CompletionParams) (*CompletionResponse, error)
}

type ToolDefinition struct {
	Name        string
	Description string
	Parameters  map[string]any
}

// CompletionParams holds the inputs for a single LLM completion request.
type CompletionParams struct {
	Model       string
	Messages    []Message
	Tools       []ToolDefinition
	ToolChoice  string
	Temperature *float64
}

// CompletionResponse holds the output from a single LLM completion request.
type CompletionResponse struct {
	Content   string
	ToolCalls []ToolCall
	Usage     Usage
}

type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

type Message struct {
	Role       string
	Content    string
	ToolCallID string
	ToolCalls  []ToolCall
}

type ToolCall struct {
	ID       string
	Function ToolFunction
}

type ToolFunction struct {
	Name      string
	Arguments map[string]any
}

// ScanResult holds the complete output of an agent-driven security scan.
type ScanResult struct {
	Findings  []report.Finding
	TestCases []report.TestCase
	Metadata  ScanMeta
	AuditLog  []logging.AuditEntry
}

type ScanMeta struct {
	Duration           time.Duration
	TokensUsed         int
	FilesAnalyzed      int
	StepsUsed          int
	StepsBudget        int
	SkillsLoaded       []string
	ASTQueriesRun      int
	FinalSummary       string
	DetectedFrameworks []string
}

// NewAgent creates a new security scanning agent configured with the given
// provider, tools, skills, and budget.
func NewAgent(cfg *config.Config) (*Agent, error) {
	provider, err := createProvider(cfg.Provider, cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM provider %q: %w", cfg.Provider, err)
	}

	registry := tools.NewRegistry()
	skillsLoader := skills.NewLoader(cfg.SkillsDir)

	return &Agent{
		provider: provider,
		model:    cfg.Model,
		tools:    registry,
		skills:   skillsLoader,
		budget:   NewBudget(cfg.Agent.MaxSteps, cfg.Agent.MaxTokens),
		logger:   logging.NewAuditLogger(cfg.Report.OutputDir),
		config:   cfg,
		progress: NewProgressReporter(cfg.Quiet, cfg.Verbose),
	}, nil
}

func (a *Agent) Run(ctx context.Context, targetDir string) (*ScanResult, error) {
	a.targetDir = targetDir
	startTime := time.Now()

	a.progress.Start(targetDir)
	a.progress.Fingerprinting()

	fp, err := Fingerprint(targetDir)
	if err != nil {
		a.progress.Error(err)
		return nil, fmt.Errorf("fingerprinting failed: %w", err)
	}
	a.fingerprint = fp
	a.progress.Fingerprinted(fp)

	a.registerTools()

	systemPrompt := a.buildSystemPrompt(targetDir, fp)

	messages := []Message{
		{Role: "user", Content: systemPrompt},
	}

	result := &ScanResult{
		Findings:  make([]report.Finding, 0),
		TestCases: make([]report.TestCase, 0),
		Metadata: ScanMeta{
			StepsBudget:        a.budget.MaxSteps,
			DetectedFrameworks: fp.FrameworkNames(),
		},
	}

	findingCollector := &tools.FindingCollector{Findings: &result.Findings}
	testCaseCollector := &tools.TestCaseCollector{TestCases: &result.TestCases}
	skillTracker := &tools.SkillTracker{SkillsLoaded: &result.Metadata.SkillsLoaded}
	a.tools.SetCollectors(findingCollector, testCaseCollector, skillTracker)

	for {
		if a.budget.Exhausted() && !a.budget.FinalMessageSent {
			messages = append(messages, Message{
				Role:    "user",
				Content: budgetExhaustedMessage,
			})
			a.budget.FinalMessageSent = true
		}

		a.progress.AgentThinking(a.budget.CurrentSteps+1, a.budget.MaxSteps)

		toolDefs := a.tools.ToLLMTools()
		var agentToolDefs []ToolDefinition
		for _, td := range toolDefs {
			agentToolDefs = append(agentToolDefs, ToolDefinition{
				Name:        td.Name,
				Description: td.Description,
				Parameters:  td.Parameters,
			})
		}

		response, err := a.provider.Completion(ctx, CompletionParams{
			Model:       a.model,
			Messages:    messages,
			Tools:       agentToolDefs,
			ToolChoice:  "auto",
			Temperature: floatPtr(a.config.Agent.Temperature),
		})
		if err != nil {
			a.progress.Error(err)
			return result, fmt.Errorf("LLM completion failed: %w", err)
		}

		a.budget.AddStep()
		a.budget.AddTokens(response.Usage.TotalTokens)
		a.logger.LogAssistantMessage(response.Content, response.ToolCalls)

		if len(response.ToolCalls) == 0 {
			result.Metadata.FinalSummary = response.Content
			break
		}

		messages = append(messages, Message{
			Role:      "assistant",
			Content:   response.Content,
			ToolCalls: response.ToolCalls,
		})

		for _, toolCall := range response.ToolCalls {
			a.progress.ToolCall(toolCall.Function.Name, toolCall.Function.Arguments)

			toolResult, err := a.tools.Dispatch(ctx, toolCall.Function.Name, toolCall.Function.Arguments)
			if err != nil {
				toolResult = fmt.Sprintf("Error: %s", err.Error())
			}

			a.logger.LogToolCall(toolCall.Function.Name, toolCall.Function.Arguments, toolResult)
			a.progress.ToolResult(toolCall.Function.Name, toolResult)

			// Track special events for progress reporting
			if toolCall.Function.Name == "create_finding" {
				if title, ok := toolCall.Function.Arguments["title"].(string); ok {
					severity, _ := toolCall.Function.Arguments["severity"].(string)
					a.progress.FindingCreated(title, severity, len(result.Findings))
				}
			}
			if toolCall.Function.Name == "load_skill" {
				if name, ok := toolCall.Function.Arguments["name"].(string); ok {
					a.progress.SkillLoaded(name)
				}
			}

			messages = append(messages, Message{
				Role:       "tool",
				Content:    toolResult,
				ToolCallID: toolCall.ID,
			})
		}

		if a.budget.Exhausted() && a.budget.FinalMessageSent {
			break
		}
	}

	result.Metadata.Duration = time.Since(startTime)
	result.Metadata.TokensUsed = a.budget.EstimatedTokens
	result.Metadata.StepsUsed = a.budget.CurrentSteps
	result.AuditLog = a.logger.Messages()

	a.progress.Complete(len(result.Findings), len(result.TestCases),
		result.Metadata.StepsUsed, result.Metadata.TokensUsed)

	if err := a.logger.Persist(); err != nil {
		return result, fmt.Errorf("failed to persist audit log: %w", err)
	}

	return result, nil
}

func (a *Agent) registerTools() {
	a.tools.Register(tools.NewListFilesTool(a.targetDir, a.config.Scan.Exclude))
	a.tools.Register(tools.NewReadFileTool(a.targetDir, a.config.Scan.MaxFileSizeKB))
	a.tools.Register(tools.NewSearchCodeTool(a.targetDir, a.config.Scan.Exclude))
	a.tools.Register(tools.NewASTQueryTool(a.targetDir))
	a.tools.Register(tools.NewLoadSkillTool(a.skills))
	a.tools.Register(tools.NewCreateFindingTool())
	a.tools.Register(tools.NewCreateTestCaseTool())
}

func createProvider(name string, baseURL string) (Provider, error) {
	return NewSimpleProvider(name, baseURL)
}

func floatPtr(f float64) *float64 {
	return &f
}

func parseToolArgs(args string) (map[string]any, error) {
	var result map[string]any
	if err := json.Unmarshal([]byte(args), &result); err != nil {
		return nil, err
	}
	return result, nil
}
