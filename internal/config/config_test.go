package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGet(t *testing.T) {
	InitConfig("", "", "", 0, 0, false, false, false)
	cfg := Get()

	if cfg == nil {
		t.Fatal("Get() should not return nil")
	}
	if cfg.Provider == "" {
		t.Error("Default provider should not be empty")
	}
}

func TestInitConfig_Defaults(t *testing.T) {
	InitConfig("", "", "", 0, 0, false, false, false)
	cfg := Get()

	if cfg.Provider != "openai" {
		t.Errorf("Default provider should be 'openai', got %q", cfg.Provider)
	}
	if cfg.Model != "gpt-4o" {
		t.Errorf("Default model should be 'gpt-4o', got %q", cfg.Model)
	}
	if cfg.Agent.MaxSteps != 50 {
		t.Errorf("Default max_steps should be 50, got %d", cfg.Agent.MaxSteps)
	}
	if cfg.Agent.MaxTokens != 100000 {
		t.Errorf("Default max_tokens should be 100000, got %d", cfg.Agent.MaxTokens)
	}
}

func TestInitConfig_WithOverrides(t *testing.T) {
	InitConfig("", "anthropic", "claude-3", 75, 200000, true, false, false)
	cfg := Get()

	if cfg.Provider != "anthropic" {
		t.Errorf("Provider should be overridden to 'anthropic', got %q", cfg.Provider)
	}
	if cfg.Model != "claude-3" {
		t.Errorf("Model should be overridden to 'claude-3', got %q", cfg.Model)
	}
	if cfg.Agent.MaxSteps != 75 {
		t.Errorf("MaxSteps should be overridden to 75, got %d", cfg.Agent.MaxSteps)
	}
	if cfg.Agent.MaxTokens != 200000 {
		t.Errorf("MaxTokens should be overridden to 200000, got %d", cfg.Agent.MaxTokens)
	}
	if !cfg.Verbose {
		t.Error("Verbose should be true")
	}
}

func TestInitConfig_Unlimited(t *testing.T) {
	InitConfig("", "", "", -1, -1, false, false, false)
	cfg := Get()

	if cfg.Agent.MaxSteps != 10000000 {
		t.Errorf("MaxSteps should be 10000000 for unlimited, got %d", cfg.Agent.MaxSteps)
	}
	if cfg.Agent.MaxTokens != 100000000 {
		t.Errorf("MaxTokens should be 100000000 for unlimited, got %d", cfg.Agent.MaxTokens)
	}
}

func TestInitConfig_QuietFlag(t *testing.T) {
	InitConfig("", "", "", 0, 0, false, false, true)
	cfg := Get()

	if !cfg.Quiet {
		t.Error("Quiet should be true")
	}
}

func TestInitConfig_FromFile(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-config-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	configContent := `provider: anthropic
model: claude-3-opus

agent:
  max_steps: 50
  max_tokens: 50000

scan:
  exclude:
    - "**/node_modules/**"
    - "**/.venv/**"

min_severity: high
`
	configPath := filepath.Join(tmpDir, ".llmguard.yaml")
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write config file: %v", err)
	}

	InitConfig(configPath, "", "", 0, 0, false, false, false)
	cfg := Get()

	if cfg.Provider != "anthropic" {
		t.Errorf("Provider should be 'anthropic', got %q", cfg.Provider)
	}
	if cfg.Model != "claude-3-opus" {
		t.Errorf("Model should be 'claude-3-opus', got %q", cfg.Model)
	}
	if cfg.Agent.MaxSteps != 50 {
		t.Errorf("MaxSteps should be 50, got %d", cfg.Agent.MaxSteps)
	}
}

func TestToRunConfig(t *testing.T) {
	InitConfig("", "anthropic", "claude-3", 75, 0, false, false, false)
	cfg := Get()

	runCfg := cfg.ToRunConfig()

	if runCfg.Provider != "anthropic" {
		t.Errorf("RunConfig Provider should be 'anthropic', got %q", runCfg.Provider)
	}
	if runCfg.Model != "claude-3" {
		t.Errorf("RunConfig Model should be 'claude-3', got %q", runCfg.Model)
	}
	if runCfg.MaxSteps != 75 {
		t.Errorf("RunConfig MaxSteps should be 75, got %d", runCfg.MaxSteps)
	}
}

func TestWriteDefault(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "llmguard-config-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	configPath := filepath.Join(tmpDir, ".llmguard.yaml")
	if err := WriteDefault(configPath); err != nil {
		t.Fatalf("WriteDefault failed: %v", err)
	}

	// Verify file exists and can be read
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read written config: %v", err)
	}

	if len(data) == 0 {
		t.Error("Written config should not be empty")
	}
}

func TestExpandEnv(t *testing.T) {
	os.Setenv("TEST_VAR", "test-value")
	defer os.Unsetenv("TEST_VAR")

	tests := []struct {
		input    string
		expected string
	}{
		{"${TEST_VAR}", "test-value"},
		{"$TEST_VAR", "test-value"},
		{"prefix-${TEST_VAR}-suffix", "prefix-test-value-suffix"},
		{"no-env-var", "no-env-var"},
		{"${NONEXISTENT}", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := expandEnv(tt.input)
			if result != tt.expected {
				t.Errorf("expandEnv(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestConfigStruct(t *testing.T) {
	cfg := &Config{
		Provider: "openai",
		Model:    "gpt-4o",
		Agent: AgentConfig{
			MaxSteps:    100,
			MaxTokens:   100000,
			Temperature: 0.0,
		},
		Scan: ScanConfig{
			Include:       []string{"**/*.py"},
			Exclude:       []string{"**/test_*.py"},
			MaxFileSizeKB: 500,
		},
		Report: ReportConfig{
			Formats:   []string{"json", "sarif"},
			OutputDir: "./reports",
		},
	}

	if cfg.Provider != "openai" {
		t.Error("Provider mismatch")
	}
	if len(cfg.Scan.Include) != 1 {
		t.Error("Include patterns mismatch")
	}
	if len(cfg.Report.Formats) != 2 {
		t.Error("Report formats mismatch")
	}
}
