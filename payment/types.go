package payment

import "time"

// ──────────────────────────────────────────────
// Money
// ──────────────────────────────────────────────

// Money represents a monetary amount in a specific currency.
// Amount is a string to avoid floating-point issues.
type Money struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

// ──────────────────────────────────────────────
// Wallet
// ──────────────────────────────────────────────

// Wallet represents a wallet account.
type Wallet struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	ApplicationCode  string    `json:"application_code"`
	OwnerType        string    `json:"owner_type"`
	OwnerID          string    `json:"owner_id"`
	AvailableBalance string    `json:"available_balance"`
	LockedBalance    string    `json:"locked_balance"`
	PendingBalance   string    `json:"pending_balance"`
	Currency         string    `json:"currency"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// WalletTransaction represents a wallet ledger transaction.
type WalletTransaction struct {
	ID              string    `json:"id"`
	WalletID        string    `json:"wallet_id"`
	Amount          string    `json:"amount"`
	Currency        string    `json:"currency"`
	TransactionType string    `json:"transaction_type"`
	ReferenceType   string    `json:"reference_type"`
	ReferenceID     string    `json:"reference_id"`
	Description     string    `json:"description"`
	CreatedAt       time.Time `json:"created_at"`
}

// ListWalletsParams specifies filters for listing wallets.
type ListWalletsParams struct {
	OwnerType       string
	OwnerID         string
	Currency        string
	Status          string
	ApplicationCode string
	ListParams
}

// ListWalletTransactionsParams specifies filters for wallet transactions.
type ListWalletTransactionsParams struct {
	TransactionType string
	CreatedFrom     *time.Time
	CreatedTo       *time.Time
	ListParams
}

// ──────────────────────────────────────────────
// Payment Intents
// ──────────────────────────────────────────────

// PaymentIntent represents a payment intent.
type PaymentIntent struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"tenant_id"`
	ApplicationCode   string     `json:"application_code"`
	Amount            string     `json:"amount"`
	Currency          string     `json:"currency"`
	Status            string     `json:"status"`
	Description       string     `json:"description,omitempty"`
	PayerUserID       string     `json:"payer_user_id,omitempty"`
	ExternalRefType   string     `json:"external_reference_type,omitempty"`
	ExternalRefID     string     `json:"external_reference_id,omitempty"`
	ExpiresAt         *time.Time `json:"expires_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// CreatePaymentIntentRequest is the request to create a payment intent.
type CreatePaymentIntentRequest struct {
	Amount                string `json:"amount"`
	Currency              string `json:"currency"`
	Description           string `json:"description,omitempty"`
	PayerUserID           string `json:"payer_user_id,omitempty"`
	ExternalReferenceType string `json:"external_reference_type,omitempty"`
	ExternalReferenceID   string `json:"external_reference_id,omitempty"`
	ReturnURL             string `json:"return_url,omitempty"`
	CallbackURL           string `json:"callback_url,omitempty"`
}

// CancelPaymentIntentRequest is the request to cancel a payment intent.
type CancelPaymentIntentRequest struct {
	Reason string `json:"reason,omitempty"`
}

// StartPaymentIntentRequest is the request to start payment for a payment intent.
type StartPaymentIntentRequest struct {
	PreferredProviderCode string `json:"preferred_provider_code,omitempty"`
	GatewayConfigID       string `json:"gateway_config_id,omitempty"`
	Metadata              string `json:"metadata,omitempty"`
}

// StartPaymentIntentResponse is the response from starting a payment intent.
type StartPaymentIntentResponse struct {
	PaymentIntentID      string     `json:"payment_intent_id"`
	PaymentTransactionID string     `json:"payment_transaction_id"`
	Status               string     `json:"status"`
	ProviderCode         string     `json:"provider_code"`
	GatewayConfigID      string     `json:"gateway_config_id"`
	RedirectURL          string     `json:"redirect_url,omitempty"`
	ExpiresAt            *time.Time `json:"expires_at,omitempty"`
}

// ──────────────────────────────────────────────
// Payment Transactions
// ──────────────────────────────────────────────

// PaymentTransaction represents a payment transaction.
type PaymentTransaction struct {
	ID              string     `json:"id"`
	PaymentIntentID string     `json:"payment_intent_id"`
	TenantID        string     `json:"tenant_id"`
	Amount          string     `json:"amount"`
	Currency        string     `json:"currency"`
	Status          string     `json:"status"`
	ProviderCode    string     `json:"provider_code"`
	Authority       string     `json:"authority,omitempty"`
	GatewayRefID    string     `json:"gateway_reference_id,omitempty"`
	TraceNumber     string     `json:"trace_number,omitempty"`
	CardPanMasked   string     `json:"card_pan_masked,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// VerifyPaymentTransactionRequest is the request to manually verify a transaction.
