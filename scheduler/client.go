package scheduler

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

// Client is the scheduler service SDK client
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
	tenantID   string
}

// ClientConfig holds configuration for scheduler client
type ClientConfig struct {
	BaseURL  string
	Token    string
	TenantID string
	Timeout  time.Duration
}

// NewClient creates a new scheduler service client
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
		Success bool `json:"success"`
		Error   struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return fmt.Errorf("request failed with status %d", resp.StatusCode)
	}
	if errResp.Error.Message != "" {
		return fmt.Errorf("%s: %s", errResp.Error.Code, errResp.Error.Message)
	}
	return fmt.Errorf("request failed with status %d", resp.StatusCode)
}

// ======================================
// Jobs
// ======================================

// CreateJob creates a new job
func (c *Client) CreateJob(ctx context.Context, job *CreateJobRequest) (*Job, error) {
	var resp struct {
		Data Job `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/jobs", job, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetJob gets a job by ID
func (c *Client) GetJob(ctx context.Context, id uuid.UUID) (*Job, error) {
	var resp struct {
		Data Job `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/jobs/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateJob updates a job
func (c *Client) UpdateJob(ctx context.Context, id uuid.UUID, job *UpdateJobRequest) (*Job, error) {
	var resp struct {
		Data Job `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/api/v1/jobs/%s", id), job, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteJob soft-deletes a job
func (c *Client) DeleteJob(ctx context.Context, id uuid.UUID) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/jobs/%s", id), nil, nil)
}

// ListJobs lists jobs with filtering
func (c *Client) ListJobs(ctx context.Context, filter *JobFilter) (*JobListResponse, error) {
	query := c.buildJobFilterQuery(filter)
	path := "/api/v1/jobs" + query

	var resp JobListResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetJobStats gets job statistics
func (c *Client) GetJobStats(ctx context.Context) (*JobStats, error) {
	var resp struct {
		Data JobStats `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/jobs/stats", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// TriggerJob manually triggers a job
func (c *Client) TriggerJob(ctx context.Context, id uuid.UUID) (*JobExecution, error) {
	var resp struct {
		Data JobExecution `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/jobs/%s/trigger", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// PauseJob pauses a job
func (c *Client) PauseJob(ctx context.Context, id uuid.UUID) (*Job, error) {
	var resp struct {
		Data Job `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/jobs/%s/pause", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ResumeJob resumes a paused job
func (c *Client) ResumeJob(ctx context.Context, id uuid.UUID) (*Job, error) {
	var resp struct {
		Data Job `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/jobs/%s/resume", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetJobExecutions lists executions for a job
func (c *Client) GetJobExecutions(ctx context.Context, jobID uuid.UUID, filter *ExecutionFilter) (*ExecutionListResponse, error) {
	query := c.buildExecutionFilterQuery(filter)
	path := fmt.Sprintf("/api/v1/jobs/%s/executions%s", jobID, query)

	var resp ExecutionListResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetJobHistory gets job execution history
func (c *Client) GetJobHistory(ctx context.Context, jobID uuid.UUID) ([]JobHistory, error) {
	var resp struct {
		Data []JobHistory `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/jobs/%s/history", jobID), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// ======================================
// Executions
// ======================================

// ListExecutions lists executions with filtering
func (c *Client) ListExecutions(ctx context.Context, filter *ExecutionFilter) (*ExecutionListResponse, error) {
	query := c.buildExecutionFilterQuery(filter)
	path := "/api/v1/executions" + query

	var resp ExecutionListResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetExecution gets an execution by ID
func (c *Client) GetExecution(ctx context.Context, id uuid.UUID) (*JobExecution, error) {
	var resp struct {
		Data JobExecution `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/executions/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetExecutionStats gets execution statistics
func (c *Client) GetExecutionStats(ctx context.Context) (*ExecutionStats, error) {
	var resp struct {
		Data ExecutionStats `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/executions/stats", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CancelExecution cancels a pending/running execution
func (c *Client) CancelExecution(ctx context.Context, id uuid.UUID) error {
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/executions/%s/cancel", id), nil, nil)
}

// ======================================
// History
// ======================================

// GetHistory gets history by date range
func (c *Client) GetHistory(ctx context.Context, startDate, endDate string) ([]JobHistory, error) {
	params := url.Values{}
	params.Set("start_date", startDate)
	params.Set("end_date", endDate)

	var resp struct {
		Data []JobHistory `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/history?"+params.Encode(), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetAggregatedStats gets aggregated history statistics
func (c *Client) GetAggregatedStats(ctx context.Context, jobID *uuid.UUID, startDate, endDate string) (*AggregatedHistoryStats, error) {
	params := url.Values{}
	if jobID != nil {
		params.Set("job_id", jobID.String())
	}
	if startDate != "" {
		params.Set("start_date", startDate)
	}
	if endDate != "" {
		params.Set("end_date", endDate)
	}

	var resp struct {
		Data AggregatedHistoryStats `json:"data"`
	}
	path := "/api/v1/history/aggregated"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ======================================
// Health
// ======================================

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

// ======================================
// Helpers
// ======================================

func (c *Client) buildJobFilterQuery(filter *JobFilter) string {
	if filter == nil {
		return ""
	}

	params := url.Values{}
	if filter.Status != "" {
		params.Set("status", string(filter.Status))
	}
	if filter.Type != "" {
		params.Set("type", string(filter.Type))
	}
	if filter.Name != "" {
		params.Set("name", filter.Name)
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

func (c *Client) buildExecutionFilterQuery(filter *ExecutionFilter) string {
	if filter == nil {
		return ""
	}

	params := url.Values{}
	if filter.JobID != nil {
		params.Set("job_id", filter.JobID.String())
	}
	if filter.Status != "" {
		params.Set("status", string(filter.Status))
	}
	if filter.StartTime != nil {
		params.Set("start_time", filter.StartTime.Format(time.RFC3339))
	}
	if filter.EndTime != nil {
		params.Set("end_time", filter.EndTime.Format(time.RFC3339))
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
