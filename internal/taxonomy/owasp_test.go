package taxonomy

import (
	"testing"
)

func TestOWASPCategories(t *testing.T) {
	// Verify all 10 categories exist
	expectedCategories := []string{
		"LLM01", "LLM02", "LLM03", "LLM04", "LLM05",
		"LLM06", "LLM07", "LLM08", "LLM09", "LLM10",
	}

	for _, id := range expectedCategories {
		if !IsValidCategory(id) {
			t.Errorf("Expected category %s to be valid", id)
		}
	}

	// Verify invalid categories return false
	invalidCategories := []string{"LLM00", "LLM11", "INVALID", "", "llm01"}
	for _, id := range invalidCategories {
		if IsValidCategory(id) {
			t.Errorf("Expected category %s to be invalid", id)
		}
	}
}

func TestGetCategory(t *testing.T) {
	tests := []struct {
		id           string
		expectedName string
	}{
		{"LLM01", "Prompt Injection"},
		{"LLM02", "Insecure Output Handling"},
		{"LLM03", "Training Data Poisoning"},
		{"LLM04", "Model Denial of Service"},
		{"LLM05", "Supply Chain Vulnerabilities"},
		{"LLM06", "Sensitive Information Disclosure"},
		{"LLM07", "Insecure Plugin Design"},
		{"LLM08", "Excessive Agency"},
		{"LLM09", "Overreliance"},
		{"LLM10", "Model Theft"},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			cat := GetCategory(tt.id)
			if cat.Name != tt.expectedName {
				t.Errorf("GetCategory(%s) name = %q, want %q", tt.id, cat.Name, tt.expectedName)
			}
			if cat.ID != tt.id {
				t.Errorf("GetCategory(%s) ID = %q, want %q", tt.id, cat.ID, tt.id)
			}
			if cat.Description == "" {
				t.Errorf("GetCategory(%s) should have a description", tt.id)
			}
		})
	}
}

func TestGetCategory_Unknown(t *testing.T) {
	cat := GetCategory("INVALID")
	if cat.Name != "Unknown" {
		t.Errorf("Unknown category should return 'Unknown', got %q", cat.Name)
	}
}
