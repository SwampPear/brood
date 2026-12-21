package tests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/brood/src/lib/terminal"
)

// How long a shell has to do what a test waits for.
const patience = 10 * time.Second

// A message on a terminal's socket.
type terminalFrame struct {
	Type    string `json:"type"`
	Resumed bool   `json:"resumed"`
	Data    string `json:"data"`
	Code    int    `json:"code"`
}

// A page attached to a shell: what the shell has said to it, and how its socket closed.
type terminalPage struct {
	t           *testing.T
	connection  *websocket.Conn
	frames      chan terminalFrame // closed when the socket closes
	resumed     bool
	said        string
	exitCode    *int // the code the shell said it exited with
	closed      bool
	closeCode   int // set before frames closes
	closeReason string
}

// Gives the shells a plain sh whose home is the test's own, so the person's startup files are not read, and returns that home.
func usePlainShell(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("HOME", home)
	t.Setenv("PS1", "$ ")
	return home
}

// Starts a fresh API with a handbook project open, whose shells are plain, and returns its address, the project's folder and the shells' home.
func startAPIForShells(t *testing.T) (string, string, string) {
	t.Helper()
	home := usePlainShell(t)
	api := startAPI(t, t.TempDir())
	handbook := makeProject(t, ownFolder(t), "handbook")
	openProject(t, api, handbook)
	return api, handbook, home
}

// Opens a terminal's socket as a page does, with these fields in its query, and reads it until the test ends.
func dialTerminal(t *testing.T, api string, fields map[string]string) *terminalPage {
	t.Helper()
	query := url.Values{}
	for name, value := range fields {
		query.Set(name, value)
	}
	connection, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(api, "http")+"/api/terminals/socket?"+query.Encode(), nil)
	if err != nil {
		t.Fatal(err)
	}
	connection.SetReadLimit(-1)
	t.Cleanup(func() { _ = connection.CloseNow() })
	page := &terminalPage{t: t, connection: connection, frames: make(chan terminalFrame, 4096)}
	go page.read()
	return page
}

// Reads the socket until it closes, and keeps how it closed.
func (p *terminalPage) read() {
	defer close(p.frames)
	for {
		_, content, err := p.connection.Read(context.Background())
		if err != nil {
			var closing websocket.CloseError
			if errors.As(err, &closing) {
				p.closeCode, p.closeReason = int(closing.Code), closing.Reason
			}
			return
		}
		var frame terminalFrame
		if json.Unmarshal(content, &frame) == nil {
			p.frames <- frame
		}
	}
}

// Attaches a page to the session's shell in a project, opened when there is none, with any other fields as "name=value", and waits until brood says it is ready.
func openTerminal(t *testing.T, api, project, session string, others ...string) *terminalPage {
	t.Helper()
	fields := map[string]string{"session": session, "project": project}
	for _, other := range others {
		name, value, _ := strings.Cut(other, "=")
		fields[name] = value
	}
	page := dialTerminal(t, api, fields)
	select {
	case frame, open := <-page.frames:
		if !open || frame.Type != "ready" {
			t.Fatalf("the terminal %s opened with %+v (closed with %d %q), want ready", session, frame, page.closeCode, page.closeReason)
		}
		page.resumed = frame.Resumed
	case <-time.After(patience):
		t.Fatalf("the terminal %s never said it was ready", session)
	}
	return page
}

// Takes in the next message before the deadline, and reports whether there was one.
func (p *terminalPage) hear(deadline time.Time) bool {
	select {
	case frame, open := <-p.frames:
		if !open {
			p.closed = true
			return false
		}
		switch frame.Type {
		case "output":
			p.said += frame.Data
		case "exit":
			p.exitCode = &frame.Code
		}
		return true
	case <-time.After(time.Until(deadline)):
		return false
	}
}

// Waits until the shell has said this, and returns all it has said.
func (p *terminalPage) says(want string) string {
	p.t.Helper()
	deadline := time.Now().Add(patience)
	for !strings.Contains(p.said, want) {
		if !p.hear(deadline) {
			p.t.Fatalf("the shell never said %q; it said %q", want, p.said)
		}
	}
	return p.said
}

// Listens for this long, and returns all the shell has said.
func (p *terminalPage) listensFor(span time.Duration) string {
	deadline := time.Now().Add(span)
	for p.hear(deadline) {
	}
	return p.said
}

