// Package debezium provides Kafka Connect and Debezium connector management.
package debezium

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

// ConnectClient is a client for the Kafka Connect REST API.
type ConnectClient struct {
	baseURL    string
	httpClient *http.Client
	logger     zerolog.Logger
}

// NewConnectClient creates a new Kafka Connect client.
func NewConnectClient(baseURL string, logger zerolog.Logger) *ConnectClient {
	return &ConnectClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger.With().Str("component", "debezium-client").Logger(),
	}
}

// ClusterInfo represents Kafka Connect cluster information.
type ClusterInfo struct {
	Version        string `json:"version"`
	Commit         string `json:"commit"`
	KafkaClusterID string `json:"kafka_cluster_id"`
}

// ConnectorInfo represents information about a connector.
type ConnectorInfo struct {
	Name   string            `json:"name"`
	Config map[string]string `json:"config"`
	Tasks  []TaskInfo        `json:"tasks"`
	Type   string            `json:"type"`
}

// TaskInfo represents information about a connector task.
type TaskInfo struct {
	Connector string `json:"connector"`
	Task      int    `json:"task"`
}

// ConnectorStatus represents the status of a connector.
type ConnectorStatus struct {
	Name      string            `json:"name"`
	Connector ConnectorState    `json:"connector"`
	Tasks     []TaskStatus      `json:"tasks"`
	Type      string            `json:"type"`
}

// ConnectorState represents the state of a connector.
type ConnectorState struct {
	State    string `json:"state"`
	WorkerID string `json:"worker_id"`
}

// TaskStatus represents the status of a task.
type TaskStatus struct {
	ID       int    `json:"id"`
	State    string `json:"state"`
	WorkerID string `json:"worker_id"`
	Trace    string `json:"trace,omitempty"`
}

// ConnectorConfig represents a connector configuration for creation.
type ConnectorConfig struct {
	Name   string            `json:"name"`
	Config map[string]string `json:"config"`
}

// GetClusterInfo gets information about the Kafka Connect cluster.
func (c *ConnectClient) GetClusterInfo(ctx context.Context) (*ClusterInfo, error) {
	var info ClusterInfo
	if err := c.doRequest(ctx, http.MethodGet, "/", nil, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// ListConnectors lists all connector names.
func (c *ConnectClient) ListConnectors(ctx context.Context) ([]string, error) {
	var connectors []string
	if err := c.doRequest(ctx, http.MethodGet, "/connectors", nil, &connectors); err != nil {
		return nil, err
	}
	return connectors, nil
}

// GetConnector gets information about a specific connector.
func (c *ConnectClient) GetConnector(ctx context.Context, name string) (*ConnectorInfo, error) {
	var info ConnectorInfo
	if err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/connectors/%s", name), nil, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// GetConnectorConfig gets the configuration of a connector.
func (c *ConnectClient) GetConnectorConfig(ctx context.Context, name string) (map[string]string, error) {
	var config map[string]string
	if err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/connectors/%s/config", name), nil, &config); err != nil {
		return nil, err
	}
	return config, nil
}

// GetConnectorStatus gets the status of a connector.
func (c *ConnectClient) GetConnectorStatus(ctx context.Context, name string) (*ConnectorStatus, error) {
	var status ConnectorStatus
	if err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/connectors/%s/status", name), nil, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// CreateConnector creates a new connector.
func (c *ConnectClient) CreateConnector(ctx context.Context, config ConnectorConfig) (*ConnectorInfo, error) {
	var info ConnectorInfo
	if err := c.doRequest(ctx, http.MethodPost, "/connectors", config, &info); err != nil {
		return nil, err
	}
	c.logger.Info().Str("name", config.Name).Msg("Connector created")
	return &info, nil
}

// UpdateConnectorConfig updates a connector's configuration.
func (c *ConnectClient) UpdateConnectorConfig(ctx context.Context, name string, config map[string]string) (*ConnectorInfo, error) {
	var info ConnectorInfo
	if err := c.doRequest(ctx, http.MethodPut, fmt.Sprintf("/connectors/%s/config", name), config, &info); err != nil {
		return nil, err
	}
	c.logger.Info().Str("name", name).Msg("Connector config updated")
	return &info, nil
}

// DeleteConnector deletes a connector.
func (c *ConnectClient) DeleteConnector(ctx context.Context, name string) error {
	if err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/connectors/%s", name), nil, nil); err != nil {
		return err
	}
	c.logger.Info().Str("name", name).Msg("Connector deleted")
	return nil
}

// PauseConnector pauses a connector.
func (c *ConnectClient) PauseConnector(ctx context.Context, name string) error {
	if err := c.doRequest(ctx, http.MethodPut, fmt.Sprintf("/connectors/%s/pause", name), nil, nil); err != nil {
		return err
	}
	c.logger.Info().Str("name", name).Msg("Connector paused")
	return nil
}

// ResumeConnector resumes a paused connector.
func (c *ConnectClient) ResumeConnector(ctx context.Context, name string) error {
	if err := c.doRequest(ctx, http.MethodPut, fmt.Sprintf("/connectors/%s/resume", name), nil, nil); err != nil {
		return err
	}
	c.logger.Info().Str("name", name).Msg("Connector resumed")
	return nil
}

// RestartConnector restarts a connector.
func (c *ConnectClient) RestartConnector(ctx context.Context, name string) error {
	if err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/connectors/%s/restart", name), nil, nil); err != nil {
		return err
	}
	c.logger.Info().Str("name", name).Msg("Connector restarted")
	return nil
}

// RestartTask restarts a specific task of a connector.
func (c *ConnectClient) RestartTask(ctx context.Context, connectorName string, taskID int) error {
	if err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/connectors/%s/tasks/%d/restart", connectorName, taskID), nil, nil); err != nil {
		return err
	}
	c.logger.Info().Str("connector", connectorName).Int("task", taskID).Msg("Task restarted")
	return nil
}

