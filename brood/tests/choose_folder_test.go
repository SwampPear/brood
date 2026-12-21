package tests

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Stands in for osascript, zenity and kdialog, so no dialog opens: it answers with the folder written beside it, or closes as its dialog does when cancelled.
const fakeFolderDialog = `#!/bin/sh
here=$(dirname "$0")
for said; do echo "$said" >> "$here/asked"; done
if [ -f "$here/refusal" ]; then . "$here/refusal"; fi
if [ -f "$here/chosen-folder" ]; then cat "$here/chosen-folder"; exit 0; fi
echo "execution error: User canceled. (-128)" >&2
exit 1
`

// Puts fake folder dialogs first on the PATH, in a desktop session and a home of the test's own, and returns the folder they are in.
func useFakeFolderDialogs(t *testing.T) string {
	t.Helper()
	programs := t.TempDir()
	for _, name := range []string{"osascript", "zenity", "kdialog"} {
		if err := os.WriteFile(filepath.Join(programs, name), []byte(fakeFolderDialog), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", programs+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("DISPLAY", ":0")
	t.Setenv("HOME", t.TempDir())
	return programs
}

// Writes a file beside the fake folder dialogs.
func writeBesideDialogs(t *testing.T, programs, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(programs, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Asks for a folder, and returns the status code, the folder chosen, which is nil when none was, and why brood refused.
func chooseFolder(t *testing.T, api string) (int, *string, string) {
	t.Helper()
	code, answer := send(t, http.MethodPost, api+"/api/folders/choose", "{}")
	var said struct {
		Path  *string
		Error string
	}
	if err := json.Unmarshal([]byte(answer), &said); err != nil || (code != http.StatusOK && said.Error == "") {
		t.Fatalf("choosing a folder answered %d %s, which does not say why", code, answer)
	}
	return code, said.Path, said.Error
}

func TestTheFolderChosenInTheDialogIsAnswered(t *testing.T) {
	programs := useFakeFolderDialogs(t)
	writeBesideDialogs(t, programs, "chosen-folder", "/Users/someone/My Notes \n")
	code, path, _ := chooseFolder(t, startAPI(t, t.TempDir()))
	if code != http.StatusOK || path == nil || *path != "/Users/someone/My Notes " {
		t.Fatalf("choosing a folder answered %d %v, not the folder with the space its name ends in", code, path)
	}
	asked, err := os.ReadFile(filepath.Join(programs, "asked"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(asked), os.Getenv("HOME")) {
		t.Fatalf("the dialog was opened with %q, which does not start it in the home folder", asked)
	}
}

func TestACancelledFolderDialogAnswersNoFolder(t *testing.T) {
	programs := useFakeFolderDialogs(t)
	api := startAPI(t, t.TempDir())
	if code, path, _ := chooseFolder(t, api); code != http.StatusOK || path != nil {
		t.Fatalf("a cancelled dialog answered %d %v, not 200 and no folder", code, path)
	}
	writeBesideDialogs(t, programs, "refusal", "echo 'the dialog broke' >&2; exit 2")
	if code, _, why := chooseFolder(t, api); code != http.StatusBadRequest || why != "the dialog broke" {
		t.Fatalf("a dialog that failed answered %d %q, not 400 and what it said", code, why)
	}
}

func TestAMachineWithNoFolderDialogSaysWhatItNeeds(t *testing.T) {
	useFakeFolderDialogs(t)
	t.Setenv("PATH", t.TempDir())
	code, _, why := chooseFolder(t, startAPI(t, t.TempDir()))
	if code != http.StatusBadRequest || !strings.HasPrefix(why, "choosing a folder needs ") {
		t.Fatalf("a machine with no dialog answered %d %q", code, why)
	}
}

func TestOnlyTheUserLoggedInOnTheMachineIsShownAFolderDialog(t *testing.T) {
	programs := useFakeFolderDialogs(t)
	writeBesideDialogs(t, programs, "chosen-folder", "/tmp\n")
	code, path, why := chooseFolder(t, startAPIAs(t, t.TempDir(), "someone-over-ssh"))
	if code != http.StatusBadRequest || path != nil || !strings.Contains(why, "only the user logged in there") {
		t.Fatalf("a user elsewhere was answered %d %v %q", code, path, why)
	}
	if _, err := os.Stat(filepath.Join(programs, "asked")); err == nil {
		t.Fatal("a dialog was opened for a user who is not at the machine")
	}
}
