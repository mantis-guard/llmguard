package tools

import (
	"context"
	"fmt"
)

// Registry manages the set of tools available to the agent and dispatches
// tool calls to the appropriate implementation.
type Registry struct {
	tools             map[string]Tool
	findingCollector  *FindingCollector
	testCaseCollector *TestCaseCollector
	skillTracker      *SkillTracker
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

func (r *Registry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

func (r *Registry) SetCollectors(fc *FindingCollector, tcc *TestCaseCollector, st *SkillTracker) {
	r.findingCollector = fc
	r.testCaseCollector = tcc
	r.skillTracker = st

	if cf, ok := r.tools["create_finding"]; ok {
		cf.(*CreateFindingTool).collector = fc
	}
	if tc, ok := r.tools["create_test_case"]; ok {
		tc.(*CreateTestCaseTool).collector = tcc
	}
	if ls, ok := r.tools["load_skill"]; ok {
		ls.(*LoadSkillTool).tracker = st
	}
}

func (r *Registry) Dispatch(ctx context.Context, name string, args map[string]any) (string, error) {
	tool, ok := r.tools[name]
	if !ok {
		return "", fmt.Errorf("unknown tool: %s", name)
	}
	return tool.Execute(ctx, args)
}

func (r *Registry) ToLLMTools() []ToolDefinition {
	defs := make([]ToolDefinition, 0, len(r.tools))
	for _, tool := range r.tools {
		defs = append(defs, ToolDefinition{
			Name:        tool.Name(),
			Description: tool.Description(),
			Parameters:  tool.Parameters(),
		})
	}
	return defs
}

type ToolDefinition struct {
	Name        string
	Description string
	Parameters  map[string]any
}

func generateFindingID(counter int) string {
	return fmt.Sprintf("LLMG-%04d", counter)
}

func generateTestCaseID(findingID string, counter int) string {
	return fmt.Sprintf("%s-T%d", findingID, counter)
}