type VerifyPaymentTransactionRequest struct {
	VerifiedByUserID string `json:"verified_by_user_id"`
}

// ──────────────────────────────────────────────
// Payment Links
// ──────────────────────────────────────────────

// PaymentLink represents a public payment link.
type PaymentLink struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	ApplicationCode string     `json:"application_code"`
	Title           string     `json:"title"`
	PublicCode      string     `json:"public_code,omitempty"`
	Currency        string     `json:"currency"`
	FixedAmount     string     `json:"fixed_amount,omitempty"`
	MinAmount       string     `json:"min_amount,omitempty"`
	MaxAmount       string     `json:"max_amount,omitempty"`
	Status          string     `json:"status"`
	TotalPaid       string     `json:"total_paid_amount,omitempty"`
	ReturnURL       string     `json:"return_url,omitempty"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// CreatePaymentLinkRequest is the request to create a payment link.
type CreatePaymentLinkRequest struct {
	Title       string `json:"title"`
	Currency    string `json:"currency"`
	FixedAmount string `json:"fixed_amount,omitempty"`
	MinAmount   string `json:"min_amount,omitempty"`
	MaxAmount   string `json:"max_amount,omitempty"`
	ReturnURL   string `json:"return_url,omitempty"`
}

// DisablePaymentLinkRequest is the request to disable a payment link.
type DisablePaymentLinkRequest struct {
	Reason string `json:"reason,omitempty"`
}

// ──────────────────────────────────────────────
// Payout Accounts
// ──────────────────────────────────────────────

// PayoutAccount represents a payout account (bank account or card).
type PayoutAccount struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	OwnerType        string    `json:"owner_type"`
	OwnerID          string    `json:"owner_id"`
	AccountType      string    `json:"account_type"`
	BankName         string    `json:"bank_name,omitempty"`
	HolderName       string    `json:"holder_name"`
	CardNumberMasked string    `json:"card_number_masked,omitempty"`
	IBAN             string    `json:"iban,omitempty"`
	Status           string    `json:"status"`
	Currency         string    `json:"currency"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ListPayoutAccountsParams specifies filters for listing payout accounts.
type ListPayoutAccountsParams struct {
	OwnerType   string
	OwnerID     string
	Status      string
	AccountType string
	ListParams
}

// ──────────────────────────────────────────────
// Withdrawals
// ──────────────────────────────────────────────

// WithdrawalRequest represents a withdrawal request.
type WithdrawalRequest struct {
	ID                  string     `json:"id"`
	TenantID            string     `json:"tenant_id"`
	WalletID            string     `json:"wallet_id"`
	PayoutAccountID     string     `json:"payout_account_id"`
	Amount              string     `json:"amount"`
	Currency            string     `json:"currency"`
	FeeAmount           string     `json:"fee_amount,omitempty"`
	NetAmount           string     `json:"net_amount,omitempty"`
	Status              string     `json:"status"`
	ApplicationCode     string     `json:"application_code,omitempty"`
	BankTrackingNumber  string     `json:"bank_tracking_number,omitempty"`
	BankReferenceID     string     `json:"bank_reference_id,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// CreateWithdrawalRequest is the request to create a withdrawal.
type CreateWithdrawalRequest struct {
	Amount          string `json:"amount"`
	Currency        string `json:"currency"`
	PayoutAccountID string `json:"payout_account_id"`
	Description     string `json:"description,omitempty"`
}

// CancelWithdrawalRequestReq is the request to cancel a withdrawal.
type CancelWithdrawalRequestReq struct {
	Reason string `json:"reason,omitempty"`
}

// ListWithdrawalRequestsParams specifies filters for listing withdrawal requests.
type ListWithdrawalRequestsParams struct {
	Status    string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	ListParams
}

// ──────────────────────────────────────────────
// Admin DTOs
// ──────────────────────────────────────────────

// GatewayConfig represents a payment gateway configuration.
type GatewayConfig struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Provider        string    `json:"provider"`
	IsActive        bool      `json:"is_active"`
	Priority        int       `json:"priority"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// LedgerEntry represents a general ledger entry.
type LedgerEntry struct {
	ID              string    `json:"id"`
	WalletID        string    `json:"wallet_id"`
	Amount          string    `json:"amount"`
	Currency        string    `json:"currency"`
	EntryType       string    `json:"entry_type"`
	ReferenceType   string    `json:"reference_type"`
	ReferenceID     string    `json:"reference_id"`
	Description     string    `json:"description"`
	BalanceBefore   string    `json:"balance_before"`
	BalanceAfter    string    `json:"balance_after"`
	CreatedAt       time.Time `json:"created_at"`
}

// RiskCase represents a fraud/risk case.
type RiskCase struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	EntityType      string    `json:"entity_type"`
	EntityID        string    `json:"entity_id"`
	RiskScore       float64   `json:"risk_score"`
	Reason          string    `json:"reason"`
	Status          string    `json:"status"`
	ResolvedBy      string    `json:"resolved_by,omitempty"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// AdminApproval represents an approval request in the system.
type AdminApproval struct {
	ID              string     `json:"id"`
	EntityType      string     `json:"entity_type"`
	EntityID        string     `json:"entity_id"`
	RequestedBy     string     `json:"requested_by"`
	ApprovedBy      string     `json:"approved_by,omitempty"`
	Status          string     `json:"status"`
	Reason          string     `json:"reason,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	ApprovedAt      *time.Time `json:"approved_at,omitempty"`
}

