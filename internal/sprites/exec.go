package sprites

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"time"

	spritesapi "github.com/superfly/sprites-go/v2"
)

// ExecResult is the outcome of a one-shot command run inside a sprite: the
// captured streams plus the exit status (0 when the command succeeded).
type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// RunCommand executes argv once inside the sprite and waits for it to exit.
// The sprite kills the command after timeout. A nonzero exit is reported
// through ExecResult.ExitCode, not as an error; transport and API failures
// are classified like every other Client call.
func (c *Client) RunCommand(ctx context.Context, sprite string, argv []string, timeout time.Duration) (ExecResult, error) {
	if err := c.guard(); err != nil {
		return ExecResult{}, err
	}

	var stdout, stderr bytes.Buffer
	cmd := c.sdk.Sprites.Exec.Command(sprite, argv[0], argv[1:]...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run(ctx, timeout)
	res := ExecResult{Stdout: stdout.String(), Stderr: stderr.String()}

	var exitErr *spritesapi.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.Code
		return res, nil
	}
	if err != nil {
		return res, classify(err, "exec "+strings.Join(argv, " "))
	}
	return res, nil
}
