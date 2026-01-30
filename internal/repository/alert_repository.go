// Package repository provides data access implementations.
package repository

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AlertRule represents an alert configuration.
type AlertRule struct {
	ID                   uuid.UUID        `json:"id"`
	Name                 string           `json:"name"`
	RuleType             string           `json:"rule_type"`
	Condition            AlertCondition   `json:"condition"`
	NotificationChannels []string         `json:"notification_channels"`
	IsActive             bool             `json:"is_active"`
	CreatedBy            *uuid.UUID       `json:"created_by,omitempty"`
	CreatedAt            time.Time        `json:"created_at"`
}

// AlertCondition defines the threshold conditions for an alert.
type AlertCondition struct {
	Metric    string  `json:"metric"`              // e.g., "lag_ms", "error_count"
	Operator  string  `json:"operator"`            // e.g., ">", ">=", "<", "=="
	Threshold float64 `json:"threshold"`           // The threshold value
	Duration  int     `json:"duration_seconds"`    // How long the condition must be true
	JobID     string  `json:"job_id,omitempty"`    // Optional: specific job to monitor
}

// AlertHistory represents a triggered alert.
type AlertHistory struct {
	ID              int64            `json:"id"`
	AlertRuleID     *uuid.UUID       `json:"alert_rule_id,omitempty"`
	Severity        string           `json:"severity"`
	Message         string           `json:"message"`
	Details         AlertDetails     `json:"details"`
	Acknowledged    bool             `json:"acknowledged"`
	AcknowledgedBy  *uuid.UUID       `json:"acknowledged_by,omitempty"`
	AcknowledgedAt  *time.Time       `json:"acknowledged_at,omitempty"`
	SnoozedUntil    *time.Time       `json:"snoozed_until,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
}

// AlertDetails contains additional context for an alert.
type AlertDetails struct {
	JobID          string  `json:"job_id,omitempty"`
	JobName        string  `json:"job_name,omitempty"`
	CurrentValue   float64 `json:"current_value,omitempty"`
	ThresholdValue float64 `json:"threshold_value,omitempty"`
	TableName      string  `json:"table_name,omitempty"`
}

// AlertRepository handles alert data access.
type AlertRepository struct {
	db *DB
}

// NewAlertRepository creates a new AlertRepository.
func NewAlertRepository(db *DB) *AlertRepository {
	return &AlertRepository{db: db}
}

// CreateRule creates a new alert rule.
func (r *AlertRepository) CreateRule(rule *AlertRule) error {
	conditionJSON, err := json.Marshal(rule.Condition)
	if err != nil {
		return err
	}

	channelsJSON, err := json.Marshal(rule.NotificationChannels)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO alert_rules (name, rule_type, condition, notification_channels, is_active, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	return r.db.QueryRow(
		query,
		rule.Name,
		rule.RuleType,
		conditionJSON,
		channelsJSON,
		rule.IsActive,
		rule.CreatedBy,
	).Scan(&rule.ID, &rule.CreatedAt)
}

// GetRule retrieves a single alert rule by ID.
func (r *AlertRepository) GetRule(id uuid.UUID) (*AlertRule, error) {
	query := `
		SELECT id, name, rule_type, condition, notification_channels, is_active, created_by, created_at
		FROM alert_rules
		WHERE id = $1
	`

	var rule AlertRule
	var conditionJSON, channelsJSON []byte

	err := r.db.QueryRow(query, id).Scan(
		&rule.ID,
		&rule.Name,
		&rule.RuleType,
		&conditionJSON,
		&channelsJSON,
		&rule.IsActive,
		&rule.CreatedBy,
		&rule.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(conditionJSON, &rule.Condition); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(channelsJSON, &rule.NotificationChannels); err != nil {
		return nil, err
	}

	return &rule, nil
}

// ListRules retrieves all alert rules.
func (r *AlertRepository) ListRules(activeOnly bool) ([]AlertRule, error) {
	query := `
		SELECT id, name, rule_type, condition, notification_channels, is_active, created_by, created_at
		FROM alert_rules
	`
	if activeOnly {
		query += " WHERE is_active = true"
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []AlertRule
	for rows.Next() {
		var rule AlertRule
		var conditionJSON, channelsJSON []byte

		err := rows.Scan(
			&rule.ID,
			&rule.Name,
			&rule.RuleType,
			&conditionJSON,
			&channelsJSON,
			&rule.IsActive,
			&rule.CreatedBy,
			&rule.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(conditionJSON, &rule.Condition); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(channelsJSON, &rule.NotificationChannels); err != nil {
			return nil, err
		}

		rules = append(rules, rule)
	}

	return rules, nil
}

// UpdateRule updates an existing alert rule.
func (r *AlertRepository) UpdateRule(rule *AlertRule) error {
	conditionJSON, err := json.Marshal(rule.Condition)
	if err != nil {
		return err
	}

	channelsJSON, err := json.Marshal(rule.NotificationChannels)
	if err != nil {
		return err
	}

	query := `
		UPDATE alert_rules
		SET name = $1, rule_type = $2, condition = $3, notification_channels = $4, is_active = $5
		WHERE id = $6
	`

	_, err = r.db.Exec(
		query,
		rule.Name,
		rule.RuleType,
		conditionJSON,
		channelsJSON,
		rule.IsActive,
		rule.ID,
	)
	return err
}

// DeleteRule deletes an alert rule.
func (r *AlertRepository) DeleteRule(id uuid.UUID) error {
	_, err := r.db.Exec(`DELETE FROM alert_rules WHERE id = $1`, id)
	return err
}

// CreateAlert creates a new alert history entry.
func (r *AlertRepository) CreateAlert(alert *AlertHistory) error {
	detailsJSON, err := json.Marshal(alert.Details)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO alert_history (alert_rule_id, severity, message, details)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`

	return r.db.QueryRow(
		query,
		alert.AlertRuleID,
		alert.Severity,
		alert.Message,
		detailsJSON,
	).Scan(&alert.ID, &alert.CreatedAt)
}

