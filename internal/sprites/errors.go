package sprites

import (
	"errors"
	"fmt"

	spritesapi "github.com/superfly/sprites-go/v2"
)

// ErrorKind classifies failures so the UI can render actionable remediation
// hints instead of raw error strings.
type ErrorKind string

const (
	// KindMissingToken means SPRITES_TOKEN is not set (client-side).
	KindMissingToken ErrorKind = "missing-token"
	// KindUnauthorized means the API rejected the token (HTTP 401/403).
	KindUnauthorized ErrorKind = "unauthorized"
	// KindNotFound means the requested sprite or resource does not exist (404).
	KindNotFound ErrorKind = "not-found"
	// KindConflict means the request conflicts with current state (409), e.g.
	// a sprite name already in use.
	KindConflict ErrorKind = "conflict"
	// KindRateLimited means too many requests (HTTP 429); back off and retry.
	KindRateLimited ErrorKind = "rate-limited"
	// KindTimeout covers deadlines and transport failures: the request never
	// completed (offline, DNS failure, connection reset, or slow response).
	KindTimeout ErrorKind = "timeout"
	// KindAPIError is any other non-success HTTP response or malformed body.
	KindAPIError ErrorKind = "api-error"
)

// APIError is a classified failure returned by every Client method.
// Message is always safe to surface in the UI: the SDK redacts credentials
// from error bodies, and the token never appears here.
type APIError struct {
	Kind       ErrorKind
	StatusCode int    // HTTP status, or 0 for client-side failures
	Op         string // request descriptor, e.g. "GET /sprites"
	Message    string
	cause      error // underlying SDK/transport error, if any
}

func (e *APIError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("sprites: %s (HTTP %d): %s", e.Op, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("sprites: %s: %s", e.Op, e.Message)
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

// classify maps an SDK or transport failure onto an *APIError. The SDK
// returns *spritesapi.Error for non-2xx responses (credentials already
// redacted) and raw transport errors otherwise.
func classify(err error, op string) error {
	if err == nil {
		return nil
	}
	var apiErr *spritesapi.Error
	if errors.As(err, &apiErr) {
		return &APIError{
			Kind:       classifyStatus(apiErr.StatusCode),
			StatusCode: apiErr.StatusCode,
			Op:         op,
			Message:    apiErrorMessage(apiErr),
			cause:      err,
		}
	}
	// Transport or context failure: the request never completed, so the
	// remediation is the same (check connectivity, retry). Cancellation is
	// preserved via Unwrap for callers that care.
	return &APIError{Kind: KindTimeout, Op: op, Message: err.Error(), cause: err}
}

func classifyStatus(status int) ErrorKind {
	switch status {
	case 401, 403:
		return KindUnauthorized
	case 404:
		return KindNotFound
	case 409:
		return KindConflict
	case 429:
		return KindRateLimited
	default:
		return KindAPIError
	}
}

// apiErrorMessage prefers the API's message, falling back to its error code
// and then to a generic status description.
func apiErrorMessage(e *spritesapi.Error) string {
	if e.Message != "" {
		return e.Message
	}
	if e.Code != "" {
		return e.Code
	}
	return fmt.Sprintf("request failed with status %d", e.StatusCode)
}
