package payment

import (
	"context"
	"fmt"
	"net/http"
)

// CreatePaymentIntent creates a new payment intent.
func (c *Client) CreatePaymentIntent(ctx context.Context, req CreatePaymentIntentRequest, opts ...RequestOption) (*PaymentIntent, error) {
	r, err := c.BuildRequest(ctx, http.MethodPost, "/v1/payment-intents", req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[PaymentIntent](c, r)
}

// GetPaymentIntent returns a single payment intent by ID.
func (c *Client) GetPaymentIntent(ctx context.Context, paymentIntentID string, opts ...RequestOption) (*PaymentIntent, error) {
	r, err := c.BuildRequest(ctx, http.MethodGet, fmt.Sprintf("/v1/payment-intents/%s", paymentIntentID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[PaymentIntent](c, r)
}

// CancelPaymentIntent cancels an existing payment intent.
func (c *Client) CancelPaymentIntent(ctx context.Context, paymentIntentID string, req CancelPaymentIntentRequest, opts ...RequestOption) (*PaymentIntent, error) {
	r, err := c.BuildRequest(ctx, http.MethodPost, fmt.Sprintf("/v1/payment-intents/%s/cancel", paymentIntentID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[PaymentIntent](c, r)
}

// StartPayment starts payment for a payment intent (redirects to gateway).
func (c *Client) StartPayment(ctx context.Context, paymentIntentID string, req StartPaymentIntentRequest, opts ...RequestOption) (*StartPaymentIntentResponse, error) {
	r, err := c.BuildRequest(ctx, http.MethodPost, fmt.Sprintf("/v1/payment-intents/%s/start", paymentIntentID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[StartPaymentIntentResponse](c, r)
}
