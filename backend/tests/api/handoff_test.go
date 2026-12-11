package api_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// waitingTerminalAgent stands in for an agent that works and then waits, as an interactive one does: it leaves the event it was handed and its route to brood under its task's name, and stays.
const waitingTerminalAgent = `printf '%s' "$BROOD_EVENT" > "event-$BROOD_TASK.txt"; printf '%s' "$BROOD_A2A_URL" > "url-$BROOD_TASK.txt.part"; mv "url-$BROOD_TASK.txt.part" "url-$BROOD_TASK.txt"; sleep 60`

func (server terminalServer) withWaitingTerminalAgent() {
	server.t.Helper()
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	body, _ := json.Marshal(map[string]any{"from": "you", "agentCommands": map[string]string{"claude": waitingTerminalAgent}})
	server.do("PUT", "/api/profiles", string(body))
	server.do("POST", "/api/projects", server.newProject("p"))
	server.do("PUT", "/api/automations", `{"name":"first","agent":"claude","instructions":"first"}`)
	server.do("PUT", "/api/automations", `{"name":"second","agent":"claude","instructions":"second"}`)
}

// handOff posts to the handoff route of the agent working on a task, as that agent would. An automation's shell is told the address the test server was made with, which is not where it listens.
func (server terminalServer) handOff(task, body string) (int, string) {
	server.t.Helper()
	file := filepath.Join(server.projectsDir, "p", "url-"+task+".txt")
	url := waitForFile(server.t, file)
	os.Remove(file)
	return a2aCall(server.t, "POST", server.url+strings.TrimPrefix(url, "http://127.0.0.1")+"/handoff", body)
}

type handedRun struct {
	Outcome string `json:"outcome"`
	Error   string `json:"error"`
	Note    string `json:"note"`
}

