// Package notification provides alert notification delivery mechanisms.
package notification

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// NotificationType represents the type of notification.
type NotificationType string

const (
	NotificationTypeJobFailure       NotificationType = "job_failure"
	NotificationTypeJobSuccess       NotificationType = "job_success"
	NotificationTypeLagAlert         NotificationType = "lag_alert"
	NotificationTypeConnectionDown   NotificationType = "connection_down"
	NotificationTypeErrorRateAlert   NotificationType = "error_rate_alert"
	NotificationTypeConnectorHealth  NotificationType = "connector_health"
)

// Severity represents alert severity levels.
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

// Alert represents a notification alert.
type Alert struct {
	ID               int64
	RuleID           *uuid.UUID
	Type             NotificationType
	Severity         Severity
	Title            string
	Message          string
	JobID            string
	JobName          string
	JobType          string // "cdc", "initial_load"
	ErrorMessage     string
	CurrentValue     float64
	ThresholdValue   float64
	TableName        string
	ConnectorName    string
	DashboardURL     string
	Timestamp        time.Time
}

// Notifier is the interface for sending notifications.
type Notifier interface {
	// Send sends a notification alert.
	Send(ctx context.Context, alert Alert) error

	// Name returns the name of the notifier.
	Name() string

	// IsEnabled returns whether the notifier is enabled.
	IsEnabled() bool
}

// MultiNotifier sends alerts to multiple notifiers.
type MultiNotifier struct {
	notifiers []Notifier
}

// NewMultiNotifier creates a new MultiNotifier.
func NewMultiNotifier(notifiers ...Notifier) *MultiNotifier {
	return &MultiNotifier{
		notifiers: notifiers,
	}
}

// Send sends the alert to all enabled notifiers.
func (m *MultiNotifier) Send(ctx context.Context, alert Alert) error {
	var lastErr error

	for _, notifier := range m.notifiers {
		if !notifier.IsEnabled() {
			continue
		}

		if err := notifier.Send(ctx, alert); err != nil {
			lastErr = err
			// Log but continue to other notifiers
		}
	}

	return lastErr
}

// Name returns the name of the multi-notifier.
func (m *MultiNotifier) Name() string {
	return "multi"
}

// IsEnabled returns true if any notifier is enabled.
func (m *MultiNotifier) IsEnabled() bool {
	for _, n := range m.notifiers {
		if n.IsEnabled() {
			return true
		}
	}
	return false
}
