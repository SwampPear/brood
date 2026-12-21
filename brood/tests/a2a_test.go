package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// A stand-in for claude, which says where it was told brood's tools are, then stays in front and says each line typed into it. It leaves at once when its home holds a file named leave.
const fakeClaude = `#!/bin/sh
echo "tools at $BROOD_MCP_URL ."
echo "config $BROOD_MCP_CONFIG ."
[ -e "$HOME/leave" ] && exit
while read -r line; do echo "heard: $line"; done
`

// What brood's tools answer a JSON-RPC request.
type toolsAnswer struct {
	Result struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name string `json:"name"`
		} `json:"serverInfo"`
		Tools []struct {
			Name        string `json:"name"`
			InputSchema struct {
				Required []string `json:"required"`
			} `json:"inputSchema"`
		} `json:"tools"`
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	} `json:"result"`
	Error *struct {
		Code int `json:"code"`
	} `json:"error"`
}

// Starts a fresh API with a handbook project open, whose user's open profile runs a stand-in for claude that takes brood's tools, and returns its address and the project's folder.
func startAPIForAgents(t *testing.T) (string, string) {
	t.Helper()
	api, handbook, home := startAPIWithAgentLine(t, `"$HOME/claude" "$BROOD_MCP_URL"`)
	if err := os.WriteFile(filepath.Join(home, "claude"), []byte(fakeClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	return api, handbook
}

// Opens a terminal as claude in the project, and returns its page and where its shell was told brood's tools are.
func openAgent(t *testing.T, api, project, session string) (*terminalPage, string) {
	t.Helper()
	page := openTerminal(t, api, project, session, "agent=claude")
	found := regexp.MustCompile(`tools at (http\S+) \.`).FindStringSubmatch(page.says("config {"))
	if found == nil {
		t.Fatalf("the agent said %q, want where brood's tools are", page.said)
	}
	return page, found[1]
}

// Sends brood's tools a JSON-RPC request, and returns the status and the answer.
func askTools(t *testing.T, toolsURL, method string, params any) (int, toolsAnswer) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		t.Fatal(err)
	}
	code, text := send(t, http.MethodPost, toolsURL, string(body))
	var answer toolsAnswer
	if code == http.StatusOK {
		if err := json.Unmarshal([]byte(text), &answer); err != nil {
			t.Fatalf("%s answered %s, want JSON-RPC", method, text)
		}
	}
	return code, answer
}

// Calls one of brood's tools, and returns what it said and whether that was a refusal.
func callTool(t *testing.T, toolsURL, tool string, arguments map[string]any) (string, bool) {
	t.Helper()
	code, answer := askTools(t, toolsURL, "tools/call", map[string]any{"name": tool, "arguments": arguments})
	if code != http.StatusOK || answer.Error != nil || len(answer.Result.Content) != 1 {
		t.Fatalf("calling %s answered %d %+v, want what the tool said", tool, code, answer)
	}
	return answer.Result.Content[0].Text, answer.Result.IsError
}

// Calls a tool that must not refuse, and returns what it said.
func toolSays(t *testing.T, toolsURL, tool string, arguments map[string]any) string {
	t.Helper()
	said, refused := callTool(t, toolsURL, tool, arguments)
	if refused {
		t.Fatalf("%s refused: %s", tool, said)
	}
	return said
}

// Fails unless the tool refuses for this reason.
func wantToolRefuses(t *testing.T, toolsURL, tool string, arguments map[string]any, why string) {
	t.Helper()
	if said, refused := callTool(t, toolsURL, tool, arguments); !refused || !strings.Contains(said, why) {
		t.Fatalf("%s said %q (refused: %v), want it refused with %q", tool, said, refused, why)
	}
}

// Sends a message from one agent, and returns what the tool said.
func sendMail(t *testing.T, toolsURL, to, text string) string {
	t.Helper()
	return toolSays(t, toolsURL, "a2a_send", map[string]any{"to": to, "text": text})
}

// Returns an agent's unread mail, which empties its inbox.
func unread(t *testing.T, toolsURL string) string {
	t.Helper()
	return toolSays(t, toolsURL, "a2a_inbox", nil)
}

