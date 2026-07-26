package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListRiskCases returns a paginated list of risk/fraud cases.
func (ac *AdminClient) ListRiskCases(ctx context.Context, params payment.ListParams, opts ...payment.RequestOption) (*payment.Page[payment.RiskCase], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/risk-cases", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	params.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.RiskCase]](ac, req)
}

// ResolveRiskCase resolves a risk case (admin only).
func (ac *AdminClient) ResolveRiskCase(ctx context.Context, riskCaseID string, req payment.ResolveRiskCaseRequest, opts ...payment.RequestOption) (*payment.RiskCase, error) {
	r, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/risk-cases/%s/resolve", riskCaseID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.RiskCase](ac, r)
}
