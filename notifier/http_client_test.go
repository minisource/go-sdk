package notifier

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/minisource/go-common/logging"
)

// nopLogger is a silent logging.Logger used in tests so no .log files are
// written to the working directory (the real logger writes to disk).
type nopLogger struct{}

func (nopLogger) Init() {}
func (nopLogger) Debug(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Debugf(string, ...interface{}) {}
func (nopLogger) Info(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Infof(string, ...interface{}) {}
func (nopLogger) Warn(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Warnf(string, ...interface{}) {}
func (nopLogger) Error(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Errorf(string, ...interface{}) {}
func (nopLogger) Fatal(logging.Category, logging.SubCategory, string, map[logging.ExtraKey]interface{}) {}
func (nopLogger) Fatalf(string, ...interface{}) {}

// mustNopLogger returns a no-op logger for tests.
func mustNopLogger() logging.Logger { return nopLogger{} }

// stubProvider returns a fixed bearer token.
type stubProvider struct{ token string }

func (p stubProvider) GetToken(ctx context.Context) (string, error) { return p.token, nil }

// echoServer records the last request and returns a canned notifier response.
// The returned getter returns the most recently received request (nil if none).
func echoServer(t *testing.T, wantPath string) (*httptest.Server, func() *http.Request) {
	t.Helper()
	var last *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != wantPath {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		last = r
		body, _ := io.ReadAll(r.Body)
		_ = body
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(SendNotificationResponse{
			Success:        true,
			NotificationID: "notif-123",
		})
	}))
	t.Cleanup(srv.Close)
	return srv, func() *http.Request { return last }
}

func TestSendNotification_ServicePath_WithTokenProvider(t *testing.T) {
	srv, getReq := echoServer(t, "/v1/service/notifications/send")

	client := NewHTTPClient(HTTPConfig{
		BaseURL:       srv.URL,
		TokenProvider: stubProvider{token: "service-token"},
		SendPath:      "/v1/service/notifications/send",
		Logger:        mustNopLogger(),
	})

	resp, err := client.SendNotification(context.Background(), &SendNotificationRequest{
		RecipientUserID: "user-1",
		Channel:         "push",
		TemplateKey:     "birthday_reminder",
		IdempotencyKey:  "idem-1",
		ApplicationCode: "yadyar",
	})
	if err != nil {
		t.Fatalf("SendNotification failed: %v", err)
	}
	if resp == nil || !resp.Success || resp.NotificationID != "notif-123" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	req := getReq()
	if req == nil {
		t.Fatal("server received no request")
	}
	if got := req.Header.Get("Authorization"); got != "Bearer service-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer service-token")
	}
	if got := req.Header.Get("X-Application-Code"); got != "yadyar" {
		t.Errorf("X-Application-Code = %q", got)
	}
	if got := req.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("Content-Type = %q", got)
	}
}

func TestSendNotification_DefaultPath_WhenSendPathEmpty(t *testing.T) {
	srv, getReq := echoServer(t, "/v1/notifications/send")

	client := NewHTTPClient(HTTPConfig{
		BaseURL:       srv.URL,
		TokenProvider: stubProvider{token: "t"},
		Logger:        mustNopLogger(),
		// SendPath intentionally empty → default
	})

	if _, err := client.SendNotification(context.Background(), &SendNotificationRequest{
		RecipientUserID: "user-1",
		Channel:         "email",
	}); err != nil {
		t.Fatalf("SendNotification failed: %v", err)
	}

	if req := getReq(); req == nil {
		t.Fatal("server received no request")
	}
}

func TestSendNotification_TenantHeader_Propagation(t *testing.T) {
	srv, getReq := echoServer(t, "/v1/service/notifications/send")
	client := NewHTTPClient(HTTPConfig{
		BaseURL:       srv.URL,
		TokenProvider: stubProvider{token: "t"},
		SendPath:      "/v1/service/notifications/send",
		Logger:        mustNopLogger(),
	})

	tid := "00000000-0000-0000-0000-000000000001"
	if _, err := client.SendNotification(context.Background(), &SendNotificationRequest{
		RecipientUserID: "user-1",
		Channel:         "push",
		TenantID:        &tid,
	}); err != nil {
		t.Fatalf("SendNotification failed: %v", err)
	}

	if req := getReq(); req == nil {
		t.Fatal("server received no request")
	} else if got := req.Header.Get("X-Tenant-Id"); got != tid {
		t.Errorf("X-Tenant-Id = %q, want %q", got, tid)
	}
}

