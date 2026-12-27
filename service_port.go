package main

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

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
	if boxURL, boxName := s.resolveSandboxURL(ctx, id); boxURL != "" {
		s.openPreviewWindow(boxName, boxURL)
	}
	return nil
}

// resolveSandboxURL returns the sprite's public URL and display name, checking
// the latest dashboard snapshot first and falling back to a direct API fetch.
func (s *SandboxService) resolveSandboxURL(ctx context.Context, id string) (string, string) {
	s.snapMu.Lock()
	for _, sb := range s.snap.Sandboxes {
		if sb.ID == id && sb.URL != "" {
			name := sb.Name
			if name == "" {
				name = sb.ID
			}
			s.snapMu.Unlock()
			return sb.URL, name
		}
	}
	s.snapMu.Unlock()

	sp, err := s.client.Get(ctx, id)
	if err != nil || sp == nil || sp.URL == "" {
		return "", id
	}
	name := sp.Name
	if name == "" {
		name = sp.ID
	}
	return sp.URL, name
}

// openPreviewWindow opens a second resizable Wails window hosting an iframe
// pointed at the exposed sandbox URL.
func (s *SandboxService) openPreviewWindow(title, targetURL string) {
	s.mu.Lock()
	app := s.app
	s.mu.Unlock()
	if app == nil || targetURL == "" {
		return
	}
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            title,
		Width:            1200,
		Height:           800,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/?preview=" + url.QueryEscape(targetURL),
	})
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
