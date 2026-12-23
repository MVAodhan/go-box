package sprites

import (
	"context"

	spritesapi "github.com/superfly/sprites-go/v2"
)

// ServiceParams describes a service to register or update on a sprite. Port is
// the port the service listens on. Command is an optional shell command for
// Sprites to run; when it is empty the service is endpoint-only and simply
// routes to a process that is already running inside the sprite.
type ServiceParams struct {
	Port    int64
	Command string
}

// SetService creates or replaces a named service on a sprite. The default
// `http` service serves the sprite's URL and cannot be deleted, but it can be
// changed with this PUT — which is how "expose a port" repoints the URL.
func (c *Client) SetService(ctx context.Context, spriteName, serviceName string, p ServiceParams) error {
	if err := c.guard(); err != nil {
		return err
	}
	params := spritesapi.ServiceDefinitionParams{
		Endpoint: spritesapi.Some(spritesapi.ServiceEndpointParams{
			Port:     spritesapi.Some(p.Port),
			Protocol: spritesapi.ServiceProtocolHTTP,
		}),
	}
	if p.Command != "" {
		params.Process = spritesapi.Some(spritesapi.ServiceProcessParams{
			Shell: spritesapi.Some(p.Command),
		})
	}
	op := "PUT /sprites/" + spriteName + "/services/" + serviceName
	stream, err := c.sdk.Sprites.Services.Set(ctx, spriteName, serviceName, params)
	if err != nil {
		return classify(err, op)
	}
	defer stream.Close()
	for stream.Next() {
		// Drain the event stream; failures surface through Err.
	}
	if err := stream.Err(); err != nil {
		return classify(err, op)
	}
	return nil
}

// SetURLPublic makes the sprite's URL publicly accessible without a token. The
// URL is served by the default `http` service; this sets the sprite's URL auth
// to `public`. URL settings are sent as a sprite update of their own (they
// answer with JSON, unlike the NDJSON stream other updates use).
func (c *Client) SetURLPublic(ctx context.Context, name string) error {
	if err := c.guard(); err != nil {
		return err
	}
	_, err := c.sdk.Sprites.Update(ctx, name, spritesapi.SpriteUpdateParams{
		URLSettings: spritesapi.URLSettingsUpdateRequest{
			Auth: spritesapi.URLAuthPublic,
		},
	})
	if err != nil {
		return classify(err, "PUT /sprites/"+name)
	}
	return nil
}

// ServingPort returns the port the sprite's default `http` service listens on —
// the port the sprite's public URL serves. Sprites defaults this to 8080, and it
// changes when a port is exposed via SetService. It reads the single service
// (not the whole sprite), so it is cheap enough to call when a box is selected.
func (c *Client) ServingPort(ctx context.Context, name string) (int64, error) {
	if err := c.guard(); err != nil {
		return 0, err
	}
	resp, err := c.sdk.Sprites.Services.Get(ctx, name, "http")
	if err != nil {
		return 0, classify(err, "GET /sprites/"+name+"/services/http")
	}
	if resp.Data.Endpoint != nil && resp.Data.Endpoint.Port != nil {
		return *resp.Data.Endpoint.Port, nil
	}
	return 0, nil
}
