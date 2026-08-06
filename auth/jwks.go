package auth

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/minisource/go-common/httpclient"
	"github.com/minisource/go-common/logging"
)

// nopLogger is a silent logging.Logger used when no logger is configured.
// Defined here (not in go-common) so jwks.go is self-sufficient against any
// published go-common version — no nil-logger panic, no log-file writes.
type nopLogger struct{}

func (nopLogger) Init() {}
func (nopLogger) Debug(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Debugf(string, ...interface{}) {}
func (nopLogger) Info(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Infof(string, ...interface{}) {}
func (nopLogger) Warn(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Warnf(string, ...interface{}) {}
func (nopLogger) Error(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Errorf(string, ...interface{}) {}
func (nopLogger) Fatal(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Fatalf(string, ...interface{}) {}

// ---------------------------------------------------------------------------
// JWK / JWKS types
// ---------------------------------------------------------------------------

// JWK represents a single JSON Web Key
type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// JWKSResponse is the container returned by the JWKS endpoint
type JWKSResponse struct {
	Keys []JWK `json:"keys"`
}

// ---------------------------------------------------------------------------
// JWKS-based token claims
// ---------------------------------------------------------------------------

// JWTUserClaims mirrors the Auth service access-token claims.
// Used by both JWKSValidator and IntrospectionClient and HS256Validator.
type JWTUserClaims struct {
	UserID       string   `json:"userId"`
	Email        string   `json:"email"`
	Roles        []string `json:"roles"`
	Permissions  []string `json:"permissions"`
	TenantID     string   `json:"tenantId,omitempty"`
	SessionID    string   `json:"sessionId"`
	TokenType    string   `json:"tokenType"`
	IsSuperAdmin bool     `json:"isSuperAdmin,omitempty"`
	jwt.RegisteredClaims
}

// ParsedTokenClaims is the normalised result after a successful token validation.
type ParsedTokenClaims struct {
	UserID       string
	Email        string
	Roles        []string
	Permissions  []string
	TenantID     string
	SessionID    string
	TokenType    string
	IsSuperAdmin bool
	Issuer       string
	Audience     []string
	Subject      string
}

// ---------------------------------------------------------------------------
// JWKS cache (internal)
// ---------------------------------------------------------------------------

type jwksCache struct {
	mu        sync.RWMutex
	keys      map[string]*rsa.PublicKey // kid → public key
	expiresAt time.Time
}

func (c *jwksCache) get(kid string) *rsa.PublicKey {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if time.Now().After(c.expiresAt) {
		return nil
	}
	return c.keys[kid]
}

func (c *jwksCache) set(keys map[string]*rsa.PublicKey, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.keys = keys
	c.expiresAt = time.Now().Add(ttl)
}

func (c *jwksCache) invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.keys = make(map[string]*rsa.PublicKey)
	c.expiresAt = time.Time{}
}

// ---------------------------------------------------------------------------
// JWKSValidator
// ---------------------------------------------------------------------------

// JWKSValidatorConfig holds configuration for the JWKS-based JWT validator.
type JWKSValidatorConfig struct {
	JWKSURL       string
	CacheTTL      time.Duration
	RefreshOnMiss bool
	HTTPTimeout   time.Duration
	Issuer        string
	Audience      string
}

// JWKSValidator validates RS256 JWT tokens by fetching the public key from
// a remote JWKS endpoint and caching it locally.
//
// Uses go-common's httpclient (retry, logging, bounded timeouts) instead of a
// hand-rolled http.Client.
type JWKSValidator struct {
	jwksURL       string
	cache         *jwksCache
	cacheTTL      time.Duration
	refreshOnMiss bool
	httpClient    *httpclient.Client
	issuer        string
	audience      string
}

// NewJWKSValidator creates a new JWKSValidator.
func NewJWKSValidator(cfg JWKSValidatorConfig) *JWKSValidator {
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = 5 * time.Minute
	}
	if cfg.HTTPTimeout == 0 {
		cfg.HTTPTimeout = 5 * time.Second
	}
	return &JWKSValidator{
		jwksURL:       cfg.JWKSURL,
		cache:         &jwksCache{keys: make(map[string]*rsa.PublicKey)},
		cacheTTL:      cfg.CacheTTL,
		refreshOnMiss: cfg.RefreshOnMiss,
		httpClient: httpclient.NewClient(httpclient.Config{
			ServiceName: "auth-service",
			Timeout:     cfg.HTTPTimeout,
			Logger:      nopLogger{},
		}),
		issuer:   cfg.Issuer,
		audience: cfg.Audience,
	}
}

// ValidateToken validates a JWT token string using the JWKS-sourced public key.
func (v *JWKSValidator) ValidateToken(tokenString string) (*ParsedTokenClaims, error) {
	if tokenString == "" {
		return nil, fmt.Errorf("AUTH_REQUIRED")
	}

	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}

	// Decode header to extract alg and kid
	headerRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerRaw, &hdr); err != nil {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}
	if hdr.Alg == "none" || hdr.Alg == "" {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}
	if hdr.Alg != "RS256" {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}

	// Look up the public key
	pubKey := v.cache.get(hdr.Kid)
	if pubKey == nil {
		if v.refreshOnMiss {
			if err := v.refresh(); err != nil {
				return nil, fmt.Errorf("AUTH_SERVICE_UNAVAILABLE")
			}
			pubKey = v.cache.get(hdr.Kid)
		}
		if pubKey == nil {
			return nil, fmt.Errorf("INVALID_TOKEN")
		}
	}

	// Parse + validate the JWT
	claims := &JWTUserClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return pubKey, nil
	})
	if err != nil {
		if strings.Contains(err.Error(), "token is expired") {
			return nil, fmt.Errorf("TOKEN_EXPIRED")
		}
		return nil, fmt.Errorf("INVALID_TOKEN")
	}
	if !token.Valid {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}

	// Validate issuer
	if v.issuer != "" && claims.Issuer != v.issuer {
		return nil, fmt.Errorf("INVALID_ISSUER")
	}

	// Validate audience
	if v.audience != "" {
		if len(claims.Audience) == 0 {
			return nil, fmt.Errorf("INVALID_AUDIENCE")
		}
		ok := false
		for _, a := range claims.Audience {
			if a == v.audience {
				ok = true
				break
			}
		}
		if !ok {
			return nil, fmt.Errorf("INVALID_AUDIENCE")
		}
	}

	// Reject non-access tokens
	if claims.TokenType != "" && claims.TokenType != "access" {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}

	return &ParsedTokenClaims{
		UserID:       claims.UserID,
		Email:        claims.Email,
		Roles:        claims.Roles,
		Permissions:  claims.Permissions,
		TenantID:     claims.TenantID,
		SessionID:    claims.SessionID,
		TokenType:    claims.TokenType,
		IsSuperAdmin: claims.IsSuperAdmin,
		Issuer:       claims.Issuer,
		Audience:     claims.Audience,
		Subject:      claims.Subject,
	}, nil
}

