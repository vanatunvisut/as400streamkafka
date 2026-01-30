// Package notification provides alert notification delivery mechanisms.
package notification

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"
)

// EmailConfig holds email notification configuration.
type EmailConfig struct {
	Enabled      bool
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	From         string
	To           []string
	UseTLS       bool
}

// EmailNotifier sends notifications via email.
type EmailNotifier struct {
	config EmailConfig
	tmpl   *template.Template
}

// NewEmailNotifier creates a new email notifier.
func NewEmailNotifier(config EmailConfig) (*EmailNotifier, error) {
	tmpl, err := template.New("email").Parse(emailTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse email template: %w", err)
	}

	return &EmailNotifier{
		config: config,
		tmpl:   tmpl,
	}, nil
}

// Send sends an email notification.
func (e *EmailNotifier) Send(ctx context.Context, alert Alert) error {
	if !e.config.Enabled {
		return nil
	}

	// Generate email content
	var body bytes.Buffer
	if err := e.tmpl.Execute(&body, alert); err != nil {
		return fmt.Errorf("failed to execute email template: %w", err)
	}

	// Prepare email
	subject := fmt.Sprintf("[400Stream %s] %s", strings.ToUpper(string(alert.Severity)), alert.Title)
	message := fmt.Sprintf("From: %s\r\n", e.config.From) +
		fmt.Sprintf("To: %s\r\n", strings.Join(e.config.To, ",")) +
		fmt.Sprintf("Subject: %s\r\n", subject) +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=UTF-8\r\n" +
		"\r\n" +
		body.String()

	// Send email
	addr := fmt.Sprintf("%s:%d", e.config.SMTPHost, e.config.SMTPPort)

	// Setup authentication
	var auth smtp.Auth
	if e.config.SMTPUsername != "" {
		auth = smtp.PlainAuth("", e.config.SMTPUsername, e.config.SMTPPassword, e.config.SMTPHost)
	}

	// Send with or without TLS
	if e.config.UseTLS {
		return e.sendWithTLS(addr, auth, e.config.From, e.config.To, []byte(message))
	}

	return smtp.SendMail(addr, auth, e.config.From, e.config.To, []byte(message))
}

// sendWithTLS sends email using TLS connection.
func (e *EmailNotifier) sendWithTLS(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
	// Connect to SMTP server with TLS
	tlsConfig := &tls.Config{
		ServerName: e.config.SMTPHost,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, e.config.SMTPHost)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer client.Quit()

	// Authenticate if credentials provided
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	// Send email
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	for _, recipient := range to {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("failed to add recipient %s: %w", recipient, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to open data writer: %w", err)
	}

	_, err = w.Write(msg)
	if err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	err = w.Close()
	if err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	return nil
}

// Name returns the name of the notifier.
func (e *EmailNotifier) Name() string {
	return "email"
}

// IsEnabled returns whether email notifications are enabled.
func (e *EmailNotifier) IsEnabled() bool {
	return e.config.Enabled
}

// emailTemplate is the HTML template for email notifications.
const emailTemplate = `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            border-radius: 8px 8px 0 0;
            text-align: center;
        }
        .header h1 {
            margin: 0;
            font-size: 24px;
        }
        .severity {
            display: inline-block;
            padding: 4px 12px;
            border-radius: 4px;
            font-size: 12px;
            font-weight: bold;
            text-transform: uppercase;
            margin-top: 10px;
        }
        .severity-info { background-color: #3b82f6; }
        .severity-warning { background-color: #f59e0b; }
        .severity-critical { background-color: #ef4444; }
        .content {
            background: white;
            border: 1px solid #e5e7eb;
            border-top: none;
            padding: 30px;
            border-radius: 0 0 8px 8px;
        }
        .message {
            background: #f9fafb;
            border-left: 4px solid #667eea;
            padding: 15px;
            margin: 20px 0;
            border-radius: 4px;
        }
        .details {
            margin: 20px 0;
        }
        .detail-row {
            display: flex;
            padding: 10px 0;
            border-bottom: 1px solid #e5e7eb;
        }
        .detail-label {
            font-weight: 600;
            width: 150px;
            color: #6b7280;
        }
        .detail-value {
            flex: 1;
            color: #111827;
        }
        .error-box {
            background: #fef2f2;
            border: 1px solid #fecaca;
            border-radius: 4px;
            padding: 15px;
            margin: 20px 0;
            color: #991b1b;
            font-family: monospace;
            font-size: 13px;
        }
        .cta-button {
            display: inline-block;
            background: #667eea;
            color: white;
            padding: 12px 24px;
            text-decoration: none;
            border-radius: 6px;
            margin: 20px 0;
            font-weight: 600;
        }
        .footer {
            text-align: center;
            margin-top: 30px;
            padding-top: 20px;
            border-top: 1px solid #e5e7eb;
            color: #6b7280;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="header">
        <h1>{{.Title}}</h1>
        <span class="severity severity-{{.Severity}}">{{.Severity}}</span>
    </div>

    <div class="content">
        <div class="message">
            <strong>{{.Message}}</strong>
        </div>

        <div class="details">
            {{if .JobID}}
            <div class="detail-row">
                <span class="detail-label">Job ID:</span>
                <span class="detail-value">{{.JobID}}</span>
            </div>
            {{end}}

            {{if .JobName}}
            <div class="detail-row">
                <span class="detail-label">Job Name:</span>
                <span class="detail-value">{{.JobName}}</span>
            </div>
            {{end}}

            {{if .JobType}}
            <div class="detail-row">
                <span class="detail-label">Job Type:</span>
                <span class="detail-value">{{.JobType}}</span>
            </div>
            {{end}}

            {{if .TableName}}
            <div class="detail-row">
                <span class="detail-label">Table:</span>
                <span class="detail-value">{{.TableName}}</span>
            </div>
            {{end}}

            {{if .ConnectorName}}
            <div class="detail-row">
                <span class="detail-label">Connector:</span>
                <span class="detail-value">{{.ConnectorName}}</span>
            </div>
            {{end}}

            {{if ne .CurrentValue 0.0}}
            <div class="detail-row">
                <span class="detail-label">Current Value:</span>
                <span class="detail-value">{{.CurrentValue}}</span>
            </div>
            {{end}}

            {{if ne .ThresholdValue 0.0}}
            <div class="detail-row">
                <span class="detail-label">Threshold:</span>
                <span class="detail-value">{{.ThresholdValue}}</span>
            </div>
            {{end}}

            <div class="detail-row">
                <span class="detail-label">Time:</span>
                <span class="detail-value">{{.Timestamp.Format "2006-01-02 15:04:05 MST"}}</span>
            </div>
        </div>

        {{if .ErrorMessage}}
        <div class="error-box">
            <strong>Error Details:</strong><br>
            {{.ErrorMessage}}
        </div>
        {{end}}

        {{if .DashboardURL}}
        <a href="{{.DashboardURL}}" class="cta-button">View in Dashboard</a>
        {{end}}
    </div>

    <div class="footer">
        <p>This is an automated alert from 400Stream. Do not reply to this email.</p>
        <p>Generated by 400Stream CDC Monitoring System</p>
    </div>
</body>
</html>`
