package automation_test

import (
	. "github.com/SwampPear/brood/backend/internal/automation"

	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type claudeState struct {
	NumStartups int `json:"numStartups"`
	Projects    map[string]struct {
		Accepted bool     `json:"hasTrustDialogAccepted"`
		Allowed  []string `json:"allowedTools"`
	} `json:"projects"`
}

func stateOf(t *testing.T, file string) claudeState {
	t.Helper()
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var state claudeState
	if err := json.Unmarshal(body, &state); err != nil {
		t.Fatal(err)
	}
	return state
}

func folderOf(t *testing.T) string {
	t.Helper()
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return folder
}

func TestAFolderIsMarkedTrustedAndTheRestOfTheStateIsKept(t *testing.T) {
	folder, other := folderOf(t), folderOf(t)
	file := filepath.Join(t.TempDir(), "claude.json")
	written, _ := json.Marshal(map[string]any{"numStartups": 3, "projects": map[string]any{
		folder: map[string]any{"allowedTools": []string{"Bash"}},
		other:  map[string]any{"hasTrustDialogAccepted": false},
	}})
	os.WriteFile(file, written, 0o600)
	if err := TrustForClaude(file, folder); err != nil {
		t.Fatal(err)
	}
	state := stateOf(t, file)
	if project := state.Projects[folder]; !project.Accepted || len(project.Allowed) != 1 {
		t.Errorf("the folder reads %+v", project)
	}
	if state.NumStartups != 3 || state.Projects[other].Accepted {
		t.Errorf("the rest of the state reads %+v", state)
	}
}

func TestAFolderInsideARepositoryIsTrustedAsItsRoot(t *testing.T) {
	root := folderOf(t)
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%s: %s", err, out)
	}
	inside := filepath.Join(root, "notes")
	os.Mkdir(inside, 0o755)
	file := filepath.Join(t.TempDir(), "claude.json")
	os.WriteFile(file, []byte("{}"), 0o600)
	if err := TrustForClaude(file, inside); err != nil {
		t.Fatal(err)
	}
	if state := stateOf(t, file); !state.Projects[root].Accepted || len(state.Projects) != 1 {
		t.Errorf("trusted %+v", state.Projects)
	}
}

func TestNoStateIsMadeWhereThereIsNoneAndOneThatDoesNotReadIsLeftAndSaid(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "claude.json")
	if err := TrustForClaude(missing, folderOf(t)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("a state file was made")
	}
	broken := filepath.Join(t.TempDir(), "claude.json")
	os.WriteFile(broken, []byte("{not json"), 0o600)
	if err := TrustForClaude(broken, folderOf(t)); err == nil {
		t.Error("a state file that does not read was not said")
	}
	if body, _ := os.ReadFile(broken); string(body) != "{not json" {
		t.Errorf("the state file was rewritten as %q", body)
	}
}

func TestAStateFileThatIsALinkStaysOneAndIsWrittenWhereItPoints(t *testing.T) {
	folder := folderOf(t)
	kept := filepath.Join(folderOf(t), "state.json")
	os.WriteFile(kept, []byte("{}"), 0o600)
	link := filepath.Join(t.TempDir(), "claude.json")
	if err := os.Symlink(kept, link); err != nil {
		t.Fatal(err)
	}
	if err := TrustForClaude(link, folder); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link became %v, %v", info, err)
	}
	if state := stateOf(t, kept); !state.Projects[folder].Accepted {
		t.Errorf("where it points reads %+v", state.Projects)
	}
}
