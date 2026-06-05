package comment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/minisource/go-common/httpclient"
	"github.com/minisource/go-common/logging"
)

// Client is the comment service client
type Client struct {
	httpClient *httpclient.Client
	authToken  string
	getToken   func(ctx context.Context) (string, error)
	logger     logging.Logger
}

// ClientConfig holds configuration for comment client
type ClientConfig struct {
	// BaseURL is the comment service URL (e.g., "http://comment:5010")
	BaseURL string
	// Timeout is the HTTP client timeout
	Timeout time.Duration
	// Logger for debug logging
	Logger logging.Logger
	// GetToken is a function to get auth token (from auth client)
	GetToken func(ctx context.Context) (string, error)
	// RetryConfig for customizing retry behavior
	RetryConfig *httpclient.RetryConfig
}

// NewClient creates a new comment client
func NewClient(config ClientConfig) *Client {
	if config.Timeout == 0 {
		config.Timeout = 10 * time.Second
	}

	if config.Logger == nil {
		config.Logger = logging.NewLogger(&logging.LoggerConfig{
			Level:  "info",
			Logger: "zap",
		})
	}

	retryConfig := httpclient.DefaultRetryConfig()
	if config.RetryConfig != nil {
		retryConfig = *config.RetryConfig
	}

	httpClient := httpclient.NewClient(httpclient.Config{
		BaseURL:     config.BaseURL,
		ServiceName: "comment-service",
		Timeout:     config.Timeout,
		RetryConfig: retryConfig,
		Logger:      config.Logger,
	})

	return &Client{
		httpClient: httpClient,
		getToken:   config.GetToken,
		logger:     config.Logger,
	}
}

type apiResponse[T any] struct {
	Success bool `json:"success"`
	Data    T    `json:"data"`
}

func decodeAPIResponse[T any](resp *httpclient.Response, okCodes ...int) (T, error) {
	var zero T
	if len(okCodes) == 0 {
		okCodes = []int{http.StatusOK}
	}
	ok := false
	for _, code := range okCodes {
		if resp.StatusCode == code {
			ok = true
			break
		}
	}
	if !ok {
		return zero, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(resp.Body))
	}
	var wrapped apiResponse[T]
	if err := json.Unmarshal(resp.Body, &wrapped); err == nil && wrapped.Success {
		return wrapped.Data, nil
	}
	var direct T
	if err := json.Unmarshal(resp.Body, &direct); err != nil {
		return zero, fmt.Errorf("failed to parse response: %w", err)
	}
	return direct, nil
}

// getAuthHeaders returns headers with authorization token
func (c *Client) getAuthHeaders(ctx context.Context) (map[string]string, error) {
	headers := make(map[string]string)
	if c.getToken != nil {
		token, err := c.getToken(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get auth token: %w", err)
		}
		headers["Authorization"] = "Bearer " + token
	}
	return headers, nil
}

// Create creates a new comment
func (c *Client) Create(ctx context.Context, req CreateCommentRequest) (*Comment, error) {
	headers, err := c.getAuthHeaders(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Post(ctx, "/api/v1/comments", req, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	comment, err := decodeAPIResponse[Comment](resp, http.StatusOK, http.StatusCreated)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}
	return &comment, nil
}

// Get gets a comment by ID
func (c *Client) Get(ctx context.Context, id string) (*Comment, error) {
	headers, err := c.getAuthHeaders(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Get(ctx, "/api/v1/comments/"+id, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrCommentNotFound
	}

	comment, err := decodeAPIResponse[Comment](resp, http.StatusOK)
	if err != nil {
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}
	return &comment, nil
}

// Update updates a comment
func (c *Client) Update(ctx context.Context, id string, req UpdateCommentRequest) (*Comment, error) {
	headers, err := c.getAuthHeaders(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Put(ctx, "/api/v1/comments/"+id, req, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrCommentNotFound
	}

	if resp.StatusCode == http.StatusForbidden {
		return nil, ErrUnauthorized
	}

	comment, err := decodeAPIResponse[Comment](resp, http.StatusOK)
	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}
	return &comment, nil
}

// Delete deletes a comment
func (c *Client) Delete(ctx context.Context, id string) error {
	headers, err := c.getAuthHeaders(ctx)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Delete(ctx, "/api/v1/comments/"+id, headers)
	if err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return ErrCommentNotFound
	}

	if resp.StatusCode == http.StatusForbidden {
		return ErrUnauthorized
	}

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to delete comment: %s", string(resp.Body))
	}

	return nil
}

// List lists comments with filters
func (c *Client) List(ctx context.Context, req ListCommentsRequest) (*ListCommentsResponse, error) {
	headers, err := c.getAuthHeaders(ctx)
	if err != nil {
		return nil, err
	}

	// Build query params
	params := req.ToQueryParams()

	resp, err := c.httpClient.Get(ctx, "/api/v1/comments?"+params, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}

	response, err := decodeAPIResponse[ListCommentsResponse](resp, http.StatusOK)
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}
	return &response, nil
}

// GetReplies gets replies to a comment
func (c *Client) GetReplies(ctx context.Context, parentID string, page, pageSize int) (*RepliesResponse, error) {
	headers, err := c.getAuthHeaders(ctx)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("/api/v1/comments/%s/replies?page=%d&page_size=%d", parentID, page, pageSize)
	resp, err := c.httpClient.Get(ctx, url, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to get replies: %w", err)
	}

	response, err := decodeAPIResponse[RepliesResponse](resp, http.StatusOK)
	if err != nil {
		return nil, fmt.Errorf("failed to get replies: %w", err)
	}
	return &response, nil
}

// GetStats gets comment statistics for a resource
func (c *Client) GetStats(ctx context.Context, tenantID, resourceType, resourceID string) (*CommentStats, error) {
	headers, err := c.getAuthHeaders(ctx)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("/api/v1/comments/stats?tenant_id=%s&resource_type=%s&resource_id=%s", tenantID, resourceType, resourceID)
	resp, err := c.httpClient.Get(ctx, url, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	stats, err := decodeAPIResponse[CommentStats](resp, http.StatusOK)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}
	return &stats, nil
}

// AddReaction adds a reaction to a comment
func (c *Client) AddReaction(ctx context.Context, commentID string, reactionType ReactionType) error {
	headers, err := c.getAuthHeaders(ctx)
	if err != nil {
		return err
	}

	body := map[string]string{"type": string(reactionType)}
	resp, err := c.httpClient.Post(ctx, "/api/v1/comments/"+commentID+"/reactions", body, headers)
	if err != nil {
		return fmt.Errorf("failed to add reaction: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to add reaction: %s", string(resp.Body))
	}

	return nil
}

// RemoveReaction removes a reaction from a comment
func (c *Client) RemoveReaction(ctx context.Context, commentID string) error {
	headers, err := c.getAuthHeaders(ctx)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Delete(ctx, "/api/v1/comments/"+commentID+"/reactions", headers)
	if err != nil {
		return fmt.Errorf("failed to remove reaction: %w", err)
	}

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to remove reaction: %s", string(resp.Body))
	}

	return nil
}
