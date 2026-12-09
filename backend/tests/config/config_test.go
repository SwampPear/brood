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
	if err != nil || store.SetAside != "" || store.Config().Profile != nil || store.Config().OpenProject() != nil {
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
	profile := "you"
	if _, err := store.Update(func(next *Config) error {
		next.Profile = &profile
		next.OpenProjects["you"] = "handbook"
		next.OpenProjects["work"] = "diary"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(file)
	held := reopened.Config()
	if err != nil || *held.OpenProject() != "handbook" || held.OpenProjects["work"] != "diary" {
		t.Errorf("got %+v, %v", held, err)
	}
}

func TestAProfileSavedBeforeASettingExistedOpensOnItsDefaultAndForgetsAgentsThatAreGone(t *testing.T) {
	if you := (Profile{Name: "you", Color: "#c084fc"}).WithDefaults(); you.Theme != DefaultTheme || you.Color != "#c084fc" || you.AgentCommands == nil || len(you.AgentCommands) != 0 {
		t.Errorf("got %#v", you)
	}
	work := (Profile{Name: "work", AgentCommands: map[string]string{"muse": "muse", "gone": "x"}}).WithDefaults()
	if len(work.AgentCommands) != 1 || work.AgentCommands["muse"] != "muse" {
		t.Errorf("got %#v", work.AgentCommands)
	}
}

func TestAConfigFromBeforeProfilesWereFoldersKeepsOnlyWhatIsOpen(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(file, []byte(`{"profile":"you","project":"vault","recentProjects":["vault"],"profiles":[{"name":"you","color":"#c084fc","projects":[{"name":"vault","path":"/somewhere/vault"}]}],"openWorktrees":{"/somewhere/vault#api":["feature"]}}`), 0o600)
	store, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	held := store.Config()
	if *held.Profile != "you" || held.OpenProject() != nil || len(held.OpenWorktrees["/somewhere/vault#api"]) != 1 {
		t.Errorf("got %+v", held)
	}
	if _, err := store.Update(func(*Config) error { return nil }); err != nil {
		t.Fatal(err)
	}
	body, _ := os.ReadFile(file)
	var saved map[string]any
	json.Unmarshal(body, &saved)
	for _, key := range []string{"project", "recentProjects", "profiles"} {
		if _, kept := saved[key]; kept {
			t.Errorf("the saved file should not keep %s: %s", key, body)
		}
	}
}
