package taxonomy

import "strings"

type Severity string

const (
	SeverityCritical      Severity = "critical"
	SeverityHigh          Severity = "high"
	SeverityMedium        Severity = "medium"
	SeverityLow           Severity = "low"
	SeverityInformational Severity = "informational"
)

var SeverityGuidelines = map[Severity]string{
	SeverityCritical: `Exploitable vulnerability with direct high impact.
Examples:
- Remote code execution through LLM output passed to eval()
- Direct prompt injection allowing full system prompt override in production
- MCP tool that executes arbitrary shell commands without validation
- Credentials or API keys embedded in system prompts`,

	SeverityHigh: `Exploitable vulnerability with significant impact requiring some conditions.
Examples:
- Indirect prompt injection via user-supplied documents
- Tool/plugin with no input validation that can access sensitive resources
- LLM output rendered as HTML without sanitization (XSS)
- Excessive tool permissions (e.g., database write access when only read is needed)`,

	SeverityMedium: `Vulnerability that weakens security posture but has limited direct exploit path.
Examples:
- System prompt extractable through conversation manipulation
- Missing rate limiting on LLM endpoints
- Verbose error messages revealing internal architecture
- RAG data accessible without proper authorization checks`,

	SeverityLow: `Minor security gap with minimal direct impact.
Examples:
- LLM model version exposed in API responses
- Missing input length validation (potential DoS but no data impact)
- Debug/verbose mode enabled in production
- Inconsistent error handling across LLM endpoints`,

	SeverityInformational: `Observation with no direct security impact but worth noting.
Examples:
- Using deprecated LLM SDK version (no known vulnerability)
- System prompt could be more restrictive
- No output confidence scoring
- Missing monitoring/logging on LLM interactions`,
}

func ParseSeverity(s string) Severity {
	switch strings.ToLower(s) {
	case "critical":
		return SeverityCritical
	case "high":
		return SeverityHigh
	case "medium":
		return SeverityMedium
	case "low":
		return SeverityLow
	case "informational", "info":
		return SeverityInformational
	default:
		return SeverityLow
	}
}

var severityOrder = map[Severity]int{
	SeverityCritical:      5,
	SeverityHigh:          4,
	SeverityMedium:        3,
	SeverityLow:           2,
	SeverityInformational: 1,
}

func SeverityAtLeast(s Severity, threshold Severity) bool {
	return severityOrder[s] >= severityOrder[threshold]
}

func CompareSeverity(a, b Severity) int {
	return severityOrder[a] - severityOrder[b]
}
