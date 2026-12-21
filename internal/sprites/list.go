package sprites

import (
	"context"

	spritesapi "github.com/superfly/sprites-go/v2"
)

// List returns every sprite visible to the token, paging through the
// organization's sprites.
func (c *Client) List(ctx context.Context) ([]Sprite, error) {
	if err := c.guard(); err != nil {
		return nil, err
	}
	params := spritesapi.SpriteListParams{MaxResults: spritesapi.Some(int64(500))}
	var out []Sprite
	for resp, err := range c.sdk.Sprites.ListAll(ctx, params) {
		if err != nil {
			return nil, classify(err, "GET /sprites")
		}
		c.setOrg(resp.Organization)
		out = append(out, spriteFromResponse(resp))
	}
	return out, nil
}

// Get fetches a single sprite by name.
func (c *Client) Get(ctx context.Context, name string) (*Sprite, error) {
	if err := c.guard(); err != nil {
		return nil, err
	}
	resp, err := c.sdk.Sprites.Get(ctx, name)
	if err != nil {
		return nil, classify(err, "GET /sprites/"+name)
	}
	c.setOrg(resp.Organization)
	s := spriteFromResponse(resp)
	return &s, nil
}
