package log

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Client is the log service SDK client
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
	tenantID   string
}

// ClientConfig holds configuration for log client
type ClientConfig struct {
	BaseURL  string
	Token    string
	TenantID string
	Timeout  time.Duration
}

// NewClient creates a new log service client
func NewClient(config ClientConfig) *Client {
	timeout := config.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &Client{
		baseURL: strings.TrimSuffix(config.BaseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
		token:    config.Token,
		tenantID: config.TenantID,
	}
}

// SetToken updates the authentication token
func (c *Client) SetToken(token string) {
	c.token = token
}

// SetTenantID updates the tenant ID
func (c *Client) SetTenantID(tenantID string) {
	c.tenantID = tenantID
}

// doRequest performs an HTTP request with auth headers
func (c *Client) doRequest(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Response, error) {
	reqURL := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, reqURL, body)
	if err != nil {
		return nil, err
	}

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.tenantID != "" {
		req.Header.Set("X-Tenant-ID", c.tenantID)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return c.httpClient.Do(req)
}

// doJSON performs a JSON request and decodes the response
func (c *Client) doJSON(ctx context.Context, method, path string, reqBody, respBody interface{}) error {
	var body io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}
		body = bytes.NewReader(data)
	}

	resp, err := c.doRequest(ctx, method, path, body, "application/json")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return c.parseError(resp)
	}

	if respBody != nil {
		if err := json.NewDecoder(resp.Body).Decode(respBody); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// parseError parses an error response
func (c *Client) parseError(resp *http.Response) error {
	var errResp struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return fmt.Errorf("request failed with status %d", resp.StatusCode)
	}
	if errResp.Message != "" {
		return fmt.Errorf("%s: %s", errResp.Error, errResp.Message)
	}
	return fmt.Errorf("%s", errResp.Error)
}

// ======================================
// Log Ingestion
// ======================================

// Ingest sends a single log entry
func (c *Client) Ingest(ctx context.Context, entry *LogEntry) error {
	return c.doJSON(ctx, http.MethodPost, "/api/v1/logs", entry, nil)
}

// IngestBatch sends multiple log entries
func (c *Client) IngestBatch(ctx context.Context, entries []LogEntry) error {
	batch := LogBatch{Entries: entries}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/logs/batch", batch, nil)
}

// ======================================
// Log Querying
// ======================================

