# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - Unreleased

### Added

- Agent-powered security scanning using LLM reasoning to explore codebases
- 7 analysis tools for file reading, pattern matching, AST queries, dependency analysis, framework detection, finding collection, and test execution
- 7 embedded security skills covering LangChain, OpenAI SDK, Anthropic SDK, CrewAI, Vercel AI SDK, MCP servers, and general prompt injection patterns
- OWASP LLM Top 10 taxonomy with full category mapping (LLM01 through LLM10)
- Test case generation with adversarial prompts tailored to discovered vulnerabilities
- Test execution engine with support for MCP servers and LLM API endpoints
- Multi-format reporting: JSON, SARIF (GitHub Code Scanning compatible), and Markdown
- CI/CD integration with structured exit codes for pipeline gating
- Slack and webhook notification support for scan results
- MCP server testing support with stdio transport
- Framework fingerprinting for LangChain, OpenAI SDK, Anthropic SDK, CrewAI, Vercel AI SDK, and MCP servers
- LLM judge evaluation for test results with configurable provider and model
- Configurable scan parameters: file size limits, include/exclude globs, severity thresholds
- CLI commands: scan, test, report, init, skills, fingerprint, taxonomy, version

[Unreleased]: https://github.com/llmguard/llmguard/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/llmguard/llmguard/releases/tag/v0.1.0
