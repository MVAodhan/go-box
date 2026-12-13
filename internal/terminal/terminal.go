// Package terminal opens interactive SSH sessions to Upstash Boxes in the
// user's macOS Terminal.app. It is intentionally tiny: build the command,
// check the key exists, hand off to osascript.
package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// KeyPath is the conventional location of the registered SSH private key.
const KeyPath = "~/.ssh/upstash_box"

// Command builds the SSH attach command for a box on the given host.
func Command(host, boxID string) string {
	return fmt.Sprintf("ssh -i %s %s@%s", KeyPath, boxID, host)
}

// KeyMissing reports whether the SSH private key file does not exist yet.
func KeyMissing() bool {
	path, err := expandHome(KeyPath)
	if err != nil {
		return true
	}
	_, err = os.Stat(path)
	return err != nil
}

// Open runs the SSH attach command for a box in Terminal.app via osascript.
// It returns a remediation error when the SSH key is missing.
func Open(host, boxID string) error {
	if KeyMissing() {
		return fmt.Errorf(
			"SSH key %s not found — register a public key in the Upstash Console and save the private key there",
			KeyPath,
		)
	}
	cmd := Command(host, boxID)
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