func TestSendNotification_RequestID_Propagation(t *testing.T) {
	srv, getReq := echoServer(t, "/v1/service/notifications/send")
	client := NewHTTPClient(HTTPConfig{
		BaseURL:       srv.URL,
		TokenProvider: stubProvider{token: "t"},
		SendPath:      "/v1/service/notifications/send",
		Logger:        mustNopLogger(),
	})

	ctx := context.WithValue(context.Background(), "requestId", "req-abc")
	if _, err := client.SendNotification(ctx, &SendNotificationRequest{
		RecipientUserID: "user-1",
		Channel:         "push",
	}); err != nil {
		t.Fatalf("SendNotification failed: %v", err)
	}

	if req := getReq(); req == nil {
		t.Fatal("server received no request")
	} else if got := req.Header.Get("X-Request-ID"); got != "req-abc" {
		t.Errorf("X-Request-ID = %q, want req-abc", got)
	}
}

func TestSendNotification_TokenProviderError(t *testing.T) {
	srv, _ := echoServer(t, "/v1/service/notifications/send")

	// Force provider error via a failing provider
	failing := &failProvider{}
	c2 := NewHTTPClient(HTTPConfig{BaseURL: srv.URL, TokenProvider: failing, SendPath: "/v1/service/notifications/send", Logger: mustNopLogger()})
	_, err := c2.SendNotification(context.Background(), &SendNotificationRequest{RecipientUserID: "u", Channel: "push"})
	if err == nil {
		t.Fatal("expected error from failing token provider")
	}
	if !strings.Contains(err.Error(), "failed to obtain service token") {
		t.Errorf("unexpected error: %v", err)
	}
}

type failProvider struct{}

func (f *failProvider) GetToken(ctx context.Context) (string, error) {
	return "", context.DeadlineExceeded
}

func TestSendNotification_FullPayload_Serialization(t *testing.T) {
	var lastBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/service/notifications/send" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		lastBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(SendNotificationResponse{Success: true, NotificationID: "notif-123"})
	}))
	t.Cleanup(srv.Close)

	client := NewHTTPClient(HTTPConfig{
		BaseURL:       srv.URL,
		TokenProvider: stubProvider{token: "t"},
		SendPath:      "/v1/service/notifications/send",
		Logger:        mustNopLogger(),
	})

	if _, err := client.SendNotification(context.Background(), &SendNotificationRequest{
		UserID:   "user-1",
		Type:     "in_app",
		Body:     "hello",
		Subject:  "Hi",
		Priority: "normal",
		Metadata: map[string]any{"comment_id": "c-1", "status": "approved"},
	}); err != nil {
		t.Fatalf("SendNotification failed: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(lastBody, &got); err != nil {
		t.Fatalf("invalid JSON body %q: %v", string(lastBody), err)
	}

	wantFields := map[string]any{
		"userId":   "user-1",
		"type":     "in_app",
		"body":     "hello",
		"subject":  "Hi",
		"priority": "normal",
	}
	for k, want := range wantFields {
		if got[k] != want {
			t.Errorf("field %q = %v, want %v (body: %s)", k, got[k], want, string(lastBody))
		}
	}

	meta, ok := got["metadata"].(map[string]any)
	if !ok || meta["comment_id"] != "c-1" || meta["status"] != "approved" {
		t.Errorf("metadata = %v, want nested payload (body: %s)", got["metadata"], string(lastBody))
	}

	// Legacy fields stay compatible.
	lastBody = nil
	if _, err := client.SendNotification(context.Background(), &SendNotificationRequest{
		RecipientUserID: "user-2",
		Channel:         "email",
		TemplateKey:     "tmpl",
		Data:            map[string]any{"k": "v"},
	}); err != nil {
		t.Fatalf("legacy-field SendNotification failed: %v", err)
	}
	var legacy map[string]any
	if err := json.Unmarshal(lastBody, &legacy); err != nil {
		t.Fatalf("invalid legacy JSON body %q: %v", string(lastBody), err)
	}
	if legacy["recipientUserId"] != "user-2" || legacy["channel"] != "email" || legacy["templateKey"] != "tmpl" {
		t.Errorf("legacy fields mismatch: %s", string(lastBody))
	}
}
