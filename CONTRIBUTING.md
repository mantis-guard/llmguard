# Contributing to LLM Guard

Thank you for your interest in contributing to LLM Guard! This guide will help you get started.

## Development Setup

```bash
# Clone the repository
git clone https://github.com/llmguard/llmguard.git
cd llmguard

# Build
make build

# Run tests
make test

# Run tests with coverage
make test-cover

# Run linter
make lint
```

### Prerequisites

- Go 1.22+
- golangci-lint (for linting)

## Architecture Overview

```
cmd/llmguard/          CLI entry point (cobra commands)
internal/
  agent/               Agent loop, LLM provider, fingerprinting, budget
  tools/               7 tools: list_files, read_file, search_code,
                       ast_query, load_skill, create_finding, create_test_case
  skills/              Embedded security knowledge (Markdown templates)
  testexec/            Test runner and assertion evaluator
  report/              Report generation (JSON, SARIF, Markdown)
  taxonomy/            OWASP LLM Top 10, MITRE ATT&CK mappings
  ast/                 Tree-sitter based code queries
  config/              Configuration loading and validation
  logging/             Audit logging
  errors/              Typed error definitions
```

### Data Flow

```
CLI args -> Config -> Agent -> [LLM Provider <-> Tools] -> ScanResult -> Report
```

1. The CLI parses arguments and loads configuration
2. The Agent builds a system prompt with detected frameworks
3. The agent loop calls the LLM, which returns tool calls
4. Tools are dispatched (read files, search code, create findings)
5. Findings and test cases are collected into a ScanResult
6. Reports are generated in the requested formats

## Adding a New Tool

1. Create `internal/tools/your_tool.go` implementing the `Tool` interface:
   ```go
   type Tool interface {
       Name() string
       Description() string
       Parameters() map[string]any
       Execute(ctx context.Context, args map[string]any) (string, error)
   }
   ```
2. Register it in `internal/agent/agent.go` in `registerTools()`
3. Add tests in `internal/tools/your_tool_test.go`

## Adding a New Skill

1. Add a Markdown template in `internal/skills/embedded.go`
2. The skill should describe framework-specific vulnerability patterns
3. Include code examples of vulnerable and secure patterns
4. Map vulnerabilities to OWASP LLM Top 10 categories

## Pull Request Process

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/my-feature`)
3. Make your changes
4. Run `make test` and `make lint` to verify
5. Commit with a clear message describing the change
6. Open a pull request against `main`

### PR Checklist

- [ ] Tests pass (`make test`)
- [ ] Linter passes (`make lint`)
- [ ] New code has tests
- [ ] GoDoc comments on exported types/functions

## Code Style

- Run `gofmt` on all Go files
- Follow [Effective Go](https://go.dev/doc/effective_go) conventions
- Use `golangci-lint` for static analysis
- Keep functions focused and reasonably sized
- Error messages should be lowercase, without trailing punctuation

## Reporting Issues

Use GitHub Issues for bug reports and feature requests. See the issue templates for guidance.

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
