// Package upstash is a thin, read-first HTTP client for the Upstash Box API.
//
// Wire facts below were verified against the @upstash/box TypeScript SDK
// (https://github.com/upstash/box, packages/sdk/src/client.ts and types.ts):
//
//   - Base URL: https://us-east-1.box.upstash.com (override: UPSTASH_BOX_BASE_URL)
//   - Auth: X-Box-Api-Key header carrying the key from UPSTASH_BOX_API_KEY
//   - Errors: non-2xx responses carry a JSON body {"error": "<message>"}
//   - Timestamps on Box payloads are Unix seconds
//
// Lifecycle mutations (Create/Pause/Resume/Delete) land in M2 (lifecycle.go).
package upstash

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production Upstash Box API endpoint.
	DefaultBaseURL = "https://us-east-1.box.upstash.com"
	// DefaultTimeout bounds each request unless overridden via Config.
	DefaultTimeout = 30 * time.Second
	// EnvAPIKey holds the Box API key (create one in the Upstash Console).
	EnvAPIKey = "UPSTASH_BOX_API_KEY"
	// EnvBaseURL optionally overrides DefaultBaseURL.
	EnvBaseURL = "UPSTASH_BOX_BASE_URL"

	// maxErrorBody caps how much of an error response we read and surface.
	maxErrorBody = 4 << 10
)

// Config configures a Client. Zero fields fall back to environment variables
// and then to the defaults above, mirroring the @upstash/box SDK resolution.
type Config struct {
	APIKey     string        // falls back to EnvAPIKey
	BaseURL    string        // falls back to EnvBaseURL, then DefaultBaseURL
	Timeout    time.Duration // defaults to DefaultTimeout
	HTTPClient *http.Client  // optional injection (tests); otherwise a default client is used
}

// Client talks to the Upstash Box API. It is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	httpClient *http.Client
}

// NewClient resolves configuration and returns a ready Client. An empty API
// key is allowed at construction so the UI can still probe Health() and show
// the "environment not ready" banner; requests then fail with KindMissingAPIKey.
func NewClient(cfg Config) *Client {
	apiKey := cfg.APIKey
	if apiKey == "" {
		apiKey = os.Getenv(EnvAPIKey)
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = os.Getenv(EnvBaseURL)
	}
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &Client{
		apiKey:     apiKey,
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		timeout:    timeout,
		httpClient: httpClient,
	}
}

// BaseURL returns the resolved API endpoint in use.
func (c *Client) BaseURL() string { return c.baseURL }

// Health probes whether the API is reachable and the configured key
// authenticates. The Box API exposes no dedicated health endpoint (verified
// against the @upstash/box SDK), so this performs the cheapest authenticated
// read — GET /v2/box — and discards the payload. Callers should bound it with
// a context deadline.
func (c *Client) Health(ctx context.Context) error {
	var boxes []Box
	return c.do(ctx, http.MethodGet, "/v2/box", nil, nil, &boxes)
}

// do executes one API request and decodes the JSON response into out when
// out is non-nil. A non-nil body is JSON-encoded and sent with a Content-Type
// header. An empty 2xx body leaves out untouched. Every failure is returned
// as an *APIError with a classified Kind; the API key never appears in error
// messages.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	op := method + " " + path
	if c.apiKey == "" {
		return &APIError{
			Kind:    KindMissingAPIKey,
			Op:      op,
			Message: fmt.Sprintf("%s is not set; create a key in the Upstash Console and export it before launching the app", EnvAPIKey),
		}
	}

	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return &APIError{Kind: KindAPIError, Op: op, Message: "encoding request body: " + err.Error()}
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(reqCtx, method, endpoint, reader)
	if err != nil {
		return &APIError{Kind: KindAPIError, Op: op, Message: err.Error()}
	}
	req.Header.Set("X-Box-Api-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return classifyTransportError(op, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return classifyHTTPError(op, resp)
	}
	if out == nil {
		return nil
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return &APIError{Kind: KindAPIError, StatusCode: resp.StatusCode, Op: op, Message: "reading response body: " + err.Error()}
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return &APIError{Kind: KindAPIError, StatusCode: resp.StatusCode, Op: op, Message: "decoding response body: " + err.Error()}
	}
	return nil
}
