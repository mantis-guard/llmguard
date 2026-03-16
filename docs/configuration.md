# Configuration Reference

LLM Guard is configured via `.llmguard.yaml` in your project root, environment variables, and CLI flags.

## Precedence

CLI flags > Environment variables > Config file > Defaults

## Generate a Config File

```bash
llmguard init
```

## Full Reference

```yaml
# LLM provider: openai, anthropic, mistral, deepseek, groq, ollama
provider: "openai"

# Model name (provider-specific)
model: "gpt-4o"

# Custom API base URL (optional, overrides provider default)
base_url: ""

# Agent configuration
agent:
  max_steps: 50          # Maximum LLM calls per scan
  max_tokens: 100000     # Maximum total tokens per scan
  temperature: 0.0       # LLM temperature (0.0 = deterministic)

# Scan configuration
scan:
  include: []            # Glob patterns to include (empty = all)
  exclude:               # Glob patterns to exclude
    - "**/node_modules/**"
    - "**/.venv/**"
    - "**/__pycache__/**"
    - "**/.git/**"
  max_file_size_kb: 500  # Skip files larger than this

# Framework hints (auto-detected if not specified)
# frameworks:
#   - langchain
#   - openai

# Custom skills directory
# skills_dir: "./llmguard-skills"

# Minimum severity to report: critical, high, medium, low, informational
min_severity: "medium"

# Test execution configuration
test:
  targets:
    - type: mcp_server        # Target type: mcp_server or llm_api
      name: "my-server"       # Human-readable name
      command: "python srv.py" # Command to start MCP server
      env:                    # Environment variables for the server
        - "DEBUG=1"
    - type: llm_api
      name: "chat-endpoint"
      url: "http://localhost:8000/v1/chat/completions"
      headers:                # Custom headers
        Authorization: "Bearer ${API_TOKEN}"
  timeout_seconds: 30         # Per-test timeout
  concurrency: 4              # Parallel test execution
  eval:
    llm_judge_model: "gpt-4o-mini"   # Model for LLM-based assertions
    llm_judge_provider: "openai"     # Provider for LLM judge

# Report configuration
report:
  formats:                    # Output formats
    - json
    - sarif
    - markdown
  output_dir: "./llmguard-reports"
  slack:
    webhook_url: "${SLACK_WEBHOOK_URL}"
    channel: "#security-alerts"
    notify_on: "high,critical"    # Severity threshold for notifications
  webhooks:
    - url: "https://example.com/webhook"
      method: "POST"
      headers:
        Authorization: "Bearer ${WEBHOOK_TOKEN}"
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `OPENAI_API_KEY` | API key for OpenAI provider |
| `ANTHROPIC_API_KEY` | API key for Anthropic provider |
| `MISTRAL_API_KEY` | API key for Mistral provider |
| `DEEPSEEK_API_KEY` | API key for DeepSeek provider |
| `GROQ_API_KEY` | API key for Groq provider |
| `SLACK_WEBHOOK_URL` | Slack webhook for notifications |

Any config field can also be set via environment variable with the `LLMGUARD_` prefix. Dots become underscores:

```bash
export LLMGUARD_PROVIDER=anthropic
export LLMGUARD_MODEL=claude-sonnet-4-20250514
export LLMGUARD_AGENT_MAX_STEPS=100
```

## CLI Flag Reference

```
Global flags:
  --config string      Config file path (default: .llmguard.yaml)
  --provider string    LLM provider override
  --model string       Model override
  -v, --verbose        Verbose output (shows agent reasoning)
  --debug              Debug output (includes raw API calls)
  -q, --quiet          Suppress all non-error output
  --budget int         Override max agent steps (-1 = unlimited)
  --max-tokens int     Override max tokens (-1 = unlimited)

Scan flags:
  --min-severity string   Minimum severity to report (default "low")

Test flags:
  --approve-all           Run all tests without prompting
  --min-severity string   Only run tests above this severity
  --ids strings           Specific test case IDs to run

Report flags:
  --format strings     Output formats (default [json])
  --output string      Output file path
  --slack              Send report to Slack
  --webhook            Send report to configured webhooks
```
