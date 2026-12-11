package files_test

import (
	. "github.com/SwampPear/brood/backend/internal/files"

	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/SwampPear/brood/backend/internal/apperr"
)

// onPath makes the given programs, as sh scripts, the only ones on PATH.
func onPath(t *testing.T, programs map[string]string) {
	t.Helper()
	bin := t.TempDir()
	for name, script := range programs {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
}

func pick(t *testing.T, goos string) (string, error) {
	t.Helper()
	return ChooseFolderOn(context.Background(), goos, "/start")
}

func TestMacOSAnswersWithThePickAndCancelsOnItsErrorNumber(t *testing.T) {
	onPath(t, map[string]string{"osascript": `echo "$3/picked/"`})
	if path, err := pick(t, "darwin"); path != "/start/picked/" || err != nil {
		t.Errorf("got %q, %v", path, err)
	}
	onPath(t, map[string]string{"osascript": `echo "execution error: User canceled. (-128)" >&2; exit 1`})
	if path, err := pick(t, "darwin"); path != "" || err != nil {
		t.Errorf("a cancel should answer nothing: %q, %v", path, err)
	}
	onPath(t, map[string]string{"osascript": `echo "execution error: broken (-1700)" >&2; exit 1`})
	if _, err := pick(t, "darwin"); err == nil || err.Error() != "execution error: broken (-1700)" {
		t.Errorf("a failure should say why: %v", err)
	}
}

func TestLinuxTriesZenityThenKdialog(t *testing.T) {
	t.Setenv("DISPLAY", ":0")
	onPath(t, map[string]string{"zenity": `for arg; do case $arg in --filename=*) echo "${arg#--filename=}zen";; esac; done`})
	if path, err := pick(t, "linux"); path != "/start/zen" || err != nil {
		t.Errorf("got %q, %v", path, err)
	}
	onPath(t, map[string]string{"zenity": `exit 1`})
	if path, err := pick(t, "linux"); path != "" || err != nil {
		t.Errorf("a cancel should answer nothing: %q, %v", path, err)
	}
	onPath(t, map[string]string{"kdialog": `echo "$4/kde"`})
	if path, err := pick(t, "linux"); path != "/start/kde" || err != nil {
		t.Errorf("without zenity kdialog should answer: %q, %v", path, err)
	}
	onPath(t, map[string]string{})
	_, err := pick(t, "linux")
	var refusal *apperr.Error
	if !errors.As(err, &refusal) || refusal.Message != "Choosing a folder needs zenity or kdialog." {
		t.Errorf("with neither it should say what is missing: %v", err)
	}
}

func TestLinuxWithNoDisplayIsRefusedRatherThanCancelled(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	onPath(t, map[string]string{"zenity": `echo "cannot open display: " >&2; exit 1`})
	_, err := pick(t, "linux")
	var refusal *apperr.Error
	if !errors.As(err, &refusal) {
		t.Errorf("no display should be refused, not taken for a cancel: %v", err)
	}
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	onPath(t, map[string]string{"zenity": `echo "/picked"`})
	if path, err := pick(t, "linux"); path != "/picked" || err != nil {
		t.Errorf("Wayland alone is a display: %q, %v", path, err)
	}
}

func TestAPickKeepsTheSpacesAtTheEndOfItsName(t *testing.T) {
	t.Setenv("DISPLAY", ":0")
	onPath(t, map[string]string{"zenity": `printf '/home/u/foo \n'`})
	if path, err := pick(t, "linux"); path != "/home/u/foo " || err != nil {
		t.Errorf("got %q, %v", path, err)
	}
	onPath(t, map[string]string{"powershell": `printf 'C:\\foo \r\n'`})
	if path, err := pick(t, "windows"); path != `C:\foo ` || err != nil {
		t.Errorf("got %q, %v", path, err)
	}
}

func TestWindowsStartsWhereItIsToldAndCancelsWithNoAnswer(t *testing.T) {
	onPath(t, map[string]string{"powershell": `echo "$BROOD_FOLDER_START\\win"`})
	if path, err := pick(t, "windows"); path != `/start\win` || err != nil {
		t.Errorf("got %q, %v", path, err)
	}
	onPath(t, map[string]string{"powershell": `exit 0`})
	if path, err := pick(t, "windows"); path != "" || err != nil {
		t.Errorf("a cancel should answer nothing: %q, %v", path, err)
	}
}
