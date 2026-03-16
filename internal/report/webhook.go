package report

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/llmguard/llmguard/internal/config"
)

type WebhookNotifier struct {
	url     string
	method  string
	headers map[string]string
}

func NewWebhookNotifier(cfg config.WebhookConfig) *WebhookNotifier {
	method := cfg.Method
	if method == "" {
		method = "POST"
	}
	return &WebhookNotifier{
		url:     cfg.URL,
		method:  method,
		headers: cfg.Headers,
	}
}

func (n *WebhookNotifier) Send(ctx context.Context, report *Report) error {
	body, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("failed to marshal report: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, n.method, n.url, bytes.NewReader(body))
	if err != nil {
		return err
	}

	for k, v := range n.headers {
		req.Header.Set(k, v)
	}
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("webhook notification failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}

	return nil
}

func SendWebhook(ctx context.Context, report *Report, cfg *config.Config) error {
	if len(cfg.Report.Webhooks) == 0 {
		return fmt.Errorf("no webhooks configured")
	}

	var lastErr error
	for _, whCfg := range cfg.Report.Webhooks {
		notifier := NewWebhookNotifier(whCfg)
		if err := notifier.Send(ctx, report); err != nil {
			lastErr = err
		}
	}
	return lastErr
}
