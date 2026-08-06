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

// ─── Notifier HTTP Client (OAuth2 / service-token enabled) ──

// TokenProvider supplies a bearer token for service-to-service requests.
// auth.Client and auth.OAuth2TokenSource both implement GetToken(ctx) (string, error).
type TokenProvider interface {
	GetToken(ctx context.Context) (string, error)
}

// HTTPClient provides an HTTP client for the Notifier service with
// service-to-service authentication support.
type HTTPClient struct {
	baseURL      string
	httpClient   *httpclient.Client
	tokenProvider TokenProvider
	sendPath     string
	logger       logging.Logger
}

// HTTPConfig holds configuration for the HTTP-based notifier client.
type HTTPConfig struct {
	// BaseURL is the Notifier service URL (e.g., "http://notifier:9002").
	BaseURL string

	// TokenProvider supplies the service bearer token used in the
	// Authorization header. auth.Client (recommended, matches the real
	// MiniSource Auth /v1/service/auth JSON contract) and
	// auth.OAuth2TokenSource both implement TokenProvider.
	// Takes precedence over OAuth2Source when both are set.
	TokenProvider TokenProvider

	// OAuth2Source is the legacy OAuth2 token source for service-to-service auth.
	// Kept for backward compatibility. Prefer TokenProvider.
	OAuth2Source *auth.OAuth2TokenSource

	// SendPath is the Notifier endpoint used by SendNotification.
	// Default: "/v1/notifications/send" (user-JWT protected route).
	// For service-to-service calls use "/v1/service/notifications/send"
	// (service token + "notifications:send" scope).
	SendPath string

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

	provider := cfg.TokenProvider
	if provider == nil && cfg.OAuth2Source != nil {
		provider = cfg.OAuth2Source
	}

	return &HTTPClient{
		baseURL:       cfg.BaseURL,
		httpClient:    httpclient.NewClient(httpclient.Config{
			BaseURL:     cfg.BaseURL,
			ServiceName: "notifier-service",
			Timeout:     cfg.Timeout,
			Logger:      cfg.Logger,
		}),
		tokenProvider: provider,
		sendPath:      cfg.SendPath,
		logger:        cfg.Logger,
	}
}

// ─── Request / Response DTOs ───────────────────────────────

// SendNotificationRequest is a request to send a notification.
//
// The serialized JSON mirrors the Notifier CreateNotificationRequest contract:
// UserID/Channel/Type/Body/Subject/Priority/Metadata/TemplateKey map directly
// to the Notifier DTO fields. RecipientUserID/Data are legacy fields kept for
// backward compatibility with existing SDK consumers.
type SendNotificationRequest struct {
	// RecipientUserID is kept only for backward compatibility with existing SDK
	// consumers. NOTE: the real Notifier CreateNotificationRequest has no
	// "recipientUserId" field, so it is silently ignored — prefer UserID
	// (maps to the Notifier "userId" field).
	RecipientUserID string `json:"recipientUserId,omitempty"`
	// UserID is the recipient user ID (Notifier "userId").
	UserID string `json:"userId,omitempty"`
	// Channel is the notification channel (push, email, sms, in_app, webhook).
	Channel string `json:"channel,omitempty"`
	// Type is a backward-compatible alias for Channel (Notifier "type").
	Type string `json:"type,omitempty"`
	// TemplateKey selects a Notifier template instead of inline content.
	TemplateKey string `json:"templateKey,omitempty"`
	// Body is the notification body.
	Body string `json:"body,omitempty"`
	// Subject is the notification subject/title.
	Subject string `json:"subject,omitempty"`
	// Priority defaults to "normal" on the Notifier side.
	Priority string `json:"priority,omitempty"`
	// Data is a legacy payload bag (Notifier ignores a top-level "data"
	// field) — prefer Metadata, which maps to the Notifier "metadata" field.
	Data map[string]any `json:"data,omitempty"`
	// Metadata carries arbitrary structured payload (Notifier "metadata").
	Metadata map[string]any `json:"metadata,omitempty"`
	// IdempotencyKey deduplicates sends on the Notifier side.
	IdempotencyKey string `json:"idempotencyKey,omitempty"`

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
// Uses a service bearer token if a TokenProvider is configured.
func (c *HTTPClient) SendNotification(ctx context.Context, req *SendNotificationRequest) (*SendNotificationResponse, error) {
	headers := map[string]string{
		"Content-Type": "application/json",
	}

	// Add service bearer token if a provider is configured
	if c.tokenProvider != nil {
		token, err := c.tokenProvider.GetToken(ctx)
		if err != nil {
			return nil, fmt.Errorf("notifier: failed to obtain service token: %w", err)
		}
		headers["Authorization"] = "Bearer " + token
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
		"channel":     req.Channel,
		"template":    req.TemplateKey,
		"recipient":   req.RecipientUserID,
		"userId":      req.UserID,
		"idempotency": req.IdempotencyKey,
	})

	sendPath := c.sendPath
	if sendPath == "" {
		sendPath = "/v1/notifications/send"
	}

	resp, err := c.httpClient.Post(ctx, sendPath, req, headers)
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
