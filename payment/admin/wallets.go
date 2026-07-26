package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListWallets returns a paginated list of all wallets (admin view).
func (ac *AdminClient) ListWallets(ctx context.Context, params payment.ListWalletsParams, opts ...payment.RequestOption) (*payment.Page[payment.Wallet], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/wallets", nil, opts...)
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
	if params.Currency != "" {
		q.Set("currency", params.Currency)
	}
	params.ListParams.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.Wallet]](ac, req)
}

// AdjustWalletCredit credits a wallet (admin only).
func (ac *AdminClient) AdjustWalletCredit(ctx context.Context, walletID string, req payment.AdjustWalletRequest, opts ...payment.RequestOption) (*payment.Wallet, error) {
	r, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/wallets/%s/credit", walletID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.Wallet](ac, r)
}

// AdjustWalletDebit debits a wallet (admin only).
func (ac *AdminClient) AdjustWalletDebit(ctx context.Context, walletID string, req payment.AdjustWalletRequest, opts ...payment.RequestOption) (*payment.Wallet, error) {
	r, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/wallets/%s/debit", walletID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.Wallet](ac, r)
}