// ListAlerts retrieves alert history.
func (r *AlertRepository) ListAlerts(unacknowledgedOnly bool, limit int) ([]AlertHistory, error) {
	query := `
		SELECT id, alert_rule_id, severity, message, details, acknowledged, 
		       acknowledged_by, acknowledged_at, created_at
		FROM alert_history
	`
	if unacknowledgedOnly {
		query += " WHERE acknowledged = false AND (snoozed_until IS NULL OR snoozed_until < NOW())"
	}
	query += " ORDER BY created_at DESC"
	if limit > 0 {
		query += " LIMIT $1"
	}

	var rows *sql.Rows
	var err error
	if limit > 0 {
		rows, err = r.db.Query(query, limit)
	} else {
		rows, err = r.db.Query(query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []AlertHistory
	for rows.Next() {
		var alert AlertHistory
		var detailsJSON []byte

		err := rows.Scan(
			&alert.ID,
			&alert.AlertRuleID,
			&alert.Severity,
			&alert.Message,
			&detailsJSON,
			&alert.Acknowledged,
			&alert.AcknowledgedBy,
			&alert.AcknowledgedAt,
			&alert.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if len(detailsJSON) > 0 {
			if err := json.Unmarshal(detailsJSON, &alert.Details); err != nil {
				// Ignore JSON parse errors for details
			}
		}

		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// AcknowledgeAlert marks an alert as acknowledged.
func (r *AlertRepository) AcknowledgeAlert(id int64, userID uuid.UUID) error {
	query := `
		UPDATE alert_history
		SET acknowledged = true, acknowledged_by = $1, acknowledged_at = NOW()
		WHERE id = $2
	`
	_, err := r.db.Exec(query, userID, id)
	return err
}

// SnoozeAlert snoozes an alert until the specified time.
func (r *AlertRepository) SnoozeAlert(id int64, until time.Time) error {
	// Add snoozed_until column if not exists (for backwards compatibility)
	_, _ = r.db.Exec(`ALTER TABLE alert_history ADD COLUMN IF NOT EXISTS snoozed_until TIMESTAMP WITH TIME ZONE`)

	query := `UPDATE alert_history SET snoozed_until = $1 WHERE id = $2`
	_, err := r.db.Exec(query, until, id)
	return err
}

// CountUnacknowledged returns the count of unacknowledged alerts.
func (r *AlertRepository) CountUnacknowledged() (int, error) {
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM alert_history 
		WHERE acknowledged = false 
		AND (snoozed_until IS NULL OR snoozed_until < NOW())
	`).Scan(&count)
	return count, err
}
