package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go-sbx/internal/sprites"
)

// createTimeout bounds sprite creation: the SDK's Create returns once the
// sprite is running, and pulling a custom image can take minutes.
const createTimeout = 6 * time.Minute

// spriteNameRe is the Sprites name rule: starts with a letter or digit, then
// letters, digits, `_`, `.`, or `-`; at most 64 bytes; no `--`.
var spriteNameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)

// CreateSandbox provisions a new sprite and waits for it to be running before
// returning, so the create dialog can surface API errors directly. Pulling a
// custom image can take minutes.
func (s *SandboxService) CreateSandbox(req CreateRequest) error {
	if err := validateCreateRequest(req); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), createTimeout)
	defer cancel()
	if _, err := s.client.Create(ctx, sprites.CreateParams{
		Name:      req.Name,
		Image:     req.Image,
		CPUs:      req.CPUs,
		RAMGb:     req.RAMGb,
		DiskGb:    req.DiskGb,
		KeepAwake: req.KeepAwake,
	}); err != nil {
		return err
	}
	piErr := s.configurePi(ctx, req.Name)
	s.reconcileAndPublish()
	if piErr != nil {
		return fmt.Errorf("sandbox created, but failed to configure Pi: %w", piErr)
	}
	return nil
}

// DeleteSandbox destroys a sprite and its filesystem. This is irreversible.
// On success the cached row is flagged deleted (kept for history) and the
// dashboard is republished so the box drops out of the active list.
func (s *SandboxService) DeleteSandbox(id string) error {
	if err := validateSpriteName(id); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := s.client.Delete(ctx, id); err != nil {
		return err
	}
	if err := s.st.MarkDeleted(ctx, id); err != nil {
		return err
	}
	s.reconcileAndPublish()
	return nil
}

// validateCreateRequest rejects names and resource values the Sprites API
// would refuse, with a message the user can act on.
func validateCreateRequest(req CreateRequest) error {
	if err := validateSpriteName(req.Name); err != nil {
		return err
	}
	if req.CPUs < 1 || req.CPUs > 16 {
		return fmt.Errorf("cpus must be between 1 and 16")
	}
	if req.RAMGb < 0 || req.RAMGb > 32 {
		return fmt.Errorf("ram must be between 0 and 32 GiB")
	}
	if req.DiskGb < 0 || req.DiskGb > 1024 {
		return fmt.Errorf("disk must be between 0 and 1024 GiB")
	}
	return nil
}

// validateSpriteName enforces the Sprites name rule.
func validateSpriteName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("name is required: a sprite's name is its identity and hostname")
	}
	if !spriteNameRe.MatchString(name) || strings.Contains(name, "--") {
		return fmt.Errorf("name must start with a letter or digit, use only letters, digits, _ . -, and contain no --")
	}
	return nil
}
