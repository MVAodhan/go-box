// Package keychain stores and retrieves the Fly Sprites organization token
// in the macOS login keychain through the built-in `security` command-line
// tool. The token never touches SQLite or logs; environment variables take
// precedence over the stored value at startup.
package keychain

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const (
	service = "com.gobox.app"
	account = "sprites_token"
)

// Lookup returns the stored key. Any failure (missing item, locked keychain)
// surfaces as an error so callers can fall back gracefully.
func Lookup() (string, error) {
	out, err := exec.Command("security", "find-generic-password", "-s", service, "-a", account, "-w").Output()
	if err != nil {
		return "", fmt.Errorf("keychain: lookup failed: %w", err)
	}
	key := strings.TrimSpace(string(out))
	if key == "" {
		return "", errors.New("keychain: stored key is empty")
	}
	return key, nil
}

// Store saves (or replaces) the key; -U updates an existing item in place.
func Store(key string) error {
	if strings.TrimSpace(key) == "" {
		return errors.New("keychain: refusing to store an empty key")
	}
	out, err := exec.Command("security", "add-generic-password", "-U", "-s", service, "-a", account, "-w", key).CombinedOutput()
	if err != nil {
		return fmt.Errorf("keychain: storing key: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Delete removes the stored key. A missing item is treated as success.
func Delete() error {
	out, err := exec.Command("security", "delete-generic-password", "-s", service, "-a", account).CombinedOutput()
	if err == nil {
		return nil
	}
	msg := strings.ToLower(strings.TrimSpace(string(out)))
	if strings.Contains(msg, "could not be found") || strings.Contains(msg, "was not found") {
		return nil
	}
	return fmt.Errorf("keychain: deleting key: %w (%s)", err, msg)
}
