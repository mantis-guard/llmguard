package logging

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type AuditLogger struct {
	messages  []AuditEntry
	startTime time.Time
	outputDir string
	stepNum   int
}

type AuditEntry struct {
	Timestamp  time.Time `json:"timestamp"`
	Role       string    `json:"role"`
	Content    string    `json:"content"`
	ToolName   string    `json:"tool_name,omitempty"`
	ToolArgs   any       `json:"tool_args,omitempty"`
	ToolResult string    `json:"tool_result,omitempty"`
	StepNum    int       `json:"step_num"`
}

func NewAuditLogger(outputDir string) *AuditLogger {
	return &AuditLogger{
		messages:  make([]AuditEntry, 0),
		startTime: time.Now(),
		outputDir: outputDir,
	}
}

func (l *AuditLogger) LogSystemMessage(content string) {
	l.stepNum++
	l.messages = append(l.messages, AuditEntry{
		Timestamp: time.Now(),
		Role:      "system",
		Content:   content,
		StepNum:   l.stepNum,
	})
}

func (l *AuditLogger) LogUserMessage(content string) {
	l.stepNum++
	l.messages = append(l.messages, AuditEntry{
		Timestamp: time.Now(),
		Role:      "user",
		Content:   content,
		StepNum:   l.stepNum,
	})
}

func (l *AuditLogger) LogAssistantMessage(content string, toolCalls any) {
	l.stepNum++
	l.messages = append(l.messages, AuditEntry{
		Timestamp: time.Now(),
		Role:      "assistant",
		Content:   content,
		ToolArgs:  toolCalls,
		StepNum:   l.stepNum,
	})
}

func (l *AuditLogger) LogToolCall(name string, args map[string]any, result string) {
	l.stepNum++
	l.messages = append(l.messages, AuditEntry{
		Timestamp:  time.Now(),
		Role:       "tool_call",
		ToolName:   name,
		ToolArgs:   args,
		ToolResult: result,
		StepNum:    l.stepNum,
	})
}

func (l *AuditLogger) Messages() []AuditEntry {
	return l.messages
}

func (l *AuditLogger) Persist() error {
	if l.outputDir == "" {
		return nil
	}

	if err := os.MkdirAll(l.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	filename := fmt.Sprintf("audit-%s.json", l.startTime.Format("2006-01-02T15-04-05"))
	path := filepath.Join(l.outputDir, filename)

	data, err := json.MarshalIndent(l.messages, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal audit log: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write audit log: %w", err)
	}

	return nil
}

func (l *AuditLogger) Duration() time.Duration {
	return time.Since(l.startTime)
}
