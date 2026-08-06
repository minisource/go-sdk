package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/minisource/go-common/logging"
)

// ─── OAuth2 Client Credentials ─────────────────────────────

// OAuth2Config holds OAuth2 client credentials configuration.
type OAuth2Config struct {
	// TokenURL is the OAuth2 token endpoint (e.g., "http://auth:9001/v1/oauth/token").
	TokenURL string

	// ClientID is the OAuth2 client identifier.
	ClientID string

	// ClientSecret is the OAuth2 client secret. NEVER log this.
	ClientSecret string

	// Scopes are the requested OAuth2 scopes.
	Scopes []string

	// Timeout for HTTP requests to the token endpoint.
	Timeout time.Duration

	// Logger for debug/info logging (tokens and secrets are never logged).
	Logger logging.Logger
}

// Deprecated: OAuth2TokenSource is an OAuth2 form-encoded token source kept
// for legacy callers. The real MiniSource Auth service exposes a JSON
// POST /v1/service/auth contract — use auth.Client (NewClient) instead.
// OAuth2TokenSource is unused by current MiniSource services.
//
// OAuth2TokenSource obtains and caches OAuth2 access tokens using the
// client_credentials grant type. Safe for concurrent use.
type OAuth2TokenSource struct {
	cfg        OAuth2Config
	httpClient *http.Client
	mu         sync.RWMutex
	token      *Token
}

// Token wraps an OAuth2 access token with expiry.
type Token struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresIn   int       `json:"expires_in"`
	Scope       string    `json:"scope,omitempty"`
	ExpiresAt   time.Time `json:"-"`
}

// NewOAuth2TokenSource creates a new OAuth2 token source.
func NewOAuth2TokenSource(cfg OAuth2Config) *OAuth2TokenSource {
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.Logger == nil {
		cfg.Logger = logging.NewLogger(&logging.LoggerConfig{
			Level:  "info",
			Logger: "zap",
		})
	}
	return &OAuth2TokenSource{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// Token returns a valid access token, refreshing if necessary.
// Safe for concurrent use.
func (s *OAuth2TokenSource) Token(ctx context.Context) (*Token, error) {
	s.mu.RLock()
	t := s.token
	s.mu.RUnlock()

	if t != nil && time.Now().Add(30*time.Second).Before(t.ExpiresAt) {
		return t, nil
	}

	return s.refresh(ctx)
}

// refresh fetches a new token from the OAuth2 endpoint.
func (s *OAuth2TokenSource) refresh(ctx context.Context) (*Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring the lock
	if s.token != nil && time.Now().Add(10*time.Second).Before(s.token.ExpiresAt) {
		return s.token, nil
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	if len(s.cfg.Scopes) > 0 {
		data.Set("scope", strings.Join(s.cfg.Scopes, " "))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("oauth2: failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(s.cfg.ClientID, s.cfg.ClientSecret)

	s.cfg.Logger.Debug(logging.General, logging.ExternalService, "Requesting OAuth2 token", map[logging.ExtraKey]interface{}{
		"tokenUrl": s.cfg.TokenURL,
		"clientId": s.cfg.ClientID,
		"scopes":   s.cfg.Scopes,
	})

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oauth2: token request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("oauth2: failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oauth2: token endpoint returned %d: %s", resp.StatusCode, string(body))
	}

	var token Token
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, fmt.Errorf("oauth2: failed to parse token response: %w", err)
	}

	if token.AccessToken == "" {
		return nil, fmt.Errorf("oauth2: empty access token in response")
	}

	// Calculate expiry
	if token.ExpiresIn > 0 {
		token.ExpiresAt = time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
	} else {
		token.ExpiresAt = time.Now().Add(1 * time.Hour) // Default: 1 hour
	}

	s.token = &token

	s.cfg.Logger.Info(logging.General, logging.ExternalService, "OAuth2 token obtained", map[logging.ExtraKey]interface{}{
		"expiresIn": token.ExpiresIn,
		"scopes":    token.Scope,
	})

	return &token, nil
}

// Invalidate clears the cached token, forcing a refresh on next Token() call.
func (s *OAuth2TokenSource) Invalidate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = nil
}

// HTTPClient returns an *http.Client that automatically adds OAuth2 Bearer
// authorization to all requests.
func (s *OAuth2TokenSource) HTTPClient(ctx context.Context) *http.Client {
	return &http.Client{
		Transport: &oauth2Transport{
			source: s,
			base:   http.DefaultTransport,
		},
		Timeout: 30 * time.Second,
	}
}

// ─── OAuth2 HTTP Transport ─────────────────────────────────

type oauth2Transport struct {
	source *OAuth2TokenSource
	base   http.RoundTripper
}

func (t *oauth2Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	token, err := t.source.Token(req.Context())
	if err != nil {
		return nil, fmt.Errorf("oauth2: failed to obtain token: %w", err)
	}

	req2 := req.Clone(req.Context())
	req2.Header.Set("Authorization", "Bearer "+token.AccessToken)

	return t.base.RoundTrip(req2)
}

// ─── go-sdk Auth Client Compatibility ──────────────────────

// GetToken implements the auth.Client token interface for OAuth2.
// Allows OAuth2TokenSource to be used where auth.Client tokens are expected.
func (s *OAuth2TokenSource) GetToken(ctx context.Context) (string, error) {
	t, err := s.Token(ctx)
	if err != nil {
		return "", err
	}
	return t.AccessToken, nil
}
