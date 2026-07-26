package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListApprovalRequests returns a paginated list of admin approval requests.
func (ac *AdminClient) ListApprovalRequests(ctx context.Context, params payment.ListParams, opts ...payment.RequestOption) (*payment.Page[payment.AdminApproval], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/approvals", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	params.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.AdminApproval]](ac, req)
}

// ApproveApprovalRequest approves an approval request (admin only).
func (ac *AdminClient) ApproveApprovalRequest(ctx context.Context, approvalID string, req payment.ApproveApprovalRequest, opts ...payment.RequestOption) (*payment.AdminApproval, error) {
	r, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/approvals/%s/approve", approvalID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.AdminApproval](ac, r)
}