// Waits for brood to close the socket, and returns the code it closed with.
func (p *terminalPage) closesWith() int {
	p.t.Helper()
	deadline := time.Now().Add(patience)
	for p.hear(deadline) {
	}
	if !p.closed {
		p.t.Fatalf("the socket never closed; the shell said %q", p.said)
	}
	return p.closeCode
}

// Sends the shell what a page does when this is typed.
func (p *terminalPage) send(data string) {
	p.t.Helper()
	message, _ := json.Marshal(map[string]string{"type": "input", "data": data})
	if err := p.connection.Write(context.Background(), websocket.MessageText, message); err != nil {
		p.t.Fatal(err)
	}
}

// Types a line into the shell.
func (p *terminalPage) typeIn(line string) {
	p.t.Helper()
	p.send(line + "\n")
}

// Leaves, as a page that is closed does.
func (p *terminalPage) leaves() {
	_ = p.connection.Close(websocket.StatusNormalClosure, "")
}

// Returns the running shells by session.
func listTerminals(t *testing.T, api string) map[string]terminal.Listed {
	t.Helper()
	code, answer := send(t, http.MethodGet, api+"/api/terminals", "")
	var listed []terminal.Listed
	if err := json.Unmarshal([]byte(answer), &listed); err != nil || code != http.StatusOK || listed == nil {
		t.Fatalf("the terminals answered %d %s, want a list", code, answer)
	}
	shells := map[string]terminal.Listed{}
	for _, one := range listed {
		shells[one.Session] = one
	}
	return shells
}

