package sprites

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync"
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

// TerminalSession wraps an interactive TTY exec session running inside a
// sprite. Stdout and stderr are merged by the Sprites API when TTY is true.
type TerminalSession struct {
	id        string
	cmd       *spritesapi.Cmd
	stdin     io.WriteCloser
	stdout    io.ReadCloser
	cancel    context.CancelFunc
	closeOnce sync.Once
}

// StartTerminal opens an interactive shell session with a PTY on the sprite.
// Prefers a login bash shell when available and falls back to POSIX sh for
// minimal images.
func (c *Client) StartTerminal(ctx context.Context, sprite string, rows, cols int) (*TerminalSession, error) {
	if err := c.guard(); err != nil {
		return nil, err
	}

	sessionCtx, cancel := context.WithCancel(ctx)
	cmd := c.sdk.Sprites.Exec.Command(
		sprite,
		"sh", "-c", "if command -v bash >/dev/null 2>&1; then exec bash -l; else exec sh; fi",
	)
	cmd.TTY = true
	cmd.Rows = rows
	cmd.Cols = cols
	cmd.Env = []string{"TERM=xterm-256color"}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, classify(err, "terminal stdin")
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, classify(err, "terminal stdout")
	}

	if err := cmd.Start(sessionCtx); err != nil {
		cancel()
		return nil, classify(err, "start terminal")
	}

	return &TerminalSession{
		id:     cmd.SessionID(),
		cmd:    cmd,
		stdin:  stdin,
		stdout: stdout,
		cancel: cancel,
	}, nil
}

// ID returns the Sprites exec session ID.
func (t *TerminalSession) ID() string { return t.id }

// Read reads raw terminal output bytes from the session.
func (t *TerminalSession) Read(p []byte) (int, error) { return t.stdout.Read(p) }

// Write sends raw terminal input bytes (keystrokes, escape sequences) to the
// session.
func (t *TerminalSession) Write(p []byte) (int, error) { return t.stdin.Write(p) }

// Resize updates the remote PTY dimensions.
func (t *TerminalSession) Resize(rows, cols int) error {
	if rows <= 0 || cols <= 0 {
		return nil
	}
	return t.cmd.Resize(rows, cols)
}

// Wait blocks until the session ends and returns its exit code. A nonzero exit
// is returned as (code, nil); transport or cancellation failures return an err.
func (t *TerminalSession) Wait() (int, error) {
	err := t.cmd.Wait()
	var exitErr *spritesapi.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.Code, nil
	}
	return 0, err
}

// Close terminates the session and releases its pipes.
func (t *TerminalSession) Close() error {
	t.closeOnce.Do(func() {
		_ = t.stdin.Close()
		t.cancel()
	})
	return nil
}