func (server terminalServer) latestAutomationRun(outcome string) handedRun {
	server.t.Helper()
	var listed struct {
		Runs []handedRun `json:"runs"`
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		response := server.do("GET", "/api/automations", "")
		json.NewDecoder(response.Body).Decode(&listed)
		response.Body.Close()
		if len(listed.Runs) > 0 && listed.Runs[0].Outcome == outcome {
			return listed.Runs[0]
		}
		if time.Now().After(deadline) {
			server.t.Fatalf("the latest run never %s: %+v", outcome, listed.Runs)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestATerminalAgentThatHandsOffEndsItsRunAtOnceWithItsNoteAndOneThatSaysItFailedFailsIt(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()

	server.do("POST", "/api/automations/run", `{"name":"first"}`)
	if status, said := server.handOff("first", `{"note":"  "}`); status != http.StatusBadRequest {
		t.Errorf("handing off no note answered %d %q", status, said)
	}
	long, _ := json.Marshal(map[string]string{"note": strings.Repeat("a", 8*1024+1)})
	server.do("PUT", "/api/automations", `{"name":"third","agent":"claude","instructions":"third"}`)
	server.do("POST", "/api/automations/run", `{"name":"third"}`)
	if status, said := server.handOff("third", string(long)); status != http.StatusBadRequest || !strings.Contains(said, "at most 8192 bytes") {
		t.Errorf("handing off a note past the limit answered %d %q", status, said)
	}
	server.do("POST", "/api/automations/run", `{"name":"second"}`)
	if status, said := server.handOff("second", `{"note":"Sorted 3 tickets."}`); status != http.StatusOK || !strings.HasPrefix(said, "Handed off.") {
		t.Fatalf("handing off answered %d %q", status, said)
	}
	if run := server.latestAutomationRun("ended"); run.Note != "Sorted 3 tickets." || run.Error != "" {
		t.Errorf("logged %+v", run)
	}
	server.do("POST", "/api/automations/run", `{"name":"second"}`)
	server.handOff("second", `{"note":"The tracker is down.","failed":true}`)
	if run := server.latestAutomationRun("failed"); run.Note != "The tracker is down." || run.Error == "" {
		t.Errorf("logged %+v", run)
	}
}

func TestATerminalAgentNoAutomationStartedHasNothingToHandOff(t *testing.T) {
	server := terminalAgentServer(t)
	if status, said := a2aCall(t, "POST", a2aURLOf(t, server, "claude")+"/handoff", `{"note":"done"}`); status != http.StatusNotFound || !strings.Contains(said, "No automation started you") {
		t.Errorf("got %d %q", status, said)
	}
}

type handedProcedure struct {
	Runs []struct {
		Outcome string `json:"outcome"`
		Steps   []struct {
			Node    string `json:"node"`
			Outcome string `json:"outcome"`
			Note    string `json:"note"`
		} `json:"steps"`
	} `json:"runs"`
}

func (server terminalServer) procedureRun(outcome string) handedProcedure {
	server.t.Helper()
	var listed handedProcedure
	deadline := time.Now().Add(15 * time.Second)
	for {
		response := server.do("GET", "/api/procedures", "")
		json.NewDecoder(response.Body).Decode(&listed)
		response.Body.Close()
		if len(listed.Runs) > 0 && listed.Runs[0].Outcome == outcome {
			return listed
		}
		if time.Now().After(deadline) {
			server.t.Fatalf("the run never %s: %+v", outcome, listed.Runs)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestAStepThatHandsOffStartsTheNextAtOnceAndHandsItTheNote(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	server.do("POST", "/api/procedures", twoSteps)

	server.do("POST", "/api/procedures/run", `{"name":"nightly"}`)
	server.handOff("first", `{"note":"Found 3 tickets."}`)
	server.handOff("second", `{"note":"Closed them."}`)
	if event := waitForFile(t, filepath.Join(server.projectsDir, "p", "event-second.txt")); !strings.Contains(event, `"handoffs":[{"step":"first","note":"Found 3 tickets."}]`) {
		t.Errorf("the second step was handed %s", event)
	}
	if event := waitForFile(t, filepath.Join(server.projectsDir, "p", "event-first.txt")); strings.Contains(event, "handoffs") {
		t.Errorf("the first step was handed %s", event)
	}
	steps := server.procedureRun("ended").Runs[0].Steps
	if steps[1].Note != "Found 3 tickets." || steps[2].Note != "Closed them." {
		t.Errorf("logged %+v", steps)
	}
}

func TestAStepWhoseTerminalAgentSaysItFailedSkipsTheStepsAfterIt(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	server.do("POST", "/api/procedures", twoSteps)

	server.do("POST", "/api/procedures/run", `{"name":"nightly"}`)
	server.handOff("first", `{"note":"The tracker is down.","failed":true}`)
	steps := server.procedureRun("failed").Runs[0].Steps
	if steps[1].Outcome != "failed" || steps[1].Note != "The tracker is down." || steps[2].Outcome != "skipped" {
		t.Errorf("logged %+v", steps)
	}
}

const choosingSteps = `{"name":"nightly","active":false,"nodes":[
	{"name":"go","trigger":{"kind":"manual"}},
	{"name":"first","after":["go"],"automation":"first","choose":true},
	{"name":"second","after":["first"],"automation":"second"},
	{"name":"third","after":["first"],"automation":"second"}]}`

func TestAChoosingStepIsToldItsOptionsAndTheRouteTakesTheOnesThatContinue(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	server.do("POST", "/api/procedures", choosingSteps)

	server.do("POST", "/api/procedures/run", `{"name":"nightly"}`)
	if event := waitForFile(t, filepath.Join(server.projectsDir, "p", "event-first.txt")); !strings.Contains(event, `"options":[{"step":"second","automation":"second"},{"step":"third","automation":"second"}]`) {
		t.Errorf("the choosing step was handed %s", event)
	}
	file := filepath.Join(server.projectsDir, "p", "url-first.txt")
	url := server.url + strings.TrimPrefix(waitForFile(t, file), "http://127.0.0.1") + "/handoff"
	if status, said := a2aCall(t, "POST", url, `{"note":"Found 3 tickets."}`); status != http.StatusBadRequest || !strings.Contains(said, "Your options are second, third.") {
		t.Errorf("a hand-off that chose nothing answered %d %s", status, said)
	}
	if status, said := a2aCall(t, "POST", url, `{"note":"Found 3 tickets.","next":["third"]}`); status != http.StatusOK {
		t.Fatalf("the choice answered %d %s", status, said)
	}
	server.handOff("second", `{"note":"Closed them."}`)
	steps := server.procedureRun("ended").Runs[0].Steps
	if steps[1].Outcome != "ended" || steps[2].Outcome != "not chosen" || steps[3].Outcome != "ended" {
		t.Errorf("logged %+v", steps)
	}
}
