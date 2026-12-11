package api_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

// a2aCall calls one of the a2a routes the way an agent's shell does, with no Origin, answering what it said or its refusal.
func a2aCall(t *testing.T, method, url, body string) (int, string) {
	t.Helper()
	request, _ := http.NewRequest(method, url, strings.NewReader(body))
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var answer struct{ Said, Error string }
	json.NewDecoder(response.Body).Decode(&answer)
	return response.StatusCode, answer.Said + answer.Error
}

// a2aURLOf opens an agent whose line the profile wrote to hand back the route to the other agents its shell was born with.
func a2aURLOf(t *testing.T, server terminalServer, terminalAgent string) string {
	t.Helper()
	server.do("PUT", "/api/profiles", `{"from":"you","agentCommands":{"`+terminalAgent+`":"printf '%s' \"$BROOD_A2A_URL\" > `+terminalAgent+`-a2a.txt"}}`)
	_, next := server.dialTerminalAgent(terminalAgent, "p", terminalAgent)
	next()
	return waitForFile(t, filepath.Join(server.projectsDir, "p", terminalAgent+"-a2a.txt"))
}

func TestTerminalAgentsOnLinesOfTheirOwnReachEachOtherByTheirRoutesNamedForTheirModels(t *testing.T) {
	server := terminalAgentServer(t)
	claude, codex := a2aURLOf(t, server, "claude"), a2aURLOf(t, server, "codex")

	if status, said := a2aCall(t, "POST", claude+"/hello", `{"model":"claude-opus-5-5"}`); status != http.StatusOK || said != "You are claude-opus-5-5#1." {
		t.Fatalf("got %d %q", status, said)
	}
	if _, said := a2aCall(t, "GET", codex+"/agents", ""); !strings.Contains(said, "claude-opus-5-5#1") || !strings.Contains(said, "codex#2") {
		t.Errorf("got %q", said)
	}
	if status, said := a2aCall(t, "POST", claude+"/send", `{"to":"codex#2","text":"I have notes/sync.md"}`); status != http.StatusOK || said != "sent m1 in thread m1" {
		t.Fatalf("got %d %q", status, said)
	}
	if _, said := a2aCall(t, "GET", codex+"/inbox", ""); !strings.Contains(said, "from claude-opus-5-5#1 to codex#2:\nI have notes/sync.md") {
		t.Errorf("got %q", said)
	}
	if status, said := a2aCall(t, "POST", codex+"/disputes", `{"title":"Who has sync","position":"me","parties":["claude-opus-5-5#1"]}`); status != http.StatusOK || !strings.HasPrefix(said, "raised ") {
		t.Errorf("got %d %q", status, said)
	}
	if _, said := a2aCall(t, "GET", claude+"/inbox", ""); !strings.Contains(said, "] from codex#2:\nWho has sync") {
		t.Errorf("the other party was not told: %q", said)
	}
}

func TestTheA2ARoutesRefuseAPageAPlainShellAndAnotherProject(t *testing.T) {
	server := terminalAgentServer(t)
	claude := a2aURLOf(t, server, "claude")

	request, _ := http.NewRequest("GET", claude+"/whoami", nil)
	request.Header.Set("Origin", "http://site.test")
	if response, err := http.DefaultClient.Do(request); err != nil || response.StatusCode != http.StatusForbidden {
		t.Errorf("a page reached the agents: %v %v", response, err)
	}
	if status, _ := a2aCall(t, "GET", strings.TrimSuffix(claude, "/p")+"/q/whoami", ""); status != http.StatusNotFound {
		t.Errorf("a token on another project's path got %d", status)
	}

	socket, next := server.dial("plain", "p")
	next()
	typeInto(t, socket, `printf '%s' "$BROOD_A2A_URL" > plain-a2a.txt`+"\r")
	plain := waitForFile(t, filepath.Join(server.projectsDir, "p", "plain-a2a.txt"))
	if status, said := a2aCall(t, "GET", plain+"/agents", ""); status != http.StatusBadRequest || !strings.Contains(said, "not one of brood's agents") {
		t.Errorf("a plain shell got %d %q", status, said)
	}
}
