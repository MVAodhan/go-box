package sprites

import (
	"context"
	"fmt"

	spritesapi "github.com/superfly/sprites-go/v2"
)

const (
	// openRouterProvider is the connector provider key for OpenRouter.
	openRouterProvider = "openrouter"
	// gatewayHost is the in-sprite connector gateway host on Sprites 2. A
	// process inside a Sprite reaches connectors here; the gateway authenticates
	// by Sprite identity and injects the stored credential, so the Sprite never
	// holds an API key.
	gatewayHost = "http://sprite.internal"
)

// OpenRouterGatewayBaseURL returns the in-sprite gateway base URL for the
// organization's OpenRouter connector. The URL ends in /v1 so a client that
// appends /chat/completions (Pi's openai-completions API) reaches the gateway's
// OpenRouter chat-completions endpoint. It returns an error when the
// organization has no OpenRouter connector.
func (c *Client) OpenRouterGatewayBaseURL(ctx context.Context) (string, error) {
	if err := c.guard(); err != nil {
		return "", err
	}
	resp, err := c.sdk.Connectors.List(ctx, spritesapi.ConnectorListParams{
		Provider: spritesapi.Some(openRouterProvider),
	})
	if err != nil {
		return "", classify(err, "GET /oauth/connections")
	}
	if len(resp.Connections) == 0 {
		return "", fmt.Errorf("no openrouter connector is configured for this organization")
	}
	return fmt.Sprintf("%s/v1/gateway/%s/%s/v1", gatewayHost, openRouterProvider, resp.Connections[0].ID), nil
}
