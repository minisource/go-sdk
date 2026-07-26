package payment

import (
	"net/url"
	"strconv"
	"time"
)

// Page holds a paginated list of items from the Payment API.
type Page[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}

// ListParams holds common list query parameters for cursor-based pagination.
type ListParams struct {
	Query       string
	Cursor      string
	Limit       int
	CreatedFrom *time.Time
	CreatedTo   *time.Time
}

// Apply adds the ListParams values to the given url.Values.
func (p ListParams) Apply(q url.Values) {
	if p.Query != "" {
		q.Set("query", p.Query)
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.CreatedFrom != nil {
		q.Set("created_from", p.CreatedFrom.Format(time.RFC3339))
	}
	if p.CreatedTo != nil {
		q.Set("created_to", p.CreatedTo.Format(time.RFC3339))
	}
}
