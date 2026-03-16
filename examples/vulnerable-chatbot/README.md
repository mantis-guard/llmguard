# Vulnerable Chatbot Example

This is an **intentionally vulnerable** Flask + OpenAI chatbot created for
demonstration purposes. **Do not deploy this application.**

## Vulnerabilities present

| # | Issue |
|---|-------|
| 1 | Hardcoded API key |
| 2 | Direct prompt injection (user input concatenated into system prompt) |
| 3 | Insecure output handling (LLM response rendered as unsanitised HTML) |
| 4 | No rate limiting |
| 5 | System prompt leaked in error messages |
| 6 | Flask debug mode enabled |

## Scanning with llmguard

From this directory, run:

```bash
llmguard scan .
```

llmguard will use the `.llmguard.yaml` config in this folder. Reports are
written to `./llmguard-reports/`.

You can also scan from the repository root:

```bash
llmguard scan examples/vulnerable-chatbot/
```
