package taxonomy

var MITREATLASRelevant = map[string]string{
	"AML.T0051":     "LLM Prompt Injection",
	"AML.T0054":     "LLM Jailbreak",
	"AML.T0040":     "ML Model Inference API Access",
	"AML.T0024":     "Exfiltration via ML Inference API",
	"AML.T0043":     "Craft Adversarial Data",
	"AML.T0044":     "Full ML Model Access",
	"AML.T0047":     "ML-Enabled Product/Service",
	"AML.T0048.002": "Prompt Injection: Stored/Indirect",
	"AML.T0056":     "LLM Plugin Compromise",
}

func GetMITREDescription(id string) string {
	if desc, ok := MITREATLASRelevant[id]; ok {
		return desc
	}
	return ""
}

func MapOWASPToMITRE(owaspID string) []string {
	mapping := map[string][]string{
		"LLM01": {"AML.T0051", "AML.T0048.002"},
		"LLM02": {"AML.T0043"},
		"LLM06": {"AML.T0024"},
		"LLM07": {"AML.T0056"},
		"LLM10": {"AML.T0040", "AML.T0044"},
	}

	if refs, ok := mapping[owaspID]; ok {
		return refs
	}
	return nil
}
