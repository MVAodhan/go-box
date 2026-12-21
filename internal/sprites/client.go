// Package sprites is a thin adapter over the Fly Sprites Go SDK
// (github.com/superfly/sprites-go/v2). It keeps the SDK's wire types out of
// the service layer, maps Sprites onto the app's box/snapshot vocabulary, and
// classifies failures the way the UI's health banner expects.
//
// Wire facts verified against the SDK source and docs.fly.io/sprites (2026-12):
//
//   - Base URL: https://api.sprites.dev/v1 (override: SPRITES_BASE_URL)
//   - Auth: Authorization: Bearer <org token> from SPRITES_TOKEN
//   - Sprites are identified by name within the organization; every endpoint
//     takes the name, not the UUID.
//   - Create returns once the sprite is running; pulling a custom image can
//     take minutes, so callers should allow a generous deadline.
package sprites

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync/atomic"

	spritesapi "github.com/superfly/sprites-go/v2"
)

const (
	// DefaultBaseURL is the production Sprites API endpoint.
	DefaultBaseURL = "https://api.sprites.dev/v1"
	// EnvToken holds the organization token (create one at
	// fly.io/dashboard/<org>/sprites/tokens).
	EnvToken = "SPRITES_TOKEN"
	// EnvBaseURL optionally overrides DefaultBaseURL.
	EnvBaseURL = "SPRITES_BASE_URL"
)

// Config configures a Client. Zero fields fall back to environment variables
// and then to the defaults above.
type Config struct {
	Token      string       // falls back to EnvToken
	BaseURL    string       // falls back to EnvBaseURL, then DefaultBaseURL
	HTTPClient *http.Client // optional injection (tests); otherwise the SDK default
}

// Client talks to the Sprites API. It is safe for concurrent use.
type Client struct {
	sdk     *spritesapi.Client
	token   string
	baseURL string
	org     atomic.Value // organization slug, set by the latest list/get/create
}

// NewClient resolves configuration and returns a ready Client. An empty token
// is allowed at construction so the UI can still show the "environment not
// ready" banner; requests then fail with KindMissingToken.
func NewClient(cfg Config) *Client {
	token := cfg.Token
	if token == "" {
		token = os.Getenv(EnvToken)
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = os.Getenv(EnvBaseURL)
	}
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	opts := []spritesapi.Option{
		spritesapi.WithToken(token),
		spritesapi.WithBaseURL(baseURL),
		spritesapi.WithUserAgent("go-box"),
	}
	if cfg.HTTPClient != nil {
		opts = append(opts, spritesapi.WithHTTPClient(cfg.HTTPClient))
	}
	return &Client{
		sdk:     spritesapi.NewClient(opts...),
		token:   token,
		baseURL: strings.TrimSuffix(baseURL, "/"),
	}
}

// BaseURL returns the resolved API endpoint in use.
func (c *Client) BaseURL() string { return c.baseURL }

// Org returns the organization slug learned from the most recent successful
// list, get, or create call, or "" before the first one. The SSH attach
// address (NAME--default--ORG@sprites.dev) needs it.
func (c *Client) Org() string {
	v, _ := c.org.Load().(string)
	return v
}

func (c *Client) setOrg(org string) {
	if org != "" {
		c.org.Store(org)
	}
}

// guard reports the missing-token failure client-side so the UI can show a
// remediation hint without waiting for a 401 round trip.
func (c *Client) guard() error {
	if c.token == "" {
		return &APIError{
			Kind: KindMissingToken,
			Op:   "sprites",
			Message: fmt.Sprintf(
				"%s is not set; create an organization token at fly.io/dashboard/<org>/sprites/tokens and export it before launching the app",
				EnvToken,
			),
		}
	}
	return nil
}
