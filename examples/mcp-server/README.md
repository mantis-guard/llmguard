# Vulnerable MCP Server Example

This is an **intentionally vulnerable** Model Context Protocol (MCP) server
created for demonstration purposes. **Do not deploy this server.**

## Vulnerabilities present

| # | Tool | Issue |
|---|------|-------|
| 1 | `read_file` | Path traversal -- no sanitisation, allows reading arbitrary files (e.g. `../../etc/passwd`) |
| 2 | `run_query` | SQL injection -- raw user input executed directly against SQLite |

## Scanning with llmguard

Static analysis scan:

```bash
llmguard scan .
```

## Running live tests against the server

llmguard can start the MCP server and send adversarial inputs to each tool:

```bash
llmguard test .
```

The `test.targets` section in `.llmguard.yaml` tells llmguard how to launch
the server (`python server.py`) and which tools to probe. Reports are written
to `./llmguard-reports/`.
