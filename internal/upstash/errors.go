package upstash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrorKind classifies failures so the UI can render actionable remediation
// hints instead of raw error strings.
type ErrorKind string

const (
	// KindMissingAPIKey means UPSTASH_BOX_API_KEY is not set (client-side).
	KindMissingAPIKey ErrorKind = "missing-api-key"
	// KindUnauthorized means the API rejected the key (HTTP 401/403).
	KindUnauthorized ErrorKind = "unauthorized"
	// KindNotFound means the requested box or resource does not exist (HTTP 404).
	KindNotFound ErrorKind = "not-found"
	// KindRateLimited means too many requests (HTTP 429); back off and retry.
	KindRateLimited ErrorKind = "rate-limited"
	// KindTimeout covers deadlines and transport failures: the request never
	// completed (offline, DNS failure, connection reset, or slow response).
	// The underlying detail is preserved in Message.
	KindTimeout ErrorKind = "timeout"
	// KindAPIError is any other non-success HTTP response or malformed body.
	KindAPIError ErrorKind = "api-error"
)

// APIError is a classified failure returned by every Client method.
// Message is always safe to surface in the UI: it never contains the API key.
type APIError struct {
	Kind       ErrorKind
	StatusCode int    // HTTP status, or 0 for client-side failures
	Op         string // request descriptor, e.g. "GET /v2/box"
	Message    string
	cause      error // underlying transport/decode error, if any
}

func (e *APIError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("upstash box: %s (HTTP %d): %s", e.Op, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("upstash box: %s: %s", e.Op, e.Message)
}

// Unwrap exposes the underlying cause for errors.Is/As chains (e.g. detecting
// context.Canceled through a wrapped APIError).
func (e *APIError) Unwrap() error { return e.cause }

// IsKind reports whether err is (or wraps) an *APIError of the given kind.
func IsKind(err error, kind ErrorKind) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Kind == kind
	}
	return false
}

// classifyTransportError maps network/deadline failures to KindTimeout: the
// request never completed, so the remediation is the same (check connectivity,
// retry). Context cancellation is preserved via Unwrap for callers that care.
func classifyTransportError(op string, err error) *APIError {
	msg := err.Error()
	if errors.Is(err, context.DeadlineExceeded) {
		msg = "request timed out"
	}
	return &APIError{Kind: KindTimeout, Op: op, Message: msg, cause: err}
}

// classifyHTTPError maps a non-2xx response to an *APIError, extracting the
// API's {"error": "..."} message when present (mirroring the SDK's
// parseErrorResponse fallback behavior).
func classifyHTTPError(op string, resp *http.Response) *APIError {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	kind := KindAPIError
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		kind = KindUnauthorized
	case http.StatusNotFound:
		kind = KindNotFound
	case http.StatusTooManyRequests:
		kind = KindRateLimited
	}
	return &APIError{
		Kind:       kind,
		StatusCode: resp.StatusCode,
		Op:         op,
		Message:    parseErrorMessage(body, resp.StatusCode),
	}
}

// errorResponse mirrors the API's error body shape (SDK: ErrorResponse).
type errorResponse struct {
	Error string `json:"error"`
}

// parseErrorMessage extracts the API's error message, falling back to a
// generic status description when the body is missing or not JSON.
func parseErrorMessage(body []byte, statusCode int) string {
	var er errorResponse
	if err := json.Unmarshal(body, &er); err == nil && er.Error != "" {
		return er.Error
	}
	return fmt.Sprintf("request failed with status %d", statusCode)
}
