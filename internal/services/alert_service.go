// Package services provides business logic implementations.
package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/datasync/internal/notification"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
)

// AlertService handles alert management and monitoring.
type AlertService struct {
	alertRepo    *repository.AlertRepository
	db           *repository.DB
	notifier     notification.Notifier
	cfg          *config.Config

	// Alert checking state
	mu              sync.RWMutex
	running         bool
	stopCh          chan struct{}
	checkInterval   time.Duration

	// Alert thresholds (configurable)
	latencyWarningMs  int64
	latencyCriticalMs int64
	errorThreshold    int64
}

// NewAlertService creates a new AlertService.
func NewAlertService(db *repository.DB, cfg *config.Config) *AlertService {
	// Initialize notifiers
	var notifiers []notification.Notifier

	// Email notifier
	if cfg.Alerts.Email.Enabled {
		emailNotifier, err := notification.NewEmailNotifier(notification.EmailConfig{
			Enabled:      cfg.Alerts.Email.Enabled,
			SMTPHost:     cfg.Alerts.Email.SMTPHost,
			SMTPPort:     cfg.Alerts.Email.SMTPPort,
			SMTPUsername: cfg.Alerts.Email.SMTPUsername,
			SMTPPassword: cfg.Alerts.Email.SMTPPassword,
			From:         cfg.Alerts.Email.From,
			To:           cfg.Alerts.Email.To,
			UseTLS:       cfg.Alerts.Email.UseTLS,
		})
		if err != nil {
			log.Printf("Failed to initialize email notifier: %v", err)
		} else {
			notifiers = append(notifiers, emailNotifier)
			log.Println("Email notifications enabled")
		}
	}

	// Slack notifier
	if cfg.Alerts.Slack.Enabled {
		slackNotifier := notification.NewSlackNotifier(notification.SlackConfig{
			Enabled:    cfg.Alerts.Slack.Enabled,
			WebhookURL: cfg.Alerts.Slack.WebhookURL,
			Channel:    cfg.Alerts.Slack.Channel,
			Username:   cfg.Alerts.Slack.Username,
			IconEmoji:  cfg.Alerts.Slack.IconEmoji,
		})
		notifiers = append(notifiers, slackNotifier)
		log.Println("Slack notifications enabled")
	}

	multiNotifier := notification.NewMultiNotifier(notifiers...)

	return &AlertService{
		alertRepo:         repository.NewAlertRepository(db),
		db:                db,
		notifier:          multiNotifier,
		cfg:               cfg,
		checkInterval:     30 * time.Second, // Check every 30 seconds
		latencyWarningMs:  5000,             // 5 seconds warning
		latencyCriticalMs: 10000,            // 10 seconds critical
		errorThreshold:    5,                // 5 errors per hour
	}
}

// Start begins the background alert monitoring.
func (s *AlertService) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	s.running = true
	s.stopCh = make(chan struct{})
	s.mu.Unlock()

	go s.monitorLoop(ctx)
	log.Println("Alert service started")
	return nil
}

// Stop stops the background alert monitoring.
func (s *AlertService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	close(s.stopCh)
	s.running = false
	log.Println("Alert service stopped")
}

// monitorLoop runs the periodic alert checks.
func (s *AlertService) monitorLoop(ctx context.Context) {
	ticker := time.NewTicker(s.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.checkAlerts()
		}
	}
}

// checkAlerts evaluates all active alert rules.
func (s *AlertService) checkAlerts() {
	rules, err := s.alertRepo.ListRules(true) // Only active rules
	if err != nil {
		log.Printf("Failed to list alert rules: %v", err)
		return
	}

	for _, rule := range rules {
		s.evaluateRule(rule)
	}

	// Also run default checks if no rules defined
	if len(rules) == 0 {
		s.checkDefaultAlerts()
	}
}

// evaluateRule checks a single alert rule.
func (s *AlertService) evaluateRule(rule repository.AlertRule) {
	switch rule.RuleType {
	case "lag_threshold":
		s.checkLagThreshold(rule)
	case "error_rate":
		s.checkErrorRate(rule)
	case "connection_down":
		s.checkConnectionDown(rule)
	case "job_failed":
		s.checkJobFailed(rule)
	}
}

// checkLagThreshold checks for latency threshold violations.
func (s *AlertService) checkLagThreshold(rule repository.AlertRule) {
	// In production, this would query actual lag from Kafka
	// For now, we'll check CDC jobs that might have high lag
	
	// This is a placeholder - real implementation would query Kafka consumer lag
	log.Printf("Checking lag threshold rule: %s", rule.Name)
}