// ReconciliationBatch represents a reconciliation batch.
type ReconciliationBatch struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	Date            string     `json:"date"`
	Status          string     `json:"status"`
	TotalCount      int        `json:"total_count"`
	MatchedCount    int        `json:"matched_count"`
	UnmatchedCount  int        `json:"unmatched_count"`
	CreatedAt       time.Time  `json:"created_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

// OutboxEvent represents an outbox event for message delivery.
type OutboxEvent struct {
	ID              string     `json:"id"`
	EventType       string     `json:"event_type"`
	AggregateType   string     `json:"aggregate_type"`
	AggregateID     string     `json:"aggregate_id"`
	Status          string     `json:"status"`
	RetryCount      int        `json:"retry_count"`
	CreatedAt       time.Time  `json:"created_at"`
	LastAttemptAt   *time.Time `json:"last_attempt_at,omitempty"`
}

// WebhookSubscription represents a webhook subscription.
type WebhookSubscription struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	URL             string    `json:"url"`
	Events          []string  `json:"events"`
	IsActive        bool      `json:"is_active"`
	SecretPrefix    string    `json:"secret_prefix,omitempty"` // masked, never the full secret
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// AuditLog represents an audit log entry.
type AuditLog struct {
	ID              string    `json:"id"`
	ActorID         string    `json:"actor_id"`
	Action          string    `json:"action"`
	EntityType      string    `json:"entity_type"`
	EntityID        string    `json:"entity_id"`
	Changes         string    `json:"changes,omitempty"`
	ClientIP        string    `json:"client_ip,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// SystemHealth represents the overall health of the Payment service.
type SystemHealth struct {
	Status      string            `json:"status"`
	Uptime      string            `json:"uptime"`
	Version     string            `json:"version"`
	Components  map[string]string `json:"components"`
	Timestamp   time.Time         `json:"timestamp"`
}

// AdjustWalletRequest is the request to adjust wallet credit/debit.
type AdjustWalletRequest struct {
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
	Description string `json:"description,omitempty"`
	ReferenceID string `json:"reference_id,omitempty"`
}

// ApproveWithdrawalRequest is the request to approve a withdrawal.
type ApproveWithdrawalRequest struct {
	ApprovedBy string `json:"approved_by"`
}

// RejectWithdrawalRequest is the request to reject a withdrawal.
type RejectWithdrawalRequest struct {
	RejectedBy string `json:"rejected_by"`
	Reason     string `json:"reason"`
}

// MarkWithdrawalPaidRequest is the request to mark a withdrawal as paid.
type MarkWithdrawalPaidRequest struct {
	BankTrackingNumber string `json:"bank_tracking_number,omitempty"`
	BankReferenceID    string `json:"bank_reference_id,omitempty"`
}

// ResolveRiskCaseRequest is the request to resolve a risk case.
type ResolveRiskCaseRequest struct {
	ResolvedBy string `json:"resolved_by"`
	Resolution string `json:"resolution"`
	Notes      string `json:"notes,omitempty"`
}

