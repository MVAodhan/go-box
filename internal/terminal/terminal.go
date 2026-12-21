// Package terminal opens interactive SSH sessions to Fly Sprites in the
// user's macOS Terminal.app. It is intentionally tiny: build the command,
// check a key exists, hand off to osascript.
//
// Every sprite is reachable over SSH at NAME--default--ORG@sprites.dev using
// the user's own SSH key (docs.fly.io/sprites/sprites-2/ssh). The first
// connection with a new key prints a code and URL to approve it for the
// organization; after that the key works without asking again.
package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// SSHHost is the Sprites SSH endpoint.
const SSHHost = "sprites.dev"

// keyCandidates are the default private keys ssh tries when no -i is given.
var keyCandidates = []string{
	"~/.ssh/id_ed25519",
	"~/.ssh/id_rsa",
	"~/.ssh/id_ecdsa",
}

// Command builds the SSH attach command for a sprite in the given org.
func Command(spriteName, org string) string {
	return fmt.Sprintf("ssh %s--default--%s@%s", spriteName, org, SSHHost)
}

// KeyMissing reports whether none of the default SSH private keys exist yet.
func KeyMissing() bool {
	for _, candidate := range keyCandidates {
		path, err := expandHome(candidate)
		if err != nil {
			continue
		}
		if _, err := os.Stat(path); err == nil {
			return false
		}
	}
	return true
}

// Open runs the SSH attach command for a sprite in Terminal.app via osascript.
// It returns a remediation error when no SSH key is found.
func Open(spriteName, org string) error {
	if KeyMissing() {
		return fmt.Errorf(
			"no SSH key found — run ssh-keygen to create one, then connect once to approve it for your Fly organization",
		)
	}
	cmd := Command(spriteName, org)
	script := fmt.Sprintf(
		"tell application \"Terminal\"\nactivate\ndo script \"%s\"\nend tell",
		escapeAppleScript(cmd),
	)
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("terminal: opening Terminal.app: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// escapeAppleScript escapes double quotes for embedding in an AppleScript
// string literal.
func escapeAppleScript(s string) string {
	return strings.ReplaceAll(s, `"`, `\"`)
}

// expandHome resolves a leading ~ to the user's home directory.
func expandHome(p string) (string, error) {
	if !strings.HasPrefix(p, "~/") {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, p[2:]), nil
}