// ListConnectorPlugins lists available connector plugins.
func (c *ConnectClient) ListConnectorPlugins(ctx context.Context) ([]PluginInfo, error) {
	var plugins []PluginInfo
	if err := c.doRequest(ctx, http.MethodGet, "/connector-plugins", nil, &plugins); err != nil {
		return nil, err
	}
	return plugins, nil
}

// PluginInfo represents information about a connector plugin.
type PluginInfo struct {
	Class   string `json:"class"`
	Type    string `json:"type"`
	Version string `json:"version"`
}

// ValidateConnectorConfig validates a connector configuration.
func (c *ConnectClient) ValidateConnectorConfig(ctx context.Context, pluginName string, config map[string]string) (*ValidationResult, error) {
	var result ValidationResult
	if err := c.doRequest(ctx, http.MethodPut, fmt.Sprintf("/connector-plugins/%s/config/validate", pluginName), config, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ValidationResult represents the result of validating a connector config.
type ValidationResult struct {
	Name       string             `json:"name"`
	ErrorCount int                `json:"error_count"`
	Groups     []string           `json:"groups"`
	Configs    []ConfigValidation `json:"configs"`
}

// ConfigValidation represents validation info for a single config property.
type ConfigValidation struct {
	Definition ConfigDefinition `json:"definition"`
	Value      ConfigValue      `json:"value"`
}

// ConfigDefinition defines a configuration property.
type ConfigDefinition struct {
	Name          string   `json:"name"`
	Type          string   `json:"type"`
	Required      bool     `json:"required"`
	DefaultValue  string   `json:"default_value"`
	Importance    string   `json:"importance"`
	Documentation string   `json:"documentation"`
	Group         string   `json:"group"`
	Width         string   `json:"width"`
	DisplayName   string   `json:"display_name"`
	Dependents    []string `json:"dependents"`
	Order         int      `json:"order"`
}

// ConfigValue represents the value of a config property.
type ConfigValue struct {
	Name              string   `json:"name"`
	Value             string   `json:"value"`
	RecommendedValues []string `json:"recommended_values"`
	Errors            []string `json:"errors"`
	Visible           bool     `json:"visible"`
}

// ConnectorError represents an error from Kafka Connect.
type ConnectorError struct {
	ErrorCode int    `json:"error_code"`
	Message   string `json:"message"`
}

func (e *ConnectorError) Error() string {
	return fmt.Sprintf("kafka connect error %d: %s", e.ErrorCode, e.Message)
}

// doRequest performs an HTTP request to the Kafka Connect API.
func (c *ConnectClient) doRequest(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	url := c.baseURL + path

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var connErr ConnectorError
		if err := json.Unmarshal(respBody, &connErr); err == nil && connErr.Message != "" {
			return &connErr
		}
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// IsHealthy checks if Kafka Connect is healthy.
func (c *ConnectClient) IsHealthy(ctx context.Context) bool {
	_, err := c.GetClusterInfo(ctx)
	return err == nil
}

// WaitForConnector waits for a connector to reach a specific state.
func (c *ConnectClient) WaitForConnector(ctx context.Context, name string, desiredState string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		status, err := c.GetConnectorStatus(ctx, name)
		if err != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(1 * time.Second):
				continue
			}
		}

		if status.Connector.State == desiredState {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(1 * time.Second):
		}
	}

	return fmt.Errorf("timeout waiting for connector %s to reach state %s", name, desiredState)
}

