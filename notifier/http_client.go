package notifier

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/minisource/go-common/httpclient"
	"github.com/minisource/go-common/logging"
	"github.com/minisource/go-sdk/auth"
)

// ─── Notifier HTTP Client (OAuth2-enabled) ─────────────────

// HTTPClient provides an HTTP client for the Notifier service with OAuth2 support.
type HTTPClient struct {
	baseURL     string
	httpClient  *httpclient.Client
	oauth2Src   *auth.OAuth2TokenSource
	logger      logging.Logger
}

// HTTPConfig holds configuration for the HTTP-based notifier client.
type HTTPConfig struct {
	// BaseURL is the Notifier service URL (e.g., "http://notifier:9002").
	BaseURL string

	// OAuth2Source is the OAuth2 token source for service-to-service auth.
	// If nil, requests are sent without Authorization header.
	OAuth2Source *auth.OAuth2TokenSource

	// Timeout for HTTP requests.
	Timeout time.Duration

	// Logger for debug/info logging.
	Logger logging.Logger
}

// NewHTTPClient creates a new HTTP-based notifier client.
func NewHTTPClient(cfg HTTPConfig) *HTTPClient {
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.Logger == nil {
		cfg.Logger = logging.NewLogger(&logging.LoggerConfig{
			Level:  "info",
			Logger: "zap",
		})
	}

	var oauth2Src *auth.OAuth2TokenSource
	if cfg.OAuth2Source != nil {
		oauth2Src = cfg.OAuth2Source
	}

	return &HTTPClient{
		baseURL:   cfg.BaseURL,
		httpClient: httpclient.NewClient(httpclient.Config{
			BaseURL:     cfg.BaseURL,
			ServiceName: "notifier-service",
			Timeout:     cfg.Timeout,
			Logger:      cfg.Logger,
		}),
		oauth2Src: oauth2Src,
		logger:    cfg.Logger,
	}
}

// ─── Request / Response DTOs ───────────────────────────────

// SendNotificationRequest is a request to send a notification.
type SendNotificationRequest struct {
	RecipientUserID string         `json:"recipientUserId"`
	Channel         string         `json:"channel"` // push, email, sms, local
	TemplateKey     string         `json:"templateKey,omitempty"`
	Data            map[string]any `json:"data,omitempty"`
	IdempotencyKey  string         `json:"idempotencyKey,omitempty"`

	// Tenant context — required for tenant-scoped notifications.
	// nil means global/system notification.
	TenantID *string `json:"tenantId,omitempty"`

	// ApplicationCode identifies the calling service/application.
	ApplicationCode string `json:"applicationCode,omitempty"`
}

// SendNotificationResponse is the response from sending a notification.
type SendNotificationResponse struct {
	Success        bool   `json:"success"`
	NotificationID string `json:"notificationId,omitempty"`
	Message        string `json:"message,omitempty"`
}

// ─── Methods ───────────────────────────────────────────────

// SendNotification sends a notification via the Notifier HTTP API.
// Uses OAuth2 Bearer token if configured.
func (c *HTTPClient) SendNotification(ctx context.Context, req *SendNotificationRequest) (*SendNotificationResponse, error) {
	headers := map[string]string{
		"Content-Type": "application/json",
	}

	// Add OAuth2 Bearer token if configured
	if c.oauth2Src != nil {
		token, err := c.oauth2Src.GetToken(ctx)
		if err != nil {
			return nil, fmt.Errorf("notifier: failed to obtain OAuth2 token: %w", err)
		}
		headers["Authorization"] = "Bearer "+token
	}

	// Propagate tenant context
	if req.TenantID != nil && *req.TenantID != "" {
		headers["X-Tenant-Id"] = *req.TenantID
	}
	if req.ApplicationCode != "" {
		headers["X-Application-Code"] = req.ApplicationCode
	}

	// Propagate request ID from context if available
	if reqID, ok := ctx.Value("requestId").(string); ok && reqID != "" {
		headers["X-Request-ID"] = reqID
	}

	c.logger.Info(logging.General, logging.ExternalService, "Sending notification via Notifier", map[logging.ExtraKey]interface{}{
		"channel":    req.Channel,
		"template":   req.TemplateKey,
		"recipient":  req.RecipientUserID,
		"idempotency": req.IdempotencyKey,
	})

	resp, err := c.httpClient.Post(ctx, "/v1/notifications/send", req, headers)
	if err != nil {
		c.logger.Error(logging.General, logging.ExternalService, "Notifier request failed", map[logging.ExtraKey]interface{}{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("notifier: send notification failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("notifier: unexpected status %d: %s", resp.StatusCode, string(resp.Body))
	}

	var result SendNotificationResponse
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		return nil, fmt.Errorf("notifier: failed to decode response: %w", err)
	}

	return &result, nil
}

// IsHealthy checks if the Notifier service is healthy.
func (c *HTTPClient) IsHealthy(ctx context.Context) bool {
	resp, err := c.httpClient.Get(ctx, "/health", nil)
	if err != nil {
		return false
	}
	return resp.StatusCode == http.StatusOK
}
