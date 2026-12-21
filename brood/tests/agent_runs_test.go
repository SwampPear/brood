package tests

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/agents"
)

// The line the tests run claude by: an agent's instructions are run as a script, in a shell that takes brood's tools and is told the model.
const scriptedClaude = `: "$BROOD_MCP_URL" "$BROOD_MODEL"; eval "$BROOD_TASK"`

// A script that says where brood's tools are, in a file in the project, then stays.
const saysItsToolsAndStays = "echo \"$BROOD_MCP_URL\" > url.txt\nsleep 30\n"

// Starts a fresh API with a handbook project open, whose runs have these limits and run their agent's instructions as a script, and returns its address and the project's folder. A limit left out is long.
func startAPIForRuns(t *testing.T, limits agents.Limits) (string, string) {
	t.Helper()
	before := agents.DefaultLimits
	t.Cleanup(func() { agents.DefaultLimits = before })
	for _, limit := range []*time.Duration{&limits.Time, &limits.Idle, &limits.Start} {
		if *limit == 0 {
			*limit = 10 * patience
		}
	}
	agents.DefaultLimits = limits
	api, handbook, _ := startAPIWithAgentLine(t, scriptedClaude)
	return api, handbook
}

// Writes the project's agent tidy, which claude runs, with this script as its instructions.
func writeTidy(t *testing.T, project, script string) {
	t.Helper()
	writeProjectFile(t, project, "agents/tidy.md", "---\nterminalAgent: claude\n---\n"+script)
}

// Asks brood to run a project's agent, and returns the status code, the run it answered with and why it refused.
func runAgent(t *testing.T, api, project, name string) (int, agents.Run, string) {
	t.Helper()
	code, answer := send(t, http.MethodPost, api+"/api/agents/run", jsonOf(t, map[string]string{"project": project, "name": name}))
	var run agents.Run
	var refusal struct{ Error string }
	if err := json.Unmarshal([]byte(answer), &run); err != nil || json.Unmarshal([]byte(answer), &refusal) != nil {
		t.Fatalf("running %s answered %d %s", name, code, answer)
	}
	return code, run, refusal.Error
}

// Writes tidy with this script and runs it, which must work.
func runTidy(t *testing.T, api, project, script string) agents.Run {
	t.Helper()
	writeTidy(t, project, script)
	code, run, refusal := runAgent(t, api, project, "tidy")
	if code != http.StatusOK || run.Outcome != agents.OutcomeRunning || !strings.HasPrefix(run.Session, "agent-") {
		t.Fatalf("running tidy answered %d %+v %s, want a run that is running", code, run, refusal)
	}
	return run
}

// Returns the newest run of a project, which must have one.
func newestRun(t *testing.T, api, project string) agents.Run {
	t.Helper()
	code, found := readAgents(t, api, project)
	if code != http.StatusOK || len(found.Runs) == 0 {
		t.Fatalf("the agents answered %d %+v, want a run", code, found)
	}
	return found.Runs[0]
}

