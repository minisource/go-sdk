package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListLedgerEntries returns a paginated list of ledger entries (admin view).
func (ac *AdminClient) ListLedgerEntries(ctx context.Context, walletID string, params payment.ListParams, opts ...payment.RequestOption) (*payment.Page[payment.LedgerEntry], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, fmt.Sprintf("/wallets/%s/ledger", walletID), nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	params.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.LedgerEntry]](ac, req)
}

// GetLedgerEntry returns a single ledger entry by ID.
func (ac *AdminClient) GetLedgerEntry(ctx context.Context, entryID string, opts ...payment.RequestOption) (*payment.LedgerEntry, error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, fmt.Sprintf("/ledger/%s", entryID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.LedgerEntry](ac, req)
}
