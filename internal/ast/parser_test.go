package ast

import (
	"testing"
)

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		filename string
		expected Language
		ok       bool
	}{
		{"main.py", LangPython, true},
		{"app.ts", LangTypeScript, true},
		{"component.tsx", LangTypeScript, true},
		{"index.js", LangJavaScript, true},
		{"Button.jsx", LangJavaScript, true},
		{"module.mjs", LangJavaScript, true},
		{"main.go", LangGo, true},
		{"unknown.xyz", "", false},
		{"config.yaml", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			lang, ok := DetectLanguage(tt.filename)
			if ok != tt.ok {
				t.Errorf("DetectLanguage(%q) ok = %v, want %v", tt.filename, ok, tt.ok)
			}
			if lang != tt.expected {
				t.Errorf("DetectLanguage(%q) = %q, want %q", tt.filename, lang, tt.expected)
			}
		})
	}
}

func TestParserPool_Supports(t *testing.T) {
	pool := NewParserPool()

	supported := []Language{LangPython, LangTypeScript, LangJavaScript, LangGo}
	for _, lang := range supported {
		if !pool.Supports(lang) {
			t.Errorf("ParserPool should support %q", lang)
		}
	}

	if pool.Supports("ruby") {
		t.Error("ParserPool should not support ruby")
	}
}

