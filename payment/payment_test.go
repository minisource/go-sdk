package payment

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ──────────────────────────────────────────────
// Helpers
// ──────────────────────────────────────────────

func testServer(handler http.HandlerFunc) (*Client, *httptest.Server) {
	srv := httptest.NewServer(handler)
	client, err := NewClient(Config{
		BaseURL: srv.URL,
		Timeout: 5 * time.Second,
	}, WithStaticToken("test-token"))
	if err != nil {
		panic(err)
	}
	return client, srv
}

func testServerNoAuth(handler http.HandlerFunc) (*Client, *httptest.Server) {
	srv := httptest.NewServer(handler)
	client, err := NewClient(Config{
		BaseURL: srv.URL,
		Timeout: 5 * time.Second,
	})
	if err != nil {
		panic(err)
	}
	return client, srv
}

// ──────────────────────────────────────────────
// NewClient
// ──────────────────────────────────────────────

func TestNewClient_ValidatesBaseURL(t *testing.T) {
	_, err := NewClient(Config{BaseURL: ""})
	if err == nil {
		t.Fatal("expected error for empty BaseURL")
	}
	if !strings.Contains(err.Error(), "BaseURL is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewClient_AppliesTimeout(t *testing.T) {
	client, err := NewClient(Config{BaseURL: "http://localhost:9999", Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if client.httpClient.Timeout != 10*time.Second {
		t.Fatalf("expected 10s timeout, got %v", client.httpClient.Timeout)
	}
}

func TestNewClient_DefaultTimeout(t *testing.T) {
	client, err := NewClient(Config{BaseURL: "http://localhost:9999"})
	if err != nil {
		t.Fatal(err)
	}
	if client.httpClient.Timeout != 30*time.Second {
		t.Fatalf("expected 30s default timeout, got %v", client.httpClient.Timeout)
	}
}

// ──────────────────────────────────────────────
// Header Propagation
// ──────────────────────────────────────────────

func TestRequest_IncludesAuthorization(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("expected Bearer test-token, got %q", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123")
	if err != nil {
		t.Fatal(err)
	}
}

func TestRequest_IncludesTenantID(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Tenant-Id") != "tenant-1" {
			t.Fatalf("expected X-Tenant-Id: tenant-1, got %q", r.Header.Get("X-Tenant-Id"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123", WithTenantID("tenant-1"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestRequest_IncludesApplicationCode(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Application-Code") != "divipay" {
			t.Fatalf("expected X-Application-Code: divipay, got %q", r.Header.Get("X-Application-Code"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123", WithApplicationCode("divipay"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestRequest_IncludesCorrelationID(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Correlation-Id") != "corr-123" {
			t.Fatalf("expected X-Correlation-Id: corr-123, got %q", r.Header.Get("X-Correlation-Id"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123", WithCorrelationID("corr-123"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestRequest_GeneratesCorrelationID(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Correlation-Id") == "" {
			t.Fatal("expected X-Correlation-Id to be auto-generated")
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123")
	if err != nil {
		t.Fatal(err)
	}
}

func TestRequest_IncludesLanguage(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Language") != "fa" {
			t.Fatalf("expected X-Language: fa, got %q", r.Header.Get("X-Language"))
		}
		if r.Header.Get("Accept-Language") != "fa-IR,fa;q=0.9,en;q=0.8" {
			t.Fatalf("unexpected Accept-Language: %q", r.Header.Get("Accept-Language"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123", WithLanguage("fa"))
	if err != nil {
		t.Fatal(err)
	}
}

// ──────────────────────────────────────────────
// Language Normalization
// ──────────────────────────────────────────────

func TestNormalizeLanguage_FaIR(t *testing.T) {
	if got := NormalizeLanguage("fa-IR"); got != "fa" {
		t.Fatalf("expected fa, got %q", got)
	}
}

func TestNormalizeLanguage_FaUnderscore(t *testing.T) {
	if got := NormalizeLanguage("fa_IR"); got != "fa" {
		t.Fatalf("expected fa, got %q", got)
	}
}

func TestNormalizeLanguage_EnUS(t *testing.T) {
	if got := NormalizeLanguage("en-US"); got != "en" {
		t.Fatalf("expected en, got %q", got)
	}
}

func TestNormalizeLanguage_UnsupportedFallsBackToFa(t *testing.T) {
	if got := NormalizeLanguage("de"); got != "fa" {
		t.Fatalf("expected fa (fallback), got %q", got)
	}
}

func TestNormalizeLanguage_EmptyFallsBackToFa(t *testing.T) {
	if got := NormalizeLanguage(""); got != "fa" {
		t.Fatalf("expected fa (fallback), got %q", got)
	}
}

// ──────────────────────────────────────────────
// Error Parsing
// ──────────────────────────────────────────────

func TestAPIError_ParsesStandardShape(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{
			"error": {
				"code": "wallet_insufficient_balance",
				"message": "Insufficient wallet balance",
				"user_message": "موجودی کیف پول کافی نیست.",
				"category": "business",
				"request_id": "req_xxx",
				"correlation_id": "corr_xxx"
			}
		}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123")
	if err == nil {
		t.Fatal("expected error")
	}

	var apiErr *APIError
	if !AsAPIError(err, &apiErr) {
		t.Fatalf("expected APIError, got %T", err)
	}

	if apiErr.Code != "wallet_insufficient_balance" {
		t.Fatalf("expected code wallet_insufficient_balance, got %q", apiErr.Code)
	}
	if apiErr.UserMessage != "موجودی کیف پول کافی نیست." {
		t.Fatalf("unexpected user_message: %q", apiErr.UserMessage)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", apiErr.StatusCode)
	}
}

func TestAPIError_FieldErrors(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{
			"error": {
				"code": "validation_error",
				"message": "Validation failed",
				"field_errors": [
					{"field": "amount", "message": "Amount is required", "code": "required"},
					{"field": "currency", "message": "Currency must be IRR or IRT", "code": "invalid"}
				]
			}
		}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123")
	if err == nil {
		t.Fatal("expected error")
	}

	var apiErr *APIError
	if !AsAPIError(err, &apiErr) {
		t.Fatalf("expected APIError")
	}

	if len(apiErr.FieldErrors) != 2 {
		t.Fatalf("expected 2 field errors, got %d", len(apiErr.FieldErrors))
	}
	if apiErr.FieldErrors[0].Field != "amount" {
		t.Fatalf("expected field 'amount', got %q", apiErr.FieldErrors[0].Field)
	}
}

func TestAPIError_UnknownShape(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`something went wrong`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123")
	if err == nil {
		t.Fatal("expected error")
	}

	var apiErr *APIError
	if !AsAPIError(err, &apiErr) {
		t.Fatalf("expected APIError")
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", apiErr.StatusCode)
	}
}

func TestAPIError_401(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":{"code":"unauthorized","message":"Invalid token"}}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123")
	if err == nil {
		t.Fatal("expected error")
	}

	var apiErr *APIError
	if !AsAPIError(err, &apiErr) {
		t.Fatalf("expected APIError")
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", apiErr.StatusCode)
	}
}

func TestAPIError_403(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":{"code":"forbidden","message":"Access denied"}}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w123")
	if err == nil {
		t.Fatal("expected error")
	}

	var apiErr *APIError
	if !AsAPIError(err, &apiErr) {
		t.Fatalf("expected APIError")
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", apiErr.StatusCode)
	}
}

func TestAPIError_404(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":{"code":"not_found","message":"Wallet not found"}}`))
	})
	defer srv.Close()

	_, err := client.GetWallet(context.Background(), "w999")
	if err == nil {
		t.Fatal("expected error")
	}

	var apiErr *APIError
	if !AsAPIError(err, &apiErr) {
		t.Fatalf("expected APIError")
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", apiErr.StatusCode)
	}
}

func TestIsAPIError(t *testing.T) {
	err := &APIError{Code: "wallet_insufficient_balance"}
	if !IsAPIError(err, "wallet_insufficient_balance") {
		t.Fatal("expected IsAPIError to match")
	}
	if IsAPIError(err, "other_error") {
		t.Fatal("expected IsAPIError to not match different code")
	}
}

// ──────────────────────────────────────────────
// Pagination
// ──────────────────────────────────────────────

func TestPagination_ParsesResponse(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"items": [{"id": "w1"}, {"id": "w2"}],
			"next_cursor": "cursor_abc",
			"has_more": true
		}`))
	})
	defer srv.Close()

	// use a concrete type that matches the mock
	type testItem struct {
		ID string `json:"id"`
	}

	req, err := client.BuildRequest(context.Background(), http.MethodGet, "/v1/wallets", nil)
	if err != nil {
		t.Fatal(err)
	}

	page, err := DoRawRequest[Page[testItem]](client, req)
	if err != nil {
		t.Fatal(err)
	}

	if len(page.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(page.Items))
	}
	if page.NextCursor == nil || *page.NextCursor != "cursor_abc" {
		t.Fatalf("unexpected next_cursor: %v", page.NextCursor)
	}
	if !page.HasMore {
		t.Fatal("expected has_more true")
	}
}

// ──────────────────────────────────────────────
// Wallet Amount Fields (string, not float)
// ──────────────────────────────────────────────

func TestWallet_AmountFieldsAreString(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"id": "w1",
			"available_balance": "1500000",
			"locked_balance": "0",
			"pending_balance": "500000",
			"currency": "IRR",
			"created_at": "2026-01-01T00:00:00Z",
			"updated_at": "2026-01-01T00:00:00Z"
		}`))
	})
	defer srv.Close()

	wallet, err := client.GetWallet(context.Background(), "w1")
	if err != nil {
		t.Fatal(err)
	}

	if wallet.AvailableBalance != "1500000" {
		t.Fatalf("expected '1500000', got %q", wallet.AvailableBalance)
	}
	if wallet.LockedBalance != "0" {
		t.Fatalf("expected '0', got %q", wallet.LockedBalance)
	}
}

// ──────────────────────────────────────────────
// Context Cancellation
// ──────────────────────────────────────────────

func TestContextCancellation(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := client.GetWallet(ctx, "w123")
	if err == nil {
		t.Fatal("expected error due to cancelled context")
	}
}

// ──────────────────────────────────────────────
// No Raw Secrets in Gateway/Webhook DTOs
// ──────────────────────────────────────────────

func TestGatewayConfig_NoRawSecrets(t *testing.T) {
	// Verify the GatewayConfig DTO doesn't have a "Secret" or "ApiKey" field
	jsonBytes, _ := json.Marshal(GatewayConfig{})
	jsonStr := string(jsonBytes)
	if strings.Contains(jsonStr, "secret") || strings.Contains(jsonStr, "api_key") || strings.Contains(jsonStr, "password") {
		t.Fatal("GatewayConfig should not expose raw secrets in DTO")
	}
}

func TestWebhookSubscription_NoRawSecrets(t *testing.T) {
	jsonBytes, _ := json.Marshal(WebhookSubscription{})
	jsonStr := string(jsonBytes)
	if strings.Contains(jsonStr, "secret") && !strings.Contains(jsonStr, "secret_prefix") {
		t.Fatal("WebhookSubscription should only expose masked secret_prefix")
	}
}

// ──────────────────────────────────────────────
// CreatePaymentIntent
// ──────────────────────────────────────────────

func TestCreatePaymentIntent_SendsIdempotencyKey(t *testing.T) {
	client, srv := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Idempotency-Key") != "idem-123" {
			t.Fatalf("expected Idempotency-Key: idem-123, got %q", r.Header.Get("Idempotency-Key"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": "pi_123"}`))
	})
	defer srv.Close()

	_, err := client.CreatePaymentIntent(context.Background(), CreatePaymentIntentRequest{
		Amount:   "100000",
		Currency: "IRR",
	}, WithIdempotencyKey("idem-123"))
	if err != nil {
		t.Fatal(err)
	}
}