func (v *JWKSValidator) refresh() error {
	resp, err := v.httpClient.Get(context.Background(), v.jwksURL, nil)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks: unexpected status %d", resp.StatusCode)
	}
	var jwks JWKSResponse
	if err := resp.DecodeJSON(&jwks); err != nil {
		return err
	}

	keys := make(map[string]*rsa.PublicKey)
	for _, k := range jwks.Keys {
		if k.Use != "sig" {
			continue
		}
		pk, err := jwkToPublicKey(&k)
		if err != nil {
			continue
		}
		keys[k.Kid] = pk
	}
	if len(keys) == 0 {
		return fmt.Errorf("no valid signing keys in JWKS")
	}
	v.cache.set(keys, v.cacheTTL)
	return nil
}

// EnsureInitialFetch forces an initial JWKS fetch (call during startup).
func (v *JWKSValidator) EnsureInitialFetch() error {
	return v.refresh()
}

func jwkToPublicKey(jwk *JWK) (*rsa.PublicKey, error) {
	if jwk.Kty != "RSA" {
		return nil, fmt.Errorf("unsupported key type: %s", jwk.Kty)
	}
	nb, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, err
	}
	eb, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, err
	}
	return &rsa.PublicKey{
		N: new(big.Int).SetBytes(nb),
		E: int(new(big.Int).SetBytes(eb).Int64()),
	}, nil
}

