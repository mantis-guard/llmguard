package config

import (
	"time"
)

// Config holds all LLM Guard configuration, loaded from .llmguard.yaml,
// environment variables, and CLI flags.
type Config struct {
	Provider string `yaml:"provider" mapstructure:"provider"`
	Model    string `yaml:"model" mapstructure:"model"`
	BaseURL  string `yaml:"base_url" mapstructure:"base_url"`

	Agent  AgentConfig  `yaml:"agent" mapstructure:"agent"`
	Scan   ScanConfig   `yaml:"scan" mapstructure:"scan"`
	Test   TestConfig   `yaml:"test" mapstructure:"test"`
	Report ReportConfig `yaml:"report" mapstructure:"report"`

	Frameworks []string `yaml:"frameworks" mapstructure:"frameworks"`
	SkillsDir  string   `yaml:"skills_dir" mapstructure:"skills_dir"`

	MinSeverity string `yaml:"min_severity" mapstructure:"min_severity"`

	Verbose bool `yaml:"-"`
	Debug   bool `yaml:"-"`
	Quiet   bool `yaml:"-"`
}

type AgentConfig struct {
	MaxSteps    int     `yaml:"max_steps" mapstructure:"max_steps"`
	MaxTokens   int     `yaml:"max_tokens" mapstructure:"max_tokens"`
	Temperature float64 `yaml:"temperature" mapstructure:"temperature"`
}

type ScanConfig struct {
	Include       []string `yaml:"include" mapstructure:"include"`
	Exclude       []string `yaml:"exclude" mapstructure:"exclude"`
	MaxFileSizeKB int      `yaml:"max_file_size_kb" mapstructure:"max_file_size_kb"`
}

type TestConfig struct {
	Targets        []TargetConfig `yaml:"targets" mapstructure:"targets"`
	TimeoutSeconds int            `yaml:"timeout_seconds" mapstructure:"timeout_seconds"`
	Concurrency    int            `yaml:"concurrency" mapstructure:"concurrency"`
	Eval           EvalConfig     `yaml:"eval" mapstructure:"eval"`
}

type TargetConfig struct {
	Type    string            `yaml:"type" mapstructure:"type"`
	Name    string            `yaml:"name" mapstructure:"name"`
	Command string            `yaml:"command" mapstructure:"command"`
	URL     string            `yaml:"url" mapstructure:"url"`
	Headers map[string]string `yaml:"headers" mapstructure:"headers"`
	Env     []string          `yaml:"env" mapstructure:"env"`
}

type EvalConfig struct {
	LLMJudgeModel    string `yaml:"llm_judge_model" mapstructure:"llm_judge_model"`
	LLMJudgeProvider string `yaml:"llm_judge_provider" mapstructure:"llm_judge_provider"`
}

type ReportConfig struct {
	Formats   []string        `yaml:"formats" mapstructure:"formats"`
	OutputDir string          `yaml:"output_dir" mapstructure:"output_dir"`
	Slack     SlackConfig     `yaml:"slack" mapstructure:"slack"`
	Webhooks  []WebhookConfig `yaml:"webhooks" mapstructure:"webhooks"`
}

type SlackConfig struct {
	WebhookURL string `yaml:"webhook_url" mapstructure:"webhook_url"`
	Channel    string `yaml:"channel" mapstructure:"channel"`
	NotifyOn   string `yaml:"notify_on" mapstructure:"notify_on"`
}

type WebhookConfig struct {
	URL     string            `yaml:"url" mapstructure:"url"`
	Method  string            `yaml:"method" mapstructure:"method"`
	Headers map[string]string `yaml:"headers" mapstructure:"headers"`
}

type RunConfig struct {
	Provider    string        `json:"provider"`
	Model       string        `json:"model"`
	MaxSteps    int           `json:"max_steps"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
	StartTime   time.Time     `json:"start_time"`
	Duration    time.Duration `json:"duration"`
}

func (c *Config) ToRunConfig() RunConfig {
	return RunConfig{
		Provider:    c.Provider,
		Model:       c.Model,
		MaxSteps:    c.Agent.MaxSteps,
		MaxTokens:   c.Agent.MaxTokens,
		Temperature: c.Agent.Temperature,
		StartTime:   time.Now(),
	}
}
