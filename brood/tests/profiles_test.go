package tests

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/SwampPear/brood/brood/src/lib/state"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
)

// A config with two profiles, Personal the open one.
const twoProfiles = `{"profile": "Personal", "profiles": [{"name": "Personal", "color": "#818cf8"}, {"name": "Work", "color": "#f472b6"}]}`

// Starts a fresh API whose config holds the two profiles, and returns its address and its data folder.
func startAPIWithProfiles(t *testing.T) (string, string) {
	t.Helper()
	folder := t.TempDir()
	writeConfig(t, folder, twoProfiles)
	return startAPI(t, folder), folder
}

// Sends the route the JSON body, and returns the status code and the config brood answered with. A refusal must say why.
func sendConfig(t *testing.T, method, url, body string) (int, state.Config) {
	t.Helper()
	code, answer := send(t, method, url, body)
	var config state.Config
	if code == http.StatusOK {
		if err := json.Unmarshal([]byte(answer), &config); err != nil {
			t.Fatalf("%s %s answered %s, which is not a config", method, url, answer)
		}
		return code, config
	}
	var refusal struct{ Error string }
	if err := json.Unmarshal([]byte(answer), &refusal); err != nil || refusal.Error == "" {
		t.Fatalf("%s %s answered %d %s, which does not say why", method, url, code, answer)
	}
	return code, config
}

// Checks a new profile gets its defaults, is the open one for the user who made it, and is saved.
func TestAProfileIsMadeWithItsDefaultsOpenedAndSaved(t *testing.T) {
	folder := t.TempDir()
	code, config := sendConfig(t, http.MethodPost, startAPIAs(t, folder, "alice")+"/api/profiles", `{"name": " you ", "color": "#818cf8"}`)
	if code != http.StatusOK || config.Profile == nil || *config.Profile != "you" {
		t.Fatalf("making a profile answered %d %+v, want you open", code, config)
	}
	if theme := config.Profiles[0].Theme; theme != state.DefaultTheme {
		t.Fatalf("the theme is %q, want the default", theme)
	}
	saved := openState(t, folder).Config()
	if len(saved.Profiles) != 1 || saved.Profile != nil || saved.OpenProfiles["alice"] != "you" {
		t.Fatalf("the saved config is %+v, want you alone and open for alice", saved)
	}
}

// Checks opening a profile is saved, and opening one that is not there changes nothing.
func TestAProfileOpenedIsSavedAndAMissingOneChangesNothing(t *testing.T) {
	folder := t.TempDir()
	writeConfig(t, folder, twoProfiles)
	api := startAPIAs(t, folder, "alice")
	if code, _ := sendConfig(t, http.MethodPut, api+"/api/profile", `{"name": "Nobody"}`); code != http.StatusNotFound {
		t.Fatalf("opening a missing profile answered %d, want 404", code)
	}
	code, config := sendConfig(t, http.MethodPut, api+"/api/profile", `{"name": "Work"}`)
	if code != http.StatusOK || *config.Profile != "Work" {
		t.Fatalf("opening Work answered %d %+v", code, config)
	}
	if saved := openState(t, folder).Config(); saved.OpenProfiles["alice"] != "Work" {
		t.Fatalf("the saved open profiles are %v, want Work for alice", saved.OpenProfiles)
	}
}

// Checks each user has an open profile of their own, one who has opened none starts on the config's, and a rename keeps it open for all who had it.
func TestEachUserHasAnOpenProfileOfTheirOwn(t *testing.T) {
	folder := t.TempDir()
	writeConfig(t, folder, twoProfiles)
	alice, bob, carol := startAPIAs(t, folder, "alice"), startAPIAs(t, folder, "bob"), startAPIAs(t, folder, "carol")
	open := func(api string) string {
		t.Helper()
		_, config := sendConfig(t, http.MethodGet, api+"/api/config", "")
		if config.Profile == nil {
			return ""
		}
		return *config.Profile
	}

	// alice opens Work, and bob stays where he started
	sendConfig(t, http.MethodPut, alice+"/api/profile", `{"name": "Work"}`)
	if open(alice) != "Work" || open(bob) != "Personal" {
		t.Fatalf("alice has %q open and bob %q, want Work and Personal", open(alice), open(bob))
	}

	// bob makes a profile, which opens for him alone
	sendConfig(t, http.MethodPost, bob+"/api/profiles", `{"name": "Bob", "color": "#111111"}`)
	if open(alice) != "Work" || open(bob) != "Bob" || open(carol) != "Personal" {
		t.Fatalf("alice has %q open, bob %q and carol %q, want Work, Bob and Personal", open(alice), open(bob), open(carol))
	}

	// carol renames the profile alice has open
	sendConfig(t, http.MethodPut, carol+"/api/profiles/Work", `{"name": "Job"}`)
	if open(alice) != "Job" || open(bob) != "Bob" || open(carol) != "Personal" {
		t.Fatalf("alice has %q open, bob %q and carol %q, want Job, Bob and Personal", open(alice), open(bob), open(carol))
	}
}

