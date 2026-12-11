package fs

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

const selectFolderPrompt = "Choose a folder"

// activate brings the dialog in front of the browser that asked for it.
const appleScript = `on run argv
	activate
	POSIX path of (choose folder with prompt "` + selectFolderPrompt + `" default location (POSIX file (item 1 of argv)))
end run`

type folderDialog struct {
	program     string
	args        []string
	isCancelled func(exitCode int, stderr string) bool
}

func exitedWithOne(exitCode int, _ string) bool { return exitCode == 1 }

// -128 is AppleScript's error number for a dialog closed with Cancel.
func appleScriptCancelled(_ int, stderr string) bool { return strings.Contains(stderr, "(-128)") }

func folderDialogsFor(goos, startIn string) []folderDialog {
	if goos == "darwin" {
		return []folderDialog{{program: "osascript", args: []string{"-e", appleScript, startIn}, isCancelled: appleScriptCancelled}}
	}
	return []folderDialog{
		{program: "zenity", args: []string{"--file-selection", "--directory", "--title=" + selectFolderPrompt, "--filename=" + startIn + "/"}, isCancelled: exitedWithOne},
		{program: "kdialog", args: []string{"--title", selectFolderPrompt, "--getexistingdirectory", startIn}, isCancelled: exitedWithOne},
	}
}

func runFolderDialog(ctx context.Context, dialog folderDialog) (string, error) {
	out, err := exec.CommandContext(ctx, dialog.program, dialog.args...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		stderr := string(exit.Stderr)
		if dialog.isCancelled(exit.ExitCode(), stderr) {
			return "", nil
		}
		return "", errors.New(strings.TrimSpace(stderr))
	}
	if err != nil {
		return "", err
	}
	// Only the line ending is the program's: spaces at the end belong to the folder's name.
	return strings.TrimSuffix(string(out), "\n"), nil
}

// SelectFolder opens the platform's folder dialog at startIn and answers "" when it is cancelled.
func SelectFolder(ctx context.Context, startIn string) (string, error) {
	return SelectFolderOn(ctx, runtime.GOOS, startIn)
}

// SelectFolderOn answers "" when the dialog is cancelled.
func SelectFolderOn(ctx context.Context, goos, startIn string) (string, error) {
	// zenity exits 1 both when cancelled and when it cannot open a display, so a session with no display is refused before the two can be confused.
	if goos != "darwin" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return "", apperr.Invalidf("Choosing a folder needs a desktop session, and neither DISPLAY nor WAYLAND_DISPLAY is set.")
	}
	missingPrograms := []string{}
	for _, dialog := range folderDialogsFor(goos, startIn) {
		path, err := runFolderDialog(ctx, dialog)
		if !errors.Is(err, exec.ErrNotFound) {
			return path, err
		}
		missingPrograms = append(missingPrograms, dialog.program)
	}
	return "", apperr.Invalidf("Choosing a folder needs %s.", strings.Join(missingPrograms, " or "))
}
