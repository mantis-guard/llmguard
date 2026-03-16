# Architecture

LLM Guard is structured as a Go CLI application with a modular internal architecture.

## Package Diagram

```
                    ┌─────────────────┐
                    │  cmd/llmguard   │  CLI entry point
                    │   (cobra)       │
                    └────────┬────────┘
                             │
              ┌──────────────┼──────────────┐
              │              │              │
     ┌────────▼───┐  ┌──────▼──────┐  ┌───▼────────┐
     │   config   │  │    agent    │  │   report   │
     │  loading   │  │    loop     │  │  formats   │
     │ validation │  │  provider   │  │ JSON/SARIF │
     └────────────┘  │  budget     │  │  Markdown  │
                     └──────┬──────┘  └────────────┘
                            │
              ┌─────────────┼─────────────┐
              │             │             │
       ┌──────▼──┐   ┌─────▼─────┐  ┌───▼──────┐
       │  tools  │   │  skills   │  │ taxonomy │
       │ 7 tools │   │ embedded  │  │  OWASP   │
       │registry │   │ security  │  │  MITRE   │
       └─────────┘   │ knowledge │  └──────────┘
                     └───────────┘
```

## Agent Loop

The core of LLM Guard is the agent loop in `internal/agent/agent.go`:

```
1. Fingerprint target directory (detect language, frameworks)
2. Build system prompt with detected frameworks and available skills
3. Loop:
   a. Send conversation to LLM provider
   b. If no tool calls -> agent is done, break
   c. For each tool call:
      - Dispatch to tool registry
      - Collect findings and test cases
      - Append result to conversation
   d. Check budget (steps and tokens)
   e. If budget exhausted -> send final message, break
4. Collect results and generate report
```

## Package Details

### `cmd/llmguard`
CLI entry point using cobra. Defines commands: `scan`, `test`, `report`, `init`, `skills`, `fingerprint`, `taxonomy`, `version`. Handles flag parsing and exit codes.

### `internal/agent`
- **agent.go**: Main agent loop orchestrating the scan
- **provider.go**: HTTP client for OpenAI-compatible and Anthropic APIs
- **budget.go**: Step and token budget tracking
- **fingerprint.go**: Heuristic framework detection (no LLM needed)
- **system_prompt.go**: Dynamic system prompt construction
- **progress.go**: Terminal progress reporting

### `internal/tools`
Seven tools available to the agent:
| Tool | Purpose |
|------|---------|
| `list_files` | Directory listing with glob filtering |
| `read_file` | Read file contents with size limits |
| `search_code` | Regex search across codebase |
| `ast_query` | Tree-sitter AST pattern matching |
| `load_skill` | Load framework-specific security knowledge |
| `create_finding` | Record a discovered vulnerability |
| `create_test_case` | Generate an adversarial test scenario |

### `internal/skills`
Embedded Markdown templates containing framework-specific vulnerability patterns. Loaded on-demand by the agent when it detects a relevant framework.

### `internal/testexec`
- **runner.go**: Executes test cases against MCP servers and LLM API endpoints
- **evaluator.go**: Assertion engine (contains, regex, LLM judge)

### `internal/report`
- **report.go**: Core report data structure and Save/Load
- **json.go**: JSON formatter
- **sarif.go**: SARIF 2.1 formatter (for GitHub Code Scanning)
- **markdown.go**: Human-readable Markdown formatter
- **slack.go**: Slack notification sender
- **webhook.go**: Generic webhook sender

### `internal/taxonomy`
OWASP LLM Top 10 (2025) categories and severity definitions. Used to classify findings.

### `internal/config`
Configuration loading via viper (YAML file + env vars + CLI flags), validation, and defaults.

### `internal/errors`
Typed errors: `ProviderError`, `ToolError`, `ConfigError`, `BudgetExhaustedError`, `ValidationError`.

## Data Flow

```
Target Directory
    │
    ▼
Fingerprint ──→ Detected Frameworks
    │
    ▼
Agent Loop ──→ LLM Provider (OpenAI / Anthropic / etc.)
    │              │
    │         Tool Calls
    │              │
    ▼              ▼
Tool Registry ──→ Findings + Test Cases
    │
    ▼
ScanResult
    │
    ▼
Report (JSON / SARIF / Markdown)
    │
    ├──→ File output
    ├──→ Slack notification
    └──→ Webhook
```
