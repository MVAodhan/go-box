package sprites

import (
	spritesapi "github.com/superfly/sprites-go/v2"
)

// Statuses reported by the Sprites API (sprites.SpriteRunningStatus).
const (
	StatusRunning   = "running"
	StatusWarm      = "warm"      // stopped with its runtime kept; wakes in ~1s
	StatusSuspended = "suspended" // stopped with memory saved; resumes in place
	StatusCold      = "cold"      // stopped; filesystem only
	StatusError     = "error"
	StatusDeleting  = "deleting"
)

// Sprite is one cloud sandbox as the app sees it, mapped from the SDK's
// SpriteResponse. Name is the sprite's identity within the organization and
// the handle every endpoint takes.
type Sprite struct {
	ID                  string // sprite UUID
	Name                string // identity within the organization
	Organization        string
	URL                 string // public URL of the http service ("" when unset)
	Status              string // one of the Status* constants
	Labels              []string
	Image               string  // OCI image ("" = Sprites base image)
	CPUs                int64   // 0 when unset (API default 8)
	RAMGb               float64 // 0 when unset (API default 4)
	DiskGb              float64 // 0 when unset (API default 100)
	AutoIdle            string  // "" (default warm) | warm | suspend | off
	KeepAwake           bool    // auto_idle disabled: never sleeps on idle
	EphemeralDisk       bool
	LastError           string
	CurrentCheckpointID string
	CreatedAt           int64 // Unix seconds
	UpdatedAt           int64
	LastRunningAt       int64
}

// spriteFromResponse maps the SDK's list/get payload onto the app type.
func spriteFromResponse(r *spritesapi.SpriteResponse) Sprite {
	s := Sprite{
		ID:           r.ID,
		Name:         r.Name,
		Organization: r.Organization,
		Status:       string(r.Status),
		Labels:       r.Labels,
		CreatedAt:    r.CreatedAt.Unix(),
		UpdatedAt:    r.UpdatedAt.Unix(),
	}
	if r.URL != nil {
		s.URL = *r.URL
	}
	if r.LastRunningAt != nil {
		s.LastRunningAt = r.LastRunningAt.Unix()
	}
	if r.LastError != nil {
		s.LastError = *r.LastError
	}
	if r.CurrentCheckpointID != nil {
		s.CurrentCheckpointID = *r.CurrentCheckpointID
	}
	applyConfig(&s, r.Config)
	return s
}

// applyConfig copies the resource and idle-policy fields of a sprite config,
// translating auto_idle into the app's AutoIdle/KeepAwake pair.
func applyConfig(s *Sprite, c *spritesapi.SpriteConfig) {
	if c == nil {
		return
	}
	if c.ImageURL != nil {
		s.Image = *c.ImageURL
	}
	if c.MaxCPUs != nil {
		s.CPUs = *c.MaxCPUs
	}
	if c.MaxRAMGb != nil {
		s.RAMGb = *c.MaxRAMGb
	}
	if c.MaxDiskGb != nil {
		s.DiskGb = *c.MaxDiskGb
	}
	if c.EphemeralDisk != nil {
		s.EphemeralDisk = *c.EphemeralDisk
	}
	switch {
	case c.AutoIdle.Bool != nil && !*c.AutoIdle.Bool:
		s.AutoIdle, s.KeepAwake = "off", true
	case c.AutoIdle.AutoIdleMode != nil:
		s.AutoIdle = string(*c.AutoIdle.AutoIdleMode)
	}
}