// checkErrorRate checks for error rate violations.
func (s *AlertService) checkErrorRate(rule repository.AlertRule) {
	var errorCount int64
	err := s.db.QueryRow(`
		SELECT COALESCE(SUM(errors_count), 0)
		FROM cdc_metrics
		WHERE timestamp > NOW() - INTERVAL '1 hour'
	`).Scan(&errorCount)
	
	if err != nil {
		return
	}

	threshold := int64(rule.Condition.Threshold)
	if threshold == 0 {
		threshold = s.errorThreshold
	}

	if errorCount > threshold {
		s.triggerAlert(repository.AlertHistory{
			AlertRuleID: &rule.ID,
			Severity:    "warning",
			Message:     fmt.Sprintf("Error rate exceeded threshold: %d errors in the last hour (threshold: %d)", errorCount, threshold),
			Details: repository.AlertDetails{
				CurrentValue:   float64(errorCount),
				ThresholdValue: float64(threshold),
			},
		})
	}
}

// checkConnectionDown checks for failed connections.
func (s *AlertService) checkConnectionDown(rule repository.AlertRule) {
	var failedCount int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM source_connections WHERE status = 'error'
	`).Scan(&failedCount)
	
	if err != nil {
		return
	}

	if failedCount > 0 {
		s.triggerAlert(repository.AlertHistory{
			AlertRuleID: &rule.ID,
			Severity:    "critical",
			Message:     fmt.Sprintf("%d source connection(s) are in error state", failedCount),
			Details: repository.AlertDetails{
				CurrentValue: float64(failedCount),
			},
		})
	}
}

// checkJobFailed checks for failed CDC jobs.
func (s *AlertService) checkJobFailed(rule repository.AlertRule) {
	var failedCount int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM cdc_jobs WHERE status = 'error'
	`).Scan(&failedCount)
	
	if err != nil {
		return
	}

	if failedCount > 0 {
		s.triggerAlert(repository.AlertHistory{
			AlertRuleID: &rule.ID,
			Severity:    "critical",
			Message:     fmt.Sprintf("%d CDC job(s) have failed", failedCount),
			Details: repository.AlertDetails{
				CurrentValue: float64(failedCount),
			},
		})
	}
}

// checkDefaultAlerts runs default checks when no rules are defined.
func (s *AlertService) checkDefaultAlerts() {
	// Check for failed jobs
	var failedJobs int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'error'`).Scan(&failedJobs)
	
	if failedJobs > 0 {
		s.triggerAlert(repository.AlertHistory{
			Severity: "critical",
			Message:  fmt.Sprintf("%d CDC job(s) have failed", failedJobs),
			Details: repository.AlertDetails{
				CurrentValue: float64(failedJobs),
			},
		})
	}

	// Check for failed connections
	var failedConns int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM source_connections WHERE status = 'error'`).Scan(&failedConns)
	
	if failedConns > 0 {
		s.triggerAlert(repository.AlertHistory{
			Severity: "critical",
			Message:  fmt.Sprintf("%d source connection(s) are in error state", failedConns),
			Details: repository.AlertDetails{
				CurrentValue: float64(failedConns),
			},
		})
	}

	// Check error rate
	var errorCount int64
	_ = s.db.QueryRow(`
		SELECT COALESCE(SUM(errors_count), 0) FROM cdc_metrics
		WHERE timestamp > NOW() - INTERVAL '1 hour'
	`).Scan(&errorCount)
	
	if errorCount > s.errorThreshold {
		s.triggerAlert(repository.AlertHistory{
			Severity: "warning",
			Message:  fmt.Sprintf("High error rate: %d errors in the last hour", errorCount),
			Details: repository.AlertDetails{
				CurrentValue:   float64(errorCount),
				ThresholdValue: float64(s.errorThreshold),
			},
		})
	}
}

// triggerAlert creates a new alert if a similar one doesn't already exist.
func (s *AlertService) triggerAlert(alert repository.AlertHistory) {
	// Check if a similar unacknowledged alert already exists
	var existingCount int
	_ = s.db.QueryRow(`
		SELECT COUNT(*) FROM alert_history
		WHERE message = $1 AND acknowledged = false
		AND created_at > NOW() - INTERVAL '1 hour'
	`, alert.Message).Scan(&existingCount)

	if existingCount > 0 {
		return // Don't create duplicate alert
	}

	err := s.alertRepo.CreateAlert(&alert)
	if err != nil {
		log.Printf("Failed to create alert: %v", err)
		return
	}

	log.Printf("Alert triggered: [%s] %s", alert.Severity, alert.Message)

	// Send notifications
	s.sendNotification(alert)
}

