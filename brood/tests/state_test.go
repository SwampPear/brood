package tests

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SwampPear/brood/brood/src/lib/state"
)

// Opens the state kept in the folder.
func openState(t *testing.T, folder string) *state.State {
	t.Helper()
	opened, err := state.Open(filepath.Join(folder, state.ConfigFileName))
	if err != nil {
		t.Fatal(err)
	}
	return opened
}

// Writes the text as the folder's config file.
func writeConfig(t *testing.T, folder, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, state.ConfigFileName), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Adds a profile of that name to the config.
func addProfile(name string) func(*state.Config) error {
	return func(config *state.Config) error {
		config.Profiles = append(config.Profiles, state.Profile{Name: name})
		return nil
	}
}

// Checks the api gives the defaults, with empty lists and no nulls for them, when there is no config file.
func TestTheConfigStartsOnTheDefaults(t *testing.T) {
	response, err := http.Get(startAPI(t, t.TempDir()) + "/api/config")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"profile":null,"openProfiles":{},"profiles":[],"openProject":null,"projectFolders":[],"openWorktrees":{},"repos":{}}`
	if got := strings.TrimSpace(string(body)); got != want {
		t.Fatalf("config is %s, want %s", got, want)
	}
}

// Checks the api gives the config the file holds.
func TestTheConfigIsReadFromItsFile(t *testing.T) {
	folder := t.TempDir()
	writeConfig(t, folder, `{"profile": "Work", "profiles": [{"name": "Work", "color": "blue"}], "openProject": "/notes"}`)
	response, err := http.Get(startAPI(t, folder) + "/api/config")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`"profile":"Work"`, `"color":"blue"`, `"theme":"sand"`, `"sleepAfterDays":14`, `"openProject":"/notes"`} {
		if !strings.Contains(string(body), part) {
			t.Fatalf("config is %s, want %s in it", body, part)
		}
	}
}

// Checks a change is saved, with a profile's defaults filled in, and is there when the state is opened again.
func TestAChangeToTheConfigIsSaved(t *testing.T) {
	folder := t.TempDir()
	if _, err := openState(t, folder).Update(addProfile("Work")); err != nil {
		t.Fatal(err)
	}
	profiles := openState(t, folder).Config().Profiles
	if len(profiles) != 1 || profiles[0].Name != "Work" {
		t.Fatalf("profiles are %+v, want one named Work", profiles)
	}
	if profiles[0].Theme != state.DefaultTheme || *profiles[0].SleepAfterDays != state.DefaultSleepAfterDays {
		t.Fatalf("profile is %+v, want the default theme and sweep", profiles[0])
	}
}

// Checks a change that fails changes neither the config nor its file.
func TestAFailedChangeLeavesTheConfig(t *testing.T) {
	folder := t.TempDir()
	opened := openState(t, folder)
	_, err := opened.Update(func(config *state.Config) error {
		config.Profiles = append(config.Profiles, state.Profile{Name: "Work"})
		return errors.New("refused")
	})
	if err == nil {
		t.Fatal("the change succeeded, want its error")
	}
	if profiles := opened.Config().Profiles; len(profiles) != 0 {
		t.Fatalf("profiles are %+v, want none", profiles)
	}
	if _, err := os.Stat(filepath.Join(folder, state.ConfigFileName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the config file was written: %v", err)
	}
}

// Checks changing a config the state handed out does not change the state.
func TestAConfigHandedOutIsACopy(t *testing.T) {
	opened := openState(t, t.TempDir())
	if _, err := opened.Update(addProfile("Work")); err != nil {
		t.Fatal(err)
	}
	opened.Config().Profiles[0].Name = "Play"
	if name := opened.Config().Profiles[0].Name; name != "Work" {
		t.Fatalf("profile is named %q, want Work", name)
	}
}

// Checks a config file that is not a config is moved aside and brood starts on the defaults.
func TestAConfigThatCannotBeReadIsSetAside(t *testing.T) {
	folder := t.TempDir()
	writeConfig(t, folder, "not a config")
	opened := openState(t, folder)
	aside := filepath.Join(folder, state.ConfigFileName+".malformed")
	if opened.SetAside != aside {
		t.Fatalf("set aside is %q, want %q", opened.SetAside, aside)
	}
	if content, err := os.ReadFile(aside); err != nil || string(content) != "not a config" {
		t.Fatalf("the file set aside holds %q (%v), want what the config held", content, err)
	}
	if profiles := opened.Config().Profiles; len(profiles) != 0 {
		t.Fatalf("profiles are %+v, want none", profiles)
	}
}

// Checks the command lines v0.2.0 kept as agentCommands are read, and nudges left on are dropped.
func TestAnOlderConfigIsRead(t *testing.T) {
	folder := t.TempDir()
	writeConfig(t, folder, `{"profiles": [{"name": "Work", "agentCommands": {"claude": "claude --fast"}, "nudges": {"claude": true, "codex": false}}]}`)
	profile := openState(t, folder).Config().Profiles[0]
	if command := profile.TerminalAgentCommands["claude"]; command != "claude --fast" {
		t.Fatalf("claude's command is %q, want the one in agentCommands", command)
	}
	if _, kept := profile.Nudges["claude"]; kept || len(profile.Nudges) != 1 {
		t.Fatalf("nudges are %v, want only codex switched off", profile.Nudges)
	}
}

// Checks a change is made to what the file holds now, so what another program saved since brood started is kept and seen.
func TestAChangeKeepsWhatAnotherProgramSaved(t *testing.T) {
	folder := t.TempDir()
	opened := openState(t, folder)
	writeConfig(t, folder, `{"openProject": "/notes"}`)
	if project := opened.Config().OpenProject; project == nil || *project != "/notes" {
		t.Fatalf("the open project is %v, want the one saved since", project)
	}
	if _, err := opened.Update(addProfile("Work")); err != nil {
		t.Fatal(err)
	}
	saved := openState(t, folder).Config()
	if saved.OpenProject == nil || *saved.OpenProject != "/notes" || len(saved.Profiles) != 1 {
		t.Fatalf("the saved config is %+v, want /notes open and one profile", saved)
	}
}

// Checks brood answers that it failed, and writes nothing, when the config file stops being a config while it runs.
func TestAConfigThatStopsBeingOneIsNotWrittenOver(t *testing.T) {
	folder := t.TempDir()
	api := startAPI(t, folder)
	writeConfig(t, folder, "not a config")
	if code, answer := send(t, http.MethodPost, api+"/api/profiles", `{"name": "Work", "color": "#818cf8"}`); code != http.StatusInternalServerError {
		t.Fatalf("making a profile answered %d %s, want 500", code, answer)
	}
	if content, err := os.ReadFile(filepath.Join(folder, state.ConfigFileName)); err != nil || string(content) != "not a config" {
		t.Fatalf("the config file holds %q (%v), want it left as it was", content, err)
	}
}

// Checks a config brood cannot save is answered as brood's failure, not the request's, and changes nothing.
func TestAConfigThatCannotBeSavedIsBroodsFailure(t *testing.T) {
	folder := t.TempDir()
	api := startAPI(t, folder)
	if err := os.Chmod(folder, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
	code, answer := send(t, http.MethodPost, api+"/api/profiles", `{"name": "Work", "color": "#818cf8"}`)
	if code != http.StatusInternalServerError || !strings.Contains(answer, "could not save") {
		t.Fatalf("making a profile answered %d %s, want 500 saying it could not save", code, answer)
	}
	if code, answer := send(t, http.MethodGet, api+"/api/config", ""); !strings.Contains(answer, `"profiles":[]`) {
		t.Fatalf("the config is %d %s, want no profiles", code, answer)
	}
}