// List retrieves logs with pagination and filters
func (c *Client) List(ctx context.Context, filter *LogFilter) (*LogQueryResult, error) {
	query := c.buildFilterQuery(filter)
	path := "/api/v1/logs" + query

	var result LogQueryResult
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Query performs an advanced log query with filters
func (c *Client) Query(ctx context.Context, filter *LogFilter) (*LogQueryResult, error) {
	var result LogQueryResult
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/logs/query", filter, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a single log entry by ID
func (c *Client) Get(ctx context.Context, id uuid.UUID) (*LogEntry, error) {
	var entry LogEntry
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/logs/%s", id), nil, &entry); err != nil {
		return nil, err
	}
	return &entry, nil
}

// GetByTraceID retrieves all logs for a distributed trace
func (c *Client) GetByTraceID(ctx context.Context, traceID string) ([]LogEntry, error) {
	var entries []LogEntry
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/logs/trace/%s", traceID), nil, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// GetByRequestID retrieves all logs for a specific request
func (c *Client) GetByRequestID(ctx context.Context, requestID string) ([]LogEntry, error) {
	var entries []LogEntry
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/logs/request/%s", requestID), nil, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// ======================================
// Statistics & Aggregation
// ======================================

// GetStats retrieves aggregated log statistics
func (c *Client) GetStats(ctx context.Context, start, end *time.Time) (*LogStats, error) {
	query := ""
	if start != nil || end != nil {
		params := url.Values{}
		if start != nil {
			params.Set("start", start.Format(time.RFC3339))
		}
		if end != nil {
			params.Set("end", end.Format(time.RFC3339))
		}
		query = "?" + params.Encode()
	}

	var stats LogStats
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/logs/stats"+query, nil, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

// GetAggregations retrieves time-bucketed log aggregations
func (c *Client) GetAggregations(ctx context.Context, req *AggregationRequest) ([]LogAggregation, error) {
	var result []LogAggregation
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/logs/aggregate", req, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListServices lists all services that have logged
func (c *Client) ListServices(ctx context.Context) ([]string, error) {
	var services []string
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/logs/services", nil, &services); err != nil {
		return nil, err
	}
	return services, nil
}

// GetStorageStats retrieves storage usage statistics
func (c *Client) GetStorageStats(ctx context.Context) (*StorageStats, error) {
	var stats StorageStats
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/logs/storage", nil, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

// ======================================
// Retention Policies
// ======================================

// ListRetentionPolicies lists all retention policies
func (c *Client) ListRetentionPolicies(ctx context.Context) ([]LogRetention, error) {
	var policies []LogRetention
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/retention", nil, &policies); err != nil {
		return nil, err
	}
	return policies, nil
}

// CreateRetentionPolicy creates a new retention policy
func (c *Client) CreateRetentionPolicy(ctx context.Context, policy *LogRetention) (*LogRetention, error) {
	var created LogRetention
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/retention", policy, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// GetRetentionPolicy gets retention policy for a tenant
func (c *Client) GetRetentionPolicy(ctx context.Context, tenantID uuid.UUID) (*LogRetention, error) {
	var policy LogRetention
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/retention/%s", tenantID), nil, &policy); err != nil {
		return nil, err
	}
	return &policy, nil
}

// UpdateRetentionPolicy updates a retention policy
func (c *Client) UpdateRetentionPolicy(ctx context.Context, id uuid.UUID, policy *LogRetention) (*LogRetention, error) {
	var updated LogRetention
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/api/v1/retention/%s", id), policy, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteRetentionPolicy deletes a retention policy
func (c *Client) DeleteRetentionPolicy(ctx context.Context, id uuid.UUID) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/retention/%s", id), nil, nil)
}

// ======================================
// Alerts
// ======================================

// ListAlerts lists all alerts for tenant
func (c *Client) ListAlerts(ctx context.Context) ([]LogAlert, error) {
	var alerts []LogAlert
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/alerts", nil, &alerts); err != nil {
		return nil, err
	}
	return alerts, nil
}

// CreateAlert creates a new alert rule
func (c *Client) CreateAlert(ctx context.Context, alert *LogAlert) (*LogAlert, error) {
	var created LogAlert
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/alerts", alert, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// GetAlert gets an alert by ID
func (c *Client) GetAlert(ctx context.Context, id uuid.UUID) (*LogAlert, error) {
	var alert LogAlert
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/alerts/%s", id), nil, &alert); err != nil {
		return nil, err
	}
	return &alert, nil
}

// UpdateAlert updates an alert
func (c *Client) UpdateAlert(ctx context.Context, id uuid.UUID, alert *LogAlert) (*LogAlert, error) {
	var updated LogAlert
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/api/v1/alerts/%s", id), alert, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteAlert deletes an alert
func (c *Client) DeleteAlert(ctx context.Context, id uuid.UUID) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/alerts/%s", id), nil, nil)
}

// EnableAlert enables an alert
func (c *Client) EnableAlert(ctx context.Context, id uuid.UUID) error {
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/alerts/%s/enable", id), nil, nil)
}

// DisableAlert disables an alert
func (c *Client) DisableAlert(ctx context.Context, id uuid.UUID) error {
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/alerts/%s/disable", id), nil, nil)
}

// ======================================
// Helpers
// ======================================

// buildFilterQuery builds query string from filter
func (c *Client) buildFilterQuery(filter *LogFilter) string {
	if filter == nil {
		return ""
	}

	params := url.Values{}
	if filter.ServiceName != "" {
		params.Set("service_name", filter.ServiceName)
	}
	if filter.Level != "" {
		params.Set("level", string(filter.Level))
	}
	if filter.MinLevel != "" {
		params.Set("min_level", string(filter.MinLevel))
	}
	if filter.StartTime != nil {
		params.Set("start_time", filter.StartTime.Format(time.RFC3339))
	}
	if filter.EndTime != nil {
		params.Set("end_time", filter.EndTime.Format(time.RFC3339))
	}
	if filter.TraceID != "" {
		params.Set("trace_id", filter.TraceID)
	}
	if filter.RequestID != "" {
		params.Set("request_id", filter.RequestID)
	}
	if filter.Search != "" {
		params.Set("search", filter.Search)
	}
	if filter.Environment != "" {
		params.Set("environment", filter.Environment)
	}
	if filter.Page > 0 {
		params.Set("page", fmt.Sprintf("%d", filter.Page))
	}
	if filter.PageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", filter.PageSize))
	}

	if len(params) == 0 {
		return ""
	}
	return "?" + params.Encode()
}

// Health checks the service health
func (c *Client) Health(ctx context.Context) error {
	resp, err := c.doRequest(ctx, http.MethodGet, "/health", nil, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed with status %d", resp.StatusCode)
	}
	return nil
}
