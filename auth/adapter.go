package auth

import (
	"context"
	"time"

	commongrpc "github.com/minisource/go-common/grpc"
	"github.com/minisource/go-common/http/middleware"
)

// Ensure Client implements the TokenValidator interfaces
var _ middleware.TokenValidator = (*HTTPClientAdapter)(nil)
var _ commongrpc.TokenValidator = (*GRPCClientAdapter)(nil)

// HTTPClientAdapter adapts auth.Client to implement HTTP middleware TokenValidator interface
type HTTPClientAdapter struct {
	client *Client
}

// NewHTTPClientAdapter creates a new HTTP adapter that wraps an auth.Client
func NewHTTPClientAdapter(client *Client) *HTTPClientAdapter {
	return &HTTPClientAdapter{client: client}
}

// ValidateToken implements middleware.TokenValidator for HTTP middleware
func (a *HTTPClientAdapter) ValidateToken(ctx context.Context, token string) (*middleware.TokenValidationResult, error) {
	resp, err := a.client.ValidateToken(ctx, token)
	if err != nil {
		return nil, err
	}

	var expiresAt time.Time
	if resp.ExpiresAt > 0 {
		expiresAt = time.Unix(resp.ExpiresAt, 0)
	}

	return &middleware.TokenValidationResult{
		Valid:       resp.Valid,
		ClientID:    resp.ClientID,
		ServiceName: resp.ServiceName,
		Scopes:      resp.Scopes,
		ExpiresAt:   expiresAt,
	}, nil
}

// GRPCClientAdapter adapts auth.Client to implement gRPC TokenValidator interface
type GRPCClientAdapter struct {
	client *Client
}

// NewGRPCClientAdapter creates a new gRPC adapter that wraps an auth.Client
func NewGRPCClientAdapter(client *Client) *GRPCClientAdapter {
	return &GRPCClientAdapter{client: client}
}

// ValidateToken implements grpc.TokenValidator for gRPC interceptors
func (a *GRPCClientAdapter) ValidateToken(ctx context.Context, token string) (*commongrpc.TokenValidationResult, error) {
	resp, err := a.client.ValidateToken(ctx, token)
	if err != nil {
		return nil, err
	}

	var expiresAt time.Time
	if resp.ExpiresAt > 0 {
		expiresAt = time.Unix(resp.ExpiresAt, 0)
	}

	return &commongrpc.TokenValidationResult{
		Valid:       resp.Valid,
		ClientID:    resp.ClientID,
		ServiceName: resp.ServiceName,
		Scopes:      resp.Scopes,
		ExpiresAt:   expiresAt,
	}, nil
}
