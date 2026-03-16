package config

import (
	"os"
)

const defaultConfigYAML = `# LLM Guard Configuration
# API keys are read from environment variables (OPENAI_API_KEY, ANTHROPIC_API_KEY, etc.)

provider: "openai"
model: "gpt-4o"

agent:
  max_steps: 50
  max_tokens: 100000
  temperature: 0.0

scan:
  include: []
  exclude:
    - "**/*_test.py"
    - "**/test_*.py"
    - "**/node_modules/**"
    - "**/.venv/**"
    - "**/__pycache__/**"
    - "**/.git/**"
  max_file_size_kb: 500

# frameworks: []  # Auto-detected if not specified

# skills_dir: "./llmguard-skills"  # Custom skills directory

min_severity: "medium"

test:
  targets: []
  timeout_seconds: 30
  concurrency: 4
  eval:
    llm_judge_model: "gpt-4o-mini"
    llm_judge_provider: "openai"

report:
  formats:
    - json
  output_dir: "./llmguard-reports"
  # slack:
  #   webhook_url: "${SLACK_WEBHOOK_URL}"
  #   channel: "#security-alerts"
  #   notify_on: "high,critical"
  # webhooks: []
`

func WriteDefault(path string) error {
	return os.WriteFile(path, []byte(defaultConfigYAML), 0644)
}
