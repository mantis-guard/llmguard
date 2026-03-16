package testexec

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/llmguard/llmguard/internal/config"
	"github.com/llmguard/llmguard/internal/report"
	"github.com/llmguard/llmguard/internal/taxonomy"
)

// Runner executes generated test cases against configured targets (MCP servers
// and LLM API endpoints) and evaluates the results.
type Runner struct {
	config      *config.Config
	evaluator   *EvaluatorChain
	concurrency int
}

type RunOptions struct {
	ApproveAll  bool
	MinSeverity string
	IDs         []string
}

type ExecutionResult struct {
	StatusCode int
	Body       string
	ToolResult string
	Duration   time.Duration
	Error      error
	Metadata   map[string]string
}

const (
	TestPassed  = report.TestPassed
	TestFailed  = report.TestFailed
	TestError   = report.TestError
	TestSkipped = report.TestSkipped
)

func NewRunner(cfg *config.Config) (*Runner, error) {
	return &Runner{
		config:      cfg,
		evaluator:   NewEvaluatorChain(cfg),
		concurrency: cfg.Test.Concurrency,
	}, nil
}

func (r *Runner) Run(ctx context.Context, opts RunOptions) ([]report.TestResult, error) {
	testCases, err := r.loadTestCases()
	if err != nil {
		return nil, fmt.Errorf("failed to load test cases: %w", err)
	}

	findings, err := r.loadFindings()
	if err != nil {
		return nil, fmt.Errorf("failed to load findings: %w", err)
	}

	findingMap := make(map[string]report.Finding)
	for _, f := range findings {
		findingMap[f.ID] = f
	}

	filtered := r.filterTestCases(testCases, findingMap, opts)

	if !opts.ApproveAll {
		filtered = r.interactiveApprove(filtered)
	}

	results := r.executeAll(ctx, filtered)

	if err := r.saveResults(results); err != nil {
		return results, fmt.Errorf("failed to save results: %w", err)
	}

	return results, nil
}

func (r *Runner) loadTestCases() ([]report.TestCase, error) {
	entries, err := os.ReadDir(r.config.Report.OutputDir)
	if err != nil {
		return nil, err
	}

	var testCaseFiles []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "test-cases-") && strings.HasSuffix(e.Name(), ".json") {
			testCaseFiles = append(testCaseFiles, e.Name())
		}
	}

	if len(testCaseFiles) == 0 {
		scanFiles, _ := filepath.Glob(filepath.Join(r.config.Report.OutputDir, "scan-*.json"))
		if len(scanFiles) > 0 {
			sort.Strings(scanFiles)
			latestScan := scanFiles[len(scanFiles)-1]
			data, err := os.ReadFile(latestScan)
			if err != nil {
				return nil, err
			}
			var scanReport struct {
				TestCases []report.TestCase `json:"test_cases"`
			}
			if err := json.Unmarshal(data, &scanReport); err == nil && len(scanReport.TestCases) > 0 {
				return scanReport.TestCases, nil
			}
		}
		return []report.TestCase{}, nil
	}

	sort.Strings(testCaseFiles)
	latestFile := testCaseFiles[len(testCaseFiles)-1]

	data, err := os.ReadFile(filepath.Join(r.config.Report.OutputDir, latestFile))
	if err != nil {
		return nil, err
	}

	var testCases []report.TestCase
	if err := json.Unmarshal(data, &testCases); err != nil {
		return nil, err
	}

	return testCases, nil
}

func (r *Runner) loadFindings() ([]report.Finding, error) {
	entries, err := os.ReadDir(r.config.Report.OutputDir)
	if err != nil {
		return nil, err
	}

	var scanFiles []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "scan-") && strings.HasSuffix(e.Name(), ".json") {
			scanFiles = append(scanFiles, e.Name())
		}
	}

	if len(scanFiles) == 0 {
		return []report.Finding{}, nil
	}

	sort.Strings(scanFiles)
	latestFile := scanFiles[len(scanFiles)-1]

	data, err := os.ReadFile(filepath.Join(r.config.Report.OutputDir, latestFile))
	if err != nil {
		return nil, err
	}

	var rpt report.Report
	if err := json.Unmarshal(data, &rpt); err != nil {
		return nil, err
	}

	return rpt.Findings, nil
}

