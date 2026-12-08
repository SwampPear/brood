// Package chooser asks the person at the machine to pick something with the system's own dialog.
package chooser

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
)

const prompt = "Open a folder as a project"

// startEnv carries the starting folder to a dialog that reads it from its environment, so no path is ever spliced into a script.
const startEnv = "BROOD_FOLDER_START"

// activate brings osascript's dialog in front of the browser that asked for it; the starting folder comes in as an argument.
const appleScript = `on run argv
	activate
	POSIX path of (choose folder with prompt "` + prompt + `" default location (POSIX file (item 1 of argv)))
end run`

// Windows PowerShell writes redirected output in the OEM code page unless told otherwise, and a path is read back as UTF-8 without a byte-order mark. The owner form is topmost so the dialog opens in front of the browser rather than behind it.
const powerShellScript = `[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding $false
Add-Type -AssemblyName System.Windows.Forms
$owner = New-Object System.Windows.Forms.Form -Property @{TopMost = $true}
$dialog = New-Object System.Windows.Forms.FolderBrowserDialog
$dialog.Description = '` + prompt + `'
$dialog.SelectedPath = $env:` + startEnv + `
if ($dialog.ShowDialog($owner) -eq 'OK') { $dialog.SelectedPath }`

type dialog struct {
	program string
	args    []string
	// cancelled tells a dialog closed without a pick from one that failed, when the program exits non-zero.
	cancelled func(code int, stderr string) bool
}

func exitedOne(code int, _ string) bool { return code == 1 }

// dialogsFor lists the dialogs a system offers, tried in order until one is installed.
func dialogsFor(goos, startIn string) ([]dialog, string) {
	switch goos {
	case "darwin":
		return []dialog{{
			program: "osascript",
			args:    []string{"-e", appleScript, startIn},
			// AppleScript's error number for a dialog closed with Cancel.
			cancelled: func(_ int, stderr string) bool { return strings.Contains(stderr, "(-128)") },
		}}, "osascript"
	case "windows":
		return []dialog{{
			program:   "powershell",
			args:      []string{"-NoProfile", "-STA", "-Command", powerShellScript},
			cancelled: func(int, string) bool { return false },
		}}, "PowerShell"
	default:
		return []dialog{
			{program: "zenity", args: []string{"--file-selection", "--directory", "--title=" + prompt, "--filename=" + startIn + "/"}, cancelled: exitedOne},
			{program: "kdialog", args: []string{"--title", prompt, "--getexistingdirectory", startIn}, cancelled: exitedOne},
		}, "zenity or kdialog"
	}
}

// Folder answers with the absolute path of the folder picked, starting in startIn, or "" when the dialog was cancelled.
func Folder(ctx context.Context, startIn string) (string, error) {
	return FolderOn(ctx, runtime.GOOS, startIn)
}

// FolderOn is Folder with the dialogs of the system named by goos, as runtime.GOOS names them.
func FolderOn(ctx context.Context, goos, startIn string) (string, error) {
	// zenity exits 1 both when cancelled and when it cannot open a display, so a session with no display is refused before either can be mistaken for the other.
	if goos != "darwin" && goos != "windows" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return "", apperr.Invalidf("Choosing a folder needs a desktop session, and neither DISPLAY nor WAYLAND_DISPLAY is set.")
	}
	dialogs, needs := dialogsFor(goos, startIn)
	for _, one := range dialogs {
		path, err := run(ctx, one, startIn)
		if errors.Is(err, exec.ErrNotFound) {
			continue
		}
		return path, err
	}
	return "", apperr.Invalidf("Choosing a folder needs %s.", needs)
}

func run(ctx context.Context, one dialog, startIn string) (string, error) {
	var stderr bytes.Buffer
	command := exec.CommandContext(ctx, one.program, one.args...)
	command.Env = append(os.Environ(), startEnv+"="+startIn)
	command.Stderr = &stderr
	out, err := command.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if one.cancelled(exit.ExitCode(), stderr.String()) {
			return "", nil
		}
		return "", errors.New(strings.TrimSpace(stderr.String()))
	}
	if err != nil {
		return "", err
	}
	// Only the line ending is the program's: spaces at the end belong to the folder's name.
	return strings.TrimSuffix(strings.TrimSuffix(string(out), "\n"), "\r"), nil
}
