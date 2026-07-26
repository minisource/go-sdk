package payment

import (
	"context"
	"fmt"
	"net/http"
)

// CreatePaymentLink creates a new payment link.
func (c *Client) CreatePaymentLink(ctx context.Context, req CreatePaymentLinkRequest, opts ...RequestOption) (*PaymentLink, error) {
	r, err := c.BuildRequest(ctx, http.MethodPost, "/v1/payment-links", req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[PaymentLink](c, r)
}

// GetPaymentLink returns a single payment link by ID.
func (c *Client) GetPaymentLink(ctx context.Context, paymentLinkID string, opts ...RequestOption) (*PaymentLink, error) {
	r, err := c.BuildRequest(ctx, http.MethodGet, fmt.Sprintf("/v1/payment-links/%s", paymentLinkID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[PaymentLink](c, r)
}

// DisablePaymentLink disables an existing payment link.
func (c *Client) DisablePaymentLink(ctx context.Context, paymentLinkID string, req DisablePaymentLinkRequest, opts ...RequestOption) (*PaymentLink, error) {
	r, err := c.BuildRequest(ctx, http.MethodPost, fmt.Sprintf("/v1/payment-links/%s/disable", paymentLinkID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[PaymentLink](c, r)
}
