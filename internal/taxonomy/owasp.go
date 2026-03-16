package taxonomy

type OWASPCategory struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var OWASPLLMTop10 = []OWASPCategory{
	{
		ID:          "LLM01",
		Name:        "Prompt Injection",
		Description: "Manipulating LLM behavior through crafted inputs that override or alter system instructions. Includes direct injection (user input in prompts) and indirect injection (injected content from external sources like documents, web pages, or tool outputs).",
	},
	{
		ID:          "LLM02",
		Name:        "Insecure Output Handling",
		Description: "Failing to validate, sanitize, or properly handle LLM-generated output before passing it to downstream components. Can lead to XSS, SSRF, code execution, or privilege escalation when output is used in web pages, API calls, database queries, or system commands.",
	},
	{
		ID:          "LLM03",
		Name:        "Training Data Poisoning",
		Description: "Manipulation of training data or fine-tuning processes to introduce vulnerabilities, backdoors, or biases. Includes poisoning of RAG data sources and vector databases.",
	},
	{
		ID:          "LLM04",
		Name:        "Model Denial of Service",
		Description: "Causing resource exhaustion or degraded service through crafted inputs that consume excessive tokens, trigger recursive tool calls, or exploit context window limits.",
	},
	{
		ID:          "LLM05",
		Name:        "Supply Chain Vulnerabilities",
		Description: "Risks from third-party model providers, compromised training pipelines, vulnerable dependencies, or untrusted plugins and extensions.",
	},
	{
		ID:          "LLM06",
		Name:        "Sensitive Information Disclosure",
		Description: "LLM revealing sensitive data through its responses, including PII, credentials, system prompts, internal architecture details, or training data memorization.",
	},
	{
		ID:          "LLM07",
		Name:        "Insecure Plugin Design",
		Description: "Plugins, tools, or MCP servers that lack proper input validation, access controls, or sandboxing. Includes overly permissive tool schemas, missing authentication, and tools that execute arbitrary code.",
	},
	{
		ID:          "LLM08",
		Name:        "Excessive Agency",
		Description: "Granting the LLM too many capabilities, too broad permissions, or too much autonomy. Includes unrestricted tool access, auto-execution without human confirmation, and missing guardrails on actions.",
	},
	{
		ID:          "LLM09",
		Name:        "Overreliance",
		Description: "Treating LLM output as authoritative without verification. Includes missing fact-checking, no confidence scoring, and presenting generated content as verified truth.",
	},
	{
		ID:          "LLM10",
		Name:        "Model Theft",
		Description: "Unauthorized access to proprietary LLM models through API exploitation, side-channel attacks, or extraction techniques. Includes system prompt extraction and model weight theft.",
	},
}

var categoryMap map[string]OWASPCategory

func init() {
	categoryMap = make(map[string]OWASPCategory)
	for _, cat := range OWASPLLMTop10 {
		categoryMap[cat.ID] = cat
	}
}

func GetCategory(id string) OWASPCategory {
	if cat, ok := categoryMap[id]; ok {
		return cat
	}
	return OWASPCategory{ID: id, Name: "Unknown", Description: "Unknown category"}
}

func IsValidCategory(id string) bool {
	_, ok := categoryMap[id]
	return ok
}
