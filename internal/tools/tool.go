package tools

import (
	"context"

	"github.com/llmguard/llmguard/internal/report"
)

// Tool is the interface that all agent tools must implement. Each tool provides
// a name, description, JSON Schema parameters, and an Execute method.
type Tool interface {
	Name() string
	Description() string
	Parameters() map[string]any
	Execute(ctx context.Context, args map[string]any) (string, error)
}

type FindingCollector struct {
	Findings *[]report.Finding
	counter  int
}

func (c *FindingCollector) Add(f report.Finding) string {
	c.counter++
	f.ID = generateFindingID(c.counter)
	*c.Findings = append(*c.Findings, f)
	return f.ID
}

type TestCaseCollector struct {
	TestCases *[]report.TestCase
	counter   int
}

func (c *TestCaseCollector) Add(tc report.TestCase) string {
	c.counter++
	tc.ID = generateTestCaseID(tc.FindingID, c.counter)
	*c.TestCases = append(*c.TestCases, tc)
	return tc.ID
}

type SkillTracker struct {
	SkillsLoaded *[]string
}

func (t *SkillTracker) Add(name string) {
	*t.SkillsLoaded = append(*t.SkillsLoaded, name)
}
