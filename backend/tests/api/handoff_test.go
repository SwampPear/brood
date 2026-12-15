package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// waitingTerminalAgent stands in for an agent that works and then waits, as an interactive one does: it leaves the event it was handed and its route to brood under its task's name, and stays.
const waitingTerminalAgent = `printf '%s' "$BROOD_EVENT" > "event-$BROOD_TASK.txt"; printf '%s' "$BROOD_A2A_URL" > "url-$BROOD_TASK.txt.part"; mv "url-$BROOD_TASK.txt.part" "url-$BROOD_TASK.txt"; sleep 60`

func (server terminalServer) withWaitingTerminalAgent() {
	server.t.Helper()
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	body, _ := json.Marshal(map[string]any{"from": "you", "terminalAgentCommands": map[string]string{"claude": waitingTerminalAgent}})
	server.do("PUT", "/api/profiles", string(body))
	server.do("POST", "/api/projects", server.newProject("p"))
	server.do("PUT", "/api/agents", `{"name":"first","terminalAgent":"claude","instructions":"first"}`)
	server.do("PUT", "/api/agents", `{"name":"second","terminalAgent":"claude","instructions":"second"}`)
}

// handOff posts to the handoff route of the agent working on a task, as that agent would. An agent's shell is told the address the test server was made with, which is not where it listens.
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

func (server terminalServer) latestAgentRun(outcome string) handedRun {
	server.t.Helper()
	var listed struct {
		Runs []handedRun `json:"runs"`
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		response := server.do("GET", "/api/agents", "")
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

	server.do("POST", "/api/agents/run", `{"name":"first"}`)
	if status, said := server.handOff("first", `{"note":"  "}`); status != http.StatusBadRequest {
		t.Errorf("handing off no note answered %d %q", status, said)
	}
	long, _ := json.Marshal(map[string]string{"note": strings.Repeat("a", 8*1024+1)})
	server.do("PUT", "/api/agents", `{"name":"third","terminalAgent":"claude","instructions":"third"}`)
	server.do("POST", "/api/agents/run", `{"name":"third"}`)
	if status, said := server.handOff("third", string(long)); status != http.StatusBadRequest || !strings.Contains(said, "at most 8192 bytes") {
		t.Errorf("handing off a note past the limit answered %d %q", status, said)
	}
	server.do("POST", "/api/agents/run", `{"name":"second"}`)
	if status, said := server.handOff("second", `{"note":"Sorted 3 tickets."}`); status != http.StatusOK || !strings.HasPrefix(said, "Handed off.") {
		t.Fatalf("handing off answered %d %q", status, said)
	}
	if run := server.latestAgentRun("ended"); run.Note != "Sorted 3 tickets." || run.Error != "" {
		t.Errorf("logged %+v", run)
	}
	server.do("POST", "/api/agents/run", `{"name":"second"}`)
	server.handOff("second", `{"note":"The tracker is down.","failed":true}`)
	if run := server.latestAgentRun("failed"); run.Note != "The tracker is down." || run.Error == "" {
		t.Errorf("logged %+v", run)
	}
}

func TestATerminalAgentNoAgentStartedHasNothingToHandOff(t *testing.T) {
	server := terminalAgentServer(t)
	if status, said := a2aCall(t, "POST", a2aURLOf(t, server, "claude")+"/handoff", `{"note":"done"}`); status != http.StatusNotFound || !strings.Contains(said, "No agent started you") {
		t.Errorf("got %d %q", status, said)
	}
}

type handedAutomation struct {
	Runs []struct {
		Outcome string `json:"outcome"`
		Steps   []struct {
			Node    string   `json:"node"`
			Outcome string   `json:"outcome"`
			Note    string   `json:"note"`
			Error   string   `json:"error"`
			Chose   []string `json:"chose"`
		} `json:"steps"`
	} `json:"runs"`
}

func (server terminalServer) automationRun(outcome string) handedAutomation {
	server.t.Helper()
	var listed handedAutomation
	deadline := time.Now().Add(15 * time.Second)
	for {
		response := server.do("GET", "/api/automations", "")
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
	server.do("POST", "/api/automations", twoSteps)

	server.do("POST", "/api/automations/run", `{"name":"nightly"}`)
	server.handOff("first", `{"note":"Found 3 tickets."}`)
	server.handOff("second", `{"note":"Closed them."}`)
	if event := waitForFile(t, filepath.Join(server.projectsDir, "p", "event-second.txt")); !strings.Contains(event, `"handoffs":[{"step":"first","note":"Found 3 tickets."}]`) {
		t.Errorf("the second step was handed %s", event)
	}
	if event := waitForFile(t, filepath.Join(server.projectsDir, "p", "event-first.txt")); strings.Contains(event, "handoffs") {
		t.Errorf("the first step was handed %s", event)
	}
	steps := server.automationRun("ended").Runs[0].Steps
	if steps[1].Note != "Found 3 tickets." || steps[2].Note != "Closed them." {
		t.Errorf("logged %+v", steps)
	}
}

func TestAStepWhoseTerminalAgentSaysItFailedSkipsTheStepsAfterIt(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	server.do("POST", "/api/automations", twoSteps)

	server.do("POST", "/api/automations/run", `{"name":"nightly"}`)
	server.handOff("first", `{"note":"The tracker is down.","failed":true}`)
	steps := server.automationRun("failed").Runs[0].Steps
	if steps[1].Outcome != "failed" || steps[1].Note != "The tracker is down." || steps[2].Outcome != "skipped" {
		t.Errorf("logged %+v", steps)
	}
}

const decidingSteps = `{"name":"nightly","active":false,"nodes":[
	{"name":"go","trigger":{"kind":"manual"}},
	{"name":"first","after":["go"],"agent":"first"},
	{"name":"route","after":["first"],"agent":"router"},
	{"name":"second","after":["route"],"agent":"second"},
	{"name":"third","after":["route"],"agent":"second"}]}`

// withDecisionModel points the decision model at a stand-in that says each part it is asked of is for what routes has by the part's text, and answers everything it was sent.
func (server terminalServer) withDecisionModel(routes map[string]string) func() string {
	server.t.Helper()
	var mutex sync.Mutex
	heard := ""
	host := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		var asked struct {
			State struct {
				Part string `json:"part"`
			} `json:"state"`
		}
		json.Unmarshal(body, &asked)
		mutex.Lock()
		heard += string(body)
		mutex.Unlock()
		choice := routes[asked.State.Part]
		json.NewEncoder(writer).Encode(map[string]any{"answers": map[string]any{"for": map[string]any{"type": "choice", "choice": choice, "probabilities": map[string]float64{choice: 0.9}}}})
	}))
	server.t.Cleanup(host.Close)
	settings, _ := json.Marshal(map[string]any{"decision": map[string]string{"host": "custom", "model": "typesafe/jev-1.14"}, "keys": map[string]string{"custom": "sk-test"}, "customBaseUrl": host.URL})
	if response := server.do("PUT", "/api/models/settings", string(settings)); response.StatusCode != http.StatusOK {
		server.t.Fatalf("the decision model was not set: %d", response.StatusCode)
	}
	return func() string {
		mutex.Lock()
		defer mutex.Unlock()
		return heard
	}
}

