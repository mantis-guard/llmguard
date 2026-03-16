package report

import (
	"encoding/json"
	"fmt"

	"github.com/llmguard/llmguard/internal/taxonomy"
)

type SARIFFormatter struct{}

type SARIFReport struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []SARIFRun `json:"runs"`
}

type SARIFRun struct {
	Tool    SARIFTool     `json:"tool"`
	Results []SARIFResult `json:"results"`
}

type SARIFTool struct {
	Driver SARIFDriver `json:"driver"`
}

type SARIFDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	InformationURI string      `json:"informationUri"`
	Rules          []SARIFRule `json:"rules"`
}

type SARIFRule struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	ShortDescription SARIFMessage    `json:"shortDescription"`
	FullDescription  SARIFMessage    `json:"fullDescription,omitempty"`
	DefaultConfig    SARIFRuleConfig `json:"defaultConfiguration"`
	Properties       SARIFProperties `json:"properties,omitempty"`
}

type SARIFMessage struct {
	Text string `json:"text"`
}

type SARIFRuleConfig struct {
	Level string `json:"level"`
}

type SARIFProperties struct {
	Tags []string `json:"tags,omitempty"`
}

type SARIFResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   SARIFMessage    `json:"message"`
	Locations []SARIFLocation `json:"locations"`
}

type SARIFLocation struct {
	PhysicalLocation SARIFPhysicalLocation `json:"physicalLocation"`
}

type SARIFPhysicalLocation struct {
	ArtifactLocation SARIFArtifactLocation `json:"artifactLocation"`
	Region           SARIFRegion           `json:"region"`
}

type SARIFArtifactLocation struct {
	URI string `json:"uri"`
}

type SARIFRegion struct {
	StartLine int `json:"startLine"`
	EndLine   int `json:"endLine"`
}

func (f *SARIFFormatter) Format(report *Report) ([]byte, error) {
	rules := make([]SARIFRule, 0, len(report.Findings))
	results := make([]SARIFResult, 0, len(report.Findings))

	ruleMap := make(map[string]bool)

	for _, finding := range report.Findings {
		ruleID := finding.Category

		if !ruleMap[ruleID] {
			ruleMap[ruleID] = true
			cat := taxonomy.GetCategory(finding.Category)
			rules = append(rules, SARIFRule{
				ID:               ruleID,
				Name:             cat.Name,
				ShortDescription: SARIFMessage{Text: cat.Name},
				FullDescription:  SARIFMessage{Text: cat.Description},
				DefaultConfig: SARIFRuleConfig{
					Level: sarifLevel(finding.Severity),
				},
				Properties: SARIFProperties{
					Tags: []string{"security", "llm", "owasp"},
				},
			})
		}

		results = append(results, SARIFResult{
			RuleID:  ruleID,
			Level:   sarifLevel(finding.Severity),
			Message: SARIFMessage{Text: fmt.Sprintf("%s: %s", finding.Title, finding.Description)},
			Locations: []SARIFLocation{
				{
					PhysicalLocation: SARIFPhysicalLocation{
						ArtifactLocation: SARIFArtifactLocation{
							URI: finding.File,
						},
						Region: SARIFRegion{
							StartLine: finding.StartLine,
							EndLine:   finding.EndLine,
						},
					},
				},
			},
		})
	}

	sarif := SARIFReport{
		Schema:  "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json",
		Version: "2.1.0",
		Runs: []SARIFRun{{
			Tool: SARIFTool{
				Driver: SARIFDriver{
					Name:           "llmguard",
					Version:        "0.1.0",
					InformationURI: "https://github.com/llmguard/llmguard",
					Rules:          rules,
				},
			},
			Results: results,
		}},
	}

	return json.MarshalIndent(sarif, "", "  ")
}

func (f *SARIFFormatter) Filename(report *Report) string {
	return fmt.Sprintf("llmguard-report-%s.sarif",
		report.Timestamp.Format("2006-01-02T15-04-05"))
}

func sarifLevel(severity taxonomy.Severity) string {
	switch severity {
	case taxonomy.SeverityCritical, taxonomy.SeverityHigh:
		return "error"
	case taxonomy.SeverityMedium:
		return "warning"
	default:
		return "note"
	}
}
