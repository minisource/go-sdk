package payment

import (
	"context"
	"fmt"
	"net/http"
)

// GetPaymentTransaction returns a single payment transaction by ID.
func (c *Client) GetPaymentTransaction(ctx context.Context, paymentTransactionID string, opts ...RequestOption) (*PaymentTransaction, error) {
	r, err := c.BuildRequest(ctx, http.MethodGet, fmt.Sprintf("/v1/payment-transactions/%s", paymentTransactionID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[PaymentTransaction](c, r)
}

// VerifyPaymentTransaction verifies a payment transaction.
func (c *Client) VerifyPaymentTransaction(ctx context.Context, paymentTransactionID string, req VerifyPaymentTransactionRequest, opts ...RequestOption) (*PaymentTransaction, error) {
	r, err := c.BuildRequest(ctx, http.MethodPost, fmt.Sprintf("/v1/payment-transactions/%s/verify", paymentTransactionID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[PaymentTransaction](c, r)
}
