package brief_test

import (
	. "github.com/SwampPear/brood/backend/internal/brief"

	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SwampPear/brood/backend/internal/catalog"
)

var update = flag.Bool("update", false, "write the golden briefs from what Write says now")

func golden(t *testing.T, name, said string) {
	t.Helper()
	file := filepath.Join("testdata", name+".txt")
	if *update {
		if err := os.WriteFile(file, []byte(said), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if said != string(want) {
		t.Errorf("%s differs from what Write says; run go test ./tests/brief -update and read the diff.\ngot:\n%s", file, said)
	}
}

func project() State {
	return State{
		API:     "http://127.0.0.1:4242",
		Home:    "/Users/me",
		Profile: "me",
		Project: &Place{Name: "notes", Path: "/Users/me/.brood/notes"},
		Repos: []Place{
			{Name: "app", Path: "/Users/me/.brood/notes/app"},
			{Name: "site", Path: "/Users/me/.brood/notes/site"},
		},
		Skills:     []catalog.Entry{{Name: "hello", Description: "prove the skills folder works"}},
		Personas:   []catalog.Entry{{Name: "writer", Description: "writes plainly"}},
		Cwd:        "/Users/me/.brood/notes",
		Tools:      []string{"list_tree", "api"},
		ToolRoutes: []string{"GET /api/config"},
	}
}

func TestABriefWithNoProjectSaysSo(t *testing.T) {
	golden(t, "no-project", Write(State{API: "http://127.0.0.1:4242", Home: "/Users/me", Cwd: "/Users/me"}))
}

func TestATerminalIsToldTheRoutes(t *testing.T) {
	golden(t, "terminal", Write(project()))
}

func TestTheCommandToCutABranchQuotesAProjectPathWithASpaceOrAnApostrophe(t *testing.T) {
	state := project()
	state.Project.Path = "/Users/me/it's notes"
	state.Repos = []Place{{Name: "my app", Path: "/Users/me/it's notes/.repos/my app"}}
	want := `  git -C '/Users/me/it'\''s notes/.repos/<repo>' worktree add -b <branch> '/Users/me/it'\''s notes/.brood/worktrees/<repo>/<folder>'`
	if said := Write(state); !strings.Contains(said, "\n"+want+"\n") {
		t.Errorf("want the line %s in:\n%s", want, said)
	}
}

func TestATerminalAgentIsToldItsTools(t *testing.T) {
	state := project()
	state.Surface = TerminalAgent
	golden(t, "agent", Write(state))
}

func TestAWorkerIsToldOfTheOtherTerminalAgents(t *testing.T) {
	state := project()
	state.Surface, state.Part = TerminalAgent, Worker
	golden(t, "worker", Write(state))
}

func TestAWorkerOnALineOfItsOwnIsToldTheRoutesToTheOtherTerminalAgents(t *testing.T) {
	state := project()
	state.Surface, state.Part = Terminal, Worker
	golden(t, "worker-routes", Write(state))
}

func TestMotherIsToldItsPartInPlaceOfAWorkers(t *testing.T) {
	state := project()
	state.Surface, state.Part = TerminalAgent, Mother
	said := Write(state)
	if !strings.Contains(said, "## Mother\n\nYou are mother") || !strings.Contains(said, "$BROOD_MOTHER_PASSPHRASE") || strings.Contains(said, "## Agents") {
		t.Errorf("got:\n%s", said)
	}
}

func TestMotherIsToldToWaitOnItsInboxAndToStopWhenItSaysNudgesAreOn(t *testing.T) {
	state := project()
	state.Surface, state.Part = TerminalAgent, Mother
	if said := Write(state); !strings.Contains(said, "When there is nothing to do, call `a2a_inbox` with `wait_seconds` 45. When nothing came, its answer says whether") {
		t.Errorf("got:\n%s", said)
	}
}

func TestTheCwdIsMarkedWhereverItIs(t *testing.T) {
	state := project()
	state.Cwd = "/Users/me/.brood/notes/site"
	said := Write(state)
	if !strings.Contains(said, "repo site  ~/.brood/notes/site   ← you are here") || strings.Count(said, "← you are here") != 1 {
		t.Errorf("got:\n%s", said)
	}
}

func TestAnAutomationsRunIsToldNobodyIsWatchingInPlaceOfHowToAnswer(t *testing.T) {
	state := project()
	state.Part, state.Unattended = Worker, true
	said := Write(state)
	if !strings.Contains(said, "## Unattended") || strings.Contains(said, "## Answering") {
		t.Errorf("got:\n%s", said)
	}
}

func TestAnAutomationsRunIsToldHowToHandOffByTheToolOrByTheRoute(t *testing.T) {
	state := project()
	state.Part, state.Unattended = Worker, true
	if said := Write(state); !strings.Contains(said, "call `hand_off`") || strings.Contains(said, "/handoff\" -d") {
		t.Errorf("got:\n%s", said)
	}
	state.Surface = Terminal
	if said := Write(state); !strings.Contains(said, `curl -s "$BROOD_A2A_URL/handoff" -d`) || strings.Contains(said, "call `hand_off`") {
		t.Errorf("got:\n%s", said)
	}
}

func TestAnAutomationsRunIsToldHowToAskThePersonByTheToolOrByTheRoute(t *testing.T) {
	state := project()
	state.Part, state.Unattended = Worker, true
	if said := Write(state); !strings.Contains(said, "call `ask_person`") || strings.Contains(said, "/ask\" -d") {
		t.Errorf("got:\n%s", said)
	}
	state.Surface = Terminal
	if said := Write(state); !strings.Contains(said, `curl -s "$BROOD_A2A_URL/ask" -d`) || strings.Contains(said, "call `ask_person`") {
		t.Errorf("got:\n%s", said)
	}
}

func TestSectionsWithNothingToSayAreLeftOut(t *testing.T) {
	state := project()
	state.Skills, state.Personas = nil, nil
	said := Write(state)
	if strings.Contains(said, "## Skills") || strings.Contains(said, "## Personas") {
		t.Errorf("got:\n%s", said)
	}
}

func TestTheTOMLFormReadsBackAsTheBrief(t *testing.T) {
	said := Write(project()) + "\n\"quoted\" \\back\\slash\ttab é 日本 \x7f \x01 </tag> \u2028"
	encoded := TOMLString(said)
	if strings.ContainsAny(encoded, "\n\t\x7f\x01") {
		t.Errorf("a control character was left bare: %q", encoded)
	}
	var decoded string
	if err := json.Unmarshal([]byte(encoded), &decoded); err != nil || decoded != said {
		t.Errorf("got %q, %v", decoded, err)
	}
}
