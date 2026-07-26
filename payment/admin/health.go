package admin

import (
	"context"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// GetSystemHealth returns the health status of the Payment service.
func (ac *AdminClient) GetSystemHealth(ctx context.Context, opts ...payment.RequestOption) (*payment.SystemHealth, error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/health", nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.SystemHealth](ac, req)
}
