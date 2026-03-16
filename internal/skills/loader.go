package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Loader struct {
	builtIn map[string]string
	custom  map[string]string
}

func NewLoader(skillsDir string) *Loader {
	loader := &Loader{
		builtIn: loadBuiltInSkills(),
		custom:  make(map[string]string),
	}

	if skillsDir != "" {
		_ = loader.loadCustomSkills(skillsDir)
	}

	return loader
}

func (l *Loader) Get(name string) (string, error) {
	if content, ok := l.custom[name]; ok {
		return content, nil
	}
	if content, ok := l.builtIn[name]; ok {
		return content, nil
	}
	return "", fmt.Errorf("skill not found: %s", name)
}

func (l *Loader) Available() string {
	names := make([]string, 0)
	for name := range l.builtIn {
		names = append(names, name)
	}
	for name := range l.custom {
		if _, exists := l.builtIn[name]; !exists {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ")
}

func (l *Loader) Entries() []SkillEntry {
	entries := make([]SkillEntry, 0)

	for name, content := range l.builtIn {
		entries = append(entries, SkillEntry{
			Name:        name,
			Description: extractDescription(content),
			Frameworks:  extractFrameworks(content),
		})
	}

	for name, content := range l.custom {
		if _, exists := l.builtIn[name]; !exists {
			entries = append(entries, SkillEntry{
				Name:        name,
				Description: extractDescription(content),
				Frameworks:  extractFrameworks(content),
				IsCustom:    true,
			})
		}
	}

	return entries
}

func (l *Loader) Manifest() string {
	var sb strings.Builder
	for _, entry := range l.Entries() {
		sb.WriteString(fmt.Sprintf("  - %s: %s (frameworks: %s)\n",
			entry.Name, entry.Description, entry.Frameworks))
	}
	return sb.String()
}

func (l *Loader) loadCustomSkills(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), ".md")
		l.custom[name] = string(content)
	}

	return nil
}

type SkillEntry struct {
	Name        string
	Description string
	Frameworks  string
	IsCustom    bool
}

func extractDescription(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "-") {
			if len(line) > 80 {
				return line[:80] + "..."
			}
			return line
		}
	}
	return "Security knowledge skill"
}

func extractFrameworks(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		if strings.Contains(line, "**Framework**:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return "general"
}