// ParseRSAPublicKeyFromPEM parses an RSA public key from a PEM-encoded string.
func ParseRSAPublicKeyFromPEM(pemData string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}
	var pub interface{}
	var err error
	switch block.Type {
	case "RSA PUBLIC KEY", "PUBLIC KEY":
		pub, err = x509.ParsePKIXPublicKey(block.Bytes)
	case "CERTIFICATE":
		cert, cerr := x509.ParseCertificate(block.Bytes)
		if cerr != nil {
			return nil, cerr
		}
		pub = cert.PublicKey
	default:
		return nil, fmt.Errorf("unsupported PEM type: %s", block.Type)
	}
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("key is not RSA")
	}
	return rsaPub, nil
}

// ---------------------------------------------------------------------------
// IntrospectionClient
// ---------------------------------------------------------------------------

// IntrospectionResponse is the shape returned by the Auth introspection endpoint.
type IntrospectionResponse struct {
	Active       bool     `json:"active"`
	Sub          string   `json:"sub,omitempty"`
	Email        string   `json:"email,omitempty"`
	Roles        []string `json:"roles,omitempty"`
	Permissions  []string `json:"permissions,omitempty"`
	TenantID     string   `json:"tenantId,omitempty"`
	IsSuperAdmin bool     `json:"isSuperAdmin,omitempty"`
	Issuer       string   `json:"iss,omitempty"`
	Audience     []string `json:"aud,omitempty"`
	TokenType    string   `json:"tokenType,omitempty"`
	SessionID    string   `json:"sessionId,omitempty"`
	ExpiresAt    int64    `json:"exp,omitempty"`
}

type introspectionCache struct {
	mu      sync.RWMutex
	entries map[string]*introspectionEntry
}

type introspectionEntry struct {
	claims    *ParsedTokenClaims
	expiresAt time.Time
}

func (c *introspectionCache) get(token string) *ParsedTokenClaims {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[token]
	if !ok || time.Now().After(e.expiresAt) {
		return nil
	}
	return e.claims
}

func (c *introspectionCache) set(token string, claims *ParsedTokenClaims, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[token] = &introspectionEntry{claims: claims, expiresAt: time.Now().Add(ttl)}
}

// IntrospectionClient validates tokens by calling the Auth introspection endpoint.
//
// Uses go-common's httpclient instead of a hand-rolled http.Client.
type IntrospectionClient struct {
	introspectionURL string
	httpClient       *httpclient.Client
	issuer           string
	audience         string
	cache            *introspectionCache
	cacheTTL         time.Duration
}

// NewIntrospectionClient creates a new introspection client.
func NewIntrospectionClient(introspectionURL string, timeout time.Duration, issuer, audience string) *IntrospectionClient {
	if timeout == 0 {
		timeout = 3 * time.Second
	}
	return &IntrospectionClient{
		introspectionURL: introspectionURL,
		httpClient: httpclient.NewClient(httpclient.Config{
			ServiceName: "auth-service",
			Timeout:     timeout,
			Logger:      nopLogger{},
		}),
		issuer:   issuer,
		audience: audience,
		cache:    &introspectionCache{entries: make(map[string]*introspectionEntry)},
		cacheTTL: 5 * time.Minute,
	}
}

