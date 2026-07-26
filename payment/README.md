# Payment Client — go-sdk

Go client for the MiniSource Payment service API. This package provides typed, secure access to the Payment backend for Go services (DiviPay, YadYar, etc.).

> **Important:** This is an SDK/client only. No payment business logic is implemented here. Business rules remain in the Payment backend service.

---

## Installation

```bash
go get github.com/minisource/go-sdk/payment
```

## Quick Start

```go
import (
    "log"

    "github.com/minisource/go-sdk/payment"
)

func main() {
    client, err := payment.NewClient(payment.Config{
        BaseURL:         "http://localhost:5000",
        ApplicationCode: "divipay",
        Language:        "fa",
    }, payment.WithStaticToken("your-token"))
    if err != nil {
        log.Fatal(err)
    }

    wallet, err := client.GetWallet(ctx, "wallet-id", payment.WithTenantID("tenant-id"))
    if err != nil {
        var apiErr *payment.APIError
        if errors.As(err, &apiErr) {
            log.Printf("payment error: code=%s user_message=%s", apiErr.Code, apiErr.UserMessage)
        }
        log.Fatal(err)
    }

    log.Printf("balance: %s %s", wallet.AvailableBalance, wallet.Currency)
}
```

---

## Client Configuration

### Config

| Field | Required | Description |
|-------|----------|-------------|
| `BaseURL` | **Yes** | Payment service base URL |
| `ApplicationCode` | No | Default application code header |
| `Language` | No | Default language (`fa` or `en`, falls back to `fa`) |
| `Timeout` | No | HTTP client timeout (default: 30s) |

### Options

| Option | Description |
|--------|-------------|
| `WithHTTPClient(c *http.Client)` | Custom HTTP client |
| `WithTokenProvider(p TokenProvider)` | Dynamic token provider |
| `WithStaticToken(token string)` | Static bearer token |
| `WithApplicationCode(code string)` | Default application code |
| `WithLanguage(lang string)` | Default language |

### Token Provider

```go
type TokenProvider interface {
    Token(ctx context.Context) (string, error)
}
```

Use `StaticTokenProvider` for tests/dev, or implement `TokenProvider` with the auth SDK for production:

```go
authClient := auth.NewClient(...)
tokenProvider := auth.NewClientCredentialsTokenProvider(authClient, ...)
paymentClient, err := payment.NewClient(payment.Config{
    BaseURL: "...",
    ApplicationCode: "divipay",
}, payment.WithTokenProvider(tokenProvider))
```

---

## Headers

Every request automatically includes these headers:

| Header | Source |
|--------|--------|
| `Authorization: Bearer <token>` | Token provider |
| `X-Tenant-Id` | Request option > context value |
| `X-Application-Code` | Request option > context > config |
| `X-Correlation-Id` | Context > auto-generated UUID |
| `X-Request-Id` | Request option (optional) |
| `X-Language` | Request option > context > config > `fa` |
| `Accept-Language` | Derived from X-Language |
| `Idempotency-Key` | Request option (optional) |

### Request Options

```go
payment.WithTenantID("tenant-123")
payment.WithApplicationCode("divipay")
payment.WithCorrelationID("corr-abc")
payment.WithLanguage("fa")
payment.WithIdempotencyKey("idem-xyz")
```

### Language Normalization

| Input | X-Language | Accept-Language |
|-------|-----------|----------------|
| `fa`, `fa-IR`, `fa_IR` | `fa` | `fa-IR,fa;q=0.9,en;q=0.8` |
| `en`, `en-US`, `en_US` | `en` | `en-US,en;q=0.9,fa;q=0.8` |
| unsupported | `fa` (fallback) | `fa-IR,fa;q=0.9,en;q=0.8` |

---

## API Methods

### Wallets

```go
ListWallets(ctx, params, opts...) (*Page[Wallet], error)
GetWallet(ctx, walletID, opts...) (*Wallet, error)
GetWalletTransactions(ctx, walletID, params, opts...) (*Page[WalletTransaction], error)
```

### Payment Intents

```go
CreatePaymentIntent(ctx, req, opts...) (*PaymentIntent, error)
GetPaymentIntent(ctx, paymentIntentID, opts...) (*PaymentIntent, error)
CancelPaymentIntent(ctx, paymentIntentID, req, opts...) (*PaymentIntent, error)
```

### Payment Transactions

```go
GetPaymentTransaction(ctx, paymentTransactionID, opts...) (*PaymentTransaction, error)
VerifyPaymentTransaction(ctx, paymentTransactionID, req, opts...) (*PaymentTransaction, error)
```

### Payment Links

```go
CreatePaymentLink(ctx, req, opts...) (*PaymentLink, error)
GetPaymentLink(ctx, paymentLinkID, opts...) (*PaymentLink, error)
DisablePaymentLink(ctx, paymentLinkID, req, opts...) (*PaymentLink, error)
```

### Payout Accounts

```go
ListPayoutAccounts(ctx, params, opts...) (*Page[PayoutAccount], error)
GetPayoutAccount(ctx, payoutAccountID, opts...) (*PayoutAccount, error)
```

### Withdrawals

```go
CreateWithdrawalRequest(ctx, req, opts...) (*WithdrawalRequest, error)
GetWithdrawalRequest(ctx, withdrawalRequestID, opts...) (*WithdrawalRequest, error)
ListWithdrawalRequests(ctx, params, opts...) (*Page[WithdrawalRequest], error)
CancelWithdrawalRequest(ctx, withdrawalRequestID, req, opts...) (*WithdrawalRequest, error)
```