// Waits until the newest run of a project has ended, and returns it.
func wantRunEnded(t *testing.T, api, project string, want agents.Outcome) agents.Run {
	t.Helper()
	deadline := time.Now().Add(patience)
	for {
		run := newestRun(t, api, project)
		if run.Outcome == want && run.EndedAt != nil && *run.EndedAt >= run.StartedAt {
			return run
		}
		if run.Outcome != agents.OutcomeRunning || time.Now().After(deadline) {
			t.Fatalf("the run is %+v, want it %s", run, want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Waits for a file the run's script writes in the project, and returns what it holds.
func writtenByRun(t *testing.T, project, name string) string {
	t.Helper()
	deadline := time.Now().Add(patience)
	for {
		content, err := os.ReadFile(filepath.Join(project, name))
		if err == nil && strings.HasSuffix(string(content), "\n") {
			return strings.TrimSpace(string(content))
		}
		if time.Now().After(deadline) {
			t.Fatalf("the run never wrote %s", name)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Returns the runs of a project whose terminal needs the person.
func stuckRuns(t *testing.T, api, project string) []agents.Run {
	t.Helper()
	code, answer := send(t, http.MethodGet, api+"/api/inbox?project="+url.QueryEscape(project), "")
	var waiting app.Waiting
	if err := json.Unmarshal([]byte(answer), &waiting); err != nil || code != http.StatusOK {
		t.Fatalf("the inbox answered %d %s", code, answer)
	}
	return waiting.Stuck
}

// Checks an agent is run in a shell of its own, told its model, its task and that nobody watches, that its run is logged as it starts and as its agent exits, and that the pages hear of both.
func TestAnAgentRunsInAShellOfItsOwnAndItsRunIsLogged(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	heard := listenForEvents(t, api)
	writeProjectFile(t, handbook, "agents/ops/tidy.md", "---\nterminalAgent: claude\nmodel: opus\n---\nprintf '%s\\n' \"$BROOD_BRIEF\" > brief.txt\necho \"$BROOD_MODEL in $PWD\" > told.txt\nsleep 0.5\n")
	wantEvents(t, heard, "agents", "tree project")
	code, run, _ := runAgent(t, api, handbook, "ops/tidy")
	if code != http.StatusOK || run.Agent != "ops/tidy" || run.TerminalAgent != "claude" || run.Model == nil || *run.Model != "opus" || run.Outcome != agents.OutcomeRunning || run.EndedAt != nil {
		t.Fatalf("running ops/tidy answered %d %+v, want it running as claude on opus", code, run)
	}
	if listed := listTerminals(t, api)[run.Session]; listed.Project != handbook || listed.Agent == nil || *listed.Agent != "claude" {
		t.Fatalf("the run's shell is listed as %+v, want claude in the handbook", listed)
	}
	if told := writtenByRun(t, handbook, "told.txt"); told != "opus in "+handbook {
		t.Fatalf("the agent was told %q, want its model, in the project's folder", told)
	}
	if brief := writtenByRun(t, handbook, "brief.txt"); !strings.Contains(brief, "## Unattended") || !strings.Contains(brief, "`hand_off`") || strings.Contains(brief, "## Answering") {
		t.Fatalf("the agent's brief is %q, want that of a run nobody watches", brief)
	}
	if ended := wantRunEnded(t, api, handbook, agents.OutcomeEnded); ended.Session != run.Session || ended.Error != nil || ended.Note != nil {
		t.Fatalf("the run ended as %+v, want it ended with no error", ended)
	}
	wantTerminals(t, api)
	wantEvents(t, heard, "agents", "terminals", "tree project")
}

// Checks an agent runs once at a time, and again once its run has ended.
func TestAnAgentRunsOnceAtATime(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	run := runTidy(t, api, handbook, "sleep 30\n")
	if code, _, refusal := runAgent(t, api, handbook, "tidy"); code != http.StatusConflict || !strings.Contains(refusal, "already running") {
		t.Fatalf("a second run answered %d %s, want 409", code, refusal)
	}
	if _, found := readAgents(t, api, handbook); len(found.Runs) != 1 {
		t.Fatalf("the runs are %+v, want one", found.Runs)
	}
	if !finishTerminal(t, api, run.Session) {
		t.Fatal("the run had no shell to end")
	}
	wantRunEnded(t, api, handbook, agents.OutcomeEnded)
	runTidy(t, api, handbook, "sleep 30\n")
}

// Checks an agent that exits with an error fails its run, and says the status.
func TestAnAgentThatExitsWithAnErrorFailsItsRun(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	runTidy(t, api, handbook, "(exit 3)\n")
	if run := wantRunEnded(t, api, handbook, agents.OutcomeFailed); run.Error == nil || *run.Error != "The agent exited with status 3." {
		t.Fatalf("the run ended as %+v, want the status it exited with", run)
	}
}

// Checks an agent that cannot run is refused and not logged: one that is not there, whose file has a problem or is not written yet, or that is a decision.
func TestAnAgentThatCannotRunIsRefusedAndNotLogged(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	if code, _, _ := runAgent(t, api, handbook, "tidy"); code != http.StatusNotFound {
		t.Fatalf("running no agent answered %d, want 404", code)
	}
	if code, _, _ := runAgent(t, api, t.TempDir(), "tidy"); code != http.StatusNotFound {
		t.Fatalf("running an agent of an unknown project answered %d, want 404", code)
	}
	for text, why := range map[string]string{
		"Tidy.\n":                            "It has no frontmatter",
		"---\nterminalAgent: claude\n---\n":  "tidy has no instructions.",
		"---\ntype: decision\n---\nReady?\n": "tidy is a decision",
	} {
		writeProjectFile(t, handbook, "agents/tidy.md", text)
		if code, _, refusal := runAgent(t, api, handbook, "tidy"); code != http.StatusBadRequest || !strings.Contains(refusal, why) {
			t.Fatalf("running %q answered %d %s, want 400 with %q", text, code, refusal, why)
		}
	}
	if _, found := readAgents(t, api, handbook); len(found.Runs) != 0 {
		t.Fatalf("the runs are %+v, want none", found.Runs)
	}
}

// Checks a run whose shell cannot start is refused and logged as failed, and that its agent can be run again.
func TestARunWhoseShellCannotStartIsRefusedAndLogged(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeTidy(t, handbook, "sleep 30\n")
	t.Setenv("SHELL", "/no/such/shell")
	code, _, refusal := runAgent(t, api, handbook, "tidy")
	if code < 400 || !strings.Contains(refusal, "could not start a shell") {
		t.Fatalf("a run with no shell answered %d %s, want it refused", code, refusal)
	}
	if run := wantRunEnded(t, api, handbook, agents.OutcomeFailed); run.Error == nil || *run.Error != refusal {
		t.Fatalf("the run is %+v, want it failed with %q", run, refusal)
	}
	t.Setenv("SHELL", "/bin/sh")
	runTidy(t, api, handbook, "sleep 30\n")
}

// Checks handing off ends the run with its note and closes its terminal, once, and that a note that says nothing or too much is refused.
func TestHandingOffEndsTheRunWithItsNote(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	runTidy(t, api, handbook, saysItsToolsAndStays)
	tools := writtenByRun(t, handbook, "url.txt")
	wantToolRefuses(t, tools, "hand_off", map[string]any{"note": " "}, "say in note")
	wantToolRefuses(t, tools, "hand_off", map[string]any{"note": strings.Repeat("x", agents.NoteBytes+1)}, "at most")
	if said := toolSays(t, tools, "hand_off", map[string]any{"note": " tidied the notes "}); !strings.Contains(said, "Handed off") {
		t.Fatalf("handing off said %q", said)
	}
	wantToolRefuses(t, tools, "hand_off", map[string]any{"note": "again"}, "handed off already")
	if run := wantRunEnded(t, api, handbook, agents.OutcomeEnded); run.Note == nil || *run.Note != "tidied the notes" || run.Error != nil {
		t.Fatalf("the run ended as %+v, want its note and no error", run)
	}
	wantTerminals(t, api)
}

// Checks an agent that says it failed fails its run and keeps its note, and that an agent in an ordinary terminal has no run to hand off.
func TestAnAgentThatSaysItFailedFailsItsRun(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	runTidy(t, api, handbook, saysItsToolsAndStays)
	toolSays(t, writtenByRun(t, handbook, "url.txt"), "hand_off", map[string]any{"note": "no notes to tidy", "failed": true})
	run := wantRunEnded(t, api, handbook, agents.OutcomeFailed)
	if run.Note == nil || *run.Note != "no notes to tidy" || run.Error == nil || *run.Error != "Its agent said it could not do the work." {
		t.Fatalf("the run ended as %+v, want it failed with its note", run)
	}
	if err := os.Remove(filepath.Join(handbook, "url.txt")); err != nil {
		t.Fatal(err)
	}
	page := openTerminal(t, api, handbook, "tab", "agent=claude")
	page.typeIn(`echo "$BROOD_MCP_URL" > url.txt`)
	wantToolRefuses(t, writtenByRun(t, handbook, "url.txt"), "hand_off", map[string]any{"note": "done"}, "no agent's run started you")
}

// Checks a run past its time limit is ended as timed out.
func TestARunPastItsTimeLimitIsEnded(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{Time: 600 * time.Millisecond})
	runTidy(t, api, handbook, "sleep 30\n")
	wantRunEnded(t, api, handbook, agents.OutcomeTimedOut)
	wantTerminals(t, api)
}

// Checks a run ends once its agent has worked and then sat idle for too long.
func TestARunEndsOnceItsAgentHasWorkedAndThenSatIdle(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{Idle: 600 * time.Millisecond})
	runTidy(t, api, handbook, "sleep 0.5; for i in 1 2 3 4 5 6 7 8; do echo working $i; sleep 0.05; done; sleep 30\n")
	if run := wantRunEnded(t, api, handbook, agents.OutcomeEnded); run.Error != nil {
		t.Fatalf("the run ended as %+v, want no error", run)
	}
}

// Checks a run that waits on the person's answer, asked as the project's agent, is neither idle nor out of time until the question goes.
func TestARunWaitingOnThePersonsAnswerIsNeitherIdleNorOutOfTime(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{Time: 1500 * time.Millisecond})
	runTidy(t, api, handbook, saysItsToolsAndStays)
	askPerson(t, writtenByRun(t, handbook, "url.txt"), "Which notes?")
	wantQuestions(t, api, handbook, "tidy: Which notes?")
	time.Sleep(2500 * time.Millisecond)
	if run := newestRun(t, api, handbook); run.Outcome != agents.OutcomeRunning || len(stuckRuns(t, api, handbook)) != 0 {
		t.Fatalf("the run is %+v, want it running and not stuck while it waits on the person", run)
	}
	if code := dismissQuestion(t, api, readInbox(t, api, handbook)[0].ID); code != http.StatusNoContent {
		t.Fatalf("dismissing answered %d, want 204", code)
	}
	wantRunEnded(t, api, handbook, agents.OutcomeTimedOut)
}

// Checks a run that does not start working, or that rings for the person, is stuck, which the inbox says and the pages hear.
func TestARunThatDoesNotStartWorkingOrRingsIsStuck(t *testing.T) {
	for script, limits := range map[string]agents.Limits{
		"sleep 30\n": {Start: 600 * time.Millisecond},
		"sleep 0.5; printf 'needs you\\007\\n'; sleep 30\n": {},
	} {
		api, handbook := startAPIForRuns(t, limits)
		heard := listenForEvents(t, api)
		run := runTidy(t, api, handbook, script)
		if stuck := stuckRuns(t, api, handbook); len(stuck) != 0 {
			t.Fatalf("the run of %q is stuck at once: %+v", script, stuck)
		}
		deadline := time.Now().Add(patience)
		for len(stuckRuns(t, api, handbook)) == 0 {
			if time.Now().After(deadline) {
				t.Fatalf("the run of %q was never stuck", script)
			}
			time.Sleep(20 * time.Millisecond)
		}
		if stuck := stuckRuns(t, api, handbook); stuck[0].Session != run.Session || newestRun(t, api, handbook).Outcome != agents.OutcomeRunning {
			t.Fatalf("the stuck runs are %+v, want the run, still running", stuck)
		}
		wantEvents(t, heard, "agents", "terminals", "tree project")
	}
}

// Checks a run is logged where its project went, and not at all once the project is deleted.
func TestARunIsLoggedWhereItsProjectWentAndNotOnceThatIsDeleted(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	runTidy(t, api, handbook, saysItsToolsAndStays)
	tools := writtenByRun(t, handbook, "url.txt")
	renamed := filepath.Join(filepath.Dir(handbook), "renamed")
	if code, _ := sendProjects(t, http.MethodPut, api+"/api/projects/rename", jsonOf(t, map[string]string{"folder": handbook, "name": "renamed"})); code != http.StatusOK {
		t.Fatalf("renaming answered %d, want 200", code)
	}
	toolSays(t, tools, "hand_off", map[string]any{"note": "moved"})
	wantRunEnded(t, api, renamed, agents.OutcomeEnded)
	runTidy(t, api, renamed, "sleep 30\n")
	if code, _ := sendProjects(t, http.MethodDelete, api+"/api/projects", jsonOf(t, map[string]string{"folder": renamed})); code != http.StatusOK {
		t.Fatalf("deleting answered %d, want 200", code)
	}
	time.Sleep(600 * time.Millisecond)
	if _, err := os.Stat(renamed); !os.IsNotExist(err) {
		t.Fatalf("the deleted project's folder is back (%v), want its run not logged", err)
	}
}
