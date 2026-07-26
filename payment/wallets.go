package payment

import (
	"context"
	"fmt"
	"net/http"
)

// ListWallets returns a paginated list of wallets matching the given filters.
func (c *Client) ListWallets(ctx context.Context, params ListWalletsParams, opts ...RequestOption) (*Page[Wallet], error) {
	req, err := c.BuildRequest(ctx, http.MethodGet, "/v1/wallets", nil, opts...)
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
	if params.Currency != "" {
		q.Set("currency", params.Currency)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.ApplicationCode != "" {
		q.Set("application_code", params.ApplicationCode)
	}
	params.ListParams.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[Page[Wallet]](c, req)
}

// GetWallet returns a single wallet by ID.
func (c *Client) GetWallet(ctx context.Context, walletID string, opts ...RequestOption) (*Wallet, error) {
	req, err := c.BuildRequest(ctx, http.MethodGet, fmt.Sprintf("/v1/wallets/%s", walletID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[Wallet](c, req)
}

// GetWalletTransactions returns a paginated list of transactions for a wallet.
func (c *Client) GetWalletTransactions(ctx context.Context, walletID string, params ListWalletTransactionsParams, opts ...RequestOption) (*Page[WalletTransaction], error) {
	req, err := c.BuildRequest(ctx, http.MethodGet, fmt.Sprintf("/v1/wallets/%s/transactions", walletID), nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	if params.TransactionType != "" {
		q.Set("transaction_type", params.TransactionType)
	}
	if params.CreatedFrom != nil {
		q.Set("created_from", params.CreatedFrom.Format(TimeLayout))
	}
	if params.CreatedTo != nil {
		q.Set("created_to", params.CreatedTo.Format(TimeLayout))
	}
	params.ListParams.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[Page[WalletTransaction]](c, req)
}
