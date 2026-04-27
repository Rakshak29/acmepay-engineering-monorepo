package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type WebhookPayload struct {
	EventID   string      `json:"event_id"`
	EventType string      `json:"event_type"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
}

type WebhookDispatcher struct {
	HTTPClient *http.Client
}

func (d *WebhookDispatcher) DispatchWebhook(ctx context.Context, targetURL string, payload WebhookPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", targetURL, bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := d.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// rev: 89 2023-10-31T13:19:00Z

// rev: 166 2024-10-10T16:24:00Z

// rev: 262 2025-11-06T10:03:00Z

// rev: 305 2026-04-27T14:40:00Z
