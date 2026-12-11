package config_test

import (
	. "github.com/SwampPear/brood/backend/internal/config"

	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAMissingFileIsAFirstRun(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil || store.SetAside != "" || store.Config().Profile != nil || store.Config().OpenProject != nil || len(store.Config().Profiles) != 0 {
		t.Errorf("got %+v, %v", store, err)
	}
}

func TestAMalformedFileIsSetAsideBeforeAnythingWritesOverIt(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(file, []byte("{not json"), 0o600)
	store, err := Open(file)
	if err != nil || store.Config().Profile != nil {
		t.Fatalf("got %+v, %v", store, err)
	}
	if _, err := store.Update(func(*Config) error { return nil }); err != nil {
		t.Fatal(err)
	}
	kept, err := os.ReadFile(store.SetAside)
	if err != nil || string(kept) != "{not json" {
		t.Errorf("the malformed file was lost: %q, %v", kept, err)
	}
}

func TestAnUpdateIsReadBackByTheNextRun(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	store, _ := Open(file)
	profile, project := "you", "/somewhere/handbook"
	if _, err := store.Update(func(next *Config) error {
		next.Profile = &profile
		next.Profiles = []Profile{{Name: "you", Color: "#c084fc", Theme: DefaultTheme, TerminalAgentCommands: map[string]string{"claude": "claude"}}}
		next.OpenProject = &project
		next.ProjectFolders = []string{project, "/elsewhere/diary"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(file)
	held := reopened.Config()
	if err != nil || *held.OpenProject != project || *held.OpenProjectName() != "handbook" || held.ProjectFolders[1] != "/elsewhere/diary" || held.Profiles[0].TerminalAgentCommands["claude"] != "claude" {
		t.Errorf("got %+v, %v", held, err)
	}
	if diary, known := held.ProjectFolder("diary"); !known || diary != "/elsewhere/diary" {
		t.Errorf("a project should be found by its folder's name: %q", diary)
	}
}

func TestAProfileSavedBeforeASettingExistedOpensOnItsDefaultAndForgetsTerminalAgentsThatAreGone(t *testing.T) {
	if you := (Profile{Name: "you", Color: "#c084fc"}).WithDefaults(); you.Theme != DefaultTheme || you.Color != "#c084fc" || you.TerminalAgentCommands == nil || len(you.TerminalAgentCommands) != 0 {
		t.Errorf("got %#v", you)
	}
	work := (Profile{Name: "work", TerminalAgentCommands: map[string]string{"muse": "muse", "gone": "x"}}).WithDefaults()
	if len(work.TerminalAgentCommands) != 1 || work.TerminalAgentCommands["muse"] != "muse" {
		t.Errorf("got %#v", work.TerminalAgentCommands)
	}
}

func TestEveryTerminalAgentIsNudgedUnlessTheProfileSwitchedItOff(t *testing.T) {
	saved := (Profile{Name: "you", Nudges: map[string]bool{"codex": true, "muse": false, "gone": false}}).WithDefaults()
	if len(saved.Nudges) != 1 || saved.Nudges["muse"] {
		t.Errorf("only the agents switched off should be kept: %v", saved.Nudges)
	}
	if !saved.NudgesOn("claude") || !saved.NudgesOn("codex") || saved.NudgesOn("muse") {
		t.Errorf("claude and codex should be nudged and muse not: %v", saved.Nudges)
	}
}

func TestAConfigFromBeforeProjectsWereFoldersKeepsItsProfilesAndNoProjects(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(file, []byte(`{"profile":"you","project":"vault","recentProjects":["vault"],"projects":[{"name":"vault","path":"/somewhere/vault"}],"profiles":[{"name":"you","color":"#c084fc"}],"openProjects":{"you":"vault"},"openWorktrees":{"/somewhere/vault#api":["feature"]}}`), 0o600)
	store, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	held := store.Config()
	if *held.Profile != "you" || len(held.Profiles) != 1 || held.OpenProject != nil || len(held.ProjectFolders) != 0 || len(held.OpenWorktrees["/somewhere/vault#api"]) != 1 {
		t.Errorf("got %+v", held)
	}
	if _, err := store.Update(func(*Config) error { return nil }); err != nil {
		t.Fatal(err)
	}
	body, _ := os.ReadFile(file)
	var saved map[string]any
	json.Unmarshal(body, &saved)
	for _, key := range []string{"project", "recentProjects", "projects", "openProjects"} {
		if _, kept := saved[key]; kept {
			t.Errorf("the saved file should not keep %s: %s", key, body)
		}
	}
}

func TestAConfigWhoseProfileIsNotListedOpensWithNoProfile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(file, []byte(`{"profile":"Michael","openProjects":{"Michael":"liquid"},"openWorktrees":{},"repos":{}}`), 0o600)
	store, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	if held := store.Config(); held.Profile != nil || len(held.Profiles) != 0 || held.OpenProject != nil {
		t.Errorf("got %+v", held)
	}
}

func TestEnsureLaysOutAnEmptySettingsFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "brood")
	userData, err := EnsureUserDataDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if userData.SettingsFile != filepath.Join(dir, "User", "settings.json") || userData.ConfigFile != filepath.Join(dir, "config.json") {
		t.Errorf("laid out as %+v", userData)
	}
	written, err := os.ReadFile(userData.SettingsFile)
	if err != nil || string(written) != "{}\n" {
		t.Errorf("got %q, %v", written, err)
	}
}

func TestEnsureLeavesExistingSettingsAlone(t *testing.T) {
	dir := t.TempDir()
	first, err := EnsureUserDataDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(first.SettingsFile, []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureUserDataDir(dir); err != nil {
		t.Fatal(err)
	}
	kept, _ := os.ReadFile(first.SettingsFile)
	if string(kept) != `{"theme":"dark"}` {
		t.Errorf("settings overwritten: %q", kept)
	}
}

func TestDefaultSitsInTheUserConfigDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir, err := DefaultUserDataDir()
	if err != nil {
		t.Fatal(err)
	}
	config, _ := os.UserConfigDir()
	if dir != filepath.Join(config, "brood") {
		t.Errorf("got %q", dir)
	}
}
