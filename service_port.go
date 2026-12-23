package main

import (
	"context"
	"fmt"
	"strings"

	"go-sbx/internal/sprites"
)

// ExposePort points the box's http service at a port so the box's URL serves the
// app running there. Every sprite has a default `http` service (port 8080) that
// serves its URL and cannot be deleted, but it can be changed — this repoints it.
// When a command is given, Sprites runs it to start the server; when blank, the
// URL routes to a server that is already running in the box. When Public is set,
// the box's URL is also made publicly accessible (no token required).
func (s *SandboxService) ExposePort(id string, req ExposePortRequest) error {
	if err := validateExposePortRequest(req); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := s.client.SetService(ctx, id, "http", sprites.ServiceParams{
		Port:    req.Port,
		Command: strings.TrimSpace(req.Command),
	}); err != nil {
		return err
	}
	if req.Public {
		if err := s.client.SetURLPublic(ctx, id); err != nil {
			return fmt.Errorf("port exposed, but failed to make the URL public: %w", err)
		}
	}
	return nil
}

// ServingPort returns the port the box's public URL serves — the port of its
// default `http` service. The detail panel shows it so you can confirm which
// port a box is exposing.
func (s *SandboxService) ServingPort(id string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	return s.client.ServingPort(ctx, id)
}

// validateExposePortRequest rejects port values the Sprites API would refuse.
func validateExposePortRequest(req ExposePortRequest) error {
	if req.Port < 1 || req.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	return nil
}
