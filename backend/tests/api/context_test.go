package api_test

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/context"
	"github.com/SwampPear/brood/backend/internal/mcp"
)

// fakeTerminalAgents puts stand-ins for every agent first on the PATH, each writing the arguments it was given, NUL-separated, into <agent>.args in the folder it runs in.
func fakeTerminalAgents(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	for _, terminalAgent := range []string{"claude", "codex", "muse"} {
		script := "#!/bin/sh\nprintf '%s\\0' \"$@\" > " + terminalAgent + ".args\n"
		if err := os.WriteFile(filepath.Join(bin, terminalAgent), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func waitForFile(t *testing.T, path string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if body, err := os.ReadFile(path); err == nil && len(body) > 0 {
			return string(body)
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s never appeared", path)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func argsOf(t *testing.T, server terminalServer, terminalAgent string) []string {
	t.Helper()
	_, next := server.dialTerminalAgent(terminalAgent, "p", terminalAgent)
	next()
	return strings.Split(strings.TrimSuffix(waitForFile(t, filepath.Join(server.projectsDir, "p", terminalAgent+".args")), "\x00"), "\x00")
}

func terminalAgentServer(t *testing.T) terminalServer {
	t.Helper()
	fakeTerminalAgents(t)
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("POST", "/api/projects", server.newProject("p"))
	server.do("POST", "/api/repos", `{"name":"r"}`)
	return server
}

const terminalAgentSurface = "Brood's own tools reach you over MCP"

// isShellsOwnURL is whether an MCP URL is on the shell's profile and project with a token of the shell's own, one the broker knows.
func isShellsOwnURL(server terminalServer, url string) bool {
	token, found := strings.CutPrefix(url, server.url+"/mcp/")
	token, found2 := strings.CutSuffix(token, "/p")
	_, known := server.broker.Card(token)
	return found && found2 && known
}

func TestClaudesDefaultLineHandsItTheToolsAndTheBrief(t *testing.T) {
	server := terminalAgentServer(t)
	args := argsOf(t, server, "claude")
	if len(args) != 5 || args[1] != "--mcp-config" || args[3] != "--append-system-prompt" {
		t.Fatalf("got %q", args)
	}
	var mcpConfig struct {
		MCPServers map[string]struct{ Type, URL string } `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(args[2]), &mcpConfig); err != nil {
		t.Fatal(err)
	}
	if brood := mcpConfig.MCPServers["brood"]; brood.Type != "http" || !isShellsOwnURL(server, brood.URL) {
		t.Errorf("got %+v", mcpConfig)
	}
	if !strings.Contains(args[4], terminalAgentSurface) || !strings.Contains(args[4], "repo r") || !strings.Contains(args[4], "profile  you") {
		t.Errorf("got:\n%s", args[4])
	}
}

func TestCodexsDefaultLineHandsItTheToolsAndTheBriefAsTOML(t *testing.T) {
	server := terminalAgentServer(t)
	args := argsOf(t, server, "codex")
	if len(args) != 5 || args[1] != "-c" || !strings.HasPrefix(args[2], "mcp_servers.brood.url=") || !isShellsOwnURL(server, strings.TrimPrefix(args[2], "mcp_servers.brood.url=")) {
		t.Fatalf("got %q", args)
	}
	encoded, found := strings.CutPrefix(args[4], "developer_instructions=")
	var instructions string
	if !found || json.Unmarshal([]byte(encoded), &instructions) != nil || !strings.Contains(instructions, terminalAgentSurface) {
		t.Errorf("got %q", args[4])
	}
}

func TestMusesDefaultLineHandsItTheToolsAndTheBriefAsItsFirstMessage(t *testing.T) {
	server := terminalAgentServer(t)
	args := argsOf(t, server, "muse")
	if len(args) != 4 || !strings.HasPrefix(args[2], `mcpServers.brood.url="`) || !isShellsOwnURL(server, strings.TrimSuffix(strings.TrimPrefix(args[2], `mcpServers.brood.url="`), `"`)) {
		t.Fatalf("got %q", args)
	}
	if !strings.Contains(args[3], terminalAgentSurface) || !strings.HasSuffix(args[3], "wait for the person to tell you what they want.") {
		t.Errorf("got:\n%s", args[3])
	}
}

func TestALineTheProfileWroteIsToldTheRoutes(t *testing.T) {
	server := terminalAgentServer(t)
	server.do("PUT", "/api/profiles", `{"from":"you","terminalAgentCommands":{"claude":"printf '%s' \"$BROOD_BRIEF\" > brief.txt"}}`)
	_, next := server.dialTerminalAgent("tab", "p", "claude")
	next()
	said := waitForFile(t, filepath.Join(server.projectsDir, "p", "brief.txt"))
	if strings.Contains(said, terminalAgentSurface) || !strings.Contains(said, "The app's backend is at "+server.url) {
		t.Errorf("got:\n%s", said)
	}
}

func TestAPlainShellIsBornWithTheBriefAndWhereTheToolsAre(t *testing.T) {
	server := terminalAgentServer(t)
	socket, next := server.dial("tab", "p")
	next()
	typeInto(t, socket, `printf '%s|%s|%s' "$BROOD_MCP_URL" "$BROOD_BRIEF_TOML" "$BROOD_BRIEF_MUSE" > env.txt; printf '%s' "$BROOD_BRIEF" > brief.txt`+"\r")
	said := waitForFile(t, filepath.Join(server.projectsDir, "p", "brief.txt"))
	env := strings.SplitN(waitForFile(t, filepath.Join(server.projectsDir, "p", "env.txt")), "|", 2)
	if !strings.HasPrefix(said, "You are running in a terminal inside brood") || !isShellsOwnURL(server, env[0]) {
		t.Errorf("got %q and:\n%s", env, said)
	}
	if !strings.HasPrefix(env[1], `"You are running`) || !strings.Contains(env[1], `"|You are running`) {
		t.Errorf("got %q", env[1])
	}
}

func TestEveryRouteTheBriefAndTheToolsNameIsServed(t *testing.T) {
	handler := newClient(t).handler
	named := []string{}
	for _, route := range context.StateRoutes {
		named = append(named, route.Method+" "+route.Path)
	}
	for _, route := range append(named, mcp.Allowed...) {
		method, path, _ := strings.Cut(route, " ")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(method, "http://127.0.0.1:4242"+path, strings.NewReader("{}")))
		if !strings.HasPrefix(recorder.Header().Get("Content-Type"), "application/json") {
			t.Errorf("%s is not served: %d %q", route, recorder.Code, recorder.Body.String())
		}
	}
}