// ValidateToken validates a token via the Auth introspection endpoint.
func (ic *IntrospectionClient) ValidateToken(tokenString string) (*ParsedTokenClaims, error) {
	if tokenString == "" {
		return nil, fmt.Errorf("AUTH_REQUIRED")
	}

	if cached := ic.cache.get(tokenString); cached != nil {
		return cached, nil
	}

	resp, err := ic.callIntrospection(tokenString)
	if err != nil {
		return nil, fmt.Errorf("AUTH_SERVICE_UNAVAILABLE")
	}
	if !resp.Active {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}
	if resp.TokenType != "" && resp.TokenType != "access" {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}

	claims := &ParsedTokenClaims{
		UserID:       resp.Sub,
		Email:        resp.Email,
		Roles:        resp.Roles,
		Permissions:  resp.Permissions,
		TenantID:     resp.TenantID,
		SessionID:    resp.SessionID,
		TokenType:    resp.TokenType,
		IsSuperAdmin: resp.IsSuperAdmin,
		Issuer:       resp.Issuer,
		Audience:     resp.Audience,
	}

	ttl := ic.cacheTTL
	if resp.ExpiresAt > 0 {
		if d := time.Until(time.Unix(resp.ExpiresAt, 0)); d < ttl && d > 0 {
			ttl = d
		}
	}
	ic.cache.set(tokenString, claims, ttl)
	return claims, nil
}

func (ic *IntrospectionClient) callIntrospection(token string) (*IntrospectionResponse, error) {
	body := map[string]string{"token": token, "token_type_hint": "access"}

	resp, err := ic.httpClient.Post(context.Background(), ic.introspectionURL, body, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("introspection: unexpected status %d", resp.StatusCode)
	}
	var intro IntrospectionResponse
	if err := resp.DecodeJSON(&intro); err != nil {
		return nil, err
	}
	return &intro, nil
}

// ---------------------------------------------------------------------------
// HS256Validator (dev-only fallback)
// ---------------------------------------------------------------------------

// HS256Validator validates tokens using a shared HMAC secret.
type HS256Validator struct {
	secret   string
	issuer   string
	audience string
}

// NewHS256Validator creates a new HS256Validator.
func NewHS256Validator(secret, issuer, audience string) *HS256Validator {
	return &HS256Validator{secret: secret, issuer: issuer, audience: audience}
}

// ValidateToken validates a JWT using the shared HS256 secret.
func (v *HS256Validator) ValidateToken(tokenString string) (*ParsedTokenClaims, error) {
	if tokenString == "" {
		return nil, fmt.Errorf("AUTH_REQUIRED")
	}
	claims := &JWTUserClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(v.secret), nil
	})
	if err != nil {
		if strings.Contains(err.Error(), "token is expired") {
			return nil, fmt.Errorf("TOKEN_EXPIRED")
		}
		return nil, fmt.Errorf("INVALID_TOKEN")
	}
	if !token.Valid {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}
	// Reject alg=none
	if alg, ok := token.Header["alg"].(string); ok && alg == "none" {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}
	if v.issuer != "" && claims.Issuer != v.issuer {
		return nil, fmt.Errorf("INVALID_ISSUER")
	}
	if v.audience != "" {
		if len(claims.Audience) == 0 {
			return nil, fmt.Errorf("INVALID_AUDIENCE")
		}
		ok := false
		for _, a := range claims.Audience {
			if a == v.audience {
				ok = true
				break
			}
		}
		if !ok {
			return nil, fmt.Errorf("INVALID_AUDIENCE")
		}
	}
	if claims.TokenType != "" && claims.TokenType != "access" {
		return nil, fmt.Errorf("INVALID_TOKEN")
	}
	return &ParsedTokenClaims{
		UserID:       claims.UserID,
		Email:        claims.Email,
		Roles:        claims.Roles,
		Permissions:  claims.Permissions,
		TenantID:     claims.TenantID,
		SessionID:    claims.SessionID,
		TokenType:    claims.TokenType,
		IsSuperAdmin: claims.IsSuperAdmin,
		Issuer:       claims.Issuer,
		Audience:     claims.Audience,
		Subject:      claims.Subject,
	}, nil
}

// ---------------------------------------------------------------------------
// TokenValidator interface (for pluggable use)
// ---------------------------------------------------------------------------

// TokenValidator is the common interface for all validation strategies.
type TokenValidator interface {
	ValidateToken(tokenString string) (*ParsedTokenClaims, error)
}

// Ensure our types implement the interface.
var _ TokenValidator = (*JWKSValidator)(nil)
var _ TokenValidator = (*IntrospectionClient)(nil)
var _ TokenValidator = (*HS256Validator)(nil)
