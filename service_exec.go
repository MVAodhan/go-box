package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// execTimeout bounds a one-shot command: the sprite kills it after this long,
// so the client deadline sits slightly above it.
const execTimeout = 2 * time.Minute

// ExecCommand runs a shell command once inside the sandbox and returns its
// captured output and exit status. The command goes through `sh -c`, so pipes
// and redirections work; a nonzero exit is data (ExitCode), not an error.
func (s *SandboxService) ExecCommand(id string, command string) (ExecResult, error) {
	if err := validateSpriteName(id); err != nil {
		return ExecResult{}, err
	}
	command = strings.TrimSpace(command)
	if command == "" {
		return ExecResult{}, fmt.Errorf("command is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), execTimeout+10*time.Second)
	defer cancel()
	res, err := s.client.RunCommand(ctx, id, []string{"sh", "-c", command}, execTimeout)
	if err != nil {
		return ExecResult{}, err
	}
	return ExecResult{Stdout: res.Stdout, Stderr: res.Stderr, ExitCode: res.ExitCode}, nil
}
