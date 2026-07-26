package payment

import (
	"context"
	"fmt"
	"net/http"
)

// ListRefunds returns a paginated list of refund requests.
func (c *Client) ListRefunds(ctx context.Context, params ListRefundsParams, opts ...RequestOption) (*Page[RefundRequest], error) {
	req, err := c.BuildRequest(ctx, http.MethodGet, "/v1/refunds", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.PaymentTransactionID != "" {
		q.Set("payment_transaction_id", params.PaymentTransactionID)
	}
	if params.WalletID != "" {
		q.Set("wallet_id", params.WalletID)
	}
	if params.ProviderCode != "" {
		q.Set("provider_code", params.ProviderCode)
	}
	if params.Currency != "" {
		q.Set("currency", params.Currency)
	}
	if params.From != nil {
		q.Set("from", params.From.Format(TimeLayout))
	}
	if params.To != nil {
		q.Set("to", params.To.Format(TimeLayout))
	}
	if params.Query != "" {
		q.Set("query", params.Query)
	}
	if params.ApplicationCode != "" {
		q.Set("application_code", params.ApplicationCode)
	}
	params.ListParams.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[Page[RefundRequest]](c, req)
}

// GetRefund returns a single refund request by ID.
func (c *Client) GetRefund(ctx context.Context, refundID string, opts ...RequestOption) (*RefundRequest, error) {
	req, err := c.BuildRequest(ctx, http.MethodGet, fmt.Sprintf("/v1/refunds/%s", refundID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[RefundRequest](c, req)
}

// CreateRefund creates a new refund request.
func (c *Client) CreateRefund(ctx context.Context, createReq CreateRefundRequest, opts ...RequestOption) (*RefundRequest, error) {
	req, err := c.BuildRequest(ctx, http.MethodPost, "/v1/refunds", createReq, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[RefundRequest](c, req)
}
