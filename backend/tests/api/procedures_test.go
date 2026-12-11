package api_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type listedProcedures struct {
	Procedures []struct {
		Name    string `json:"name"`
		Problem string `json:"problem"`
	} `json:"procedures"`
	Runs []struct {
		Procedure string `json:"procedure"`
		Outcome   string `json:"outcome"`
		Steps     []struct {
			Node    string `json:"node"`
			Outcome string `json:"outcome"`
		} `json:"steps"`
	} `json:"runs"`
}

func (server terminalServer) procedures() listedProcedures {
	server.t.Helper()
	response := server.do("GET", "/api/procedures", "")
	defer response.Body.Close()
	var listed listedProcedures
	json.NewDecoder(response.Body).Decode(&listed)
	return listed
}

const twoSteps = `{"name":"nightly","active":false,"nodes":[
	{"name":"go","trigger":{"kind":"manual"}},
	{"name":"first","after":["go"],"automation":"first"},
	{"name":"second","after":["first"],"automation":"second"}
]}`

func TestRunningAProcedureRunsEachStepAfterTheOnesBeforeItAndLogsHowEachEnded(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("PUT", "/api/profiles", `{"from":"you","agentCommands":{"claude":"sleep 0.2; printf '%s\\n' \"$BROOD_TASK\" >> order.txt"}}`)
	server.do("POST", "/api/projects", server.newProject("p"))
	server.do("PUT", "/api/automations", `{"name":"first","agent":"claude","instructions":"first"}`)
	server.do("PUT", "/api/automations", `{"name":"second","agent":"claude","instructions":"second"}`)
	if response := server.do("POST", "/api/procedures", twoSteps); response.StatusCode != http.StatusOK {
		t.Fatalf("creating answered %d", response.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(server.projectsDir, "p", "procedures", "nightly.md")); err != nil {
		t.Fatal(err)
	}
	if response := server.do("POST", "/api/procedures/run", `{"name":"nightly"}`); response.StatusCode != http.StatusOK {
		t.Fatalf("running answered %d", response.StatusCode)
	}
	deadline := time.Now().Add(15 * time.Second)
	for runs := server.procedures().Runs; len(runs) == 0 || runs[0].Outcome != "ended"; runs = server.procedures().Runs {
		if time.Now().After(deadline) {
			t.Fatalf("the run never ended: %+v", runs)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if order, _ := os.ReadFile(filepath.Join(server.projectsDir, "p", "order.txt")); string(order) != "first\nsecond\n" {
		t.Errorf("the steps ran as %q", order)
	}
	for _, step := range server.procedures().Runs[0].Steps {
		if step.Outcome != "ended" {
			t.Errorf("%s %s", step.Node, step.Outcome)
		}
	}
}

func TestAProcedureThatCannotRunIsRefused(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("POST", "/api/projects", server.newProject("p"))
	looped := `{"name":"p","nodes":[{"name":"a","after":["b"],"automation":"x"},{"name":"b","after":["a"],"automation":"x"}]}`
	if response := server.do("PUT", "/api/procedures", looped); response.StatusCode != http.StatusBadRequest {
		t.Errorf("saving a loop answered %d", response.StatusCode)
	}
	if response := server.do("POST", "/api/procedures/run", `{"name":"missing"}`); response.StatusCode != http.StatusNotFound {
		t.Errorf("running a missing procedure answered %d", response.StatusCode)
	}
	server.do("POST", "/api/procedures", twoSteps)
	if response := server.do("POST", "/api/procedures/rename", `{"from":"nightly","to":"daily"}`); response.StatusCode != http.StatusOK {
		t.Errorf("renaming answered %d", response.StatusCode)
	}
	if response := server.do("DELETE", "/api/procedures?name=daily", ""); response.StatusCode != http.StatusOK {
		t.Errorf("deleting answered %d", response.StatusCode)
	}
	if listed := server.procedures(); len(listed.Procedures) != 0 {
		t.Errorf("listed %+v", listed)
	}
}

func TestStoppingAProcedureEndsItsRunAndSkipsTheStepsNotStarted(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("PUT", "/api/profiles", `{"from":"you","agentCommands":{"claude":"sleep 60"}}`)
	server.do("POST", "/api/projects", server.newProject("p"))
	server.do("PUT", "/api/automations", `{"name":"first","agent":"claude","instructions":"first"}`)
	server.do("PUT", "/api/automations", `{"name":"second","agent":"claude","instructions":"second"}`)
	server.do("POST", "/api/procedures", twoSteps)
	if response := server.do("POST", "/api/procedures/stop", `{"name":"nightly"}`); response.StatusCode != http.StatusNotFound {
		t.Errorf("stopping a procedure that is not running answered %d", response.StatusCode)
	}
	server.do("POST", "/api/procedures/run", `{"name":"nightly"}`)
	if response := server.do("POST", "/api/procedures/stop", `{"name":"nightly"}`); response.StatusCode != http.StatusOK {
		t.Fatalf("stopping answered %d", response.StatusCode)
	}
	deadline := time.Now().Add(15 * time.Second)
	for runs := server.procedures().Runs; runs[0].Outcome == "running"; runs = server.procedures().Runs {
		if time.Now().After(deadline) {
			t.Fatalf("the run never ended: %+v", runs)
		}
		time.Sleep(50 * time.Millisecond)
	}
	steps := server.procedures().Runs[0].Steps
	if steps[1].Outcome == "running" || steps[2].Outcome != "skipped" {
		t.Errorf("the steps ended as %+v", steps)
	}
}
