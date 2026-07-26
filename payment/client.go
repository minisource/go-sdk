package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
	gocontext "github.com/minisource/go-common/context"
)

// TokenProvider provides auth tokens for service-to-service calls.
type TokenProvider interface {
	Token(ctx context.Context) (string, error)
}

// StaticTokenProvider implements TokenProvider with a static token.
type StaticTokenProvider struct {
	token string
}

// NewStaticTokenProvider creates a new StaticTokenProvider.
func NewStaticTokenProvider(token string) StaticTokenProvider {
	return StaticTokenProvider{token: token}
}

func (p StaticTokenProvider) Token(_ context.Context) (string, error) {
	return p.token, nil
}


// Config holds the payment client configuration.
type Config struct {
	BaseURL         string
	ApplicationCode string
	Language        string
	Timeout         time.Duration
}

// Client is the HTTP client for the Payment service API.
type Client struct {
	baseURL    string
	appCode    string
	language   string
	httpClient *http.Client
	tokenProvider TokenProvider
}

// Option configures the Client.
type Option func(*Client)

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(c *http.Client) Option {
	return func(cl *Client) { cl.httpClient = c }
}

// WithTokenProvider sets the auth token provider.
func WithTokenProvider(p TokenProvider) Option {
	return func(cl *Client) { cl.tokenProvider = p }
}

// WithStaticToken sets a static bearer token.
func WithStaticToken(token string) Option {
	return func(cl *Client) { cl.tokenProvider = NewStaticTokenProvider(token) }
}



// NewClient creates a new Payment client.
func NewClient(cfg Config, opts ...Option) (*Client, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("payment: BaseURL is required")
	}

	c := &Client{
		baseURL:  cfg.BaseURL,
		appCode:  cfg.ApplicationCode,
		language: NormalizeLanguage(cfg.Language),
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}

	if c.httpClient.Timeout == 0 {
		c.httpClient.Timeout = 30 * time.Second
	}

	for _, opt := range opts {
		opt(c)
	}

	return c, nil
}

// BaseURL returns the configured base URL.
func (c *Client) BaseURL() string { return c.baseURL }

// BuildRequest builds an *http.Request with all required headers.
// Exported so the admin sub-package can use it.
func (c *Client) BuildRequest(ctx context.Context, method, path string, body any, opts ...RequestOption) (*http.Request, error) {
	ro := c.resolveOptions(ctx, opts...)

	u, err := url.JoinPath(c.baseURL, path)
	if err != nil {
		return nil, fmt.Errorf("payment: invalid URL: %w", err)
	}

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("payment: marshal error: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("payment: create request: %w", err)
	}

	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")

	// Auth
	if c.tokenProvider != nil {
		token, err := c.tokenProvider.Token(ctx)
		if err != nil {
			return nil, fmt.Errorf("payment: token error: %w", err)
		}
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}

	// Tenant
	if ro.tenantID != "" {
		httpReq.Header.Set("X-Tenant-Id", ro.tenantID)
	}

	// Application code
	if ro.appCode != "" {
		httpReq.Header.Set("X-Application-Code", ro.appCode)
	}

	// Correlation ID
	correlationID := ro.correlationID
	if correlationID == "" {
		correlationID = uuid.New().String()
	}
	httpReq.Header.Set("X-Correlation-Id", correlationID)

	// Request ID
	if ro.requestID != "" {
		httpReq.Header.Set("X-Request-Id", ro.requestID)
	}

	// Language
	lang := NormalizeLanguage(ro.language)
	httpReq.Header.Set("X-Language", lang)
	httpReq.Header.Set("Accept-Language", AcceptLanguageHeader(lang))

	// Idempotency
	if ro.idempotencyKey != "" {
		httpReq.Header.Set("Idempotency-Key", ro.idempotencyKey)
	}

	return httpReq, nil
}

// resolveOptions builds request options with context propagation and explicit opts.
func (c *Client) resolveOptions(ctx context.Context, opts ...RequestOption) *requestOptions {
	ro := &requestOptions{
		language: c.language,
		appCode:  c.appCode,
	}

	// Apply header propagation from go-common context
	if tenantID, ok := gocontext.GetTenantID(ctx); ok {
		ro.tenantID = tenantID.String()
	}
	if corrID, ok := gocontext.GetTraceID(ctx); ok {
		ro.correlationID = corrID
	} else if corrID, ok := gocontext.GetRequestID(ctx); ok {
		ro.correlationID = corrID
	}
	if lang := gocontext.GetLanguage(ctx); lang != "" {
		ro.language = lang
	}

	for _, opt := range opts {
		opt(ro)
	}

	return ro
}

// Do performs a raw *http.Request and parses the response body into the target.
// Exported so the admin sub-package can use it.
func (c *Client) Do(req *http.Request, respBody any) error {
	httpResp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("payment: http error: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode >= 400 {
		return parseError(httpResp)
	}

	if respBody != nil {
		body, err := io.ReadAll(httpResp.Body)
		if err != nil {
			return fmt.Errorf("payment: read error: %w", err)
		}
		if err := json.Unmarshal(body, respBody); err != nil {
			return fmt.Errorf("payment: decode error: %w", err)
		}
	}

	return nil
}

// doRequest is a generic helper: executes the request and decodes the response.
func doRequest[T any](c *Client, req *http.Request) (*T, error) {
	return DoRawRequest[T](c, req)
}

// DoRawRequest is a generic helper exported for use by sub-packages (e.g. admin).
func DoRawRequest[T any](c *Client, req *http.Request) (*T, error) {
	var result T
	if err := c.Do(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