// withDecisionAgent saves the decision agent the deciding steps name, as the page does, and checks it is not run by hand.
func (server terminalServer) withDecisionAgent() {
	server.t.Helper()
	if response := server.do("PUT", "/api/agents", `{"name":"router","type":"decision","terminalAgent":"","instructions":"Close tickets when there are any."}`); response.StatusCode != http.StatusOK {
		server.t.Fatalf("the decision agent was refused: %d", response.StatusCode)
	}
	if text, _ := os.ReadFile(filepath.Join(server.projectsDir, "p", "agents", "router.md")); string(text) != "---\ntype: decision\n---\n\nClose tickets when there are any.\n" {
		server.t.Errorf("the decision agent was written as %q", text)
	}
	response := server.do("POST", "/api/agents/run", `{"name":"router"}`)
	said, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusBadRequest || !strings.Contains(string(said), "runs only as a step of an automation") {
		server.t.Errorf("running a decision agent by hand answered %d %s", response.StatusCode, said)
	}
}

func TestADecisionAsksTheDecisionModelAndStartsOnlyTheStepsItChoseHandedTheNoteBeforeIt(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	heard := server.withDecisionModel(map[string]string{"The build is green.": "no step", "Found 3 tickets.": "2. third"})
	server.withDecisionAgent()
	if response := server.do("POST", "/api/automations", decidingSteps); response.StatusCode != http.StatusOK {
		t.Fatalf("the automation was refused: %d", response.StatusCode)
	}

	server.do("POST", "/api/automations/run", `{"name":"nightly"}`)
	if event := waitForFile(t, filepath.Join(server.projectsDir, "p", "event-first.txt")); strings.Contains(event, "options") {
		t.Errorf("the step before the decision was handed %s", event)
	}
	if status, said := server.handOff("first", `{"note":"The build is green.\n\nFound 3 tickets."}`); status != http.StatusOK {
		t.Fatalf("the hand-off answered %d %s", status, said)
	}
	if event := waitForFile(t, filepath.Join(server.projectsDir, "p", "event-second.txt")); !strings.Contains(event, `"subject":"automation nightly, step third, after route, each ended"`) || !strings.Contains(event, `"handoffs":[{"step":"first","note":"Found 3 tickets."}]`) {
		t.Errorf("the chosen step was handed %s", event)
	}
	server.handOff("second", `{"note":"Closed them."}`)
	run := server.automationRun("ended").Runs[0]
	if steps := run.Steps; steps[2].Outcome != "ended" || !slices.Equal(steps[2].Chose, []string{"third"}) || steps[3].Outcome != "not chosen" || steps[4].Outcome != "ended" {
		t.Errorf("logged %+v", steps)
	}
	if sent := heard(); !strings.Contains(sent, `Found 3 tickets.`) || !strings.Contains(sent, `Close tickets when there are any.`) || !strings.Contains(sent, `which runs the agent \"second\"`) {
		t.Errorf("the decision model was sent %s", sent)
	}
}

func TestADecisionWithNoDecisionModelSetFailsAndSkipsTheStepsAfterIt(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	server.withDecisionAgent()
	server.do("POST", "/api/automations", decidingSteps)

	server.do("POST", "/api/automations/run", `{"name":"nightly"}`)
	server.handOff("first", `{"note":"Found 3 tickets."}`)
	steps := server.automationRun("failed").Runs[0].Steps
	if steps[2].Outcome != "failed" || !strings.Contains(steps[2].Error, "set in Settings") || steps[3].Outcome != "skipped" || steps[4].Outcome != "skipped" {
		t.Errorf("logged %+v", steps)
	}
}

func TestAStepOrTriggerFollowedByTwoNodesIsRefused(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	fanned := `{"name":"nightly","nodes":[{"name":"go","trigger":{"kind":"manual"}},{"name":"second","after":["go"],"agent":"second"},{"name":"third","after":["go"],"agent":"second"}]}`
	response := server.do("POST", "/api/automations", fanned)
	said, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusBadRequest || !strings.Contains(string(said), "only a step that runs a decision agent goes on to more than one node") {
		t.Errorf("answered %d %s", response.StatusCode, said)
	}
}
