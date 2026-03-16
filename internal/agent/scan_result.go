package agent

import (
	"time"

	"github.com/llmguard/llmguard/internal/report"
)

func (r *ScanResult) GetFindings() []report.Finding {
	return r.Findings
}

func (r *ScanResult) GetTestCases() []report.TestCase {
	return r.TestCases
}

func (r *ScanResult) GetDuration() time.Duration {
	return r.Metadata.Duration
}

func (r *ScanResult) GetTokensUsed() int {
	return r.Metadata.TokensUsed
}

func (r *ScanResult) GetStepsUsed() int {
	return r.Metadata.StepsUsed
}

func (r *ScanResult) GetStepsBudget() int {
	return r.Metadata.StepsBudget
}

func (r *ScanResult) GetSkillsLoaded() []string {
	return r.Metadata.SkillsLoaded
}
