package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListWithdrawals returns a paginated list of all withdrawal requests (admin view).
func (ac *AdminClient) ListWithdrawals(ctx context.Context, params payment.ListWithdrawalRequestsParams, opts ...payment.RequestOption) (*payment.Page[payment.WithdrawalRequest], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/withdrawals", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.CreatedFrom != nil {
		q.Set("created_from", params.CreatedFrom.Format(payment.TimeLayout))
	}
	if params.CreatedTo != nil {
		q.Set("created_to", params.CreatedTo.Format(payment.TimeLayout))
	}
	params.ListParams.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.WithdrawalRequest]](ac, req)
}

// ApproveWithdrawal approves a withdrawal request (admin only).
func (ac *AdminClient) ApproveWithdrawal(ctx context.Context, withdrawalID string, req payment.ApproveWithdrawalRequest, opts ...payment.RequestOption) (*payment.WithdrawalRequest, error) {
	r, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/withdrawals/%s/approve", withdrawalID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.WithdrawalRequest](ac, r)
}

// RejectWithdrawal rejects a withdrawal request (admin only).
func (ac *AdminClient) RejectWithdrawal(ctx context.Context, withdrawalID string, req payment.RejectWithdrawalRequest, opts ...payment.RequestOption) (*payment.WithdrawalRequest, error) {
	r, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/withdrawals/%s/reject", withdrawalID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.WithdrawalRequest](ac, r)
}

// MarkWithdrawalPaid marks a withdrawal as paid (admin only).
func (ac *AdminClient) MarkWithdrawalPaid(ctx context.Context, withdrawalID string, req payment.MarkWithdrawalPaidRequest, opts ...payment.RequestOption) (*payment.WithdrawalRequest, error) {
	r, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/withdrawals/%s/mark-paid", withdrawalID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.WithdrawalRequest](ac, r)
}
