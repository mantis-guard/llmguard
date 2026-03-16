package report

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/llmguard/llmguard/internal/config"
)

type SlackNotifier struct {
	webhookURL string
	channel    string
	notifyOn   []string
}

func NewSlackNotifier(cfg config.SlackConfig) *SlackNotifier {
	notifyOn := strings.Split(cfg.NotifyOn, ",")
	for i := range notifyOn {
		notifyOn[i] = strings.TrimSpace(notifyOn[i])
	}
	return &SlackNotifier{
		webhookURL: cfg.WebhookURL,
		channel:    cfg.Channel,
		notifyOn:   notifyOn,
	}
}

func (n *SlackNotifier) shouldNotify(report *Report) bool {
	if len(n.notifyOn) == 0 {
		return true
	}
	for _, sev := range n.notifyOn {
		if report.Summary.FindingsBySeverity[sev] > 0 {
			return true
		}
	}
	return false
}

func (n *SlackNotifier) Send(ctx context.Context, report *Report) error {
	if !n.shouldNotify(report) {
		return nil
	}

	payload := n.buildPayload(report)
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, "POST", n.webhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("Slack notification failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Slack returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

func (n *SlackNotifier) buildPayload(report *Report) map[string]any {
	headerText := fmt.Sprintf("LLM Guard Scan — %s", filepath.Base(report.TargetDir))

	summaryLines := []string{}
	severities := []string{"critical", "high", "medium", "low"}
	for _, sev := range severities {
		count := report.Summary.FindingsBySeverity[sev]
		if count > 0 {
			emoji := severityEmoji(sev)
			summaryLines = append(summaryLines, fmt.Sprintf("%s %d %s", emoji, count, sev))
		}
	}

	findingSummary := strings.Join(summaryLines, "  |  ")
	if findingSummary == "" {
		findingSummary = "No findings"
	}

	testSummary := ""
	if report.Summary.TotalTests > 0 {
		testSummary = fmt.Sprintf("\n*Tests*: %d run — %d passed, %d failed",
			report.Summary.TotalTests, report.Summary.TestsPassed, report.Summary.TestsFailed)
	}

	var topFindings []map[string]any
	count := 0
	for _, f := range report.Findings {
		if count >= 5 {
			break
		}
		if f.Severity == "critical" || f.Severity == "high" {
			topFindings = append(topFindings, map[string]any{
				"type": "section",
				"text": map[string]string{
					"type": "mrkdwn",
					"text": fmt.Sprintf("*%s* `%s`\n%s — `%s:%d`",
						f.Severity, f.Category, f.Title, f.File, f.StartLine),
				},
			})
			count++
		}
	}

	blocks := []map[string]any{
		{
			"type": "header",
			"text": map[string]string{"type": "plain_text", "text": headerText},
		},
		{
			"type": "section",
			"text": map[string]string{
				"type": "mrkdwn",
				"text": fmt.Sprintf("*%d findings*: %s%s",
					report.Summary.TotalFindings, findingSummary, testSummary),
			},
		},
	}

	if len(topFindings) > 0 {
		blocks = append(blocks, map[string]any{"type": "divider"})
		blocks = append(blocks, topFindings...)
	}

	blocks = append(blocks, map[string]any{
		"type": "context",
		"elements": []map[string]string{
			{"type": "mrkdwn", "text": fmt.Sprintf("Scanned at %s | Duration: %s | Model: %s",
				report.Timestamp.Format("15:04 MST"), report.Duration, report.Config.Model)},
		},
	})

	result := map[string]any{
		"blocks": blocks,
	}
	if n.channel != "" {
		result["channel"] = n.channel
	}

	return result
}

func severityEmoji(sev string) string {
	switch sev {
	case "critical":
		return ":red_circle:"
	case "high":
		return ":large_orange_circle:"
	case "medium":
		return ":large_yellow_circle:"
	case "low":
		return ":large_blue_circle:"
	default:
		return ":white_circle:"
	}
}

func SendSlack(ctx context.Context, report *Report, cfg *config.Config) error {
	if cfg.Report.Slack.WebhookURL == "" {
		return fmt.Errorf("Slack webhook URL not configured")
	}
	notifier := NewSlackNotifier(cfg.Report.Slack)
	return notifier.Send(ctx, report)
}
