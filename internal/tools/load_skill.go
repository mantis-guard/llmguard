package tools

import (
	"context"
	"fmt"

	"github.com/llmguard/llmguard/internal/skills"
)

type LoadSkillTool struct {
	loader  *skills.Loader
	loaded  map[string]bool
	tracker *SkillTracker
}

func NewLoadSkillTool(loader *skills.Loader) *LoadSkillTool {
	return &LoadSkillTool{
		loader: loader,
		loaded: make(map[string]bool),
	}
}

func (t *LoadSkillTool) Name() string {
	return "load_skill"
}

func (t *LoadSkillTool) Description() string {
	return `Load a framework-specific security skill into your analysis context.
Skills contain detailed vulnerability patterns, code examples, and test strategies
for a specific framework. Load a skill when you detect that framework in the code.

Only load skills for frameworks you've confirmed are present in the codebase.
Don't load skills speculatively.`
}

func (t *LoadSkillTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"name": map[string]any{
				"type":        "string",
				"description": "Skill name to load",
			},
		},
		"required": []string{"name"},
	}
}

func (t *LoadSkillTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	name, ok := args["name"].(string)
	if !ok || name == "" {
		return "", fmt.Errorf("name is required")
	}

	if t.loaded[name] {
		return fmt.Sprintf("Skill %q is already loaded in your context.", name), nil
	}

	content, err := t.loader.Get(name)
	if err != nil {
		return "", fmt.Errorf("skill %q not found. Available: %s", name, t.loader.Available())
	}

	t.loaded[name] = true

	if t.tracker != nil {
		t.tracker.Add(name)
	}

	return content, nil
}