// ApproveApprovalRequest is the request to approve an admin approval.
type ApproveApprovalRequest struct {
	ApprovedBy string `json:"approved_by"`
	Notes      string `json:"notes,omitempty"`
}

// RetryOutboxEventRequest is the request to retry an outbox event.
type RetryOutboxEventRequest struct {
	Reason string `json:"reason,omitempty"`
}

// RunReconciliationRequest is the request to run reconciliation.
type RunReconciliationRequest struct {
	Date string `json:"date"`
}

// ──────────────────────────────────────────────
// Refund
// ──────────────────────────────────────────────

// RefundRequest represents a refund request.
type RefundRequest struct {
	ID                   string     `json:"id"`
	TenantID             string     `json:"tenant_id"`
	ApplicationCode      string     `json:"application_code,omitempty"`
	PaymentIntentID      string     `json:"payment_intent_id,omitempty"`
	PaymentTransactionID string     `json:"payment_transaction_id"`
	WalletID             string     `json:"wallet_id,omitempty"`
	RequestedByUserID    string     `json:"requested_by_user_id"`
	RequestedByAdminID   string     `json:"requested_by_admin_id,omitempty"`
	RequestSource        string     `json:"request_source"`
	Amount               string     `json:"amount"`
	Currency             string     `json:"currency"`
	Reason               string     `json:"reason"`
	AdminNote            string     `json:"admin_note,omitempty"`
	RejectReason         string     `json:"reject_reason,omitempty"`
	Status               string     `json:"status"`
	GatewayConfigID      string     `json:"gateway_config_id"`
	ProviderCode         string     `json:"provider_code"`
	GatewayName          string     `json:"gateway_name"`
	GatewayRefundID      string     `json:"gateway_refund_id,omitempty"`
	GatewayTrackingCode  string     `json:"gateway_tracking_code,omitempty"`
	GatewayReferenceID   string     `json:"gateway_reference_id,omitempty"`
	WalletHoldID         string     `json:"wallet_hold_id,omitempty"`
	ApprovedByUserID     string     `json:"approved_by_user_id,omitempty"`
	ApprovedAt           *time.Time `json:"approved_at,omitempty"`
	ProcessedByUserID    string     `json:"processed_by_user_id,omitempty"`
	ProcessedAt          *time.Time `json:"processed_at,omitempty"`
	CompletedAt          *time.Time `json:"completed_at,omitempty"`
	FailedAt             *time.Time `json:"failed_at,omitempty"`
	FailureCode          string     `json:"failure_code,omitempty"`
	FailureMessage       string     `json:"failure_message,omitempty"`
	IdempotencyKey       string     `json:"idempotency_key,omitempty"`
	CorrelationID        string     `json:"correlation_id,omitempty"`
	RequestID            string     `json:"request_id,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	Attempts             []RefundGatewayAttempt `json:"attempts,omitempty"`
}

// RefundGatewayAttempt represents a single gateway refund attempt.
type RefundGatewayAttempt struct {
	ID                   string `json:"id"`
	AttemptNo           int    `json:"attempt_no"`
	Status              string `json:"status"`
	GatewayRefundID     string `json:"gateway_refund_id,omitempty"`
	GatewayTrackingCode string `json:"gateway_tracking_code,omitempty"`
	GatewayStatus       string `json:"gateway_status,omitempty"`
	HttpStatusCode      int    `json:"http_status_code,omitempty"`
	ErrorCode           string `json:"error_code,omitempty"`
	ErrorMessage        string `json:"error_message,omitempty"`
}

// CreateRefundRequest is the request to create a refund.
type CreateRefundRequest struct {
	PaymentTransactionID string `json:"payment_transaction_id"`
	Amount               string `json:"amount"`
	Currency             string `json:"currency"`
	Reason               string `json:"reason"`
	IdempotencyKey       string `json:"idempotency_key,omitempty"`
}

// ApproveRefundRequest is the request to approve a refund.
type ApproveRefundRequest struct {
	AdminNote string `json:"admin_note,omitempty"`
}

// RejectRefundRequest is the request to reject a refund.
type RejectRefundRequest struct {
	Reason string `json:"reason"`
}

// ListRefundsParams specifies filters for listing refunds.
type ListRefundsParams struct {
	Status               string
	PaymentTransactionID string
	WalletID             string
	ProviderCode         string
	Currency             string
	From                 *time.Time
	To                   *time.Time
	Query                string
	ApplicationCode      string
	ListParams
}
