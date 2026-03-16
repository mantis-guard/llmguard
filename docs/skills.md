# Skills

Skills are framework-specific security knowledge that the agent loads on demand during a scan.

## How Skills Work

1. During fingerprinting, LLM Guard detects which frameworks your project uses (e.g., LangChain, OpenAI SDK, MCP)
2. The agent's system prompt lists available skills matching detected frameworks
3. The agent calls the `load_skill` tool to load detailed vulnerability patterns
4. The skill content guides the agent to look for specific security issues

Skills are Markdown documents embedded in the binary. They contain:
- Framework-specific vulnerability patterns
- Code examples of vulnerable and secure implementations
- OWASP LLM Top 10 category mappings
- Remediation guidance

## Built-in Skills

| Skill | Framework | Key Patterns |
|-------|-----------|-------------|
| `langchain` | LangChain (Python) | Prompt injection via chains, unsafe tool execution, ReAct agent issues |
| `openai-sdk` | OpenAI SDK | API key exposure, unsanitized completions, function calling risks |
| `anthropic-sdk` | Anthropic SDK | Similar to OpenAI, plus Anthropic-specific patterns |
| `crewai` | CrewAI | Multi-agent delegation risks, task injection |
| `vercel-ai-sdk` | Vercel AI SDK | Streaming response handling, client-side exposure |
| `mcp-server` | MCP Servers | Tool input validation, path traversal, command injection |
| `general-llm` | Any LLM app | Cross-framework patterns (output handling, prompt leaking) |

## Writing Custom Skills

Create a Markdown file in your custom skills directory:

```yaml
# In .llmguard.yaml
skills_dir: "./llmguard-skills"
```

### Skill File Format

Create a `.md` file in the skills directory:

```markdown
# My Framework Security Patterns

## Vulnerability: Unsafe Input Handling

**Category**: LLM01 (Prompt Injection)
**Severity**: High

### Description
Describe the vulnerability pattern specific to this framework.

### Vulnerable Code
\`\`\`python
# Show what vulnerable code looks like
user_input = request.get("prompt")
response = my_framework.complete(user_input)  # Direct injection
\`\`\`

### Secure Code
\`\`\`python
# Show the remediation
user_input = sanitize(request.get("prompt"))
response = my_framework.complete(
    system="You are a helpful assistant.",
    user=user_input  # Separated from system prompt
)
\`\`\`

### Detection Hints
- Look for direct string concatenation with user input
- Check for missing input validation before LLM calls
- Search for `my_framework.complete` calls with unsanitized arguments
```

### Tips for Effective Skills

- Be specific about code patterns to look for
- Include both vulnerable and secure examples
- Map each pattern to an OWASP LLM Top 10 category
- Provide concrete remediation steps
- Include regex patterns or AST queries the agent can use
