package api_test

import (
	. "github.com/SwampPear/brood/backend/internal/api"

	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
)

const motherPassphrase = "correct horse battery staple"

// fakeClaudeTellingThePassphrase is a claude that also writes down the mother passphrase its shell was handed, if any.
func fakeClaudeTellingThePassphrase(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\nprintf '%s' \"${BROOD_MOTHER_PASSPHRASE-none}\" > claude-$$.pass\nprintf '%s\\0' \"$@\" > claude-$$.args\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// waitForGlob is the text of the one file matching pattern once it appears.
func waitForGlob(t *testing.T, pattern string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if found, _ := filepath.Glob(pattern); len(found) == 1 {
			return waitForFile(t, found[0])
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s never appeared", pattern)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func motherServer(t *testing.T) terminalServer {
	t.Helper()
	fakeTerminalAgents(t)
	fakeClaudeTellingThePassphrase(t)
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	return server
}

func (server terminalServer) setUpMother() {
	server.t.Helper()
	response := server.do("PUT", "/api/profiles", `{"from":"you","mother":{"agent":"claude","passphrase":"`+motherPassphrase+`"}}`)
	if response.StatusCode != http.StatusOK {
		server.t.Fatalf("setting mother up got %d", response.StatusCode)
	}
}

func refusedWith(t *testing.T, socket *websocket.Conn) (websocket.StatusCode, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		if _, _, err := socket.Read(ctx); err != nil {
			var closed websocket.CloseError
			errors.As(err, &closed)
			return closed.Code, closed.Reason
		}
	}
}

func TestMothersShellAloneIsHandedThePassphraseAndTheMotherBrief(t *testing.T) {
	server := motherServer(t)
	server.setUpMother()
	_, next := server.dialURL(server.socketURL("mother", "p") + "&mother=1")
	next()
	dir := filepath.Join(server.projectsDir, "p")
	if said := waitForGlob(t, filepath.Join(dir, "claude-*.pass")); said != motherPassphrase {
		t.Errorf("mother was handed %q", said)
	}
	args := strings.Split(waitForGlob(t, filepath.Join(dir, "claude-*.args")), "\x00")
	if len(args) < 5 || !strings.Contains(args[4], "## Mother") || strings.Contains(args[4], "## Agents") {
		t.Errorf("got:\n%s", args)
	}

	for _, found := range must(filepath.Glob(filepath.Join(dir, "claude-*"))) {
		os.Remove(found)
	}
	_, next = server.dialTerminalAgent("worker", "p", "claude")
	next()
	if said := waitForGlob(t, filepath.Join(dir, "claude-*.pass")); said != "none" {
		t.Errorf("a worker was handed %q", said)
	}
	args = strings.Split(waitForGlob(t, filepath.Join(dir, "claude-*.args")), "\x00")
	if len(args) < 5 || !strings.Contains(args[4], "## Agents") || strings.Contains(args[4], "## Mother") {
		t.Errorf("got:\n%s", args)
	}
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func TestEachShellHasATokenOfItsOwn(t *testing.T) {
	server := motherServer(t)
	_, next := server.dialTerminalAgent("one", "p", "codex")
	next()
	_, next = server.dialTerminalAgent("two", "p", "muse")
	next()
	dir := filepath.Join(server.projectsDir, "p")
	codex := strings.Split(waitForFile(t, filepath.Join(dir, "codex.args")), "\x00")[2]
	muse := strings.Split(waitForFile(t, filepath.Join(dir, "muse.args")), "\x00")[2]
	codexToken := strings.Split(codex, "/mcp/")[1]
	museToken := strings.Split(muse, "/mcp/")[1]
	if codexToken == museToken {
		t.Errorf("both shells got %q", codexToken)
	}
	for _, terminalAgent := range []string{"codex", "muse"} {
		if !strings.Contains(waitForFile(t, filepath.Join(dir, terminalAgent+".args")), "## Agents") {
			t.Errorf("%s was not told of the other agents", terminalAgent)
		}
	}
}

func TestMotherIsRefusedUntilSetUp(t *testing.T) {
	server := motherServer(t)
	socket, _ := server.dialURL(server.socketURL("mother", "p") + "&mother=1")
	if code, reason := refusedWith(t, socket); code != 4004 || !strings.Contains(reason, "Mother is not set up") {
		t.Errorf("closed with %d %q", code, reason)
	}
}

func TestMotherIsRefusedWhileItsLineIsNotTheDefault(t *testing.T) {
	server := motherServer(t)
	server.setUpMother()
	server.do("PUT", "/api/profiles", `{"from":"you","agentCommands":{"claude":"claude --model opus"}}`)
	socket, _ := server.dialURL(server.socketURL("mother", "p") + "&mother=1")
	if code, reason := refusedWith(t, socket); code != 4004 || !strings.Contains(reason, "put it back on its default") {
		t.Errorf("closed with %d %q", code, reason)
	}
}

func TestThePassphraseIsKeptOnlyAsAHashAndUnlocksMotherAfterARestart(t *testing.T) {
	fakeTerminalAgents(t)
	t.Setenv("SHELL", "/bin/sh")
	configFile := filepath.Join(t.TempDir(), "config.json")
	projectsDir := resolved(t, t.TempDir())
	serve := func() terminalServer {
		store, err := config.Open(configFile)
		if err != nil {
			t.Fatal(err)
		}
		workspace := app.New(store)
		shells := terminal.NewShells()
		t.Cleanup(shells.Close)
		server := httptest.NewServer(Routes(workspace, shells, watch.NewHub(), brokerOf(workspace, shells), automationsOf(workspace, shells), []string{"http://site.test"}))
		t.Cleanup(server.Close)
		return terminalServer{t: t, url: server.URL, projectsDir: projectsDir, shells: shells, workspace: workspace}
	}
	first := serve()
	first.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	first.do("POST", "/api/projects", first.newProject("p"))
	first.setUpMother()

	saved := waitForFile(t, configFile)
	if strings.Contains(saved, motherPassphrase) || !strings.Contains(saved, `"passphraseHash"`) || !strings.Contains(saved, `"agent": "claude"`) {
		t.Errorf("config.json holds:\n%s", saved)
	}
	if listed := profilesOf(t, first); !strings.Contains(listed, `"mother":{"agent":"claude","unlocked":true}`) || strings.Contains(listed, "passphrase") {
		t.Errorf("got %s", listed)
	}

	second := serve()
	if listed := profilesOf(t, second); !strings.Contains(listed, `"unlocked":false`) {
		t.Errorf("got %s", listed)
	}
	socket, _ := second.dialURL(second.socketURL("mother", "p") + "&mother=1")
	if code, reason := refusedWith(t, socket); code != 4004 || !strings.Contains(reason, "Mother is locked") {
		t.Errorf("closed with %d %q", code, reason)
	}
	if response := second.do("POST", "/api/mother/unlock", `{"passphrase":"wrong guess entirely"}`); response.StatusCode != http.StatusBadRequest {
		t.Errorf("a wrong passphrase got %d", response.StatusCode)
	}
	if response := second.do("POST", "/api/mother/unlock", `{"passphrase":"`+motherPassphrase+`"}`); response.StatusCode != http.StatusOK {
		t.Errorf("the passphrase got %d", response.StatusCode)
	}
	_, next := second.dialURL(second.socketURL("mother", "p") + "&mother=1")
	if frame := next(); frame.Type != "ready" {
		t.Errorf("got %+v", frame)
	}
}

func TestAShortPassphraseIsRefused(t *testing.T) {
	server := motherServer(t)
	if response := server.do("PUT", "/api/profiles", `{"from":"you","mother":{"passphrase":"short"}}`); response.StatusCode != http.StatusBadRequest {
		t.Errorf("got %d", response.StatusCode)
	}
}

func profilesOf(t *testing.T, server terminalServer) string {
	t.Helper()
	response := server.do("GET", "/api/profiles", "")
	defer response.Body.Close()
	var body json.RawMessage
	json.NewDecoder(response.Body).Decode(&body)
	return string(body)
}

func TestMotherIsNotSetUpByChoosingItsTerminalAgentAlone(t *testing.T) {
	server := motherServer(t)
	if response := server.do("PUT", "/api/profiles", `{"from":"you","mother":{"agent":"codex"}}`); response.StatusCode != http.StatusBadRequest {
		t.Errorf("got %d", response.StatusCode)
	}
	if listed := profilesOf(t, server); !strings.Contains(listed, `"mother":null`) {
		t.Errorf("got %s", listed)
	}
}