// Checks an agent's shell is told where brood's tools are, as an MCP server that offers them, answers in the client's version, and lets in neither a page nor a token it never gave.
func TestAnAgentReachesBroodsToolsOverMCP(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	page, tools := openAgent(t, api, handbook, "a1")
	if want := `config {"mcpServers":{"brood":{"type":"http","url":"` + tools + `"}}} .`; !strings.HasPrefix(tools, api+"/mcp/") || !strings.Contains(page.says("} ."), want) {
		t.Fatalf("the agent said %q, want its tools under %s/mcp/ and %s", page.said, api, want)
	}

	// the handshake
	if code, answer := askTools(t, tools, "initialize", map[string]any{"protocolVersion": "2025-03-26"}); code != http.StatusOK || answer.Result.ProtocolVersion != "2025-03-26" || answer.Result.ServerInfo.Name != "brood" {
		t.Fatalf("initialize answered %d %+v, want brood in the client's version", code, answer)
	}
	if _, answer := askTools(t, tools, "initialize", map[string]any{"protocolVersion": "1999-01-01"}); answer.Result.ProtocolVersion != "2025-11-25" {
		t.Fatalf("initialize answered a version it does not know with %q, want its newest", answer.Result.ProtocolVersion)
	}
	if code, _ := send(t, http.MethodPost, tools, `{"jsonrpc": "2.0", "method": "notifications/initialized"}`); code != http.StatusAccepted {
		t.Fatalf("a notification answered %d, want 202", code)
	}

	// the tools
	_, answer := askTools(t, tools, "tools/list", nil)
	names := []string{}
	for _, tool := range answer.Result.Tools {
		names = append(names, tool.Name)
		if tool.Name == "a2a_send" && strings.Join(tool.InputSchema.Required, ",") != "to,text" {
			t.Fatalf("a2a_send requires %v, want to and text", tool.InputSchema.Required)
		}
	}
	if listed := strings.Join(names, ","); !strings.HasPrefix(listed, "api,a2a_hello,a2a_whoami,a2a_agents,a2a_send,a2a_inbox") {
		t.Fatalf("the tools are %s, want api and the a2a tools first", listed)
	}
	if said := toolSays(t, tools, "api", map[string]any{"route": "/api/projects"}); !strings.Contains(said, `"folder":"`+handbook+`"`) {
		t.Fatalf("the api tool said %s, want the projects", said)
	}
	if said := toolSays(t, tools, "api", map[string]any{"route": "/api/config"}); !strings.Contains(said, `"profile":"Work"`) {
		t.Fatalf("the api tool said %s, want the config with the open profile", said)
	}
	wantToolRefuses(t, tools, "api", map[string]any{"route": "/api/users"}, "/api/users is not a route you can read: these are /api/config, /api/projects, /api/terminal-agents")

	// what is refused
	if _, answer := askTools(t, tools, "tools/call", map[string]any{"name": "rm"}); answer.Error == nil || answer.Error.Code != -32602 {
		t.Fatalf("a tool brood does not have answered %+v, want -32602", answer)
	}
	if _, answer := askTools(t, tools, "resources/list", nil); answer.Error == nil || answer.Error.Code != -32601 {
		t.Fatalf("a method brood does not have answered %+v, want -32601", answer)
	}
	if code, _ := send(t, http.MethodGet, tools, ""); code != http.StatusMethodNotAllowed {
		t.Fatalf("a GET answered %d, want 405", code)
	}
	if code, _ := send(t, http.MethodPost, api+"/mcp/NOBODYSTOKEN", `{"jsonrpc": "2.0", "id": 1, "method": "ping"}`); code != http.StatusNotFound {
		t.Fatalf("a token brood never gave answered %d, want 404", code)
	}
	fromPage, err := http.NewRequest(http.MethodPost, tools, strings.NewReader(`{"jsonrpc": "2.0", "id": 1, "method": "ping"}`))
	if err != nil {
		t.Fatal(err)
	}
	fromPage.Header.Set("Origin", site)
	answered, err := http.DefaultClient.Do(fromPage)
	if err != nil {
		t.Fatal(err)
	}
	defer answered.Body.Close()
	if answered.StatusCode != http.StatusForbidden {
		t.Fatalf("a page answered %d, want 403", answered.StatusCode)
	}
}

