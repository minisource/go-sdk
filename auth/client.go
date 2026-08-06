package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/minisource/go-common/httpclient"
	"github.com/minisource/go-common/logging"
)

// Client is the auth service client for service-to-service authentication
type Client struct {
	baseURL      string
	clientID     string
	clientSecret string
	httpClient   *httpclient.Client
	token        *ServiceToken
	tokenMu      sync.RWMutex
	autoRefresh  bool
	logger       logging.Logger
}

// ServiceToken represents the cached service token
type ServiceToken struct {
	AccessToken string
	ExpiresAt   time.Time
}

// ClientConfig holds configuration for auth client
type ClientConfig struct {
	// BaseURL is the auth service URL (e.g., "http://auth:8080")
	BaseURL string
	// ClientID is the service client ID
	ClientID string
	// ClientSecret is the service client secret
	ClientSecret string
	// Timeout is the HTTP client timeout
	Timeout time.Duration
	// AutoRefresh enables automatic token refresh
	AutoRefresh bool
	// Logger for debug logging
	Logger logging.Logger
	// RetryConfig for customizing retry behavior
	RetryConfig *httpclient.RetryConfig
}

// NewClient creates a new auth client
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
		ServiceName: "auth-service",
		Timeout:     config.Timeout,
		RetryConfig: retryConfig,
		Logger:      config.Logger,
	})

	return &Client{
		baseURL:      config.BaseURL,
		clientID:     config.ClientID,
		clientSecret: config.ClientSecret,
		httpClient:   httpClient,
		autoRefresh:  config.AutoRefresh,
		logger:       config.Logger,
	}
}

// ServiceAuthResponse represents authentication response
type ServiceAuthResponse struct {
	AccessToken string `json:"accessToken"`
	ExpiresIn   int    `json:"expiresIn"`
	TokenType   string `json:"tokenType"`
}

// ErrUserNotFound is returned when the requested user does not exist in the
// Auth service directory.
var ErrUserNotFound = errors.New("auth: user not found")

// UserInfo is a safe subset of the Auth service's admin user DTO (the JSON
// payload of GET /v1/admin/users/{id}). Sensitive fields (password hashes,
// OTP, tokens, 2FA secrets) are never exposed by the Auth service and are
// intentionally absent here.
type UserInfo struct {
	ID            string     `json:"id"`
	TenantID      string     `json:"tenantId,omitempty"`
	Email         string     `json:"email"`
	Phone         string     `json:"phone,omitempty"`
	Username      string     `json:"username"`
	FirstName     string     `json:"firstName"`
	LastName      string     `json:"lastName"`
	Avatar        string     `json:"avatar,omitempty"`
	EmailVerified bool       `json:"emailVerified"`
	PhoneVerified bool       `json:"phoneVerified"`
	IsActive      bool       `json:"isActive"`
	IsSuperAdmin  bool       `json:"isSuperAdmin"`
	Roles         []RoleInfo `json:"roles"`
}

// RoleInfo is a safe subset of the Auth service's role DTO.
type RoleInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName,omitempty"`
	Description string `json:"description,omitempty"`
}

// getUserOptions holds optional GetUser request settings.
type getUserOptions struct {
	tenantID string
}

// GetUserOption configures an optional GetUser request behavior.
type GetUserOption func(*getUserOptions)

// WithTenantID sets the X-Tenant-Id header forwarded to the Auth service,
// scoping the lookup to the caller's tenant context.
func WithTenantID(tenantID string) GetUserOption {
	return func(o *getUserOptions) { o.tenantID = tenantID }
}

