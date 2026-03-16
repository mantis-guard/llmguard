package queries

import (
	"github.com/llmguard/llmguard/internal/ast"
)

type QueryTemplate struct {
	Name        string
	Description string
	Languages   []ast.Language
}

type TemplateRegistry struct {
	templates map[string]*QueryTemplate
}

func NewTemplateRegistry() *TemplateRegistry {
	r := &TemplateRegistry{templates: make(map[string]*QueryTemplate)}

	r.registerUniversalTemplates()
	r.registerPythonTemplates()
	r.registerTypeScriptTemplates()
	r.registerGoTemplates()

	return r
}

func (r *TemplateRegistry) registerUniversalTemplates() {
	universalLangs := []ast.Language{ast.LangPython, ast.LangTypeScript, ast.LangJavaScript, ast.LangGo}

	r.templates["imports"] = &QueryTemplate{
		Name:        "imports",
		Description: "Find all import statements",
		Languages:   universalLangs,
	}
	r.templates["string_literals"] = &QueryTemplate{
		Name:        "string_literals",
		Description: "Find all string literals, optionally filtered by substring",
		Languages:   universalLangs,
	}
	r.templates["function_definitions"] = &QueryTemplate{
		Name:        "function_definitions",
		Description: "Find all function/method definitions",
		Languages:   universalLangs,
	}
	r.templates["class_definitions"] = &QueryTemplate{
		Name:        "class_definitions",
		Description: "Find all class definitions",
		Languages:   universalLangs,
	}
	r.templates["comments"] = &QueryTemplate{
		Name:        "comments",
		Description: "Find all comments and docstrings",
		Languages:   universalLangs,
	}
}

func (r *TemplateRegistry) registerPythonTemplates() {
	pythonLangs := []ast.Language{ast.LangPython}

	r.templates["function_calls"] = &QueryTemplate{
		Name:        "function_calls",
		Description: "Find function call expressions",
		Languages:   []ast.Language{ast.LangPython, ast.LangTypeScript, ast.LangJavaScript, ast.LangGo},
	}
	r.templates["function_parameters"] = &QueryTemplate{
		Name:        "function_parameters",
		Description: "Find parameter list of a function",
		Languages:   pythonLangs,
	}
	r.templates["decorator_usage"] = &QueryTemplate{
		Name:        "decorator_usage",
		Description: "Find functions/classes with decorators",
		Languages:   pythonLangs,
	}
	r.templates["f_string_expressions"] = &QueryTemplate{
		Name:        "f_string_expressions",
		Description: "Find all f-strings with interpolated variables",
		Languages:   pythonLangs,
	}
	r.templates["dict_literals"] = &QueryTemplate{
		Name:        "dict_literals",
		Description: "Find dictionary literals",
		Languages:   pythonLangs,
	}
	r.templates["with_statements"] = &QueryTemplate{
		Name:        "with_statements",
		Description: "Find all with blocks",
		Languages:   pythonLangs,
	}
	r.templates["try_except"] = &QueryTemplate{
		Name:        "try_except",
		Description: "Find all try/except blocks",
		Languages:   pythonLangs,
	}
	r.templates["variable_assignments"] = &QueryTemplate{
		Name:        "variable_assignments",
		Description: "Find variable assignments",
		Languages:   pythonLangs,
	}
	r.templates["class_methods"] = &QueryTemplate{
		Name:        "class_methods",
		Description: "Find all methods of a specific class",
		Languages:   pythonLangs,
	}
}

func (r *TemplateRegistry) registerTypeScriptTemplates() {
	tsLangs := []ast.Language{ast.LangTypeScript, ast.LangJavaScript}

	r.templates["arrow_functions"] = &QueryTemplate{
		Name:        "arrow_functions",
		Description: "Find arrow function definitions",
		Languages:   tsLangs,
	}
	r.templates["object_properties"] = &QueryTemplate{
		Name:        "object_properties",
		Description: "Find object literal properties",
		Languages:   tsLangs,
	}
	r.templates["template_literals"] = &QueryTemplate{
		Name:        "template_literals",
		Description: "Find template literal strings",
		Languages:   tsLangs,
	}
	r.templates["type_annotations"] = &QueryTemplate{
		Name:        "type_annotations",
		Description: "Find type annotations and interfaces",
		Languages:   []ast.Language{ast.LangTypeScript},
	}
	r.templates["jsx_elements"] = &QueryTemplate{
		Name:        "jsx_elements",
		Description: "Find JSX elements",
		Languages:   tsLangs,
	}
}

func (r *TemplateRegistry) registerGoTemplates() {
	goLangs := []ast.Language{ast.LangGo}

	r.templates["struct_definitions"] = &QueryTemplate{
		Name:        "struct_definitions",
		Description: "Find struct type definitions",
		Languages:   goLangs,
	}
	r.templates["interface_implementations"] = &QueryTemplate{
		Name:        "interface_implementations",
		Description: "Find types implementing an interface",
		Languages:   goLangs,
	}
	r.templates["http_handlers"] = &QueryTemplate{
		Name:        "http_handlers",
		Description: "Find HTTP handler function patterns",
		Languages:   goLangs,
	}
}

func (r *TemplateRegistry) Get(name string) (*QueryTemplate, bool) {
	tmpl, ok := r.templates[name]
	return tmpl, ok
}

func (r *TemplateRegistry) Execute(name string, params map[string]string, lang ast.Language, source []byte) ([]ast.QueryMatch, error) {
	return ast.SimplePatternMatch(source, lang, name, params)
}

func (r *TemplateRegistry) Available() []string {
	names := make([]string, 0, len(r.templates))
	for name := range r.templates {
		names = append(names, name)
	}
	return names
}