// sendNotification sends the alert through all configured notification channels.
func (s *AlertService) sendNotification(alert repository.AlertHistory) {
	if s.notifier == nil || !s.notifier.IsEnabled() {
		return
	}

	// Convert repository alert to notification alert
	notifAlert := s.convertToNotificationAlert(alert)

	// Send notification
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.notifier.Send(ctx, notifAlert); err != nil {
		log.Printf("Failed to send notification: %v", err)
	}
}

// convertToNotificationAlert converts repository alert to notification alert.
func (s *AlertService) convertToNotificationAlert(alert repository.AlertHistory) notification.Alert {
	// Determine notification type based on message content
	notifType := s.determineNotificationType(alert.Message)

	// Build dashboard URL if configured
	dashboardURL := ""
	if s.cfg.Alerts.DashboardURL != "" && alert.Details.JobID != "" {
		dashboardURL = fmt.Sprintf("%s/jobs/%s", s.cfg.Alerts.DashboardURL, alert.Details.JobID)
	}

	return notification.Alert{
		ID:             alert.ID,
		RuleID:         alert.AlertRuleID,
		Type:           notifType,
		Severity:       notification.Severity(alert.Severity),
		Title:          s.generateAlertTitle(alert),
		Message:        alert.Message,
		JobID:          alert.Details.JobID,
		JobName:        alert.Details.JobName,
		JobType:        s.determineJobType(alert.Details.JobID),
		CurrentValue:   alert.Details.CurrentValue,
		ThresholdValue: alert.Details.ThresholdValue,
		TableName:      alert.Details.TableName,
		DashboardURL:   dashboardURL,
		Timestamp:      alert.CreatedAt,
	}
}

// determineNotificationType determines the notification type from the alert message.
func (s *AlertService) determineNotificationType(message string) notification.NotificationType {
	switch {
	case contains(message, "CDC job", "failed"):
		return notification.NotificationTypeJobFailure
	case contains(message, "initial load", "failed"):
		return notification.NotificationTypeJobFailure
	case contains(message, "lag", "threshold"):
		return notification.NotificationTypeLagAlert
	case contains(message, "connection", "error", "down"):
		return notification.NotificationTypeConnectionDown
	case contains(message, "error rate", "exceeded"):
		return notification.NotificationTypeErrorRateAlert
	case contains(message, "connector", "health"):
		return notification.NotificationTypeConnectorHealth
	default:
		return notification.NotificationTypeJobFailure
	}
}

// determineJobType determines the job type from job ID.
func (s *AlertService) determineJobType(jobID string) string {
	if jobID == "" {
		return ""
	}

	// Check if job exists in cdc_jobs
	var count int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE id = $1`, jobID).Scan(&count)
	if count > 0 {
		return "cdc"
	}

	// Check if job exists in initial_load_jobs
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM initial_load_jobs WHERE id = $1`, jobID).Scan(&count)
	if count > 0 {
		return "initial_load"
	}

	return ""
}

// generateAlertTitle generates a user-friendly title for the alert.
func (s *AlertService) generateAlertTitle(alert repository.AlertHistory) string {
	switch {
	case contains(alert.Message, "CDC job", "failed"):
		return "CDC Job Failed"
	case contains(alert.Message, "initial load", "failed"):
		return "Initial Load Job Failed"
	case contains(alert.Message, "lag", "threshold"):
		return "High Replication Lag Detected"
	case contains(alert.Message, "connection", "error"):
		return "Connection Failure"
	case contains(alert.Message, "error rate"):
		return "High Error Rate Alert"
	case contains(alert.Message, "connector"):
		return "Connector Health Issue"
	default:
		return "400Stream Alert"
	}
}

// contains checks if a string contains all the given substrings (case-insensitive).
func contains(s string, substrs ...string) bool {
	lower := strings.ToLower(s)
	for _, substr := range substrs {
		if !strings.Contains(lower, strings.ToLower(substr)) {
			return false
		}
	}
	return true
}

// GetAlerts retrieves alerts with optional filters.
func (s *AlertService) GetAlerts(unacknowledgedOnly bool, limit int) ([]repository.AlertHistory, error) {
	return s.alertRepo.ListAlerts(unacknowledgedOnly, limit)
}

