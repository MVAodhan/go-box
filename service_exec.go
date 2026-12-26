package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"go-sbx/internal/sprites"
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

// TerminalStart opens an interactive TTY exec session inside the sandbox and
// begins streaming its output via `terminal:output` / `terminal:exit` events.
// Returns the session ID used by TerminalWrite, TerminalResize, and TerminalClose.
func (s *SandboxService) TerminalStart(id string, rows int, cols int) (string, error) {
	if err := validateSpriteName(id); err != nil {
		return "", err
	}
	if rows <= 0 {
		rows = 24
	}
	if cols <= 0 {
		cols = 80
	}

	sess, err := s.client.StartTerminal(context.Background(), id, rows, cols)
	if err != nil {
		return "", err
	}

	sessionID := sess.ID()
	s.termMu.Lock()
	if s.terminals == nil {
		s.terminals = make(map[string]*sprites.TerminalSession)
	}
	s.terminals[sessionID] = sess
	s.termMu.Unlock()

	go s.pumpTerminal(sessionID, sess)
	return sessionID, nil
}

// TerminalWrite forwards raw keystrokes/bytes from xterm into the session's PTY.
func (s *SandboxService) TerminalWrite(sessionID string, data string) error {
	sess := s.getTerminal(sessionID)
	if sess == nil {
		return fmt.Errorf("terminal session not found")
	}
	_, err := sess.Write([]byte(data))
	return err
}

// TerminalResize updates the remote PTY size to match xterm's fitted dimensions.
func (s *SandboxService) TerminalResize(sessionID string, rows int, cols int) error {
	sess := s.getTerminal(sessionID)
	if sess == nil {
		return nil
	}
	return sess.Resize(rows, cols)
}

// TerminalClose terminates an active terminal session and removes it from the map.
func (s *SandboxService) TerminalClose(sessionID string) error {
	s.termMu.Lock()
	sess := s.terminals[sessionID]
	delete(s.terminals, sessionID)
	s.termMu.Unlock()
	if sess == nil {
		return nil
	}
	return sess.Close()
}

func (s *SandboxService) getTerminal(sessionID string) *sprites.TerminalSession {
	s.termMu.Lock()
	defer s.termMu.Unlock()
	return s.terminals[sessionID]
}

// pumpTerminal forwards PTY output chunks to the frontend until EOF, then waits
// for the exit status and emits terminal:exit.
func (s *SandboxService) pumpTerminal(sessionID string, sess *sprites.TerminalSession) {
	buf := make([]byte, 4096)
	for {
		n, err := sess.Read(buf)
		if n > 0 {
			s.emit("terminal:output", TerminalOutputEvent{
				SessionID: sessionID,
				Data:      base64.StdEncoding.EncodeToString(buf[:n]),
			})
		}
		if err != nil {
			break
		}
	}

	code, waitErr := sess.Wait()

	s.termMu.Lock()
	delete(s.terminals, sessionID)
	s.termMu.Unlock()

	ev := TerminalExitEvent{SessionID: sessionID, ExitCode: code}
	if waitErr != nil && waitErr != context.Canceled {
		ev.Error = waitErr.Error()
	}
	s.emit("terminal:exit", ev)
}

func (s *SandboxService) emit(name string, payload any) {
	s.mu.Lock()
	app := s.app
	s.mu.Unlock()
	if app != nil {
		app.Event.Emit(name, payload)
	}
}
