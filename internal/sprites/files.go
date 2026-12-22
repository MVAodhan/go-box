package sprites

import (
	"bytes"
	"context"

	spritesapi "github.com/superfly/sprites-go/v2"
)

// WriteFile writes content to a file inside the sprite at path, creating parent
// directories as needed. The sprite is started if it is stopped. The body is
// sent as application/octet-stream, so the file receives the raw bytes.
func (c *Client) WriteFile(ctx context.Context, name, path string, content []byte) error {
	if err := c.guard(); err != nil {
		return err
	}
	_, err := c.sdk.Sprites.Files.Write(ctx, name, spritesapi.FileWriteParams{
		Path:         path,
		MkdirParents: spritesapi.Some(true),
	}, bytes.NewReader(content))
	if err != nil {
		return classify(err, "PUT /sprites/"+name+"/fs/write")
	}
	return nil
}
