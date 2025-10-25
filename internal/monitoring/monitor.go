package monitoring

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Monitor handles error notifications to Discord
type Monitor struct {
	webhookURL string
	username   string
	httpClient *http.Client
}

// NewMonitor creates a new monitoring client
func NewMonitor(webhookURL, username string) *Monitor {
	return &Monitor{
		webhookURL: webhookURL,
		username:   username,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// MonitoringEmbed represents a Discord embed for monitoring
type MonitoringEmbed struct {
	Title       string               `json:"title"`
	Description string               `json:"description"`
	Color       int                  `json:"color"`
	Fields      []MonitoringField    `json:"fields,omitempty"`
	Footer      *MonitoringFooter    `json:"footer,omitempty"`
	Timestamp   string               `json:"timestamp,omitempty"`
}

// MonitoringField represents a field in a Discord embed
type MonitoringField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// MonitoringFooter represents the footer of a Discord embed
type MonitoringFooter struct {
	Text string `json:"text"`
}

// MonitoringPayload represents the payload to send to Discord
type MonitoringPayload struct {
	Embeds []MonitoringEmbed `json:"embeds"`
}

// SendError sends an error notification to the monitoring channel
func (m *Monitor) SendError(errorType, errorMsg string, details map[string]string) error {
	if m.webhookURL == "" {
		// Monitoring not configured, skip silently
		return nil
	}

	// Truncate error message if too long
	if len(errorMsg) > 1000 {
		errorMsg = errorMsg[:1000] + "...\n(truncated)"
	}

	fields := []MonitoringField{
		{
			Name:   "Error Type",
			Value:  errorType,
			Inline: true,
		},
		{
			Name:   "Timestamp",
			Value:  fmt.Sprintf("<t:%d:F>", time.Now().Unix()),
			Inline: true,
		},
	}

	// Add additional details
	for key, value := range details {
		fields = append(fields, MonitoringField{
			Name:   key,
			Value:  value,
			Inline: false,
		})
	}

	// Add error message
	fields = append(fields, MonitoringField{
		Name:  "Error Details",
		Value: fmt.Sprintf("```\n%s\n```", errorMsg),
	})

	embed := MonitoringEmbed{
		Title:       "🚨 X Discord Bot Error",
		Description: "The bot encountered an error during execution.",
		Color:       15158332, // Red color
		Fields:      fields,
		Footer: &MonitoringFooter{
			Text: fmt.Sprintf("Bot: @%s", m.username),
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	payload := MonitoringPayload{
		Embeds: []MonitoringEmbed{embed},
	}

	return m.sendWebhook(payload)
}

// SendSuccess sends a success notification to the monitoring channel
func (m *Monitor) SendSuccess(message string, details map[string]string) error {
	if m.webhookURL == "" {
		// Monitoring not configured, skip silently
		return nil
	}

	fields := []MonitoringField{
		{
			Name:   "Status",
			Value:  "✅ Success",
			Inline: true,
		},
		{
			Name:   "Timestamp",
			Value:  fmt.Sprintf("<t:%d:F>", time.Now().Unix()),
			Inline: true,
		},
	}

	// Add additional details
	for key, value := range details {
		fields = append(fields, MonitoringField{
			Name:   key,
			Value:  value,
			Inline: true,
		})
	}

	embed := MonitoringEmbed{
		Title:       "✅ " + message,
		Description: "Bot operation completed successfully.",
		Color:       3066993, // Green color
		Fields:      fields,
		Footer: &MonitoringFooter{
			Text: fmt.Sprintf("Bot: @%s", m.username),
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	payload := MonitoringPayload{
		Embeds: []MonitoringEmbed{embed},
	}

	return m.sendWebhook(payload)
}

// SendWarning sends a warning notification to the monitoring channel
func (m *Monitor) SendWarning(message string, details map[string]string) error {
	if m.webhookURL == "" {
		// Monitoring not configured, skip silently
		return nil
	}

	fields := []MonitoringField{
		{
			Name:   "Warning",
			Value:  message,
			Inline: false,
		},
		{
			Name:   "Timestamp",
			Value:  fmt.Sprintf("<t:%d:F>", time.Now().Unix()),
			Inline: true,
		},
	}

	// Add additional details
	for key, value := range details {
		fields = append(fields, MonitoringField{
			Name:   key,
			Value:  value,
			Inline: true,
		})
	}

	embed := MonitoringEmbed{
		Title:       "⚠️ Bot Warning",
		Description: "The bot encountered a non-critical issue.",
		Color:       16776960, // Yellow color
		Fields:      fields,
		Footer: &MonitoringFooter{
			Text: fmt.Sprintf("Bot: @%s", m.username),
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	payload := MonitoringPayload{
		Embeds: []MonitoringEmbed{embed},
	}

	return m.sendWebhook(payload)
}

// SendStartup sends a startup notification
func (m *Monitor) SendStartup() error {
	if m.webhookURL == "" {
		return nil
	}

	embed := MonitoringEmbed{
		Title:       "🚀 Bot Started",
		Description: fmt.Sprintf("X Discord Bot has started monitoring @%s", m.username),
		Color:       3447003, // Blue color
		Fields: []MonitoringField{
			{
				Name:   "Status",
				Value:  "🟢 Online",
				Inline: true,
			},
			{
				Name:   "Timestamp",
				Value:  fmt.Sprintf("<t:%d:F>", time.Now().Unix()),
				Inline: true,
			},
		},
		Footer: &MonitoringFooter{
			Text: fmt.Sprintf("Bot: @%s", m.username),
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	payload := MonitoringPayload{
		Embeds: []MonitoringEmbed{embed},
	}

	return m.sendWebhook(payload)
}

// sendWebhook sends a payload to the Discord webhook
func (m *Monitor) sendWebhook(payload MonitoringPayload) error {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest("POST", m.webhookURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