// Checks a user's open profile that is no longer there is closed when the config is read.
func TestAMissingOpenProfileIsClosed(t *testing.T) {
	folder := t.TempDir()
	writeConfig(t, folder, `{"openProfiles": {"alice": "Gone", "bob": "Work"}, "profiles": [{"name": "Work"}]}`)
	if open := openState(t, folder).Config().OpenProfiles; len(open) != 1 || open["bob"] != "Work" {
		t.Fatalf("the open profiles are %v, want bob's alone", open)
	}
}

// Checks a renamed profile stays the open one, takes its other changes, and is saved.
func TestAProfileRenamedStaysTheOpenOneAndIsSaved(t *testing.T) {
	api, folder := startAPIWithProfiles(t)
	code, config := sendConfig(t, http.MethodPut, api+"/api/profiles/Personal", `{"name": "At Home", "color": "#22D3EE"}`)
	if code != http.StatusOK || *config.Profile != "At Home" {
		t.Fatalf("renaming answered %d %+v, want At Home open", code, config)
	}
	if profile := config.Profiles[0]; profile.Name != "At Home" || profile.Color != "#22D3EE" {
		t.Fatalf("the profile is %+v, want At Home in #22D3EE", profile)
	}
	if saved := openState(t, folder).Config(); *saved.OpenProfileOf("anyone") != "At Home" {
		t.Fatalf("the saved open profile is %q, want At Home", *saved.OpenProfileOf("anyone"))
	}

	// a name with a space in the path
	if code, config := sendConfig(t, http.MethodPut, api+"/api/profiles/At%20Home", `{"theme": "night"}`); code != http.StatusOK || config.Profiles[0].Theme != "night" {
		t.Fatalf("changing At Home answered %d %+v, want its theme night", code, config)
	}
}

// Checks renaming a profile that is not open leaves the open one open.
func TestRenamingAnotherProfileKeepsTheOpenOne(t *testing.T) {
	api, _ := startAPIWithProfiles(t)
	code, config := sendConfig(t, http.MethodPut, api+"/api/profiles/Work", `{"name": "Job"}`)
	if code != http.StatusOK || *config.Profile != "Personal" || config.Profiles[1].Name != "Job" {
		t.Fatalf("renaming Work answered %d %+v, want Job with Personal open", code, config)
	}
}

// Checks a taken name, a bad name, a bad colour, an unknown agent and a missing profile are refused and change nothing.
func TestARefusedChangeToAProfileChangesNothing(t *testing.T) {
	api, folder := startAPIWithProfiles(t)
	for _, refused := range []struct {
		path, body string
		code       int
	}{
		{"/api/profiles/Personal", `{"name": "Work"}`, http.StatusConflict},
		{"/api/profiles/Personal", `{"name": "a/b"}`, http.StatusBadRequest},
		{"/api/profiles/Personal", `{"name": " "}`, http.StatusBadRequest},
		{"/api/profiles/Personal", `{"color": "blue"}`, http.StatusBadRequest},
		{"/api/profiles/Personal", `{"color": "#111111", "nudges": {"nobody": false}}`, http.StatusBadRequest},
		{"/api/profiles/Personal", `{"color": "#111111", "terminalAgentCommands": {"nobody": "x"}}`, http.StatusBadRequest},
		{"/api/profiles/Personal", `{"color": "#111111", "nudges": {"claude": null}}`, http.StatusBadRequest},
		{"/api/profiles/Personal", `{"color": "#111111", "terminalAgentCommands": {"claude": null}}`, http.StatusBadRequest},
		{"/api/profiles/Nobody", `{"name": "Somebody"}`, http.StatusNotFound},
	} {
		if code, _ := sendConfig(t, http.MethodPut, api+refused.path, refused.body); code != refused.code {
			t.Fatalf("%s with %s answered %d, want %d", refused.path, refused.body, code, refused.code)
		}
	}
	if code, _ := sendConfig(t, http.MethodPost, api+"/api/profiles", `{"name": "Work", "color": "#111111"}`); code != http.StatusConflict {
		t.Fatalf("making a second Work answered %d, want 409", code)
	}
	if code, _ := sendConfig(t, http.MethodPost, api+"/api/profiles", `{"name": "a/b", "color": "#111111"}`); code != http.StatusBadRequest {
		t.Fatalf("making a profile named a/b answered %d, want 400", code)
	}
	saved := openState(t, folder).Config()
	if *saved.Profile != "Personal" || saved.Profiles[0].Color != "#818cf8" || len(saved.Profiles) != 2 {
		t.Fatalf("the config is %+v, want it as it was", saved)
	}
}

