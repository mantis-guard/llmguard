# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in LLM Guard, please report it responsibly.

**Email:** [security@llmguard.dev](mailto:security@llmguard.dev)

Please include:

- A description of the vulnerability
- Steps to reproduce the issue
- Any relevant logs, screenshots, or proof-of-concept code
- Your assessment of the severity

## Response Timeline

- **Acknowledgment:** Within 48 hours of receiving your report.
- **Fix timeline:** We aim to release a fix within 90 days of a confirmed vulnerability.
- **Disclosure:** We will coordinate with you on public disclosure timing after a fix is available.

## Scope

The following are in scope for security reports:

- The LLM Guard scanner binary and its codebase
- Configuration parsing and handling
- Report generation and output
- Test execution engine
- Any behavior that could allow the scanner itself to be exploited

The following are out of scope:

- Vulnerabilities in third-party LLM providers (OpenAI, Anthropic, etc.)
- Issues in the applications being scanned (those are what LLM Guard finds, not bugs in LLM Guard)
- Social engineering attacks against maintainers

## Supported Versions

| Version | Supported |
|---------|-----------|
| Latest  | Yes       |

We recommend always running the latest version of LLM Guard.
