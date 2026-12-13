package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go-sbx/internal/keychain"
	"go-sbx/internal/terminal"
)

// Settings keys stored in the SQLite settings table. Secrets are never
// stored here — UPSTASH_BOX_API_KEY stays in the environment.
const (
	settingPollInterval   = "poll_interval_sec"
	settingDefaultRuntime = "default_runtime"
	settingDefaultSize    = "default_size"

	defaultPollIntervalSec = 5
	minPollIntervalSec     = 2
	maxPollIntervalSec     = 300

	defaultRuntime = "node"
	defaultSize    = "small"
)

// validRuntimes / validSizes mirror the Upstash Box SDK type definitions;
// anything else would fail at the API, so reject it here with a clear message.
var validRuntimes = map[string]bool{
	"node": true, "python": true, "golang": true, "ruby": true, "rust": true,
	"node-alpine": true, "python-alpine": true, "golang-alpine": true,
	"ruby-alpine": true, "rust-alpine": true,
}

var validSizes = map[string]bool{"small": true, "medium": true, "large": true}

// RecentOperations returns recent operation history from the local store.
func (s *SandboxService) RecentOperations(limit int) ([]Operation, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	recs, err := s.st.RecentOperations(ctx, limit)
	if err != nil {
		return nil, err
	}
	ops := make([]Operation, 0, len(recs))
	for _, r := range recs {
		name := r.BoxName
		if name == "" {
			name = r.BoxID
		}
		ops = append(ops, Operation{
			ID: r.ID, SandboxName: name, Op: r.Op, Status: r.Status,
			Detail: r.Detail, StartedAt: r.StartedAt, FinishedAt: r.FinishedAt,
		})
	}
	return ops, nil
}

// UpdateSandboxMetadata persists app-owned metadata for a box (display name,
// notes, tags, pin) and republishes the dashboard so the table reflects it
// immediately. Fails with sql.ErrNoRows when the box is unknown locally.
func (s *SandboxService) UpdateSandboxMetadata(id, displayName, notes, tags string, pinned bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := s.st.SetMetadata(ctx, id, displayName, notes, tags, pinned); err != nil {
		return err
	}
	s.reconcileAndPublish()
	return nil
}

// Settings returns the effective app settings, applying defaults for unset or
// invalid stored values.
func (s *SandboxService) Settings() (AppSettings, error) {
	settings := AppSettings{
		PollIntervalSec: defaultPollIntervalSec,
		DefaultRuntime:  defaultRuntime,
		DefaultSize:     defaultSize,
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()

	v, ok, err := s.st.Setting(ctx, settingPollInterval)
	if err != nil {
		return AppSettings{}, err
	}
	if ok {
		if sec, perr := strconv.Atoi(v); perr == nil && sec >= minPollIntervalSec && sec <= maxPollIntervalSec {
			settings.PollIntervalSec = sec
		}
	}
	if v, ok, err := s.st.Setting(ctx, settingDefaultRuntime); err != nil {
		return AppSettings{}, err
	} else if ok && validRuntimes[v] {
		settings.DefaultRuntime = v
	}
	if v, ok, err := s.st.Setting(ctx, settingDefaultSize); err != nil {
		return AppSettings{}, err
	} else if ok && validSizes[v] {
		settings.DefaultSize = v
	}
	return settings, nil
}

// SaveSettings validates and persists settings, applies the poll interval to
// the running loop immediately, and returns the effective settings.
func (s *SandboxService) SaveSettings(req AppSettings) (AppSettings, error) {
	if req.PollIntervalSec < minPollIntervalSec || req.PollIntervalSec > maxPollIntervalSec {
		return AppSettings{}, fmt.Errorf("poll interval must be between %d and %d seconds",
			minPollIntervalSec, maxPollIntervalSec)
	}
	if !validRuntimes[req.DefaultRuntime] {
		return AppSettings{}, fmt.Errorf("invalid runtime %q", req.DefaultRuntime)
	}
	if !validSizes[req.DefaultSize] {
		return AppSettings{}, fmt.Errorf("invalid size %q", req.DefaultSize)
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	values := map[string]string{
		settingPollInterval:   strconv.Itoa(req.PollIntervalSec),
		settingDefaultRuntime: req.DefaultRuntime,
		settingDefaultSize:    req.DefaultSize,
	}
	for key, value := range values {
		if err := s.st.SetSetting(ctx, key, value); err != nil {
			return AppSettings{}, err
		}
	}
	s.pollSec.Store(int32(req.PollIntervalSec))
	return req, nil
}

// loadPollInterval reads the persisted poll interval, returning 0 when unset
// or unparseable so callers can keep their default.
func (s *SandboxService) loadPollInterval() int {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	v, ok, err := s.st.Setting(ctx, settingPollInterval)
	if err != nil || !ok {
		return 0
	}
	sec, err := strconv.Atoi(v)
	if err != nil || sec < minPollIntervalSec || sec > maxPollIntervalSec {
		return 0
	}
	return sec
}

// KeyStored reports whether a Box API key exists in the macOS keychain.
func (s *SandboxService) KeyStored() (bool, error) {
	_, err := keychain.Lookup()
	return err == nil, nil
}

// SaveBoxKey stores the Box API key in the macOS keychain. It is never
// written to SQLite or logs; environment variables take precedence at
// startup when set.
func (s *SandboxService) SaveBoxKey(key string) error {
	return keychain.Store(key)
}

// ClearBoxKey removes the stored key from the macOS keychain.
func (s *SandboxService) ClearBoxKey() error {
	return keychain.Delete()
}

// SSHInfo returns the attach command for a box and whether the registered
// SSH private key is missing, so the UI can show remediation hints.
func (s *SandboxService) SSHInfo(id string) SSHInfo {
	info := SSHInfo{Command: terminal.Command(s.sshHost(), id)}
	if terminal.KeyMissing() {
		info.KeyMissing = true
		info.Hint = "SSH key ~/.ssh/upstash_box not found — register a public key in the Upstash Console and save the private key there"
	}
	return info
}

// OpenTerminal opens an SSH session to the box in Terminal.app.
func (s *SandboxService) OpenTerminal(id string) error {
	return terminal.Open(s.sshHost(), id)
}

// sshHost derives the SSH hostname from the configured API endpoint
// (https://us-east-1.box.upstash.com → us-east-1.box.upstash.com).
func (s *SandboxService) sshHost() string {
	base := s.client.BaseURL()
	if i := strings.Index(base, "://"); i >= 0 {
		base = base[i+3:]
	}
	return strings.TrimSuffix(base, "/")
}
