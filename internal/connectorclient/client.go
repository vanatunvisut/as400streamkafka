package connectorclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// TableInfo mirrors the table information returned by the connector service.
type TableInfo struct {
	Name     string `json:"name"`
	Library  string `json:"library"`
	Type     string `json:"type"`
	RowCount int64  `json:"row_count"`
}

// ColumnInfo mirrors the column information returned by the connector service.
type ColumnInfo struct {
	Name         string `json:"name"`
	DataType     string `json:"data_type"`
	Length       int    `json:"length"`
	Precision    int    `json:"precision"`
	Scale        int    `json:"scale"`
	Nullable     bool   `json:"nullable"`
	IsPrimaryKey bool   `json:"is_primary_key"`
	Position     int    `json:"position"`
}

// TableRowCount represents the row count response from the connector.
type TableRowCount struct {
	TableName string `json:"table_name"`
	RowCount  int64  `json:"row_count"`
}

// JournalEntry represents a journal entry from AS/400.
type JournalEntry struct {
	SequenceNumber      int64              `json:"sequence_number"`
	Timestamp           string             `json:"timestamp"`
	EntryType           string             `json:"entry_type"`
	TableName           string             `json:"table_name"`
	Library             string             `json:"library"`
	Object              string             `json:"object"`
	User                string             `json:"user"`
	JobName             string             `json:"job_name"`
	ProgramName         string             `json:"program_name"`
	EntryData           string             `json:"entry_data"`
	NullIndicators      string             `json:"null_indicators"`
	RelativeRecordNumber *int64            `json:"relative_record_number,omitempty"`
	ColumnData          map[string]interface{} `json:"column_data,omitempty"`
}

// JournalRequest represents parameters for reading journal entries.
type JournalRequest struct {
	JournalName    string   `json:"journal_name"`
	JournalLibrary string   `json:"journal_library"`
	StartSequence  *int64   `json:"start_sequence,omitempty"`
	Tables         []string `json:"tables,omitempty"`
	Library        string   `json:"library,omitempty"`
	Limit          *int     `json:"limit,omitempty"`
	EntryTypes     []string `json:"entry_types,omitempty"`
}

// Client defines the interface used by services to talk to the connector.
type Client interface {
	TestConnectionByID(ctx context.Context, id uuid.UUID) error
	ListTables(ctx context.Context, id uuid.UUID) ([]TableInfo, error)
	GetTableColumns(ctx context.Context, id uuid.UUID, table string) ([]ColumnInfo, error)
	GetTableRowCount(ctx context.Context, id uuid.UUID, table string) (*TableRowCount, error)
	ReadJournalEntries(ctx context.Context, id uuid.UUID, request JournalRequest) ([]JournalEntry, error)
}

type httpClient struct {
	baseURL    string
	httpClient *http.Client
	logger     zerolog.Logger
}

const defaultBaseURL = "http://connector:8082"
const localhostBaseURL = "http://localhost:8082"

// New creates a new connector HTTP client.
// It will use CONNECTOR_BASE_URL env if set, otherwise tries to detect if running locally.
func New(logger zerolog.Logger) Client {
	baseURL := os.Getenv("CONNECTOR_BASE_URL")
	if baseURL == "" {
		// For local development, try localhost first
		// In Docker, use the service name
		// Check if we're in Docker by looking for common Docker env vars
		if os.Getenv("DOCKER_CONTAINER") == "" && os.Getenv("KUBERNETES_SERVICE_HOST") == "" {
			// Likely running locally, use localhost
			baseURL = localhostBaseURL
			logger.Info().Str("base_url", baseURL).Msg("Using localhost for connector (local development)")
		} else {
			// Running in Docker/Kubernetes, use service name
			baseURL = defaultBaseURL
			logger.Info().Str("base_url", baseURL).Msg("Using service name for connector (Docker)")
		}
	} else {
		logger.Info().Str("base_url", baseURL).Msg("Using CONNECTOR_BASE_URL from environment")
	}

	return &httpClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		logger: logger.With().Str("component", "connector_client").Logger(),
	}
}

// ErrorDetails represents structured error information from the connector
type ErrorDetails struct {
	Category         string `json:"category"`
	Message          string `json:"message"`
	Action           string `json:"action"`
	TechnicalDetails string `json:"technical_details"`
}

