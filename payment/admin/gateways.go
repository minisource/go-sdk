package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListGatewayConfigs returns a paginated list of gateway configurations.
func (ac *AdminClient) ListGatewayConfigs(ctx context.Context, params payment.ListParams, opts ...payment.RequestOption) (*payment.Page[payment.GatewayConfig], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/gateways", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	params.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.GatewayConfig]](ac, req)
}

// GetGatewayConfig returns a single gateway configuration by ID.
func (ac *AdminClient) GetGatewayConfig(ctx context.Context, gatewayID string, opts ...payment.RequestOption) (*payment.GatewayConfig, error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, fmt.Sprintf("/gateways/%s", gatewayID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.GatewayConfig](ac, req)
}
