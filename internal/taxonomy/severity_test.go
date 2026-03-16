package taxonomy

import (
	"testing"
)

func TestParseSeverity(t *testing.T) {
	tests := []struct {
		input    string
		expected Severity
	}{
		{"critical", SeverityCritical},
		{"CRITICAL", SeverityCritical},
		{"Critical", SeverityCritical},
		{"high", SeverityHigh},
		{"HIGH", SeverityHigh},
		{"medium", SeverityMedium},
		{"low", SeverityLow},
		{"informational", SeverityInformational},
		{"info", SeverityInformational},
		{"INFO", SeverityInformational},
		{"unknown", SeverityLow}, // defaults to low
		{"", SeverityLow},        // empty defaults to low
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ParseSeverity(tt.input)
			if result != tt.expected {
				t.Errorf("ParseSeverity(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestSeverityAtLeast(t *testing.T) {
	tests := []struct {
		severity  Severity
		threshold Severity
		expected  bool
	}{
		// Critical is at least everything
		{SeverityCritical, SeverityCritical, true},
		{SeverityCritical, SeverityHigh, true},
		{SeverityCritical, SeverityMedium, true},
		{SeverityCritical, SeverityLow, true},
		{SeverityCritical, SeverityInformational, true},

		// High is at least high and below
		{SeverityHigh, SeverityCritical, false},
		{SeverityHigh, SeverityHigh, true},
		{SeverityHigh, SeverityMedium, true},
		{SeverityHigh, SeverityLow, true},

		// Medium is at least medium and below
		{SeverityMedium, SeverityCritical, false},
		{SeverityMedium, SeverityHigh, false},
		{SeverityMedium, SeverityMedium, true},
		{SeverityMedium, SeverityLow, true},

		// Low
		{SeverityLow, SeverityHigh, false},
		{SeverityLow, SeverityMedium, false},
		{SeverityLow, SeverityLow, true},
		{SeverityLow, SeverityInformational, true},

		// Informational is only at least informational
		{SeverityInformational, SeverityLow, false},
		{SeverityInformational, SeverityInformational, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.severity)+"_vs_"+string(tt.threshold), func(t *testing.T) {
			result := SeverityAtLeast(tt.severity, tt.threshold)
			if result != tt.expected {
				t.Errorf("SeverityAtLeast(%q, %q) = %v, want %v",
					tt.severity, tt.threshold, result, tt.expected)
			}
		})
	}
}

func TestCompareSeverity(t *testing.T) {
	tests := []struct {
		a, b     Severity
		positive bool // true if a > b, false if a < b, nil check for equal
		equal    bool
	}{
		{SeverityCritical, SeverityHigh, true, false},
		{SeverityHigh, SeverityCritical, false, false},
		{SeverityCritical, SeverityCritical, false, true},
		{SeverityMedium, SeverityLow, true, false},
		{SeverityInformational, SeverityLow, false, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.a)+"_vs_"+string(tt.b), func(t *testing.T) {
			result := CompareSeverity(tt.a, tt.b)
			if tt.equal && result != 0 {
				t.Errorf("CompareSeverity(%q, %q) = %d, want 0 (equal)", tt.a, tt.b, result)
			}
			if tt.positive && result <= 0 {
				t.Errorf("CompareSeverity(%q, %q) = %d, want positive", tt.a, tt.b, result)
			}
			if !tt.positive && !tt.equal && result >= 0 {
				t.Errorf("CompareSeverity(%q, %q) = %d, want negative", tt.a, tt.b, result)
			}
		})
	}
}

func TestSeverityConstants(t *testing.T) {
	// Verify severity constants have expected string values
	if SeverityCritical != "critical" {
		t.Errorf("SeverityCritical should be 'critical'")
	}
	if SeverityHigh != "high" {
		t.Errorf("SeverityHigh should be 'high'")
	}
	if SeverityMedium != "medium" {
		t.Errorf("SeverityMedium should be 'medium'")
	}
	if SeverityLow != "low" {
		t.Errorf("SeverityLow should be 'low'")
	}
	if SeverityInformational != "informational" {
		t.Errorf("SeverityInformational should be 'informational'")
	}
}
