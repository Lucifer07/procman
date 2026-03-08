package webhook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Lucifer07/procman/internal/models"
)

type WebhookEvent struct {
	Event       string                 `json:"event"`
	ProcessID   int64                  `json:"process_id"`
	ProcessName string                 `json:"process_name"`
	Status      models.ProcessStatus   `json:"status"`
	Timestamp   time.Time              `json:"timestamp"`
	Data        map[string]interface{} `json:"data"`
}

type WebhookClient struct {
	httpClient *http.Client
}

func NewClient() *WebhookClient {
	return &WebhookClient{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (w *WebhookClient) SendWebhook(url string, event WebhookEvent) error {
	if url == "" {
		return nil
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}

	resp, err := w.httpClient.Post(url, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status code: %d", resp.StatusCode)
	}

	return nil
}

func CreateEvent(eventType string, process *models.Process, additionalData map[string]interface{}) WebhookEvent {
	event := WebhookEvent{
		Event:       eventType,
		ProcessID:   process.ID,
		ProcessName: process.Name,
		Status:      process.Status,
		Timestamp:   time.Now(),
		Data: map[string]interface{}{
			"pid":           process.PID,
			"restart_count": process.RestartCount,
			"command":       process.Command,
		},
	}

	for k, v := range additionalData {
		event.Data[k] = v
	}

	return event
}
