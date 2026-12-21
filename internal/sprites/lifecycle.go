package sprites

import (
	"context"

	spritesapi "github.com/superfly/sprites-go/v2"
)

// CreateParams describes a new sprite. Only Name is required; the rest fall
// back to the API's defaults (base image, 8 vCPU, 4 GiB RAM, 100 GiB disk,
// warm auto-idle).
type CreateParams struct {
	Name      string  // required; the sprite's identity and hostname
	Image     string  // optional OCI image with an explicit tag or digest
	CPUs      int64   // 1-16 (API default 8)
	RAMGb     float64 // GiB, up to 32 (API default 4)
	DiskGb    float64 // GiB (API default 100)
	KeepAwake bool    // auto_idle off: never sleeps on idle
}

// Create provisions a new sprite and returns it once it is running. Pulling a
// custom image can take minutes, so callers should allow a generous deadline.
func (c *Client) Create(ctx context.Context, p CreateParams) (*Sprite, error) {
	if err := c.guard(); err != nil {
		return nil, err
	}
	params := spritesapi.SpriteCreateParams{Name: p.Name}
	config := spritesapi.SpriteConfigParams{}
	if p.Image != "" {
		config.ImageURL = spritesapi.Some(p.Image)
	}
	if p.CPUs > 0 {
		config.MaxCPUs = spritesapi.Some(p.CPUs)
	}
	if p.RAMGb > 0 {
		config.MaxRAMGb = spritesapi.Some(p.RAMGb)
	}
	if p.DiskGb > 0 {
		config.MaxDiskGb = spritesapi.Some(p.DiskGb)
	}
	if p.KeepAwake {
		never := false
		config.AutoIdle = spritesapi.AutoIdle{Bool: &never}
	}
	params.Config = config

	resp, err := c.sdk.Sprites.Create(ctx, params)
	if err != nil {
		return nil, classify(err, "POST /sprites")
	}
	c.setOrg(resp.Organization)
	s := spriteFromResponse(resp)
	return &s, nil
}

// Delete destroys a sprite and its filesystem. This is irreversible. The API
// answers 204 on success and 404 not_found when the sprite does not exist
// (the SDK sends Sprites-Delete-Policy: require-existing), which classify maps
// onto KindNotFound.
func (c *Client) Delete(ctx context.Context, name string) error {
	if err := c.guard(); err != nil {
		return err
	}
	if err := c.sdk.Sprites.Delete(ctx, name); err != nil {
		return classify(err, "DELETE /sprites/"+name)
	}
	return nil
}