// Checks a message reaches its agent once, with who sent it and its thread, that brood types a line into the agent's terminal to say so, and that an answer keeps the thread.
func TestAMessageReachesItsAgentOnceAndNudgesIt(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	_, first := openAgent(t, api, handbook, "a1")
	other, second := openAgent(t, api, handbook, "b2")
	if sent := sendMail(t, first, "b2", "I am taking notes/sync.md"); sent != "sent m1 in thread m1" {
		t.Fatalf("sending said %q", sent)
	}
	other.says("heard: [brood a2a] There is mail for you. Read your inbox.")
	got := unread(t, second)
	if !strings.HasPrefix(got, "[message m1, thread m1, ") || !strings.HasSuffix(got, "] from claude#1 to b2:\nI am taking notes/sync.md") {
		t.Fatalf("the inbox said %q", got)
	}
	if again, sender := unread(t, second), unread(t, first); again != "Nothing new." || sender != "Nothing new." {
		t.Fatalf("the inboxes said %q and %q, want nothing new in either", again, sender)
	}

	// an answer in the thread
	toolSays(t, second, "a2a_send", map[string]any{"to": "claude#1", "text": "fine", "thread": "m1"})
	if got := unread(t, first); !strings.HasPrefix(got, "[message m2, thread m1, ") {
		t.Fatalf("the answer came as %q, want it in thread m1", got)
	}
}

// Checks mail to all reaches every other agent in the project, and neither its sender, an agent in another project, nor a shell that is not an agent, which can reach nobody.
func TestMailToAllReachesEveryOtherAgentInTheProjectAlone(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	guide := makeProject(t, ownFolder(t), "guide")
	openProject(t, api, guide)
	_, first := openAgent(t, api, handbook, "a1")
	_, second := openAgent(t, api, handbook, "b2")
	_, third := openAgent(t, api, handbook, "c3")
	_, elsewhere := openAgent(t, api, guide, "d4")
	plain := openTerminal(t, api, handbook, "s5")
	plainTools := bornWith(t, plain, os.Getenv("HOME"), "BROOD_MCP_URL")
	sendMail(t, first, "all", "standup")
	for _, tools := range []string{second, third} {
		if got := unread(t, tools); !strings.Contains(got, "] from claude#1 to all:\nstandup") {
			t.Fatalf("an agent in the project read %q, want the standup", got)
		}
	}
	for _, tools := range []string{first, elsewhere} {
		if got := unread(t, tools); got != "Nothing new." {
			t.Fatalf("the sender or an agent elsewhere read %q, want nothing", got)
		}
	}

	// the shell that is not an agent
	why := "this shell is not one of brood's agents"
	wantToolRefuses(t, plainTools, "a2a_send", map[string]any{"to": "a1", "text": "hi"}, why)
	wantToolRefuses(t, plainTools, "a2a_inbox", nil, why)
	if listed := toolSays(t, first, "a2a_agents", nil); listed != "name  id\nclaude#1  a1  (you)\nclaude#2  b2\nclaude#3  c3" {
		t.Fatalf("the agents are listed as %q", listed)
	}
}

// Checks a message to nobody here is refused with who is here, and so are an empty one and one to its own sender.
func TestSendingToNobodyHereIsRefusedWithWhoIs(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	guide := makeProject(t, ownFolder(t), "guide")
	openProject(t, api, guide)
	_, first := openAgent(t, api, handbook, "a1")
	openAgent(t, api, handbook, "b2")
	openAgent(t, api, guide, "c3")
	wantToolRefuses(t, first, "a2a_send", map[string]any{"to": "c3", "text": "hi"}, "there is no agent c3 in this project: send to all, or to one of: claude#1, claude#2")
	wantToolRefuses(t, first, "a2a_send", map[string]any{"to": "claude#3", "text": "hi"}, "there is no agent claude#3")
	wantToolRefuses(t, first, "a2a_send", map[string]any{"to": "#2", "text": "hi"}, "there is no agent #2")
	wantToolRefuses(t, first, "a2a_send", map[string]any{"to": "b2", "text": "  "}, "the message is empty")
	wantToolRefuses(t, first, "a2a_send", map[string]any{"to": "claude#1", "text": "hi"}, "that is you")
}

