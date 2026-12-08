package config_test

import (
	. "github.com/SwampPear/brood/backend/internal/config"

	"os"
	"path/filepath"
	"testing"
)

func TestAMissingFileIsAFirstRun(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil || store.SetAside != "" || store.Config().Project != nil {
		t.Errorf("got %+v, %v", store, err)
	}
}

func TestAMalformedFileIsSetAsideBeforeAnythingWritesOverIt(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(file, []byte("{not json"), 0o600)
	store, err := Open(file)
	if err != nil || len(store.Config().RecentProjects) != 0 {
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
	project := "handbook"
	if _, err := store.Update(func(next *Config) error {
		next.Project = &project
		next.RecentProjects = []string{project}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(file)
	if err != nil || *reopened.Config().Project != "handbook" || reopened.Config().RecentProjects[0] != "handbook" {
		t.Errorf("got %+v, %v", reopened.Config(), err)
	}
}

func TestAProfileSavedBeforeThemesExistedOpensOnTheDefault(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(file, []byte(`{"profile":"you","project":null,"recentProjects":[],"profiles":[{"name":"you","color":"#c084fc"}]}`), 0o600)
	store, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	if you := store.Config().Profiles[0]; you.Theme != DefaultTheme || you.Color != "#c084fc" {
		t.Errorf("got %+v", you)
	}
}

func TestAProfileSavedBeforeAgentsExistedOpensWithNoLinesAndForgetsAgentsThatAreGone(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(file, []byte(`{"profile":"you","project":null,"recentProjects":[],"profiles":[{"name":"you","color":"#c084fc"},{"name":"work","color":"#22d3ee","agentCommands":{"muse":"muse","gone":"x"}}]}`), 0o600)
	store, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	profiles := store.Config().Profiles
	if profiles[0].AgentCommands == nil || len(profiles[0].AgentCommands) != 0 {
		t.Errorf("got %#v", profiles[0].AgentCommands)
	}
	if len(profiles[1].AgentCommands) != 1 || profiles[1].AgentCommands["muse"] != "muse" {
		t.Errorf("got %#v", profiles[1].AgentCommands)
	}
}

func TestProjectsSavedAsLinkedAreKeptAsProjects(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(file, []byte(`{"profile":null,"project":"vault","recentProjects":["vault"],"profiles":[],"linkedProjects":[{"name":"vault","path":"/somewhere/vault"}]}`), 0o600)
	store, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	if projects := store.Config().Projects; len(projects) != 1 || projects[0] != (ProjectFolder{Name: "vault", Path: "/somewhere/vault"}) {
		t.Errorf("got %+v", projects)
	}
}