// Waits until the running shells are these sessions alone.
func wantTerminals(t *testing.T, api string, sessions ...string) {
	t.Helper()
	deadline := time.Now().Add(patience)
	for {
		listed := listTerminals(t, api)
		same := len(listed) == len(sessions)
		for _, session := range sessions {
			_, running := listed[session]
			same = same && running
		}
		if same {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the shells are %v, want %v", listed, sessions)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Ends a shell, and returns whether brood says there was one.
func finishTerminal(t *testing.T, api, session string) bool {
	t.Helper()
	code, answer := send(t, http.MethodDelete, api+"/api/terminals?"+url.Values{"session": {session}}.Encode(), "")
	var said struct{ Closed *bool }
	if err := json.Unmarshal([]byte(answer), &said); err != nil || code != http.StatusOK || said.Closed == nil {
		t.Fatalf("finishing %s answered %d %s, want whether it closed", session, code, answer)
	}
	return *said.Closed
}

// Has the shell run a sleep that holds its terminal, and returns the sleep's process id.
func runSleepIn(t *testing.T, page *terminalPage) string {
	t.Helper()
	page.typeIn("sh -c 'echo pid-$$-; exec sleep 60'")
	found := regexp.MustCompile(`pid-(\d+)-`).FindStringSubmatch(page.says("-\r\n"))
	if found == nil {
		t.Fatalf("the shell said %q, want the sleep's pid", page.said)
	}
	return found[1]
}

// Waits until the process is gone.
func wantProcessGone(t *testing.T, pid string) {
	t.Helper()
	deadline := time.Now().Add(patience)
	for exec.Command("ps", "-p", pid).Run() == nil {
		if time.Now().After(deadline) {
			t.Fatalf("%s is still running", pid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Checks a shell opens in its project's folder, at the size the page shows it, and answers what is typed, and that it follows a resize.
func TestAShellOpensInItsFolderAndAnswersWhatIsTyped(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	page := openTerminal(t, api, handbook, "tab", "cols=90", "rows=20")
	if page.resumed {
		t.Fatal("a new shell said it was resumed")
	}
	page.typeIn("touch made-here; echo typed-$((1+1)); echo \"size-$(stty size)\"")
	page.says("typed-2")
	page.says("size-20 90")
	if _, err := os.Stat(filepath.Join(handbook, "made-here")); err != nil {
		t.Fatalf("the shell did not open in its project: %v", err)
	}
	if listed := listTerminals(t, api)["tab"]; listed.Project != handbook || listed.Agent != nil {
		t.Fatalf("the shell is listed as %+v, want it in %s with no agent", listed, handbook)
	}

	// a resize
	message, _ := json.Marshal(map[string]any{"type": "resize", "cols": 100, "rows": 30})
	if err := page.connection.Write(context.Background(), websocket.MessageText, message); err != nil {
		t.Fatal(err)
	}
	page.typeIn("echo \"now-$(stty size)\"")
	page.says("now-30 100")
}

// Checks a shell opens in the root asked for.
func TestAShellOpensInARepo(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	page := openTerminal(t, api, handbook, "tab", "root=repo:site")
	page.typeIn("echo \"in-$(basename \"$PWD\")-$((1+1))\"")
	page.says("in-site-2")
}

// Checks a page that leaves leaves its shell running, and that coming back is shown what it missed.
func TestLeavingLeavesTheShellRunningAndComingBackReplaysWhatWasMissed(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	first := openTerminal(t, api, handbook, "tab")
	first.typeIn("echo before-$((1+1)); sleep 1; echo while-$((2+1))-away")
	first.says("before-2")
	first.leaves()
	time.Sleep(1500 * time.Millisecond)
	wantTerminals(t, api, "tab")
	again := openTerminal(t, api, handbook, "tab")
	if said := again.says("while-3-away"); !again.resumed || !strings.Contains(said, "before-2") {
		t.Fatalf("coming back was resumed: %v and said %q, want all the shell said", again.resumed, said)
	}
}

// Checks a second page takes the shell from the first, which is told not to come back.
func TestASecondPageTakesTheShellFromTheFirst(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	first := openTerminal(t, api, handbook, "tab")
	second := openTerminal(t, api, handbook, "tab")
	if code := first.closesWith(); code != 4000 {
		t.Fatalf("the first page's socket closed with %d, want 4000", code)
	}
	second.typeIn("echo to-the-$((1+1))nd")
	second.says("to-the-2nd")
}

// Checks a shell that cannot open says why and is not kept.
func TestAShellThatCannotOpenSaysWhyAndIsNotKept(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	refuse := func(why string, fields map[string]string) {
		t.Helper()
		page := dialTerminal(t, api, fields)
		if code := page.closesWith(); code != 4004 || !strings.Contains(page.closeReason, why) {
			t.Fatalf("%v closed with %d %q, want 4004 and %q", fields, code, page.closeReason, why)
		}
	}
	refuse("there is no project", map[string]string{"session": "tab", "project": filepath.Join(handbook, "gone")})
	refuse("not a root", map[string]string{"session": "tab", "project": handbook, "root": "repo:gone"})
	refuse("no terminal agent", map[string]string{"session": "tab", "project": handbook, "agent": "nobody"})
	t.Setenv("SHELL", "/no/such/shell")
	refuse("could not start a shell", map[string]string{"session": "tab", "project": handbook})
	wantTerminals(t, api)
}

// Checks finishing ends one shell with what it was running, and answers whether there was one.
func TestFinishingEndsOneShellAndWhatItWasRunning(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	page := openTerminal(t, api, handbook, "tab")
	openTerminal(t, api, handbook, "other")
	pid := runSleepIn(t, page)
	if !finishTerminal(t, api, "tab") {
		t.Fatal("finishing a running shell said there was none")
	}
	if code := page.closesWith(); code != 4001 || page.exitCode != nil {
		t.Fatalf("the socket closed with %d and exit %v, want 4001 and no exit", code, page.exitCode)
	}
	wantProcessGone(t, pid)
	wantTerminals(t, api, "other")
	if finishTerminal(t, api, "tab") {
		t.Fatal("finishing a shell that is gone said there was one")
	}
}

// Checks a shell that exits says its code and is forgotten.
func TestAShellThatExitsSaysItsCodeAndIsForgotten(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	page := openTerminal(t, api, handbook, "tab")
	page.typeIn("exit 3")
	if code := page.closesWith(); code != 1000 || page.exitCode == nil || *page.exitCode != 3 {
		t.Fatalf("the socket closed with %d and exit %v, want 1000 and exit 3", code, page.exitCode)
	}
	wantTerminals(t, api)
}

// Checks a project's shells follow its rename and end when it is deleted, and no other project's do.
func TestAProjectsShellsFollowItsRenameAndEndWithIt(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	other := makeProject(t, ownFolder(t), "other")
	openProject(t, api, other)
	ours := openTerminal(t, api, handbook, "ours")
	openTerminal(t, api, other, "theirs")

	// rename
	renamed := filepath.Join(filepath.Dir(handbook), "renamed")
	if code, _ := sendProjects(t, http.MethodPut, api+"/api/projects/rename", jsonOf(t, map[string]string{"folder": handbook, "name": "renamed"})); code != http.StatusOK {
		t.Fatalf("renaming answered %d, want 200", code)
	}
	if listed := listTerminals(t, api); listed["ours"].Project != renamed || listed["theirs"].Project != other {
		t.Fatalf("the shells are %+v, want ours in %s", listed, renamed)
	}

	// delete
	if code, _ := sendProjects(t, http.MethodDelete, api+"/api/projects", jsonOf(t, map[string]string{"folder": renamed})); code != http.StatusOK {
		t.Fatalf("deleting answered %d, want 200", code)
	}
	if code := ours.closesWith(); code != 4001 {
		t.Fatalf("the socket closed with %d, want 4001", code)
	}
	wantTerminals(t, api, "theirs")
}

// Checks a brood that stops ends its shells, and tells each page to come back to the next one.
func TestStoppingEndsTheShellsAndLetsTheirPagesComeBack(t *testing.T) {
	usePlainShell(t)
	handbook := makeProject(t, ownFolder(t), "handbook")
	port := freePort(t)
	api := "http://127.0.0.1:" + port
	server := startBrood(t, func() bool {
		response, err := http.Get(api + "/api/status")
		if err == nil {
			_ = response.Body.Close()
		}
		return err == nil
	}, "serve", "--port", port)
	openProject(t, api, handbook)
	page := openTerminal(t, api, handbook, "tab")
	pid := runSleepIn(t, page)
	if err := server.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if code := page.closesWith(); code != 1001 {
		t.Fatalf("the socket closed with %d, want 1001", code)
	}
	wantProcessGone(t, pid)
}

// Checks a flood of output arrives whole, no character broken where a read ended.
func TestAFloodOfOutputArrivesWhole(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	page := openTerminal(t, api, handbook, "tab")
	page.typeIn(`awk 'BEGIN{s="────────────────";for(i=0;i<4000;i++)print s}'; echo dr'awn'`)
	said := page.says("\r\ndrawn")
	if strings.Contains(said, "\uFFFD") || strings.Count(said, "─") < 4000*16 {
		t.Fatalf("the flood arrived with %d of its characters, some broken: %v", strings.Count(said, "─"), strings.Contains(said, "\uFFFD"))
	}
}

// Checks a shell is told the ground its page shows it on, and not the session brood was started in.
func TestAShellIsToldItsGroundAndNotTheSessionBroodStartedIn(t *testing.T) {
	t.Setenv("CLAUDECODE", "1")
	t.Setenv("NO_COLOR", "1")
	api, handbook, _ := startAPIForShells(t)
	dark := openTerminal(t, api, handbook, "dark", "dark=true")
	dark.typeIn(`echo "[$COLORFGBG][$TERM][${CLAUDECODE:-none}][${NO_COLOR:-none}]"`)
	dark.says("[15;0][xterm-256color][none][none]")
	light := openTerminal(t, api, handbook, "light")
	light.typeIn(`echo "[$COLORFGBG]"`)
	light.says("[0;15]")
}

// Checks removing a worktree ends the shells opened in it, and no other.
func TestRemovingAWorktreeEndsTheShellsInIt(t *testing.T) {
	usePlainShell(t)
	api, _, handbook, _ := startAPIWithRepository(t)
	_, root := cutBranch(t, api, handbook, "draft")
	inside := openTerminal(t, api, handbook, "inside", "root="+root)
	openTerminal(t, api, handbook, "beside", "root=repo:site")
	inside.typeIn("echo \"in-$(basename \"$PWD\")-$((1+1))\"")
	inside.says("in-draft-2")
	if code, why := removeWorktree(t, api, handbook, root); code != http.StatusNoContent {
		t.Fatalf("removing the worktree answered %d %s, want 204", code, why)
	}
	if code := inside.closesWith(); code != 4001 {
		t.Fatalf("the socket closed with %d, want 4001", code)
	}
	wantTerminals(t, api, "beside")
}
