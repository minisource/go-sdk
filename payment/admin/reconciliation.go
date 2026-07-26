package admin

import (
	"context"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListReconciliationBatches returns a paginated list of reconciliation batches.
func (ac *AdminClient) ListReconciliationBatches(ctx context.Context, params payment.ListParams, opts ...payment.RequestOption) (*payment.Page[payment.ReconciliationBatch], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/reconciliation", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	params.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.ReconciliationBatch]](ac, req)
}

// RunReconciliation triggers a new reconciliation run.
func (ac *AdminClient) RunReconciliation(ctx context.Context, req payment.RunReconciliationRequest, opts ...payment.RequestOption) (*payment.ReconciliationBatch, error) {
	r, err := ac.buildRequest(ctx, http.MethodPost, "/reconciliation/run", req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.ReconciliationBatch](ac, r)
}