func (c *httpClient) TestConnectionByID(ctx context.Context, id uuid.UUID) error {
	url := fmt.Sprintf("%s/internal/connector/sources/%s/test", c.baseURL, id.String())

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("connector service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		var body struct {
			Success      bool          `json:"success"`
			Error        string        `json:"error"`
			ErrorDetails *ErrorDetails `json:"error_details"`
		}

		// Try to decode error response
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			// If JSON decode fails, read raw body
			bodyBytes, _ := io.ReadAll(resp.Body)
			c.logger.Error().
				Int("status", resp.StatusCode).
				Str("body", string(bodyBytes)).
				Msg("Connector returned error but response is not valid JSON")
			return fmt.Errorf("connection test failed: HTTP %d - %s", resp.StatusCode, string(bodyBytes))
		}

		// If we have structured error details, format them for the user
		if body.ErrorDetails != nil {
			c.logger.Error().
				Int("status", resp.StatusCode).
				Str("category", body.ErrorDetails.Category).
				Str("message", body.ErrorDetails.Message).
				Msg("Connector test failed")

			// Build user-friendly error message with action and details
			errMsg := body.ErrorDetails.Message
			if body.ErrorDetails.Action != "" {
				errMsg += " | Action: " + body.ErrorDetails.Action
			}
			if body.ErrorDetails.TechnicalDetails != "" {
				errMsg += " | Details: " + body.ErrorDetails.TechnicalDetails
			}
			return fmt.Errorf("%s", errMsg)
		}

		// Fallback to simple error
		if body.Error != "" {
			c.logger.Error().
				Int("status", resp.StatusCode).
				Str("error", body.Error).
				Msg("Connector test failed")
			return fmt.Errorf("%s", body.Error)
		}

		c.logger.Error().
			Int("status", resp.StatusCode).
			Msg("Connector test failed with unknown error")
		return fmt.Errorf("connection test failed: HTTP status %d", resp.StatusCode)
	}

	return nil
}

func (c *httpClient) ListTables(ctx context.Context, id uuid.UUID) ([]TableInfo, error) {
	url := fmt.Sprintf("%s/internal/connector/sources/%s/tables", c.baseURL, id.String())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		var body struct {
			Success bool   `json:"success"`
			Error   string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)

		if body.Error != "" {
			return nil, fmt.Errorf("connector list tables error: %s", body.Error)
		}
		return nil, fmt.Errorf("connector list tables error: status %d", resp.StatusCode)
	}

	var body struct {
		Success bool       `json:"success"`
		Data    []TableInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}

	return body.Data, nil
}

func (c *httpClient) GetTableColumns(ctx context.Context, id uuid.UUID, table string) ([]ColumnInfo, error) {
	url := fmt.Sprintf("%s/internal/connector/sources/%s/tables/%s/columns", c.baseURL, id.String(), table)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		var body struct {
			Success bool   `json:"success"`
			Error   string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)

		if body.Error != "" {
			return nil, fmt.Errorf("connector get columns error: %s", body.Error)
		}
		return nil, fmt.Errorf("connector get columns error: status %d", resp.StatusCode)
	}

	var body struct {
		Success bool         `json:"success"`
		Data    []ColumnInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}

	return body.Data, nil
}

func (c *httpClient) GetTableRowCount(ctx context.Context, id uuid.UUID, table string) (*TableRowCount, error) {
	url := fmt.Sprintf("%s/internal/connector/sources/%s/tables/%s/count", c.baseURL, id.String(), table)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connector service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		var body struct {
			Success bool   `json:"success"`
			Error   string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)

		if body.Error != "" {
			return nil, fmt.Errorf("connector get row count error: %s", body.Error)
		}
		return nil, fmt.Errorf("connector get row count error: status %d", resp.StatusCode)
	}

	var body struct {
		Success bool          `json:"success"`
		Data    TableRowCount `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}

	return &body.Data, nil
}

func (c *httpClient) ReadJournalEntries(ctx context.Context, id uuid.UUID, request JournalRequest) ([]JournalEntry, error) {
	url := fmt.Sprintf("%s/internal/connector/sources/%s/journal/read", c.baseURL, id.String())

	// Encode request body
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(requestBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Use a longer timeout for journal reads (can be slow)
	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connector service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		var body struct {
			Success bool   `json:"success"`
			Error   string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)

		if body.Error != "" {
			return nil, fmt.Errorf("connector read journal error: %s", body.Error)
		}
		return nil, fmt.Errorf("connector read journal error: status %d", resp.StatusCode)
	}

	var body struct {
		Success bool           `json:"success"`
		Data    []JournalEntry `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return body.Data, nil
}

