package feedback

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
)

// Client is the feedback service SDK client
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
	tenantID   string
	userID     string
}

// ClientConfig holds configuration for feedback client
type ClientConfig struct {
	BaseURL  string
	Token    string
	TenantID string
	UserID   string
	Timeout  time.Duration
}

// NewClient creates a new feedback service client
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
		userID:   config.UserID,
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

// SetUserID updates the user ID
func (c *Client) SetUserID(userID string) {
	c.userID = userID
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
	if c.userID != "" {
		req.Header.Set("X-User-ID", c.userID)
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
// Feedback
// ======================================

// CreateFeedback creates new feedback
func (c *Client) CreateFeedback(ctx context.Context, req *CreateFeedbackRequest) (*Feedback, error) {
	var resp struct {
		Data Feedback `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/feedback", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetFeedback gets feedback by ID
func (c *Client) GetFeedback(ctx context.Context, id string) (*Feedback, error) {
	var resp struct {
		Data Feedback `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/feedback/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateFeedback updates feedback
func (c *Client) UpdateFeedback(ctx context.Context, id string, req *UpdateFeedbackRequest) (*Feedback, error) {
	var resp struct {
		Data Feedback `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/api/v1/feedback/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteFeedback deletes feedback
func (c *Client) DeleteFeedback(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/feedback/%s", id), nil, nil)
}

// ListFeedback lists feedback with filtering
func (c *Client) ListFeedback(ctx context.Context, filter *FeedbackFilter) (*FeedbackListResponse, error) {
	query := c.buildFeedbackFilterQuery(filter)
	path := "/api/v1/feedback" + query

	var resp FeedbackListResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTrending gets trending feedback
func (c *Client) GetTrending(ctx context.Context, limit int) ([]Feedback, error) {
	path := "/api/v1/feedback/trending"
	if limit > 0 {
		path += fmt.Sprintf("?limit=%d", limit)
	}

	var resp struct {
		Data []Feedback `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetStats gets feedback statistics
func (c *Client) GetStats(ctx context.Context) (*FeedbackStats, error) {
	var resp struct {
		Data FeedbackStats `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/feedback/stats", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Vote votes on feedback
func (c *Client) Vote(ctx context.Context, id string, voteType VoteType) error {
	req := VoteRequest{VoteType: voteType}
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/feedback/%s/vote", id), req, nil)
}

// ======================================
// Categories
// ======================================

// ListCategories lists all categories
func (c *Client) ListCategories(ctx context.Context, activeOnly bool) ([]Category, error) {
	path := "/api/v1/categories"
	if activeOnly {
		path += "?active_only=true"
	}

	var resp struct {
		Data []Category `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetCategory gets a category by ID
func (c *Client) GetCategory(ctx context.Context, id string) (*Category, error) {
	var resp struct {
		Data Category `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/categories/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CreateCategory creates a category (admin)
func (c *Client) CreateCategory(ctx context.Context, req *CreateCategoryRequest) (*Category, error) {
	var resp struct {
		Data Category `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/admin/categories", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateCategory updates a category (admin)
func (c *Client) UpdateCategory(ctx context.Context, id string, req *UpdateCategoryRequest) (*Category, error) {
	var resp struct {
		Data Category `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/api/v1/admin/categories/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteCategory deletes a category (admin)
func (c *Client) DeleteCategory(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/admin/categories/%s", id), nil, nil)
}

// ======================================
// Subscriptions
// ======================================

// ListSubscriptions lists user's subscriptions
func (c *Client) ListSubscriptions(ctx context.Context) ([]Subscription, error) {
	var resp struct {
		Data []Subscription `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/subscriptions", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Subscribe creates a subscription
func (c *Client) Subscribe(ctx context.Context, req *SubscribeRequest) (*Subscription, error) {
	var resp struct {
		Data Subscription `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/subscriptions", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateSubscription updates subscription preferences
func (c *Client) UpdateSubscription(ctx context.Context, id string, req *UpdateSubscriptionRequest) (*Subscription, error) {
	var resp struct {
		Data Subscription `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/api/v1/subscriptions/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Unsubscribe removes a subscription
func (c *Client) Unsubscribe(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/subscriptions/%s", id), nil, nil)
}

// CheckSubscription checks subscription status for a feedback
func (c *Client) CheckSubscription(ctx context.Context, feedbackID string) (*SubscriptionStatus, error) {
	var resp struct {
		Data SubscriptionStatus `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/feedback/%s/subscription", feedbackID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UnsubscribeFromFeedback unsubscribes from a specific feedback
func (c *Client) UnsubscribeFromFeedback(ctx context.Context, feedbackID string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/feedback/%s/subscription", feedbackID), nil, nil)
}

// ======================================
// Admin
// ======================================

// GetPendingFeedback gets pending feedback for moderation
func (c *Client) GetPendingFeedback(ctx context.Context, page, perPage int) (*FeedbackListResponse, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", fmt.Sprintf("%d", page))
	}
	if perPage > 0 {
		params.Set("per_page", fmt.Sprintf("%d", perPage))
	}

	path := "/api/v1/admin/feedback/pending"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var resp FeedbackListResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ApproveFeedback approves feedback
func (c *Client) ApproveFeedback(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/admin/feedback/%s/approve", id), nil, nil)
}

// RejectFeedback rejects feedback
func (c *Client) RejectFeedback(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/admin/feedback/%s/reject", id), nil, nil)
}

// UpdateFeedbackStatus updates feedback status
func (c *Client) UpdateFeedbackStatus(ctx context.Context, id string, status FeedbackStatus) error {
	req := struct {
		Status FeedbackStatus `json:"status"`
	}{Status: status}
	return c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/api/v1/admin/feedback/%s/status", id), req, nil)
}

// AddOfficialResponse adds an official response to feedback
func (c *Client) AddOfficialResponse(ctx context.Context, id, content string) error {
	req := struct {
		Content string `json:"content"`
	}{Content: content}
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/admin/feedback/%s/response", id), req, nil)
}

// GetAdminDashboard gets admin dashboard stats
func (c *Client) GetAdminDashboard(ctx context.Context) (*DashboardStats, error) {
	var resp struct {
		Data DashboardStats `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/admin/dashboard", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ======================================
// Settings
// ======================================

// GetPublicSettings gets public settings
func (c *Client) GetPublicSettings(ctx context.Context) (map[string]interface{}, error) {
	var resp struct {
		Data map[string]interface{} `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/settings", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetAllSettings gets all settings (admin)
func (c *Client) GetAllSettings(ctx context.Context) ([]Setting, error) {
	var resp struct {
		Data []Setting `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/admin/settings", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// UpdateSetting updates a setting (admin)
func (c *Client) UpdateSetting(ctx context.Context, req *UpdateSettingRequest) (*Setting, error) {
	var resp struct {
		Data Setting `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPut, "/api/v1/admin/settings", req, &resp); err != nil {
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

func (c *Client) buildFeedbackFilterQuery(filter *FeedbackFilter) string {
	if filter == nil {
		return ""
	}

	params := url.Values{}
	if filter.Status != "" {
		params.Set("status", string(filter.Status))
	}
	if filter.CategoryID != "" {
		params.Set("category_id", filter.CategoryID)
	}
	if filter.AuthorID != "" {
		params.Set("author_id", filter.AuthorID)
	}
	if len(filter.Tags) > 0 {
		params.Set("tags", strings.Join(filter.Tags, ","))
	}
	if filter.Search != "" {
		params.Set("search", filter.Search)
	}
	if filter.SortBy != "" {
		params.Set("sort_by", filter.SortBy)
	}
	if filter.SortOrder != "" {
		params.Set("sort_order", filter.SortOrder)
	}
	if filter.Page > 0 {
		params.Set("page", fmt.Sprintf("%d", filter.Page))
	}
	if filter.PerPage > 0 {
		params.Set("per_page", fmt.Sprintf("%d", filter.PerPage))
	}

	if len(params) == 0 {
		return ""
	}
	return "?" + params.Encode()
}