---

## Admin API

The admin sub-client provides elevated operations. Use with tokens that have appropriate permissions.

```go
admin := client.Admin()
```

### Wallet Management

```go
admin.ListWallets(ctx, params, opts...) (*Page[Wallet], error)
admin.AdjustWalletCredit(ctx, walletID, req, opts...) (*Wallet, error)
admin.AdjustWalletDebit(ctx, walletID, req, opts...) (*Wallet, error)
```

### Ledger

```go
admin.ListLedgerEntries(ctx, walletID, params, opts...) (*Page[LedgerEntry], error)
admin.GetLedgerEntry(ctx, entryID, opts...) (*LedgerEntry, error)
```

### Gateway Configs

```go
admin.ListGatewayConfigs(ctx, params, opts...) (*Page[GatewayConfig], error)
admin.GetGatewayConfig(ctx, gatewayID, opts...) (*GatewayConfig, error)
```

### Withdrawals (Admin)

```go
admin.ListWithdrawals(ctx, params, opts...) (*Page[WithdrawalRequest], error)
admin.ApproveWithdrawal(ctx, withdrawalID, req, opts...) (*WithdrawalRequest, error)
admin.RejectWithdrawal(ctx, withdrawalID, req, opts...) (*WithdrawalRequest, error)
admin.MarkWithdrawalPaid(ctx, withdrawalID, req, opts...) (*WithdrawalRequest, error)
```

### Reconciliation

```go
admin.ListReconciliationBatches(ctx, params, opts...) (*Page[ReconciliationBatch], error)
admin.RunReconciliation(ctx, req, opts...) (*ReconciliationBatch, error)
```

### Risk Management

```go
admin.ListRiskCases(ctx, params, opts...) (*Page[RiskCase], error)
admin.ResolveRiskCase(ctx, riskCaseID, req, opts...) (*RiskCase, error)
```

### Approvals

```go
admin.ListApprovalRequests(ctx, params, opts...) (*Page[AdminApproval], error)
admin.ApproveApprovalRequest(ctx, approvalID, req, opts...) (*AdminApproval, error)
```

### Outbox

```go
admin.ListOutboxEvents(ctx, params, opts...) (*Page[OutboxEvent], error)
admin.RetryOutboxEvent(ctx, eventID, req, opts...) (*OutboxEvent, error)
```

### Audit Logs

```go
admin.ListAuditLogs(ctx, params, opts...) (*Page[AuditLog], error)
```

### Health

```go
admin.GetSystemHealth(ctx, opts...) (*SystemHealth, error)
```

---

## Error Handling

All API errors return `*APIError` which implements the `error` interface:

```go
type APIError struct {
    StatusCode    int
    Code          string
    Message       string
    UserMessage   string
    Category      string
    Details       map[string]any
    FieldErrors   []FieldError
    RequestID     string
    CorrelationID string
}
```

```go
if err != nil {
    var apiErr *payment.APIError
    if errors.As(err, &apiErr) {
        switch apiErr.Code {
        case "wallet_insufficient_balance":
            // handle specific error
        case "validation_error":
            for _, fe := range apiErr.FieldErrors {
                log.Printf("field %s: %s", fe.Field, fe.Message)
            }
        }
    }
}
```

Helper functions:

```go
payment.IsAPIError(err, "wallet_insufficient_balance")  // bool
payment.AsAPIError(err, &target)                         // bool
```

---

## Pagination

All list methods return a `Page[T]`:

```go
type Page[T any] struct {
    Items      []T
    NextCursor *string
    HasMore    bool
}
```

```go
page, err := client.ListWallets(ctx, payment.ListWalletsParams{
    ListParams: payment.ListParams{
        Limit: 20,
        Cursor: nextCursor,
    },
    Status: "active",
})

for page.HasMore {
    // process page.Items
    page, err = client.ListWallets(ctx, payment.ListWalletsParams{
        ListParams: payment.ListParams{
            Limit:  20,
            Cursor: *page.NextCursor,
        },
    })
}
```

---

## DTO Safety

- **Amount fields** are `string`, never `float64` — prevents floating-point issues
- **No raw secrets** in gateway/webhook DTOs — only masked/safe fields exposed
- **Timestamps** use `time.Time` with `*time.Time` for nullable timestamps

---

## Context Propagation

When using `go-common`'s `context` package, the client automatically propagates:
- Tenant ID (from `context.GetTenantID`)
- Trace/Request ID (from `context.GetTraceID` / `context.GetRequestID`)
- Language (from `context.GetLanguage`)

---

## Tests

```bash
cd go-sdk
go test ./payment/... -v
```

Tests use `httptest` servers — no external dependencies.

---

## Known Limitations / TODOs

1. **Auth token provider integration** — `TokenProvider` interface is ready. Integration with the auth SDK client (client credentials flow) is TBD.
2. **Retry logic** — Not yet implemented. Backend timeout/retry behavior (`Idempotency-Key`) can be leveraged for safe retries.
3. **Rate limiting** — Not handled in the SDK. Services should implement their own backoff if 429 responses are encountered.
4. **Some admin endpoints** — May need adjustment when the Payment backend admin API routes are finalized.
5. **`go.work` integration** — Ensure `go-sdk` and `go-common` are both included in the workspace `go.work` file.