// AcknowledgeAlert marks an alert as acknowledged.
func (s *AlertService) AcknowledgeAlert(alertID int64, userID uuid.UUID) error {
	return s.alertRepo.AcknowledgeAlert(alertID, userID)
}

// SnoozeAlert snoozes an alert for the specified duration.
func (s *AlertService) SnoozeAlert(alertID int64, duration time.Duration) error {
	until := time.Now().Add(duration)
	return s.alertRepo.SnoozeAlert(alertID, until)
}

// GetRules retrieves all alert rules.
func (s *AlertService) GetRules(activeOnly bool) ([]repository.AlertRule, error) {
	return s.alertRepo.ListRules(activeOnly)
}

// GetRule retrieves a single alert rule.
func (s *AlertService) GetRule(id uuid.UUID) (*repository.AlertRule, error) {
	return s.alertRepo.GetRule(id)
}

// CreateRule creates a new alert rule.
func (s *AlertService) CreateRule(rule *repository.AlertRule) error {
	return s.alertRepo.CreateRule(rule)
}

// UpdateRule updates an existing alert rule.
func (s *AlertService) UpdateRule(rule *repository.AlertRule) error {
	return s.alertRepo.UpdateRule(rule)
}

// DeleteRule deletes an alert rule.
func (s *AlertService) DeleteRule(id uuid.UUID) error {
	return s.alertRepo.DeleteRule(id)
}

// CountUnacknowledged returns the count of unacknowledged alerts.
func (s *AlertService) CountUnacknowledged() (int, error) {
	return s.alertRepo.CountUnacknowledged()
}

// TriggerJobFailure triggers a job failure alert.
func (s *AlertService) TriggerJobFailure(jobID, jobName, jobType, errorMessage string) {
	severity := "critical"
	message := fmt.Sprintf("%s job '%s' has failed", jobType, jobName)

	alert := repository.AlertHistory{
		Severity: severity,
		Message:  message,
		Details: repository.AlertDetails{
			JobID:   jobID,
			JobName: jobName,
		},
	}

	s.triggerAlert(alert)
}

// TriggerLagAlert triggers a lag threshold alert.
func (s *AlertService) TriggerLagAlert(jobID, jobName string, currentLagMs, thresholdMs int64) {
	severity := "warning"
	if currentLagMs > s.latencyCriticalMs {
		severity = "critical"
	}

	message := fmt.Sprintf("CDC job '%s' lag (%dms) exceeds threshold (%dms)", jobName, currentLagMs, thresholdMs)

	alert := repository.AlertHistory{
		Severity: severity,
		Message:  message,
		Details: repository.AlertDetails{
			JobID:          jobID,
			JobName:        jobName,
			CurrentValue:   float64(currentLagMs),
			ThresholdValue: float64(thresholdMs),
		},
	}

	s.triggerAlert(alert)
}

// TriggerConnectorHealthAlert triggers a connector health alert.
func (s *AlertService) TriggerConnectorHealthAlert(connectorName, connectorType, errorMessage string) {
	severity := "critical"
	message := fmt.Sprintf("%s connector '%s' is unhealthy", connectorType, connectorName)

	alert := repository.AlertHistory{
		Severity: severity,
		Message:  message,
		Details: repository.AlertDetails{
			JobName: connectorName,
		},
	}

	s.triggerAlert(alert)
}

// TriggerConnectionDownAlert triggers a connection failure alert.
func (s *AlertService) TriggerConnectionDownAlert(connectionID, connectionName, connectionType string) {
	severity := "critical"
	message := fmt.Sprintf("%s connection '%s' is down or unreachable", connectionType, connectionName)

	alert := repository.AlertHistory{
		Severity: severity,
		Message:  message,
		Details: repository.AlertDetails{
			JobName: connectionName,
		},
	}

	s.triggerAlert(alert)
}

// UpdateSettings updates alert service settings.
func (s *AlertService) UpdateSettings(latencyWarning, latencyCritical, errorThreshold int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if latencyWarning > 0 {
		s.latencyWarningMs = latencyWarning
	}
	if latencyCritical > 0 {
		s.latencyCriticalMs = latencyCritical
	}
	if errorThreshold > 0 {
		s.errorThreshold = errorThreshold
	}
}

// GetSettings returns the current alert settings.
func (s *AlertService) GetSettings() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	return map[string]interface{}{
		"latency_warning_ms":  s.latencyWarningMs,
		"latency_critical_ms": s.latencyCriticalMs,
		"error_threshold":     s.errorThreshold,
		"check_interval_sec":  s.checkInterval.Seconds(),
	}
}