// Checks an agent whose shell ended is gone, with its tools, and that its session opened again gets a new card in place of the old.
func TestAnAgentWhoseShellEndedIsGone(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	_, first := openAgent(t, api, handbook, "a1")
	_, second := openAgent(t, api, handbook, "b2")
	if !finishTerminal(t, api, "b2") {
		t.Fatal("there was no shell b2 to end")
	}
	if code, _ := send(t, http.MethodPost, second, `{"jsonrpc": "2.0", "id": 1, "method": "ping"}`); code != http.StatusNotFound {
		t.Fatalf("the tools of a shell that ended answered %d, want 404", code)
	}
	if listed := toolSays(t, first, "a2a_agents", nil); strings.Contains(listed, "b2") {
		t.Fatalf("the agents are listed as %q, want b2 gone", listed)
	}
	wantToolRefuses(t, first, "a2a_send", map[string]any{"to": "b2", "text": "hi"}, "there is no agent b2")

	// the session opened again
	_, again := openAgent(t, api, handbook, "b2")
	if listed := toolSays(t, first, "a2a_agents", nil); listed != "name  id\nclaude#1  a1  (you)\nclaude#3  b2" {
		t.Fatalf("the agents are listed as %q, want b2 once under a new card", listed)
	}
	sendMail(t, first, "b2", "hi again")
	if got := unread(t, again); again == second || !strings.Contains(got, "hi again") {
		t.Fatalf("the new shell read %q at %s, want the mail under a token of its own", got, again)
	}
}

// Checks an agent is named for the model it says, cut short and to plain words, and is still reached by the name it had before.
func TestAnAgentIsNamedForTheModelItSays(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	_, first := openAgent(t, api, handbook, "a1")
	_, second := openAgent(t, api, handbook, "b2")
	if said := toolSays(t, first, "a2a_whoami", nil); said != "You are claude#1 (card a1), in project handbook.\nSay the model you run on with a2a_hello, so the others see it in your name." {
		t.Fatalf("whoami said %q", said)
	}
	if said := toolSays(t, first, "a2a_hello", map[string]any{"model": "  GPT-5 Codex (high) "}); said != "You are gpt-5-codex-high#1." {
		t.Fatalf("hello said %q", said)
	}
	if listed := toolSays(t, second, "a2a_agents", nil); listed != "name  id\ngpt-5-codex-high#1  a1\nclaude#2  b2  (you)" {
		t.Fatalf("the agents are listed as %q", listed)
	}
	sendMail(t, second, "claude#1", "by its old name")
	sendMail(t, second, "GPT-5-Codex-High#1", "by its new one")
	if got := unread(t, first); !strings.Contains(got, "by its old name") || !strings.Contains(got, "by its new one") {
		t.Fatalf("the renamed agent read %q, want both messages", got)
	}
	if long := toolSays(t, second, "a2a_hello", map[string]any{"model": strings.Repeat("long-", 20)}); len(long) > len("You are #2.")+40 {
		t.Fatalf("a long model made the name %q, want it cut to 40", long)
	}
	wantToolRefuses(t, first, "a2a_hello", map[string]any{"model": " #! "}, "say the model you run on")
}

