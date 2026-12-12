package api_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// a2aOf is the route to brood of the agent working on a task, left there for as long as it runs. An agent's shell is told the address the test server was made with, which is not where it listens.
func (server terminalServer) a2aOf(task string) string {
	server.t.Helper()
	url := waitForFile(server.t, filepath.Join(server.projectsDir, "p", "url-"+task+".txt"))
	return server.url + strings.TrimPrefix(url, "http://127.0.0.1")
}

type askedStep struct {
	Node     string `json:"node"`
	Outcome  string `json:"outcome"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// stepOnceIt reads a step of the latest automation run once it is as wanted.
func (server terminalServer) stepOnceIt(node string, wanted func(step askedStep) bool) askedStep {
	server.t.Helper()
	var listed struct {
		Runs []struct {
			Steps []askedStep `json:"steps"`
		} `json:"runs"`
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		response := server.do("GET", "/api/automations", "")
		json.NewDecoder(response.Body).Decode(&listed)
		response.Body.Close()
		if len(listed.Runs) > 0 {
			for _, step := range listed.Runs[0].Steps {
				if step.Node == node && wanted(step) {
					return step
				}
			}
		}
		if time.Now().After(deadline) {
			server.t.Fatalf("step %s never became as wanted: %+v", node, listed.Runs)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestAStepsTerminalAgentAsksThePersonAndTheirAnswerReachesItsInbox(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	server.do("POST", "/api/automations", twoSteps)
	server.do("POST", "/api/automations/run", `{"name":"nightly"}`)
	first := server.a2aOf("first")

	if status, said := a2aCall(t, "POST", first+"/ask", `{"question":"  "}`); status != http.StatusBadRequest {
		t.Errorf("asking nothing answered %d %q", status, said)
	}
	if status, said := a2aCall(t, "POST", first+"/ask", `{"question":"Drop the old table?"}`); status != http.StatusOK || !strings.HasPrefix(said, "Asked:") {
		t.Fatalf("asking answered %d %q", status, said)
	}
	if step := server.stepOnceIt("first", func(step askedStep) bool { return step.Question != "" }); step.Question != "Drop the old table?" || step.Answer != "" || step.Outcome != "running" {
		t.Errorf("logged %+v", step)
	}
	if status, said := a2aCall(t, "POST", first+"/ask", `{"question":"And the new one?"}`); status != http.StatusConflict || !strings.Contains(said, "still waits on the person") {
		t.Errorf("a second question answered %d %q", status, said)
	}

	if response := server.do("POST", "/api/automations/answer", `{"automation":"nightly","node":"first","question":"Drop the old table?","answer":" "}`); response.StatusCode != http.StatusBadRequest {
		t.Errorf("an empty answer answered %d", response.StatusCode)
	}
	if response := server.do("POST", "/api/automations/answer", `{"automation":"nightly","node":"second","answer":"Yes."}`); response.StatusCode != http.StatusNotFound {
		t.Errorf("answering a step not yet started answered %d", response.StatusCode)
	}
	if response := server.do("POST", "/api/automations/answer", `{"automation":"nightly","node":"first","question":"Drop the new table?","answer":"Yes."}`); response.StatusCode != http.StatusConflict {
		t.Errorf("answering a question the step did not ask answered %d", response.StatusCode)
	}
	if response := server.do("POST", "/api/automations/answer", `{"automation":"nightly","node":"first","answer":"Yes."}`); response.StatusCode != http.StatusConflict {
		t.Errorf("answering no question while one waits answered %d", response.StatusCode)
	}
	const answering = `{"automation":"nightly","node":"first","question":"Drop the old table?","answer":"Yes, drop it."}`
	if response := server.do("POST", "/api/automations/answer", answering); response.StatusCode != http.StatusOK {
		t.Fatalf("answering answered %d", response.StatusCode)
	}
	if response := server.do("POST", "/api/automations/answer", answering); response.StatusCode != http.StatusConflict {
		t.Errorf("answering a question a second time answered %d", response.StatusCode)
	}
	if step := server.stepOnceIt("first", func(step askedStep) bool { return step.Answer != "" }); step.Answer != "Yes, drop it." || step.Question != "Drop the old table?" {
		t.Errorf("logged %+v", step)
	}
	if status, said := a2aCall(t, "GET", first+"/inbox", ""); status != http.StatusOK || !strings.Contains(said, "The person answers you:\nYes, drop it.") {
		t.Errorf("the agent's inbox answered %d %q", status, said)
	}

	if status, said := a2aCall(t, "POST", first+"/ask", `{"question":"And the new one?"}`); status != http.StatusOK {
		t.Fatalf("asking again once answered answered %d %q", status, said)
	}
	if step := server.stepOnceIt("first", func(step askedStep) bool { return step.Question == "And the new one?" }); step.Answer != "" {
		t.Errorf("a new question kept the last answer: %+v", step)
	}
}

func TestATerminalAgentThatStoppedWithoutAskingIsToldWhatThePersonSaysAndNothingIsLogged(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	server.do("POST", "/api/automations", twoSteps)
	server.do("POST", "/api/automations/run", `{"name":"nightly"}`)
	first := server.a2aOf("first")
	server.stepOnceIt("first", func(step askedStep) bool { return step.Outcome == "running" })

	if response := server.do("POST", "/api/automations/answer", `{"automation":"nightly","node":"first","answer":"Carry on."}`); response.StatusCode != http.StatusOK {
		t.Fatalf("answering answered %d", response.StatusCode)
	}
	if status, said := a2aCall(t, "GET", first+"/inbox", ""); status != http.StatusOK || !strings.Contains(said, "The person answers you:\nCarry on.") {
		t.Errorf("the agent's inbox answered %d %q", status, said)
	}
	if step := server.stepOnceIt("first", func(step askedStep) bool { return true }); step.Question != "" || step.Answer != "" {
		t.Errorf("logged %+v", step)
	}

	a2aCall(t, "POST", first+"/handoff", `{"note":"done"}`)
	server.stepOnceIt("first", func(step askedStep) bool { return step.Outcome == "ended" })
	if response := server.do("POST", "/api/automations/answer", `{"automation":"nightly","node":"first","answer":"Too late."}`); response.StatusCode != http.StatusNotFound {
		t.Errorf("answering a step that ended answered %d", response.StatusCode)
	}
}

func TestATerminalAgentNoAutomationStartedHasNobodyToAsk(t *testing.T) {
	server := newTerminalServer(t)
	server.withWaitingTerminalAgent()
	server.do("POST", "/api/agents/run", `{"name":"first"}`)
	if status, said := a2aCall(t, "POST", server.a2aOf("first")+"/ask", `{"question":"Drop the old table?"}`); status != http.StatusNotFound || !strings.Contains(said, "No automation started you") {
		t.Errorf("got %d %q", status, said)
	}
}
