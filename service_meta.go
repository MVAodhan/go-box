package main

import (
	"fmt"

	"go-sbx/internal/keychain"
	"go-sbx/internal/terminal"
)

// KeyStored reports whether a Sprites token exists in the macOS keychain.
func (s *SandboxService) KeyStored() (bool, error) {
	_, err := keychain.Lookup()
	return err == nil, nil
}

// SaveSpritesToken stores the Sprites organization token in the macOS
// keychain. It is never written to SQLite or logs; environment variables take
// precedence at startup when set.
func (s *SandboxService) SaveSpritesToken(token string) error {
	return keychain.Store(token)
}

// ClearSpritesToken removes the stored token from the macOS keychain.
func (s *SandboxService) ClearSpritesToken() error {
	return keychain.Delete()
}

// SSHInfo returns the attach command for a sprite and whether the SSH private
// key is missing, so the UI can show remediation hints. The command is only
// buildable once the organization slug has been learned from the API.
func (s *SandboxService) SSHInfo(id string) SSHInfo {
	org := s.client.Org()
	var info SSHInfo
	if org != "" {
		info.Command = terminal.Command(id, org)
	}
	switch {
	case org == "":
		info.Hint = "Organization not known yet — it is learned from the first successful API call."
	case terminal.KeyMissing():
		info.KeyMissing = true
		info.Hint = "No SSH key found — run ssh-keygen to create one, then connect once to approve it for your Fly organization"
	}
	return info
}

// OpenTerminal opens an SSH session to the sprite in Terminal.app.
func (s *SandboxService) OpenTerminal(id string) error {
	org := s.client.Org()
	if org == "" {
		return fmt.Errorf("organization not known yet — wait for the first sync, then retry")
	}
	return terminal.Open(id, org)
}
