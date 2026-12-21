package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// What a folder dialog asks the person.
const folderPrompt = "Choose a folder"

// Opens macOS's folder dialog where its one argument says. Its activate brings the dialog in front of the browser that asked for it.
const folderAppleScript = `on run argv
	activate
	POSIX path of (choose folder with prompt "` + folderPrompt + `" default location (POSIX file (item 1 of argv)))
end run`

// The folder the person chose.
type ChosenFolder struct {
	Path *string `json:"path"` // null when the dialog was cancelled
}

// A program that opens a folder dialog.
type folderDialog struct {
	program   string
	arguments []string
}

// Asks the person for a folder, in the platform's own dialog on the machine brood runs on.
func (a *App) ChooseFolder(user users.User, _ struct{}) (ChosenFolder, error) {
	// the dialog opens on this machine, so only the user logged in on it is asked
	if user != users.Local() {
		return ChosenFolder{}, errors.New("choosing a folder opens a dialog on the machine brood runs on, which only the user logged in there sees")
	}

	// zenity exits 1 both when cancelled and when it cannot open a display, so a session with no display is refused before the two can be confused
	if runtime.GOOS != "darwin" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return ChosenFolder{}, errors.New("choosing a folder needs a desktop session, and neither DISPLAY nor WAYLAND_DISPLAY is set")
	}

	// open the first dialog this machine has, in the home folder
	startIn, err := os.UserHomeDir()
	if err != nil {
		startIn = "/"
	}
	var missing []string
	for _, dialog := range folderDialogs(runtime.GOOS, startIn) {
		chosen, err := dialog.open()
		if errors.Is(err, exec.ErrNotFound) {
			missing = append(missing, dialog.program)
			continue
		}

		return chosen, err
	}

	return ChosenFolder{}, fmt.Errorf("choosing a folder needs %s", strings.Join(missing, " or "))
}

// Returns the programs that open a folder dialog on the system, each starting in the folder, in the order to try them.
func folderDialogs(system, startIn string) []folderDialog {
	if system == "darwin" {
		return []folderDialog{{program: "osascript", arguments: []string{"-e", folderAppleScript, startIn}}}
	}

	return []folderDialog{
		{program: "zenity", arguments: []string{"--file-selection", "--directory", "--title=" + folderPrompt, "--filename=" + startIn + "/"}},
		{program: "kdialog", arguments: []string{"--title", folderPrompt, "--getexistingdirectory", startIn}},
	}
}

// Opens the dialog and returns the folder chosen, or none when it is cancelled.
func (d folderDialog) open() (ChosenFolder, error) {
	// open it and wait for the person
	var refused bytes.Buffer
	command := exec.Command(d.program, d.arguments...)
	command.Stderr = &refused
	printed, err := command.Output()

	// read how it closed
	var exited *exec.ExitError
	switch {
	case err == nil:
		// only the line ending is the program's: spaces at the end belong to the folder's name
		path := strings.TrimSuffix(string(printed), "\n")
		return ChosenFolder{Path: &path}, nil
	case errors.Is(err, exec.ErrNotFound):
		return ChosenFolder{}, err
	case !errors.As(err, &exited):
		return ChosenFolder{}, failure.Internal("brood could not open the folder dialog: %w", err)
	case d.isCancelled(exited.ExitCode(), refused.String()):
		return ChosenFolder{}, nil
	}

	return ChosenFolder{}, errors.New(strings.TrimSpace(refused.String()))
}

// Reports whether the dialog closed because the person cancelled it.
func (d folderDialog) isCancelled(exitCode int, refused string) bool {
	// -128 is AppleScript's error number for a dialog closed with Cancel
	if d.program == "osascript" {
		return strings.Contains(refused, "(-128)")
	}

	return exitCode == 1
}