// TokenValidationResponse represents token validation response
type TokenValidationResponse struct {
	Valid       bool     `json:"valid"`
	ClientID    string   `json:"clientId"`
	ServiceName string   `json:"serviceName"`
	UserID      string   `json:"userId"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	Scopes      []string `json:"scopes"`
	ExpiresAt   int64    `json:"expiresAt"`
	TokenType   string   `json:"tokenType"`
}

// Authenticate authenticates the service and returns a token
func (c *Client) Authenticate(ctx context.Context) (*ServiceAuthResponse, error) {
	body := map[string]string{
		"clientId":     c.clientID,
		"clientSecret": c.clientSecret,
	}

	resp, err := c.httpClient.Post(ctx, "/api/v1/service/auth", body, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to authenticate: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("authentication failed: %s", string(resp.Body))
	}

	var authResp ServiceAuthResponse
	if err := resp.DecodeJSON(&authResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Cache token
	c.tokenMu.Lock()
	c.token = &ServiceToken{
		AccessToken: authResp.AccessToken,
		ExpiresAt:   time.Now().Add(time.Duration(authResp.ExpiresIn) * time.Second).Add(-1 * time.Minute), // 1 min buffer
	}
	c.tokenMu.Unlock()

	c.logger.Debug(logging.General, logging.ExternalService, "Service authenticated successfully", map[logging.ExtraKey]interface{}{
		"clientId":  c.clientID,
		"expiresIn": authResp.ExpiresIn,
	})

	return &authResp, nil
}

// GetToken returns a valid token, refreshing if necessary
func (c *Client) GetToken(ctx context.Context) (string, error) {
	c.tokenMu.RLock()
	token := c.token
	c.tokenMu.RUnlock()

	// Check if token is valid
	if token != nil && time.Now().Before(token.ExpiresAt) {
		return token.AccessToken, nil
	}

	// Refresh token
	authResp, err := c.Authenticate(ctx)
	if err != nil {
		return "", err
	}

	return authResp.AccessToken, nil
}

// ValidateToken validates a token with the auth service
func (c *Client) ValidateToken(ctx context.Context, token string) (*TokenValidationResponse, error) {
	headers := map[string]string{
		"Authorization": "Bearer " + token,
	}

	resp, err := c.httpClient.Get(ctx, "/api/v1/tokens/validate", headers)
	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token validation failed: %s", string(resp.Body))
	}

	var validationResp TokenValidationResponse
	if err := resp.DecodeJSON(&validationResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	c.logger.Debug(logging.General, logging.ExternalService, "Token validated", map[logging.ExtraKey]interface{}{
		"valid":    validationResp.Valid,
		"clientId": validationResp.ClientID,
	})

	return &validationResp, nil
}

// GetUser fetches a user by ID from the Auth service's admin directory
// (GET /v1/admin/users/{id}).
//
// The admin users endpoint is protected by user-token authentication with an
// admin role, so token must be the caller's raw JWT (without the "Bearer "
// prefix) — it is forwarded as-is, mirroring ValidateToken. The service token
// (client credentials) is NOT used here because the endpoint rejects it.
//
// Returns ErrUserNotFound when the user does not exist.
func (c *Client) GetUser(ctx context.Context, token, userID string, opts ...GetUserOption) (*UserInfo, error) {
	reqOpts := getUserOptions{}
	for _, opt := range opts {
		opt(&reqOpts)
	}

	headers := map[string]string{
		"Authorization": "Bearer " + token,
	}
	if reqOpts.tenantID != "" {
		headers["X-Tenant-Id"] = reqOpts.tenantID
	}

	resp, err := c.httpClient.Get(ctx, "/v1/admin/users/"+userID, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		var user UserInfo
		if err := resp.DecodeJSON(&user); err != nil {
			return nil, fmt.Errorf("failed to parse user response: %w", err)
		}
		return &user, nil
	case http.StatusNotFound:
		return nil, ErrUserNotFound
	default:
		return nil, fmt.Errorf("get user failed: HTTP %d: %s", resp.StatusCode, string(resp.Body))
	}
}

// RoundTripper creates an http.RoundTripper that adds auth header
func (c *Client) RoundTripper(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &authRoundTripper{
		client: c,
		base:   base,
	}
}

// HTTPClient returns an http.Client with automatic auth
func (c *Client) HTTPClient() *http.Client {
	return &http.Client{
		Transport: c.RoundTripper(nil),
		Timeout:   30 * time.Second,
	}
}

// authRoundTripper adds auth header to requests
type authRoundTripper struct {
	client *Client
	base   http.RoundTripper
}

func (rt *authRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	token, err := rt.client.GetToken(req.Context())
	if err != nil {
		return nil, fmt.Errorf("failed to get auth token: %w", err)
	}

	// Clone request to avoid mutating the original
	newReq := req.Clone(req.Context())
	newReq.Header.Set("Authorization", "Bearer "+token)

	return rt.base.RoundTrip(newReq)
}

// IsHealthy checks if auth service is healthy
func (c *Client) IsHealthy(ctx context.Context) bool {
	resp, err := c.httpClient.Get(ctx, "/health", nil)
	if err != nil {
		c.logger.Warn(logging.General, logging.ExternalService, "Health check failed", map[logging.ExtraKey]interface{}{
			"error": err.Error(),
		})
		return false
	}

	return resp.StatusCode == http.StatusOK
}

// TokenValidationResult implements go-common middleware.TokenValidator interface
type TokenValidationResult struct {
	Valid       bool
	ClientID    string
	ServiceName string
	TenantID    string
	UserID      string
	Scopes      []string
	ExpiresAt   time.Time
}

// ValidateTokenRemote validates a token and returns result compatible with go-common middleware
// This implements the middleware.TokenValidator interface for use with RemoteServiceAuthMiddleware
func (c *Client) ValidateTokenRemote(ctx context.Context, token string) (*TokenValidationResult, error) {
	resp, err := c.ValidateToken(ctx, token)
	if err != nil {
		return nil, err
	}

	if !resp.Valid {
		return &TokenValidationResult{Valid: false}, nil
	}

	userID := resp.UserID
	if userID == "" {
		userID = resp.ClientID
	}
	return &TokenValidationResult{
		Valid:       resp.Valid,
		ClientID:    resp.ClientID,
		ServiceName: resp.ServiceName,
		UserID:      userID,
		Scopes:      resp.Scopes,
		ExpiresAt:   time.Unix(resp.ExpiresAt, 0),
	}, nil
}

// AsTokenValidator returns a TokenValidator adapter for go-common RemoteServiceAuthMiddleware
func (c *Client) AsTokenValidator() TokenValidatorAdapter {
	return TokenValidatorAdapter{client: c}
}

// TokenValidatorAdapter adapts Client to the middleware.TokenValidator interface
type TokenValidatorAdapter struct {
	client *Client
}

// ValidateToken implements middleware.TokenValidator interface
func (a TokenValidatorAdapter) ValidateToken(ctx context.Context, token string) (interface{}, error) {
	return a.client.ValidateTokenRemote(ctx, token)
}
