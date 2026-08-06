package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/minisource/go-common/httpclient"
	"github.com/minisource/go-common/logging"
)

// testClient builds an auth.Client pointed at the given server URL with a
// single attempt and nothing marked retryable, so tests are fast and
// deterministic regardless of the response status.
func testClient(t *testing.T, baseURL string) *Client {
	t.Helper()
	return NewClient(ClientConfig{
		BaseURL: baseURL,
		Logger:  logging.NopLogger{},
		RetryConfig: &httpclient.RetryConfig{
			MaxRetries:      1,
			RetryableErrors: []int{},
		},
	})
}

func TestGetUser_Success(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotTenant string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotTenant = r.Header.Get("X-Tenant-Id")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"id": "u-123",
			"tenantId": "ten-1",
			"email": "ali@example.com",
			"phone": "+989120000000",
			"username": "ali",
			"firstName": "Ali",
			"lastName": "Rezaei",
			"avatar": "https://cdn.example.com/a.png",
			"emailVerified": true,
			"phoneVerified": false,
			"isActive": true,
			"isSuperAdmin": false,
			"roles": [
				{"id": "r-1", "name": "user", "displayName": "User", "description": "Regular user"}
			]
		}`))
	}))
	defer server.Close()

	client := testClient(t, server.URL)
	user, err := client.GetUser(context.Background(), "raw-jwt-token", "u-123", WithTenantID("ten-1"))
	if err != nil {
		t.Fatalf("GetUser returned error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/v1/admin/users/u-123" {
		t.Errorf("path = %q, want /v1/admin/users/u-123", gotPath)
	}
	if gotAuth != "Bearer raw-jwt-token" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer raw-jwt-token")
	}
	if gotTenant != "ten-1" {
		t.Errorf("X-Tenant-Id = %q, want ten-1", gotTenant)
	}

	if user.ID != "u-123" || user.Email != "ali@example.com" {
		t.Errorf("parsed user mismatch: %+v", user)
	}
	if !user.EmailVerified || user.PhoneVerified {
		t.Errorf("verification flags mismatch: %+v", user)
	}
	if !user.IsActive {
		t.Errorf("isActive = false, want true")
	}
	if len(user.Roles) != 1 || user.Roles[0].Name != "user" || user.Roles[0].ID != "r-1" {
		t.Errorf("roles mismatch: %+v", user.Roles)
	}
}

func TestGetUser_NoTenantHeader(t *testing.T) {
	var gotTenant string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTenant = r.Header.Get("X-Tenant-Id")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"u-1","email":"a@b.c","username":"a","firstName":"","lastName":"","emailVerified":false,"phoneVerified":false,"isActive":true,"isSuperAdmin":false,"roles":[]}`))
	}))
	defer server.Close()

	client := testClient(t, server.URL)
	if _, err := client.GetUser(context.Background(), "tok", "u-1"); err != nil {
		t.Fatalf("GetUser returned error: %v", err)
	}
	if gotTenant != "" {
		t.Errorf("X-Tenant-Id = %q, want empty when WithTenantID is not used", gotTenant)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := testClient(t, server.URL)
	_, err := client.GetUser(context.Background(), "tok", "missing-user")
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("error = %v, want ErrUserNotFound", err)
	}
}

func TestGetUser_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("boom"))
	}))
	defer server.Close()

	client := testClient(t, server.URL)
	_, err := client.GetUser(context.Background(), "tok", "u-1")
	if err == nil {
		t.Fatal("expected error for HTTP 500, got nil")
	}
	if !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("error = %q, want it to mention HTTP 500", err.Error())
	}
}