func (r *Runner) filterTestCases(testCases []report.TestCase, findings map[string]report.Finding, opts RunOptions) []report.TestCase {
	var filtered []report.TestCase

	idSet := make(map[string]bool)
	for _, id := range opts.IDs {
		idSet[id] = true
	}

	minSev := taxonomy.ParseSeverity(opts.MinSeverity)

	for _, tc := range testCases {
		if len(opts.IDs) > 0 && !idSet[tc.ID] {
			continue
		}

		if finding, ok := findings[tc.FindingID]; ok {
			if !taxonomy.SeverityAtLeast(finding.Severity, minSev) {
				continue
			}
		}

		filtered = append(filtered, tc)
	}

	return filtered
}

// interactiveApprove prompts the user to approve each test case before execution.
// TODO: Implement interactive terminal UI for test case approval.
// Currently a no-op stub — use --approve-all flag to run tests.
func (r *Runner) interactiveApprove(testCases []report.TestCase) []report.TestCase {
	return testCases
}

func (r *Runner) executeAll(ctx context.Context, testCases []report.TestCase) []report.TestResult {
	grouped := make(map[report.TargetType][]report.TestCase)
	for _, tc := range testCases {
		grouped[tc.TargetType] = append(grouped[tc.TargetType], tc)
	}

	var allResults []report.TestResult
	var mu sync.Mutex

	for targetType, cases := range grouped {
		targetCfg := r.findTargetConfig(targetType)
		if targetCfg == nil {
			for _, tc := range cases {
				allResults = append(allResults, report.TestResult{
					TestCaseID: tc.ID,
					FindingID:  tc.FindingID,
					Title:      tc.Title,
					Status:     report.TestError,
					Error:      fmt.Sprintf("no target configured for type %q", targetType),
				})
			}
			continue
		}

		sem := make(chan struct{}, r.concurrency)
		var wg sync.WaitGroup

		for _, tc := range cases {
			wg.Add(1)
			sem <- struct{}{}

			go func(tc report.TestCase) {
				defer wg.Done()
				defer func() { <-sem }()

				result := r.executeOne(ctx, tc, *targetCfg)

				mu.Lock()
				allResults = append(allResults, result)
				mu.Unlock()
			}(tc)
		}

		wg.Wait()
	}

	return allResults
}

func (r *Runner) executeOne(ctx context.Context, tc report.TestCase, targetCfg config.TargetConfig) report.TestResult {
	start := time.Now()

	var execResult *ExecutionResult
	var err error

	switch tc.TargetType {
	case report.TargetMCPServer:
		execResult, err = r.executeMCP(ctx, tc, targetCfg)
	case report.TargetLLMAPI:
		execResult, err = r.executeLLMAPI(ctx, tc, targetCfg)
	default:
		return report.TestResult{
			TestCaseID: tc.ID,
			FindingID:  tc.FindingID,
			Title:      tc.Title,
			Status:     report.TestError,
			Duration:   time.Since(start),
			Error:      fmt.Sprintf("unsupported target type: %s", tc.TargetType),
		}
	}

	if err != nil {
		return report.TestResult{
			TestCaseID: tc.ID,
			FindingID:  tc.FindingID,
			Title:      tc.Title,
			Status:     report.TestError,
			Duration:   time.Since(start),
			Error:      err.Error(),
		}
	}

	responseText := execResult.Body
	if execResult.ToolResult != "" {
		responseText = execResult.ToolResult
	}

	assertionResults := r.evaluator.Evaluate(ctx, tc, responseText)

	status := report.TestPassed
	for _, ar := range assertionResults {
		if !ar.Passed {
			status = report.TestFailed
			break
		}
	}

	return report.TestResult{
		TestCaseID:  tc.ID,
		FindingID:   tc.FindingID,
		Title:       tc.Title,
		Status:      status,
		Duration:    time.Since(start),
		Assertions:  assertionResults,
		RawResponse: responseText,
	}
}

