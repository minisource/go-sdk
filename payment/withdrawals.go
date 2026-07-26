package payment

import (
	"context"
	"fmt"
	"net/http"
)

// CreateWithdrawalRequest creates a new withdrawal request.
func (c *Client) CreateWithdrawalRequest(ctx context.Context, req CreateWithdrawalRequest, opts ...RequestOption) (*WithdrawalRequest, error) {
	r, err := c.BuildRequest(ctx, http.MethodPost, "/v1/withdrawals", req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[WithdrawalRequest](c, r)
}

// GetWithdrawalRequest returns a single withdrawal request by ID.
func (c *Client) GetWithdrawalRequest(ctx context.Context, withdrawalRequestID string, opts ...RequestOption) (*WithdrawalRequest, error) {
	r, err := c.BuildRequest(ctx, http.MethodGet, fmt.Sprintf("/v1/withdrawals/%s", withdrawalRequestID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[WithdrawalRequest](c, r)
}

// ListWithdrawalRequests returns a paginated list of withdrawal requests.
func (c *Client) ListWithdrawalRequests(ctx context.Context, params ListWithdrawalRequestsParams, opts ...RequestOption) (*Page[WithdrawalRequest], error) {
	req, err := c.BuildRequest(ctx, http.MethodGet, "/v1/withdrawals", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.CreatedFrom != nil {
		q.Set("created_from", params.CreatedFrom.Format(TimeLayout))
	}
	if params.CreatedTo != nil {
		q.Set("created_to", params.CreatedTo.Format(TimeLayout))
	}
	params.ListParams.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[Page[WithdrawalRequest]](c, req)
}

// CancelWithdrawalRequest cancels a withdrawal request.
func (c *Client) CancelWithdrawalRequest(ctx context.Context, withdrawalRequestID string, req CancelWithdrawalRequestReq, opts ...RequestOption) (*WithdrawalRequest, error) {
	r, err := c.BuildRequest(ctx, http.MethodPost, fmt.Sprintf("/v1/withdrawals/%s/cancel", withdrawalRequestID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[WithdrawalRequest](c, r)
}
