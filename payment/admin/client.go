package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// AdminClient provides administrative Payment API operations.
// These methods require elevated permissions and must not be called
// with user-level tokens that lack the required scopes.
type AdminClient struct {
	client *payment.Client
}

// NewAdminClient creates a new AdminClient wrapping the given Payment client.
func NewAdminClient(client *payment.Client) *AdminClient {
	return &AdminClient{client: client}
}

// buildRequest builds an admin-prefixed request using the underlying client.
func (ac *AdminClient) buildRequest(ctx context.Context, method, path string, body any, opts ...payment.RequestOption) (*http.Request, error) {
	adminPath := fmt.Sprintf("/v1/admin%s", path)
	return ac.client.BuildRequest(ctx, method, adminPath, body, opts...)
}

// doRequest performs a request and parses the response into the target type.
func doRequest[T any](ac *AdminClient, req *http.Request) (*T, error) {
	return payment.DoRawRequest[T](ac.client, req)
}