// Checks a profile keeps a terminal agent's own command line and its nudges switched off, changes only the agents named, and goes back to the defaults when told.
func TestAProfileKeepsWhatItSaysOfTerminalAgents(t *testing.T) {
	api, _ := startAPIWithProfiles(t)
	change := func(body string) state.Profile {
		t.Helper()
		code, config := sendConfig(t, http.MethodPut, api+"/api/profiles/Personal", body)
		if code != http.StatusOK {
			t.Fatalf("changing Personal with %s answered %d, want 200", body, code)
		}
		return config.Profiles[0]
	}
	wantKept := func(profile state.Profile, commands map[string]string, nudges map[string]bool) {
		t.Helper()
		if !reflect.DeepEqual(profile.TerminalAgentCommands, commands) || !reflect.DeepEqual(profile.Nudges, nudges) {
			t.Fatalf("the profile keeps %v and %v, want %v and %v", profile.TerminalAgentCommands, profile.Nudges, commands, nudges)
		}
	}

	// a line of its own, trimmed, and nudges off
	profile := change(`{"terminalAgentCommands": {"claude": " claude --fast "}, "nudges": {"codex": false, "muse": true}}`)
	wantKept(profile, map[string]string{"claude": "claude --fast"}, map[string]bool{"codex": false})

	// another agent alone
	profile = change(`{"terminalAgentCommands": {"muse": "muse --slow"}, "nudges": {"muse": false}}`)
	wantKept(profile, map[string]string{"claude": "claude --fast", "muse": "muse --slow"}, map[string]bool{"codex": false, "muse": false})

	// an empty line, the default itself, and nudges switched on
	claude, _ := terminal.AgentByID("claude")
	body, err := json.Marshal(map[string]any{"terminalAgentCommands": map[string]string{"claude": claude.DefaultCommand, "muse": " "}, "nudges": map[string]bool{"codex": true, "muse": true}})
	if err != nil {
		t.Fatal(err)
	}
	wantKept(change(string(body)), map[string]string{}, map[string]bool{})
}

// Checks what a config says of terminal agents brood does not know is dropped when it is read.
func TestUnknownTerminalAgentsAreDroppedFromAConfig(t *testing.T) {
	folder := t.TempDir()
	writeConfig(t, folder, `{"profiles": [{"name": "Work", "terminalAgentCommands": {"claude": "claude --fast", "gone": "gone"}, "nudges": {"gone": false}}]}`)
	profile := openState(t, folder).Config().Profiles[0]
	if len(profile.TerminalAgentCommands) != 1 || len(profile.Nudges) != 0 {
		t.Fatalf("the profile is %+v, want claude's command alone", profile)
	}
}

// Checks the api lists the terminal agents in the order they are offered.
func TestTheTerminalAgentsAreListed(t *testing.T) {
	response, err := http.Get(startAPI(t, t.TempDir()) + "/api/terminal-agents")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var agents []terminal.Agent
	if err := json.NewDecoder(response.Body).Decode(&agents); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(agents, terminal.Agents) || agents[0].ID != "claude" {
		t.Fatalf("the terminal agents are %+v, want brood's own with claude first", agents)
	}
}
