package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListRefunds returns a paginated list of all refund requests (admin view).
func (ac *AdminClient) ListRefunds(ctx context.Context, params payment.ListRefundsParams, opts ...payment.RequestOption) (*payment.Page[payment.RefundRequest], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/refunds", nil, opts...)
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
		q.Set("from", params.From.Format(payment.TimeLayout))
	}
	if params.To != nil {
		q.Set("to", params.To.Format(payment.TimeLayout))
	}
	if params.Query != "" {
		q.Set("query", params.Query)
	}
	if params.ApplicationCode != "" {
		q.Set("application_code", params.ApplicationCode)
	}
	params.ListParams.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.RefundRequest]](ac, req)
}

// GetRefund returns a single refund request by ID (admin view).
func (ac *AdminClient) GetRefund(ctx context.Context, refundID string, opts ...payment.RequestOption) (*payment.RefundRequest, error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, fmt.Sprintf("/refunds/%s", refundID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.RefundRequest](ac, req)
}

// CreateRefund creates a new refund request (admin).
func (ac *AdminClient) CreateRefund(ctx context.Context, createReq payment.CreateRefundRequest, opts ...payment.RequestOption) (*payment.RefundRequest, error) {
	req, err := ac.buildRequest(ctx, http.MethodPost, "/refunds", createReq, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.RefundRequest](ac, req)
}

// ApproveRefund approves a pending refund request.
func (ac *AdminClient) ApproveRefund(ctx context.Context, refundID string, approveReq payment.ApproveRefundRequest, opts ...payment.RequestOption) (*payment.RefundRequest, error) {
	req, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/refunds/%s/approve", refundID), approveReq, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.RefundRequest](ac, req)
}

// RejectRefund rejects a pending refund request.
func (ac *AdminClient) RejectRefund(ctx context.Context, refundID string, rejectReq payment.RejectRefundRequest, opts ...payment.RequestOption) (*payment.RefundRequest, error) {
	req, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/refunds/%s/reject", refundID), rejectReq, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.RefundRequest](ac, req)
}

// ProcessRefund processes a refund: creates wallet hold, calls gateway, captures hold.
func (ac *AdminClient) ProcessRefund(ctx context.Context, refundID string, opts ...payment.RequestOption) (*payment.RefundRequest, error) {
	req, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/refunds/%s/process", refundID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.RefundRequest](ac, req)
}

// RetryRefund retries a previously failed refund.
func (ac *AdminClient) RetryRefund(ctx context.Context, refundID string, opts ...payment.RequestOption) (*payment.RefundRequest, error) {
	req, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/refunds/%s/retry", refundID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.RefundRequest](ac, req)
}

// CancelRefund cancels a refund request.
func (ac *AdminClient) CancelRefund(ctx context.Context, refundID string, opts ...payment.RequestOption) (*payment.RefundRequest, error) {
	req, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/refunds/%s/cancel", refundID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.RefundRequest](ac, req)
}

// MarkRefundManualReview marks a refund as requiring manual review.
func (ac *AdminClient) MarkRefundManualReview(ctx context.Context, refundID string, reason string, opts ...payment.RequestOption) (*payment.RefundRequest, error) {
	req, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/refunds/%s/mark-manual-review", refundID), reason, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.RefundRequest](ac, req)
}
