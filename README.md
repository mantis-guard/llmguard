# LLM Guard

[![CI](https://github.com/llmguard/llmguard/actions/workflows/ci.yaml/badge.svg)](https://github.com/llmguard/llmguard/actions/workflows/ci.yaml)
[![Go Report Card](https://goreportcard.com/badge/github.com/llmguard/llmguard)](https://goreportcard.com/report/github.com/llmguard/llmguard)
[![GoDoc](https://pkg.go.dev/badge/github.com/llmguard/llmguard)](https://pkg.go.dev/github.com/llmguard/llmguard)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**Think Semgrep, but for LLM vulnerabilities.** LLM Guard uses an AI agent to explore your codebase and find security issues specific to LLM-powered applications. It maps findings to the OWASP Top 10 for LLM Applications, generates adversarial test cases, and produces reports in JSON, SARIF, and Markdown.

Single binary. No dependencies. Works with OpenAI, Anthropic, Mistral, and more.

## Quick Start

```bash
# Install
go install github.com/llmguard/llmguard/cmd/llmguard@latest

# Set your API key
export OPENAI_API_KEY="sk-..."

# Scan a codebase
llmguard scan ./my-llm-app
```

## What It Finds

- **Prompt injection** -- user input reaching LLM calls without sanitization
- **Insecure output handling** -- LLM responses rendered as HTML, executed as code
- **Sensitive data exposure** -- API keys hardcoded, PII in prompts/logs
- **Excessive agency** -- tools and plugins with overly broad permissions
- **MCP server vulnerabilities** -- path traversal, command injection in tool handlers

All findings are mapped to [OWASP LLM Top 10](https://owasp.org/www-project-top-10-for-large-language-model-applications/) categories.

## Features

- **Agent-powered analysis**: An LLM agent explores your code, loads relevant security knowledge, and traces data flows
- **Framework detection**: Auto-detects LangChain, OpenAI SDK, Anthropic SDK, CrewAI, Vercel AI SDK, MCP servers
- **Test generation**: Creates adversarial test cases to verify vulnerabilities
- **Test execution**: Runs tests against MCP servers and LLM API endpoints
- **Multi-format reports**: JSON, SARIF (GitHub Code Scanning), Markdown
- **CI/CD ready**: Exit codes for pipeline gating, Slack/webhook notifications

## CLI Commands

```
llmguard scan <directory>      Scan a codebase for LLM security issues
llmguard test                  Execute generated test cases
llmguard report                Generate or send reports

llmguard init                  Create a .llmguard.yaml config file
llmguard skills list           List available security skills
llmguard skills show <name>    Show a skill's content
llmguard fingerprint <dir>     Detect frameworks (no LLM needed)
llmguard taxonomy              Print the OWASP LLM Top 10
llmguard version               Print version
```

## Configuration

Generate a config file with `llmguard init`. See [docs/configuration.md](docs/configuration.md) for the full reference.

```yaml
provider: "openai"
model: "gpt-4o"
agent:
  max_steps: 50
  max_tokens: 100000
min_severity: "medium"
report:
  formats: [json, sarif]
```

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | No findings above threshold |
| 1 | Findings found |
| 2 | Test failures (vulnerabilities confirmed) |
| 3 | Tool error |

## CI/CD Integration

```yaml
# .github/workflows/llmguard.yaml
name: LLM Security Scan
on:
  pull_request:
    branches: [main]

jobs:
  llmguard:
    runs-on: ubuntu-latest
    permissions:
      security-events: write
    steps:
      - uses: actions/checkout@v4
      - name: Install LLM Guard
        run: go install github.com/llmguard/llmguard/cmd/llmguard@latest
      - name: Run scan
        env:
          OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
        run: |
          llmguard scan . --min-severity medium
          llmguard report --format sarif --output results.sarif
      - name: Upload SARIF
        uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: results.sarif
```

## Supported Frameworks

| Framework | Language | Status |
|-----------|----------|--------|
| LangChain | Python | Supported |
| OpenAI SDK | Python, TypeScript | Supported |
| Anthropic SDK | Python, TypeScript | Supported |
| CrewAI | Python | Supported |
| Vercel AI SDK | TypeScript | Supported |
| MCP Servers | Any | Supported |
| LlamaIndex | Python | Planned |
| Haystack | Python | Planned |

## Documentation

- [Configuration Reference](docs/configuration.md)
- [Architecture](docs/architecture.md)
- [Skills System](docs/skills.md)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, architecture overview, and how to add new tools and skills.

## License

MIT License. See [LICENSE](LICENSE).
