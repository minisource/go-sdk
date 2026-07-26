package payment

import (
	"context"
	"fmt"
	"net/http"
)

// ListPayoutAccounts returns a paginated list of payout accounts.
func (c *Client) ListPayoutAccounts(ctx context.Context, params ListPayoutAccountsParams, opts ...RequestOption) (*Page[PayoutAccount], error) {
	req, err := c.BuildRequest(ctx, http.MethodGet, "/v1/payout-accounts", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	if params.OwnerType != "" {
		q.Set("owner_type", params.OwnerType)
	}
	if params.OwnerID != "" {
		q.Set("owner_id", params.OwnerID)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.AccountType != "" {
		q.Set("account_type", params.AccountType)
	}
	params.ListParams.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[Page[PayoutAccount]](c, req)
}

// GetPayoutAccount returns a single payout account by ID.
func (c *Client) GetPayoutAccount(ctx context.Context, payoutAccountID string, opts ...RequestOption) (*PayoutAccount, error) {
	req, err := c.BuildRequest(ctx, http.MethodGet, fmt.Sprintf("/v1/payout-accounts/%s", payoutAccountID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[PayoutAccount](c, req)
}