// ConnectorOffsets represents the offsets response from Kafka Connect.
type ConnectorOffsets struct {
	Offsets []ConnectorOffset `json:"offsets"`
}

// ConnectorOffset represents a single partition offset.
type ConnectorOffset struct {
	Partition map[string]interface{} `json:"partition"`
	Offset    map[string]interface{} `json:"offset"`
}

// GetConnectorOffsets gets the offsets for a connector.
// For sink connectors, this returns the Kafka consumer offsets (messages consumed per topic-partition).
// Available since Kafka Connect 3.5+.
func (c *ConnectClient) GetConnectorOffsets(ctx context.Context, name string) (*ConnectorOffsets, error) {
	var offsets ConnectorOffsets
	if err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/connectors/%s/offsets", name), nil, &offsets); err != nil {
		return nil, err
	}
	return &offsets, nil
}

// GetSinkConsumedCount returns the total number of messages consumed by a sink connector
// by summing the offsets across all topic-partitions.
// Returns -1 if offsets are unavailable.
func (c *ConnectClient) GetSinkConsumedCount(ctx context.Context, sinkConnectorName string) int64 {
	offsets, err := c.GetConnectorOffsets(ctx, sinkConnectorName)
	if err != nil {
		c.logger.Debug().Err(err).Str("connector", sinkConnectorName).Msg("Failed to get sink offsets")
		return -1
	}

	var total int64
	for _, o := range offsets.Offsets {
		// Sink connector offsets store the committed consumer offset,
		// which is the offset of the next record to fetch.
		// So offset value = number of messages consumed from that partition.
		if v, ok := o.Offset["kafka_offset"]; ok {
			switch n := v.(type) {
			case float64:
				total += int64(n)
			case json.Number:
				if i, err := n.Int64(); err == nil {
					total += i
				}
			}
		}
	}
	return total
}

// GetConnectorMetrics gets metrics for a connector from the tasks endpoint.
// Returns raw metrics data that can be parsed for snapshot progress, offsets, etc.
func (c *ConnectClient) GetConnectorMetrics(ctx context.Context, name string) (map[string]interface{}, error) {
	var metrics map[string]interface{}
	if err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/connectors/%s/topics", name), nil, &metrics); err != nil {
		// If topics endpoint fails, try status which includes more details
		status, statusErr := c.GetConnectorStatus(ctx, name)
		if statusErr != nil {
			return nil, fmt.Errorf("failed to get metrics: %w", err)
		}

		// Convert status to metrics-like format
		result := make(map[string]interface{})
		result["name"] = status.Name
		result["connector_state"] = status.Connector.State
		result["tasks"] = status.Tasks
		return result, nil
	}
	return metrics, nil
}
