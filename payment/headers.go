package payment

import (
	"strings"
	"time"
)

const TimeLayout = time.RFC3339

// NormalizeLanguage normalizes a language tag to a short code (fa or en).
// Supports: fa, fa-IR, fa_IR, en, en-US, en_US.
// Returns "fa" for unsupported languages as fallback.
func NormalizeLanguage(lang string) string {
	if lang == "" {
		return "fa"
	}
	lang = strings.ToLower(strings.Split(lang, "-")[0])
	lang = strings.Split(lang, "_")[0]
	switch lang {
	case "fa":
		return "fa"
	case "en":
		return "en"
	default:
		return "fa"
	}
}

// AcceptLanguageHeader builds an Accept-Language header value from a language code.
func AcceptLanguageHeader(lang string) string {
	switch NormalizeLanguage(lang) {
	case "fa":
		return "fa-IR,fa;q=0.9,en;q=0.8"
	case "en":
		return "en-US,en;q=0.9,fa;q=0.8"
	default:
		return "fa-IR,fa;q=0.9,en;q=0.8"
	}
}

// requestOptions carries per-request header options.
type requestOptions struct {
	tenantID       string
	appCode        string
	correlationID  string
	requestID      string
	language       string
	idempotencyKey string
}

// RequestOption sets per-request options.
type RequestOption func(*requestOptions)

// WithTenantID sets the tenant ID for the request.
func WithTenantID(tenantID string) RequestOption {
	return func(o *requestOptions) { o.tenantID = tenantID }
}

// WithApplicationCode sets the application code for the request.
func WithApplicationCode(code string) RequestOption {
	return func(o *requestOptions) { o.appCode = code }
}

// WithCorrelationID sets the correlation ID for the request.
func WithCorrelationID(id string) RequestOption {
	return func(o *requestOptions) { o.correlationID = id }
}

// WithLanguage sets the language for the request.
func WithLanguage(lang string) RequestOption {
	return func(o *requestOptions) { o.language = lang }
}

// WithIdempotencyKey sets the idempotency key for the request.
func WithIdempotencyKey(key string) RequestOption {
	return func(o *requestOptions) { o.idempotencyKey = key }
}
