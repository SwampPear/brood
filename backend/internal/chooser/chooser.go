// Package chooser asks the person at the machine to pick something with the system's own dialog.
package chooser

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
)

// activate brings osascript's dialog in front of the browser that asked for it; the starting folder comes in as an argument so no path is ever spliced into the script.
const folderScript = `on run argv
	activate
	POSIX path of (choose folder with prompt "Open a folder as a project" default location (POSIX file (item 1 of argv)))
end run`

// userCanceled is AppleScript's error number for a dialog closed with Cancel.
const userCanceled = "(-128)"

// Folder answers with the absolute path of the folder picked, starting in startIn, or "" when the dialog was cancelled.
func Folder(ctx context.Context, startIn string) (string, error) {
	var stderr bytes.Buffer
	command := exec.CommandContext(ctx, "osascript", "-e", folderScript, startIn)
	command.Stderr = &stderr
	out, err := command.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && strings.Contains(stderr.String(), userCanceled) {
		return "", nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return "", apperr.Invalidf("Choosing a folder needs macOS.")
	}
	if err != nil {
		return "", errors.New(strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}
