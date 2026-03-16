package report

import "fmt"

// Formatter converts a Report into a specific output format (JSON, SARIF, Markdown).
type Formatter interface {
	Format(report *Report) ([]byte, error)
	Filename(report *Report) string
}

func GetFormatter(format string) (Formatter, error) {
	switch format {
	case "json":
		return &JSONFormatter{}, nil
	case "sarif":
		return &SARIFFormatter{}, nil
	case "markdown", "md":
		return &MarkdownFormatter{}, nil
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}