// Checks an inbox waits for mail when asked, and that a wait that ends with nothing says how the next mail will come, as the nudges stand then.
func TestAnInboxWaitsForMailWhenAsked(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	_, first := openAgent(t, api, handbook, "a1")
	_, second := openAgent(t, api, handbook, "b2")
	go func() {
		time.Sleep(200 * time.Millisecond)
		body := `{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "a2a_send", "arguments": {"to": "b2", "text": "late"}}}`
		response, err := http.Post(first, "application/json", strings.NewReader(body))
		if err == nil {
			_ = response.Body.Close()
		}
	}()
	began := time.Now()
	if got := toolSays(t, second, "a2a_inbox", map[string]any{"wait_seconds": 10}); !strings.Contains(got, "late") || time.Since(began) > 5*time.Second {
		t.Fatalf("the wait said %q after %v, want the late mail as it came", got, time.Since(began))
	}

	// a wait that ends with nothing
	if got := toolSays(t, second, "a2a_inbox", map[string]any{"wait_seconds": 1}); !strings.HasPrefix(got, "Nothing new.\nYour nudges are on") {
		t.Fatalf("the wait ended with %q, want it to say the nudges are on", got)
	}
	if code, _ := sendConfig(t, http.MethodPut, api+"/api/profiles/Work", `{"nudges": {"claude": false}}`); code != http.StatusOK {
		t.Fatalf("switching the nudges off answered %d, want 200", code)
	}
	if got := toolSays(t, second, "a2a_inbox", map[string]any{"wait_seconds": 1}); !strings.HasPrefix(got, "Nothing new.\nYour nudges are off") {
		t.Fatalf("the wait ended with %q, want it to say the nudges are off", got)
	}
}

// Checks nothing is typed into an agent whose nudges are off, nor into a shell whose agent has exited, where the line would run as a command.
func TestAnAgentWhoseNudgesAreOffOrThatHasExitedIsNotNudged(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	_, first := openAgent(t, api, handbook, "a1")
	if err := os.WriteFile(filepath.Join(os.Getenv("HOME"), "leave"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	exited, _ := openAgent(t, api, handbook, "b2")
	sendMail(t, first, "b2", "hi")
	if said := exited.listensFor(1500 * time.Millisecond); strings.Contains(said, "[brood a2a]") {
		t.Fatalf("a shell whose agent had exited was typed into: %q", said)
	}

	// nudges off
	if err := os.Remove(filepath.Join(os.Getenv("HOME"), "leave")); err != nil {
		t.Fatal(err)
	}
	if code, _ := sendConfig(t, http.MethodPut, api+"/api/profiles/Work", `{"nudges": {"claude": false}}`); code != http.StatusOK {
		t.Fatalf("switching the nudges off answered %d, want 200", code)
	}
	quiet, _ := openAgent(t, api, handbook, "c3")
	sendMail(t, first, "c3", "hi")
	if said := quiet.listensFor(1500 * time.Millisecond); strings.Contains(said, "[brood a2a]") {
		t.Fatalf("an agent whose nudges are off was nudged: %q", said)
	}
}

// Checks a nudge waits until the person has stopped typing into the agent's terminal, and that a burst of mail is one nudge.
func TestANudgeWaitsForThePersonToStopTyping(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	_, first := openAgent(t, api, handbook, "a1")
	other, _ := openAgent(t, api, handbook, "b2")
	other.typeIn("half a thought")
	other.says("heard: half a thought")
	for range 3 {
		sendMail(t, first, "b2", "hi")
	}
	if said := other.listensFor(2 * time.Second); strings.Contains(said, "[brood a2a]") {
		t.Fatalf("the nudge came while the person was typing: %q", said)
	}
	other.says("heard: [brood a2a]")
	if said := other.listensFor(time.Second); strings.Count(said, "heard: [brood a2a]") != 1 {
		t.Fatalf("a burst of mail nudged more than once: %q", said)
	}
}

// Checks an inbox holds the latest 500 messages.
func TestAnInboxHoldsTheLatest500(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	_, first := openAgent(t, api, handbook, "a1")
	_, second := openAgent(t, api, handbook, "b2")
	for range 510 {
		sendMail(t, first, "b2", "again")
	}
	if got := unread(t, second); strings.Count(got, "again") != 500 || !strings.HasPrefix(got, "[message m11,") {
		t.Fatalf("the inbox holds %d messages and opens with %q, want the latest 500", strings.Count(got, "again"), fmt.Sprintf("%.20s", got))
	}
}
