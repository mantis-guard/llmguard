package report

import (
	"encoding/json"
	"fmt"
)

type JSONFormatter struct{}

func (f *JSONFormatter) Format(report *Report) ([]byte, error) {
	return json.MarshalIndent(report, "", "  ")
}

func (f *JSONFormatter) Filename(report *Report) string {
	return fmt.Sprintf("llmguard-report-%s.json",
		report.Timestamp.Format("2006-01-02T15-04-05"))
}
