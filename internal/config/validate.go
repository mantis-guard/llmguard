package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ValidateForScan checks that the configuration is valid for running a scan.
// It returns a user-friendly error message if something is wrong.
func ValidateForScan(cfg *Config, targetDir string) error {
	if err := validateProvider(cfg); err != nil {
		return err
	}

	if err := validateTargetDir(targetDir); err != nil {
		return err
	}

	return nil
}

// ValidateForTest checks that the configuration is valid for running tests.
func ValidateForTest(cfg *Config) error {
	if len(cfg.Test.Targets) == 0 {
		return fmt.Errorf("no test targets configured. Add targets to your .llmguard.yaml:\n\n" +
			"  test:\n" +
			"    targets:\n" +
			"      - type: mcp_server\n" +
			"        name: \"my-server\"\n" +
			"        command: \"python server.py\"")
	}
	return nil
}

var validProviders = map[string]struct{}{
	"openai":    {},
	"anthropic": {},
	"mistral":   {},
	"deepseek":  {},
	"groq":      {},
	"ollama":    {},
}

func validateProvider(cfg *Config) error {
	provider := strings.ToLower(cfg.Provider)
	if _, ok := validProviders[provider]; !ok {
		return fmt.Errorf("unsupported provider %q. Valid providers: openai, anthropic, mistral, deepseek, groq, ollama", cfg.Provider)
	}

	if provider == "ollama" {
		return nil
	}

	envVars := map[string]string{
		"openai":    "OPENAI_API_KEY",
		"anthropic": "ANTHROPIC_API_KEY",
		"mistral":   "MISTRAL_API_KEY",
		"deepseek":  "DEEPSEEK_API_KEY",
		"groq":      "GROQ_API_KEY",
	}

	envVar := envVars[provider]
	if os.Getenv(envVar) == "" {
		return fmt.Errorf("API key not set. Export %s:\n\n  export %s=\"your-key-here\"", envVar, envVar)
	}

	return nil
}

func validateTargetDir(targetDir string) error {
	info, err := os.Stat(targetDir)
	if os.IsNotExist(err) {
		return fmt.Errorf("target directory does not exist: %s", targetDir)
	}
	if err != nil {
		return fmt.Errorf("cannot access target directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("target is not a directory: %s", targetDir)
	}

	scannable := false
	exts := map[string]bool{
		".py": true, ".ts": true, ".js": true, ".tsx": true,
		".jsx": true, ".go": true, ".java": true, ".rb": true,
	}

	_ = filepath.Walk(targetDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if exts[filepath.Ext(path)] {
			scannable = true
			return filepath.SkipAll
		}
		return nil
	})

	if !scannable {
		return fmt.Errorf("no scannable source files found in %s. LLM Guard scans .py, .ts, .js, .go, and other source files", targetDir)
	}

	return nil
}
