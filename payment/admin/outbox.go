package admin

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minisource/go-sdk/payment"
)

// ListOutboxEvents returns a paginated list of outbox events.
func (ac *AdminClient) ListOutboxEvents(ctx context.Context, params payment.ListParams, opts ...payment.RequestOption) (*payment.Page[payment.OutboxEvent], error) {
	req, err := ac.buildRequest(ctx, http.MethodGet, "/outbox", nil, opts...)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	params.Apply(q)
	req.URL.RawQuery = q.Encode()

	return doRequest[payment.Page[payment.OutboxEvent]](ac, req)
}

// RetryOutboxEvent retries a failed outbox event (admin only).
func (ac *AdminClient) RetryOutboxEvent(ctx context.Context, eventID string, req payment.RetryOutboxEventRequest, opts ...payment.RequestOption) (*payment.OutboxEvent, error) {
	r, err := ac.buildRequest(ctx, http.MethodPost, fmt.Sprintf("/outbox/%s/retry", eventID), req, opts...)
	if err != nil {
		return nil, err
	}
	return doRequest[payment.OutboxEvent](ac, r)
}