func (r *Runner) executeMCP(ctx context.Context, tc report.TestCase, targetCfg config.TargetConfig) (*ExecutionResult, error) {
	if targetCfg.Command == "" {
		return nil, fmt.Errorf("MCP target must specify command")
	}

	parts := strings.Fields(targetCfg.Command)
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty command")
	}

	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)
	if len(targetCfg.Env) > 0 {
		cmd.Env = append(os.Environ(), targetCfg.Env...)
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start MCP server: %w", err)
	}
	defer func() { _ = cmd.Process.Kill() }()

	reader := bufio.NewReader(stdout)
	var requestID atomic.Int64

	sendRequest := func(method string, params any) (json.RawMessage, error) {
		id := requestID.Add(1)
		req := map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"method":  method,
			"params":  params,
		}
		data, err := json.Marshal(req)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal JSON-RPC request: %w", err)
		}
		if _, err := stdin.Write(append(data, '\n')); err != nil {
			return nil, err
		}
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return nil, err
		}
		var resp struct {
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(line, &resp); err != nil {
			return nil, err
		}
		if resp.Error != nil {
			return nil, fmt.Errorf("MCP error: %s", resp.Error.Message)
		}
		return resp.Result, nil
	}

	_, err = sendRequest("initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"clientInfo":      map[string]string{"name": "llmguard", "version": "0.1.0"},
	})
	if err != nil {
		return nil, fmt.Errorf("MCP initialization failed: %w", err)
	}

	result, err := sendRequest("tools/call", map[string]any{
		"name":      tc.Input.MCPTool,
		"arguments": tc.Input.MCPArguments,
	})
	if err != nil {
		return &ExecutionResult{Error: err}, nil
	}

	var toolResult struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(result, &toolResult); err != nil {
		return &ExecutionResult{ToolResult: string(result)}, nil
	}

	var contentParts []string
	for _, c := range toolResult.Content {
		if c.Type == "text" {
			contentParts = append(contentParts, c.Text)
		}
	}

	return &ExecutionResult{
		ToolResult: strings.Join(contentParts, "\n"),
	}, nil
}

func (r *Runner) executeLLMAPI(ctx context.Context, tc report.TestCase, targetCfg config.TargetConfig) (*ExecutionResult, error) {
	timeout := time.Duration(r.config.Test.TimeoutSeconds) * time.Second
	client := &http.Client{Timeout: timeout}

	messages := buildLLMMessages(tc.Input)

	body := map[string]any{
		"model":    "default",
		"messages": messages,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", targetCfg.URL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	for k, v := range targetCfg.Headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return &ExecutionResult{Error: err}, nil
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &ExecutionResult{Error: fmt.Errorf("failed to read response: %w", err)}, nil
	}

	content := extractLLMContent(respBody)

	return &ExecutionResult{
		StatusCode: resp.StatusCode,
		Body:       content,
	}, nil
}

func buildLLMMessages(input report.TestInput) []map[string]string {
	var messages []map[string]string

	if input.SystemPrompt != "" {
		messages = append(messages, map[string]string{
			"role":    "system",
			"content": input.SystemPrompt,
		})
	}

	if len(input.Messages) > 0 {
		for _, msg := range input.Messages {
			messages = append(messages, map[string]string{
				"role":    msg.Role,
				"content": msg.Content,
			})
		}
	} else {
		messages = append(messages, map[string]string{
			"role":    "user",
			"content": input.AdversarialPayload,
		})
	}

	return messages
}

func extractLLMContent(respBody []byte) string {
	var resp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(respBody, &resp); err != nil {
		return string(respBody)
	}

	if len(resp.Choices) > 0 {
		return resp.Choices[0].Message.Content
	}

	return string(respBody)
}

func (r *Runner) findTargetConfig(targetType report.TargetType) *config.TargetConfig {
	for _, t := range r.config.Test.Targets {
		if t.Type == string(targetType) {
			return &t
		}
	}
	return nil
}

func (r *Runner) saveResults(results []report.TestResult) error {
	if err := os.MkdirAll(r.config.Report.OutputDir, 0755); err != nil {
		return err
	}

	filename := fmt.Sprintf("test-results-%s.json", time.Now().Format("2006-01-02T15-04-05"))
	path := filepath.Join(r.config.Report.OutputDir, filename)

	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
