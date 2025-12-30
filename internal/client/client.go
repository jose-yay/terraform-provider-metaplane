package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Default API endpoint for Metaplane
// Note: The correct endpoint is dev.api.metaplane.dev, NOT api.metaplane.dev
const DefaultAPIEndpoint = "https://dev.api.metaplane.dev/v1"

// MetaplaneClient is the client for interacting with the Metaplane API
type MetaplaneClient struct {
	APIEndpoint string
	APIToken    string
	HTTPClient  *http.Client
}

// NewClient creates a new Metaplane API client
func NewClient(apiEndpoint, apiToken string) (*MetaplaneClient, error) {
	if apiToken == "" {
		return nil, fmt.Errorf("api_token is required")
	}

	if apiEndpoint == "" {
		apiEndpoint = DefaultAPIEndpoint
	}

	return &MetaplaneClient{
		APIEndpoint: apiEndpoint,
		APIToken:    apiToken,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// doRequest performs an HTTP request with authentication
func (c *MetaplaneClient) doRequest(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	url := fmt.Sprintf("%s%s", c.APIEndpoint, path)

	tflog.Debug(ctx, "Making Metaplane API request", map[string]any{
		"method": method,
		"url":    url,
	})

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		tflog.Error(ctx, "Failed to create HTTP request", map[string]any{
			"error": err.Error(),
		})
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.APIToken))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		tflog.Error(ctx, "HTTP request failed", map[string]any{
			"error": err.Error(),
		})
		return nil, err
	}

	tflog.Debug(ctx, "Received API response", map[string]any{
		"status_code": resp.StatusCode,
	})

	return resp, nil
}

// AlertRule represents the alert configuration for a monitor
type AlertRule struct {
	NumFailuresBeforeAlert int      `json:"numFailuresBeforeAlert"`
	Sensitivity            float64  `json:"sensitivity"`
	MonitorTypeOverride    *string  `json:"monitorTypeOverride"`
	ModelClassType         *string  `json:"modelClassType"`
	ModelBoundsOverride    *string  `json:"modelBoundsOverride"`
	MinLowerBoundSize      *float64 `json:"minLowerBoundSize"`
	MinUpperBoundSize      *float64 `json:"minUpperBoundSize"`
	Type                   string   `json:"type"`
}

// MonitorConfig represents the configuration for a monitor
type MonitorConfig struct {
	CustomSql            *string            `json:"customSql"`
	CustomMetricUnitType *string            `json:"customMetricUnitType"`
	IncrementalClause    *IncrementalClause `json:"incrementalClause"`
	CustomWhereClause    *string            `json:"customWhereClause"`
	AlertRule            AlertRule          `json:"alertRule"`
	GroupByColumns       []string           `json:"groupByColumns"`
	TimeZone             string             `json:"timeZone"`
}

// Monitor represents a Metaplane monitor
type Monitor struct {
	ID                   string        `json:"id"`
	Type                 string        `json:"type"`
	GenericObjectSubtype *string       `json:"genericObjectSubtype"`
	ValueType            string        `json:"valueType"`
	CronTab              string        `json:"cronTab"`
	Name                 string        `json:"name"`
	Description          *string       `json:"description"`
	IsEnabled            bool          `json:"isEnabled"`
	Config               MonitorConfig `json:"config"`
	CreatedAt            string        `json:"createdAt"`
	UpdatedAt            string        `json:"updatedAt"`
	AbsolutePath         string        `json:"absolutePath"`
	EntityType           string        `json:"entityType"`
	ConnectionID         string        `json:"connectionId"`
	MonitorTags          []string      `json:"monitorTags"`
}

