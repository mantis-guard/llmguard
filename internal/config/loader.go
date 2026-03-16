package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

var globalConfig *Config

func InitConfig(cfgFile, provider, model string, budget, maxTokens int, verbose, debug, quiet bool) {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName(".llmguard")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("$HOME")
	}

	viper.SetEnvPrefix("LLMGUARD")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefaults()

	_ = viper.ReadInConfig()

	globalConfig = &Config{}
	if err := viper.Unmarshal(globalConfig); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to parse configuration: %v\n", err)
	}

	if provider != "" {
		globalConfig.Provider = provider
	}
	if model != "" {
		globalConfig.Model = model
	}

	// Handle budget: -1 means unlimited (use very large number)
	if budget == -1 {
		globalConfig.Agent.MaxSteps = 10000000
	} else if budget > 0 {
		globalConfig.Agent.MaxSteps = budget
	}

	// Handle max tokens: -1 means unlimited (use very large number)
	if maxTokens == -1 {
		globalConfig.Agent.MaxTokens = 100000000
	} else if maxTokens > 0 {
		globalConfig.Agent.MaxTokens = maxTokens
	}

	globalConfig.Verbose = verbose
	globalConfig.Debug = debug
	globalConfig.Quiet = quiet

	resolveEnvVars(globalConfig)
}

func setDefaults() {
	viper.SetDefault("provider", "openai")
	viper.SetDefault("model", "gpt-4o")

	viper.SetDefault("agent.max_steps", 50)
	viper.SetDefault("agent.max_tokens", 100000)
	viper.SetDefault("agent.temperature", 0.0)

	viper.SetDefault("scan.max_file_size_kb", 500)
	viper.SetDefault("scan.exclude", []string{
		"**/*_test.py",
		"**/test_*.py",
		"**/node_modules/**",
		"**/.venv/**",
		"**/__pycache__/**",
		"**/.git/**",
	})

	viper.SetDefault("test.timeout_seconds", 30)
	viper.SetDefault("test.concurrency", 4)
	viper.SetDefault("test.eval.llm_judge_model", "gpt-4o-mini")
	viper.SetDefault("test.eval.llm_judge_provider", "openai")

	viper.SetDefault("report.formats", []string{"json"})
	viper.SetDefault("report.output_dir", "./llmguard-reports")

	viper.SetDefault("min_severity", "medium")
}

func resolveEnvVars(cfg *Config) {
	cfg.Report.Slack.WebhookURL = expandEnv(cfg.Report.Slack.WebhookURL)

	for i := range cfg.Report.Webhooks {
		cfg.Report.Webhooks[i].URL = expandEnv(cfg.Report.Webhooks[i].URL)
		for k, v := range cfg.Report.Webhooks[i].Headers {
			cfg.Report.Webhooks[i].Headers[k] = expandEnv(v)
		}
	}

	for i := range cfg.Test.Targets {
		for k, v := range cfg.Test.Targets[i].Headers {
			cfg.Test.Targets[i].Headers[k] = expandEnv(v)
		}
	}
}

func expandEnv(s string) string {
	if strings.HasPrefix(s, "${") && strings.HasSuffix(s, "}") {
		envVar := s[2 : len(s)-1]
		return os.Getenv(envVar)
	}
	return os.ExpandEnv(s)
}

func Get() *Config {
	if globalConfig == nil {
		InitConfig("", "", "", 0, 0, false, false, false)
	}
	return globalConfig
}
