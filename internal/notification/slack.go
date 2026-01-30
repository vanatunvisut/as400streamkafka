// Package notification provides alert notification delivery mechanisms.
package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// SlackConfig holds Slack notification configuration.
type SlackConfig struct {
	Enabled    bool
	WebhookURL string
	Channel    string
	Username   string
	IconEmoji  string
}

// SlackNotifier sends notifications via Slack.
type SlackNotifier struct {
	config SlackConfig
	client *http.Client
}

// NewSlackNotifier creates a new Slack notifier.
func NewSlackNotifier(config SlackConfig) *SlackNotifier {
	return &SlackNotifier{
		config: config,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Send sends a Slack notification.
func (s *SlackNotifier) Send(ctx context.Context, alert Alert) error {
	if !s.config.Enabled {
		return nil
	}

	payload := s.buildSlackPayload(alert)

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal Slack payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.config.WebhookURL, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send Slack notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Slack API returned non-200 status: %d", resp.StatusCode)
	}

	return nil
}

// buildSlackPayload builds the Slack message payload.
func (s *SlackNotifier) buildSlackPayload(alert Alert) slackPayload {
	color := s.getSeverityColor(alert.Severity)
	emoji := s.getSeverityEmoji(alert.Severity)

	// Build fields
	fields := []slackField{}

	if alert.JobID != "" {
		fields = append(fields, slackField{
			Title: "Job ID",
			Value: alert.JobID,
			Short: true,
		})
	}

	if alert.JobName != "" {
		fields = append(fields, slackField{
			Title: "Job Name",
			Value: alert.JobName,
			Short: true,
		})
	}

	if alert.JobType != "" {
		fields = append(fields, slackField{
			Title: "Job Type",
			Value: alert.JobType,
			Short: true,
		})
	}

	if alert.TableName != "" {
		fields = append(fields, slackField{
			Title: "Table",
			Value: alert.TableName,
			Short: true,
		})
	}

	if alert.ConnectorName != "" {
		fields = append(fields, slackField{
			Title: "Connector",
			Value: alert.ConnectorName,
			Short: true,
		})
	}

	if alert.CurrentValue != 0 {
		fields = append(fields, slackField{
			Title: "Current Value",
			Value: fmt.Sprintf("%.2f", alert.CurrentValue),
			Short: true,
		})
	}

	if alert.ThresholdValue != 0 {
		fields = append(fields, slackField{
			Title: "Threshold",
			Value: fmt.Sprintf("%.2f", alert.ThresholdValue),
			Short: true,
		})
	}

	fields = append(fields, slackField{
		Title: "Time",
		Value: alert.Timestamp.Format("2006-01-02 15:04:05 MST"),
		Short: true,
	})

	// Build attachment
	attachment := slackAttachment{
		Color:      color,
		Title:      fmt.Sprintf("%s %s", emoji, alert.Title),
		Text:       alert.Message,
		Fields:     fields,
		Footer:     "400Stream CDC Monitoring",
		FooterIcon: "https://platform.slack-edge.com/img/default_application_icon.png",
		Timestamp:  alert.Timestamp.Unix(),
	}

	// Add error message as a separate field if present
	if alert.ErrorMessage != "" {
		attachment.Fields = append(attachment.Fields, slackField{
			Title: "Error Details",
			Value: fmt.Sprintf("```%s```", alert.ErrorMessage),
			Short: false,
		})
	}

	// Add dashboard link button if available
	if alert.DashboardURL != "" {
		attachment.Actions = []slackAction{
			{
				Type: "button",
				Text: "View in Dashboard",
				URL:  alert.DashboardURL,
				Style: "primary",
			},
		}
	}

	username := s.config.Username
	if username == "" {
		username = "400Stream Alerts"
	}

	iconEmoji := s.config.IconEmoji
	if iconEmoji == "" {
		iconEmoji = ":warning:"
	}

	return slackPayload{
		Channel:     s.config.Channel,
		Username:    username,
		IconEmoji:   iconEmoji,
		Attachments: []slackAttachment{attachment},
	}
}

// getSeverityColor returns the color for a given severity.
func (s *SlackNotifier) getSeverityColor(severity Severity) string {
	switch severity {
	case SeverityInfo:
		return "#36a64f" // green
	case SeverityWarning:
		return "#ff9900" // orange
	case SeverityCritical:
		return "#ff0000" // red
	default:
		return "#808080" // gray
	}
}

// getSeverityEmoji returns the emoji for a given severity.
func (s *SlackNotifier) getSeverityEmoji(severity Severity) string {
	switch severity {
	case SeverityInfo:
		return ":information_source:"
	case SeverityWarning:
		return ":warning:"
	case SeverityCritical:
		return ":rotating_light:"
	default:
		return ":bell:"
	}
}

// Name returns the name of the notifier.
func (s *SlackNotifier) Name() string {
	return "slack"
}

// IsEnabled returns whether Slack notifications are enabled.
func (s *SlackNotifier) IsEnabled() bool {
	return s.config.Enabled
}

// slackPayload represents a Slack webhook payload.
type slackPayload struct {
	Channel     string             `json:"channel,omitempty"`
	Username    string             `json:"username,omitempty"`
	IconEmoji   string             `json:"icon_emoji,omitempty"`
	Text        string             `json:"text,omitempty"`
	Attachments []slackAttachment  `json:"attachments,omitempty"`
}

// slackAttachment represents a Slack message attachment.
type slackAttachment struct {
	Color      string        `json:"color,omitempty"`
	Title      string        `json:"title,omitempty"`
	Text       string        `json:"text,omitempty"`
	Fields     []slackField  `json:"fields,omitempty"`
	Actions    []slackAction `json:"actions,omitempty"`
	Footer     string        `json:"footer,omitempty"`
	FooterIcon string        `json:"footer_icon,omitempty"`
	Timestamp  int64         `json:"ts,omitempty"`
}

// slackField represents a field in a Slack attachment.
type slackField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

// slackAction represents an action button in a Slack attachment.
type slackAction struct {
	Type  string `json:"type"`
	Text  string `json:"text"`
	URL   string `json:"url"`
	Style string `json:"style,omitempty"`
}
