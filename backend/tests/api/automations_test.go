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

type listedRuns struct {
	Runs []struct {
		Automation string `json:"automation"`
		Outcome    string `json:"outcome"`
		Event      struct {
			Kind string `json:"kind"`
		} `json:"event"`
	} `json:"runs"`
}

func (server terminalServer) runs() listedRuns {
	server.t.Helper()
	response := server.do("GET", "/api/automations", "")
	defer response.Body.Close()
	var listed listedRuns
	json.NewDecoder(response.Body).Decode(&listed)
	return listed
}

func TestRunningAnAutomationHandsItsTerminalAgentTheInstructionsAndLogsTheRunUntilTheTerminalAgentExits(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("PUT", "/api/profiles", `{"from":"you","agentCommands":{"claude":"printf '%s' \"$BROOD_EVENT\" > event.txt; printf '%s' \"$BROOD_TASK\" > ran.txt"}}`)
	server.do("POST", "/api/projects", server.newProject("p"))
	if response := server.do("PUT", "/api/automations", `{"name":"triage","agent":"claude","instructions":"Sort the tickets."}`); response.StatusCode != http.StatusOK {
		t.Fatalf("saving answered %d", response.StatusCode)
	}

	if response := server.do("POST", "/api/automations/run", `{"name":"triage"}`); response.StatusCode != http.StatusOK {
		t.Fatalf("running answered %d", response.StatusCode)
	}
	if said := waitForFile(t, filepath.Join(server.projectsDir, "p", "ran.txt")); said != "Sort the tickets." {
		t.Errorf("the agent was told %q", said)
	}
	if event := waitForFile(t, filepath.Join(server.projectsDir, "p", "event.txt")); event != `{"kind":"manual"}` {
		t.Errorf("the agent was handed the event %q", event)
	}
	deadline := time.Now().Add(10 * time.Second)
	for server.runs().Runs[0].Outcome != "ended" {
		if time.Now().After(deadline) {
			t.Fatalf("the run was never logged as ended: %+v", server.runs())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if run := server.runs().Runs[0]; run.Automation != "triage" || run.Event.Kind != "manual" {
		t.Errorf("logged %+v", run)
	}
}

// fakeTerminalAgent puts a program on the PATH that writes the last two arguments it was given, one per line, to prompt.txt.
func fakeTerminalAgent(t *testing.T, name string) {
	t.Helper()
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\nfor last; do before=$previous; previous=$last; done\nprintf '%s\\n%s' \"$before\" \"$last\" > prompt.txt\n"), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func (server terminalServer) runOnce(terminalAgent, line, instructions string) string {
	server.t.Helper()
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	if line != "" {
		body, _ := json.Marshal(map[string]any{"from": "you", "agentCommands": map[string]string{terminalAgent: line}})
		server.do("PUT", "/api/profiles", string(body))
	}
	server.do("POST", "/api/projects", server.newProject("p"))
	body, _ := json.Marshal(map[string]string{"name": "a", "agent": terminalAgent, "instructions": instructions})
	server.do("PUT", "/api/automations", string(body))
	server.do("POST", "/api/automations/run", `{"name":"a"}`)
	return waitForFile(server.t, filepath.Join(server.projectsDir, "p", "prompt.txt"))
}

func TestATerminalAgentOnItsDefaultLineTakesTheInstructionsAsItsPromptEvenWhenTheyStartWithADash(t *testing.T) {
	fakeTerminalAgent(t, "codex")
	server := newTerminalServer(t)
	if said := server.runOnce("codex", "", "- Say hi."); said != "--\n- Say hi." {
		t.Errorf("codex was prompted with %q", said)
	}
}

func TestMuseOnItsDefaultLineTakesTheInstructionsAfterItsBrief(t *testing.T) {
	fakeTerminalAgent(t, "muse")
	server := newTerminalServer(t)
	if said := server.runOnce("muse", "", "Say hi."); !strings.HasSuffix(said, "\n\nSay hi.") || !strings.Contains(said, "brood") {
		t.Errorf("muse was told %q", said)
	}
}

func TestALineTheProfileWroteWithoutTheBriefStillTakesTheInstructions(t *testing.T) {
	fakeTerminalAgent(t, "muse")
	server := newTerminalServer(t)
	if said := server.runOnce("muse", "muse --model fast", "Say hi."); said != "--\nSay hi." {
		t.Errorf("muse was prompted with %q", said)
	}
}

func (server terminalServer) runOnModel(line, model string) string {
	server.t.Helper()
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	if line != "" {
		body, _ := json.Marshal(map[string]any{"from": "you", "agentCommands": map[string]string{"codex": line}})
		server.do("PUT", "/api/profiles", string(body))
	}
	server.do("POST", "/api/projects", server.newProject("p"))
	if response := server.do("PUT", "/api/automations", `{"name":"a","agent":"codex","model":"`+model+`","instructions":"Say hi."}`); response.StatusCode != http.StatusOK {
		server.t.Fatalf("saving answered %d", response.StatusCode)
	}
	server.do("POST", "/api/automations/run", `{"name":"a"}`)
	return waitForFile(server.t, filepath.Join(server.projectsDir, "p", "ran.txt"))
}

func TestAnAutomationThatNamesAModelStartsItsTerminalAgentOnItBeforeTheInstructionsAndLogsItOnTheRun(t *testing.T) {
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\nfor last; do third=$second; second=$first; first=$last; done\nprintf '%s %s %s' \"$third\" \"$second\" \"$first\" > arguments.txt\nmv arguments.txt ran.txt\n"), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	server := newTerminalServer(t)
	if said := server.runOnModel("", "gpt-fast"); !strings.HasSuffix(said, "gpt-fast -- Say hi.") {
		t.Errorf("codex was started with %q", said)
	}
	response := server.do("GET", "/api/automations", "")
	defer response.Body.Close()
	var listed struct {
		Runs []struct {
			Model string `json:"model"`
		} `json:"runs"`
	}
	json.NewDecoder(response.Body).Decode(&listed)
	if len(listed.Runs) != 1 || listed.Runs[0].Model != "gpt-fast" {
		t.Errorf("logged %+v", listed.Runs)
	}
}

func TestALineThatNamesTheModelTakesItThereAndIsNotGivenTheOption(t *testing.T) {
	server := newTerminalServer(t)
	if said := server.runOnModel(`sh -c 'printf "%s|%s" "$BROOD_MODEL" "$*" > ran.txt' agent`, "gpt-fast"); said != "gpt-fast|-- Say hi." {
		t.Errorf("the line was handed %q", said)
	}
}

func TestARunWhoseTerminalAgentFailsIsLoggedAsFailed(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("PUT", "/api/profiles", `{"from":"you","agentCommands":{"claude":"echo $BROOD_TASK > ran.txt; false"}}`)
	server.do("POST", "/api/projects", server.newProject("p"))
	server.do("PUT", "/api/automations", `{"name":"a","agent":"claude","instructions":"hi"}`)
	server.do("POST", "/api/automations/run", `{"name":"a"}`)
	deadline := time.Now().Add(10 * time.Second)
	for server.runs().Runs[0].Outcome != "failed" {
		if time.Now().After(deadline) {
			t.Fatalf("the run was never logged as failed: %+v", server.runs())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestAnAutomationThatCannotRunIsRefused(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("POST", "/api/projects", server.newProject("p"))
	if response := server.do("PUT", "/api/automations", `{"name":"a","agent":"nobody","instructions":"hi"}`); response.StatusCode != http.StatusBadRequest {
		t.Errorf("saving an unknown agent answered %d", response.StatusCode)
	}
	if response := server.do("PUT", "/api/automations", `{"name":"a","agent":"claude","model":"opus sonnet","instructions":"hi"}`); response.StatusCode != http.StatusBadRequest {
		t.Errorf("saving a model with a space in it answered %d", response.StatusCode)
	}
	if response := server.do("POST", "/api/automations/run", `{"name":"missing"}`); response.StatusCode != http.StatusNotFound {
		t.Errorf("running a missing automation answered %d", response.StatusCode)
	}
}