func TestSimplePatternMatch_Imports(t *testing.T) {
	pythonCode := []byte(`from langchain import LLMChain
from langchain.chains import RetrievalQA
import openai
import os
`)

	matches, err := SimplePatternMatch(pythonCode, LangPython, "imports", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 4 {
		t.Errorf("Expected 4 imports, got %d", len(matches))
	}

	// Test with filter
	matches, err = SimplePatternMatch(pythonCode, LangPython, "imports", map[string]string{"module": "langchain"})
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 2 {
		t.Errorf("Expected 2 langchain imports, got %d", len(matches))
	}
}

func TestSimplePatternMatch_FunctionDefinitions(t *testing.T) {
	pythonCode := []byte(`def create_chain(user_input):
    pass

async def fetch_data():
    pass

def helper():
    pass
`)

	matches, err := SimplePatternMatch(pythonCode, LangPython, "function_definitions", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 3 {
		t.Errorf("Expected 3 functions, got %d", len(matches))
	}

	// Test with name filter
	matches, err = SimplePatternMatch(pythonCode, LangPython, "function_definitions", map[string]string{"name": "helper"})
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 1 {
		t.Errorf("Expected 1 function named 'helper', got %d", len(matches))
	}
}

func TestSimplePatternMatch_FStrings(t *testing.T) {
	pythonCode := []byte(`prompt = f"Answer: {user_input}"
message = f'Hello {name}'
regular = "no variables here"
`)

	matches, err := SimplePatternMatch(pythonCode, LangPython, "f_string_expressions", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 2 {
		t.Errorf("Expected 2 f-strings, got %d", len(matches))
	}
}

func TestSimplePatternMatch_FunctionCalls(t *testing.T) {
	pythonCode := []byte(`chain.invoke(user_input)
llm.generate(prompt)
openai.ChatCompletion.create(model="gpt-4")
print("hello")
`)

	matches, err := SimplePatternMatch(pythonCode, LangPython, "function_calls", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) < 4 {
		t.Errorf("Expected at least 4 function calls, got %d", len(matches))
	}

	// Test with method filter
	matches, err = SimplePatternMatch(pythonCode, LangPython, "function_calls", map[string]string{"method": "invoke"})
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 1 {
		t.Errorf("Expected 1 invoke call, got %d", len(matches))
	}
}

func TestSimplePatternMatch_ClassDefinitions(t *testing.T) {
	pythonCode := []byte(`class MyChain(LLMChain):
    pass

class Helper:
    pass

class Tool(BaseTool):
    pass
`)

	matches, err := SimplePatternMatch(pythonCode, LangPython, "class_definitions", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 3 {
		t.Errorf("Expected 3 classes, got %d", len(matches))
	}

	// Test with inherits filter
	matches, err = SimplePatternMatch(pythonCode, LangPython, "class_definitions", map[string]string{"inherits": "LLMChain"})
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 1 {
		t.Errorf("Expected 1 class inheriting LLMChain, got %d", len(matches))
	}
}

func TestSimplePatternMatch_Decorators(t *testing.T) {
	pythonCode := []byte(`@tool
def my_tool():
    pass

@server.list_tools()
async def handle_list():
    pass

@app.route("/api")
def endpoint():
    pass
`)

	matches, err := SimplePatternMatch(pythonCode, LangPython, "decorator_usage", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 3 {
		t.Errorf("Expected 3 decorators, got %d", len(matches))
	}

	// Test with name filter
	matches, err = SimplePatternMatch(pythonCode, LangPython, "decorator_usage", map[string]string{"name": "server"})
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 1 {
		t.Errorf("Expected 1 server decorator, got %d", len(matches))
	}
}

func TestSimplePatternMatch_VariableAssignments(t *testing.T) {
	pythonCode := []byte(`api_key = "sk-secret"
model = "gpt-4"
temperature = 0.7
`)

	matches, err := SimplePatternMatch(pythonCode, LangPython, "variable_assignments", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 3 {
		t.Errorf("Expected 3 assignments, got %d", len(matches))
	}

	// Test with name filter
	matches, err = SimplePatternMatch(pythonCode, LangPython, "variable_assignments", map[string]string{"name": "api_key"})
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 1 {
		t.Errorf("Expected 1 api_key assignment, got %d", len(matches))
	}
}

func TestSimplePatternMatch_Comments(t *testing.T) {
	pythonCode := []byte(`# This is a comment
def func():
    # Another comment
    pass
`)

	matches, err := SimplePatternMatch(pythonCode, LangPython, "comments", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 2 {
		t.Errorf("Expected 2 comments, got %d", len(matches))
	}
}

func TestSimplePatternMatch_StringLiterals(t *testing.T) {
	code := []byte(`api_key = "sk-secret-123"
message = "Hello world"
model = "gpt-4"
`)

	matches, err := SimplePatternMatch(code, LangPython, "string_literals", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) < 3 {
		t.Errorf("Expected at least 3 strings, got %d", len(matches))
	}

	// Test with contains filter
	matches, err = SimplePatternMatch(code, LangPython, "string_literals", map[string]string{"contains": "sk-"})
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}

	if len(matches) != 1 {
		t.Errorf("Expected 1 string containing 'sk-', got %d", len(matches))
	}
}

func TestSimplePatternMatch_UnknownPattern(t *testing.T) {
	_, err := SimplePatternMatch([]byte("code"), LangPython, "unknown_pattern", nil)
	if err == nil {
		t.Error("Expected error for unknown pattern")
	}
}

func TestSimplePatternMatch_TypeScript(t *testing.T) {
	tsCode := []byte(`import { OpenAI } from 'openai';
import { generateText } from 'ai';

async function callLLM(prompt: string) {
    return await client.chat.completions.create({});
}

class MyClient extends OpenAI {
    constructor() {}
}
`)

	// Test imports
	matches, err := SimplePatternMatch(tsCode, LangTypeScript, "imports", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}
	if len(matches) != 2 {
		t.Errorf("Expected 2 imports, got %d", len(matches))
	}

	// Test function definitions
	matches, err = SimplePatternMatch(tsCode, LangTypeScript, "function_definitions", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}
	if len(matches) == 0 {
		t.Error("Expected at least 1 function definition")
	}

	// Test class definitions
	matches, err = SimplePatternMatch(tsCode, LangTypeScript, "class_definitions", nil)
	if err != nil {
		t.Fatalf("SimplePatternMatch failed: %v", err)
	}
	if len(matches) != 1 {
		t.Errorf("Expected 1 class, got %d", len(matches))
	}
}

func TestQueryMatch(t *testing.T) {
	match := QueryMatch{
		StartLine: 10,
		EndLine:   15,
		Text:      "def func():",
		NodeType:  "function",
	}

	if match.StartLine != 10 {
		t.Error("StartLine mismatch")
	}
	if match.EndLine != 15 {
		t.Error("EndLine mismatch")
	}
	if match.NodeType != "function" {
		t.Error("NodeType mismatch")
	}
}
