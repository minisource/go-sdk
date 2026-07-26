package admin

import (
	"context"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListAuditLogs returns a paginated list of audit log entries.
func (ac *AdminClient) ListAuditLogs(ctx context.Context, params payment.ListParams, opts ...payment.RequestOption) (*payment.Page[payment.AuditLog], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/audit-logs", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	params.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.AuditLog]](ac, req)
}