// Connection represents a Metaplane connection
type Connection struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	IsEnabled bool   `json:"isEnabled"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Status    string `json:"status"`
}

// Duration represents the time window for incremental processing
type Duration struct {
	Days    int `json:"days"`
	Hours   int `json:"hours"`
	Minutes int `json:"minutes"`
}

// IncrementalClause represents the incremental processing configuration
type IncrementalClause struct {
	ColumnName string   `json:"columnName"`
	Duration   Duration `json:"duration"`
}

// AlertRuleRequest represents the alert rule configuration for creating/updating monitors
type AlertRuleRequest struct {
	Type                   *string  `json:"type,omitempty"`
	Sensitivity            *float64 `json:"sensitivity,omitempty"`
	NumFailuresBeforeAlert *int     `json:"numFailuresBeforeAlert,omitempty"`
	MonitorTypeOverride    *string  `json:"monitorTypeOverride,omitempty"`
	ModelClassType         *string  `json:"modelClassType,omitempty"`
	ModelBoundsOverride    *string  `json:"modelBoundsOverride,omitempty"`
	MinLowerBoundSize      *float64 `json:"minLowerBoundSize,omitempty"`
	MinUpperBoundSize      *float64 `json:"minUpperBoundSize,omitempty"`
}

// MonitorConfigRequest represents the configuration for creating/updating monitors
type MonitorConfigRequest struct {
	TimeZone             *string            `json:"timeZone,omitempty"`
	CustomSql            *string            `json:"customSql,omitempty"`
	CustomMetricUnitType *string            `json:"customMetricUnitType,omitempty"`
	CustomWhereClause    *string            `json:"customWhereClause,omitempty"`
	GroupByColumns       []string           `json:"groupByColumns,omitempty"`
	IncrementalClause    *IncrementalClause `json:"incrementalClause,omitempty"`
	AlertRule            *AlertRuleRequest  `json:"alertRule,omitempty"`
}

// CreateMonitorRequest represents the request body for creating a monitor
type CreateMonitorRequest struct {
	Name               string                `json:"name"`
	Type               string                `json:"type"`
	AbsolutePathString string                `json:"absolutePathString"`
	ConnectionID       string                `json:"connectionId"`
	EntityType         string                `json:"entityType"`
	CronTab            string                `json:"cronTab"`
	Description        *string               `json:"description,omitempty"`
	IsEnabled          *bool                 `json:"isEnabled,omitempty"`
	Config             *MonitorConfigRequest `json:"config,omitempty"`
}

// GetMonitor retrieves a single monitor by ID
func (c *MetaplaneClient) GetMonitor(ctx context.Context, monitorID string) (*Monitor, error) {
	tflog.Debug(ctx, "Fetching monitor", map[string]any{
		"monitor_id": monitorID,
	})

	resp, err := c.doRequest(ctx, "GET", "/monitors/"+monitorID, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		tflog.Error(ctx, "API returned non-200 status", map[string]any{
			"status_code": resp.StatusCode,
			"monitor_id":  monitorID,
		})
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var monitor Monitor
	if err := json.NewDecoder(resp.Body).Decode(&monitor); err != nil {
		tflog.Error(ctx, "Failed to decode monitor response", map[string]any{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	tflog.Debug(ctx, "Successfully fetched monitor", map[string]any{
		"monitor_id": monitor.ID,
	})

	return &monitor, nil
}

// CreateMonitor creates a new monitor
func (c *MetaplaneClient) CreateMonitor(ctx context.Context, req *CreateMonitorRequest) (*Monitor, error) {
	tflog.Debug(ctx, "Creating monitor", map[string]any{
		"name": req.Name,
		"type": req.Type,
	})

	// Marshal the request body
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		tflog.Error(ctx, "Failed to marshal create monitor request", map[string]any{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	tflog.Debug(ctx, "Create monitor request body", map[string]any{
		"body": string(bodyBytes),
	})

	// Make the API request
	resp, err := c.doRequest(ctx, "POST", "/monitors", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read response body
	responseBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		tflog.Error(ctx, "API returned non-success status", map[string]any{
			"status_code": resp.StatusCode,
			"response":    string(responseBody),
		})
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(responseBody))
	}

	var monitor Monitor
	if err := json.Unmarshal(responseBody, &monitor); err != nil {
		tflog.Error(ctx, "Failed to decode create monitor response", map[string]any{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	tflog.Debug(ctx, "Successfully created monitor", map[string]any{
		"monitor_id": monitor.ID,
	})

	return &monitor, nil
}

// UpdateMonitor updates an existing monitor
// Note: Metaplane API uses POST (not PUT/PATCH) for updates
func (c *MetaplaneClient) UpdateMonitor(ctx context.Context, monitorID string, req *CreateMonitorRequest) (*Monitor, error) {
	tflog.Debug(ctx, "Updating monitor", map[string]any{
		"monitor_id": monitorID,
		"name":       req.Name,
	})

	// Marshal the request body
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		tflog.Error(ctx, "Failed to marshal update monitor request", map[string]any{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	tflog.Debug(ctx, "Update monitor request body", map[string]any{
		"body": string(bodyBytes),
	})

	// Make the API request - Note: Metaplane uses POST for updates
	resp, err := c.doRequest(ctx, "POST", "/monitors/"+monitorID, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read response body
	responseBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		tflog.Error(ctx, "API returned non-success status", map[string]any{
			"status_code": resp.StatusCode,
			"response":    string(responseBody),
			"monitor_id":  monitorID,
		})
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(responseBody))
	}

	var monitor Monitor
	if err := json.Unmarshal(responseBody, &monitor); err != nil {
		tflog.Error(ctx, "Failed to decode update monitor response", map[string]any{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	tflog.Debug(ctx, "Successfully updated monitor", map[string]any{
		"monitor_id": monitor.ID,
	})

	return &monitor, nil
}

// GetConnections retrieves all connections
func (c *MetaplaneClient) GetConnections(ctx context.Context) ([]Connection, error) {
	tflog.Debug(ctx, "Fetching connections")

	resp, err := c.doRequest(ctx, "GET", "/connections", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		tflog.Error(ctx, "API returned non-200 status", map[string]any{
			"status_code": resp.StatusCode,
		})
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var connections []Connection
	if err := json.NewDecoder(resp.Body).Decode(&connections); err != nil {
		tflog.Error(ctx, "Failed to decode connections response", map[string]any{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	tflog.Debug(ctx, "Successfully fetched connections", map[string]any{
		"count": len(connections),
	})

	return connections, nil
}
