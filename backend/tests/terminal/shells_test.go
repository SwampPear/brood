package terminal_test

import (
	. "github.com/SwampPear/brood/backend/internal/terminal"

	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

type recorder struct {
	mutex    sync.Mutex
	output   strings.Builder
	exited   *int
	closed   bool
	closedAs Departure
	// The first chunk that was not UTF-8 on its own, since a socket sends each chunk as a frame of its own.
	broken string
}

func (watcher *recorder) Output(data string) {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	if watcher.broken == "" && !utf8.ValidString(data) {
		watcher.broken = data
	}
	watcher.output.WriteString(data)
}

func (watcher *recorder) Exit(code int) {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	watcher.exited = &code
}

func (watcher *recorder) Close(why Departure) {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	watcher.closed = true
	watcher.closedAs = why
}

func (watcher *recorder) closedFor(why Departure) bool {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	return watcher.closed && watcher.closedAs == why
}

func (watcher *recorder) said() string {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	return watcher.output.String()
}

func (watcher *recorder) isClosed() bool {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	return watcher.closed
}

func (watcher *recorder) exitCode() (int, bool) {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	if watcher.exited == nil {
		return 0, false
	}
	return *watcher.exited, true
}

func newShells(t *testing.T) (*Shells, string) {
	t.Helper()
	t.Setenv("SHELL", "/bin/sh")
	shells := NewShells()
	t.Cleanup(shells.Close)
	return shells, t.TempDir()
}

func waitFor(t *testing.T, watcher *recorder, want string) string {
	t.Helper()
	for range 400 {
		if said := watcher.said(); strings.Contains(said, want) {
			return said
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("the shell never said %q; it said %q", want, watcher.said())
	return ""
}

func TestAShellOpensInItsFolderAndAnswersWhatIsTyped(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	id, resumed, _ := shells.Attach(watcher, Request{Dir: dir, Cols: 100, Rows: 30})
	if id == "" || resumed {
		t.Fatalf("first attach gave %q, resumed %v", id, resumed)
	}
	shells.Write(id, "pwd\n")
	waitFor(t, watcher, dir)
}

func TestDetachingLeavesTheShellRunningAndReattachingReplaysWhatWasMissed(t *testing.T) {
	shells, dir := newShells(t)
	first := &recorder{}
	id, _, _ := shells.Attach(first, Request{Session: "tab", Dir: dir})
	shells.Write(id, "echo before-detach\n")
	waitFor(t, first, "before-detach")

	shells.Detach(id, first)
	shells.Write(id, "echo while-detached\n")
	time.Sleep(150 * time.Millisecond)

	second := &recorder{}
	again, resumed, missed := shells.Attach(second, Request{Session: "tab", Dir: dir})
	if again != id || !resumed {
		t.Fatalf("came back to %s (resumed %v), want %s", again, resumed, id)
	}
	if !strings.Contains(missed, "before-detach") || !strings.Contains(missed, "while-detached") {
		t.Errorf("missed %q", missed)
	}
}

func TestASecondWatcherTakesTheShellFromTheFirst(t *testing.T) {
	shells, dir := newShells(t)
	first := &recorder{}
	id, _, _ := shells.Attach(first, Request{Session: "tab", Dir: dir})
	second := &recorder{}
	shells.Attach(second, Request{Session: "tab", Dir: dir})
	if !first.closedFor(Taken) {
		t.Error("the first watcher was not let go as taken")
	}
	shells.Write(id, "echo to-the-second\n")
	waitFor(t, second, "to-the-second")
}

func TestStartAnswersWhyAShellCouldNotStartAndKeepsNothing(t *testing.T) {
	shells, dir := newShells(t)
	if err := shells.Start(Request{Session: "s", Dir: filepath.Join(dir, "missing")}); err == nil {
		t.Fatal("a shell in a folder that is not there started")
	}
	if shells.Finish("s") {
		t.Error("the shell that could not start was kept")
	}
}

func TestAskingForAShellThatIsGoneOpensANewOne(t *testing.T) {
	shells, dir := newShells(t)
	id, resumed, _ := shells.Attach(&recorder{}, Request{Session: "from-last-time", Dir: dir})
	if resumed || id != "from-last-time" {
		t.Errorf("got %q resumed %v", id, resumed)
	}
}

func TestFinishEndsOneShellAndAnswersWhetherThereWasOne(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	shells.Attach(watcher, Request{Session: "tab", Dir: dir})
	shells.Attach(&recorder{}, Request{Session: "other", Dir: dir})
	if !shells.Finish("tab") || shells.Count() != 1 {
		t.Fatalf("finish left %d shells", shells.Count())
	}
	if !watcher.closedFor(Ended) {
		t.Error("the watcher was not let go as ended")
	}
	if shells.Finish("tab") {
		t.Error("finished a shell that was already gone")
	}
}

func TestAShellThatExitsSaysSoAndIsForgotten(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir})
	shells.Write(id, "exit 3\n")
	for range 400 {
		if code, ended := watcher.exitCode(); ended {
			if code != 3 || !watcher.closedFor(Exited) || shells.Count() != 0 {
				t.Errorf("code %d, closed %v, %d shells left", code, watcher.isClosed(), shells.Count())
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("never exited; it said %q", watcher.said())
}

func TestOnlyShellsNobodyIsWatchingAreReaped(t *testing.T) {
	shells, dir := newShells(t)
	left := &recorder{}
	leftID, _, _ := shells.Attach(left, Request{Session: "left", Dir: dir})
	watched := &recorder{}
	shells.Attach(watched, Request{Session: "watched", Dir: dir})
	shells.Detach(leftID, left)

	shells.ReapNow(0)
	if shells.Count() != 1 || watched.isClosed() {
		t.Fatalf("%d shells after the reap, watched closed %v", shells.Count(), watched.isClosed())
	}
	shells.Write("watched", "echo still-here\n")
	waitFor(t, watched, "still-here")
}

func TestClaudeSessionMarksDoNotReachAShell(t *testing.T) {
	t.Setenv("CLAUDECODE", "1")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "abc")
	t.Setenv("CLAUDE_CONFIG_DIR", "/somewhere")
	held := map[string]string{}
	for _, entry := range Ambient() {
		name, value, _ := strings.Cut(entry, "=")
		held[name] = value
	}
	for _, gone := range []string{"CLAUDECODE", "CLAUDE_CODE_SESSION_ID"} {
		if _, still := held[gone]; still {
			t.Errorf("%s was handed down", gone)
		}
	}
	if held["CLAUDE_CONFIG_DIR"] != "/somewhere" {
		t.Error("CLAUDE_CONFIG_DIR did not survive")
	}
}

func TestACharacterSplitAcrossReadsArrivesWhole(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, Cols: 100, Rows: 30})

	const rows, doublings = 2000, 5
	const wide = 4 << doublings
	// Quoted apart so the echoed command line is not itself the word waited for.
	shells.Write(id, "awk 'BEGIN{s=\"────\";for(i=0;i<"+strconv.Itoa(doublings)+";i++)s=s s;for(i=0;i<"+strconv.Itoa(rows)+";i++)print s}'; echo dr'awn'\n")
	said := waitFor(t, watcher, "\r\ndrawn")

	watcher.mutex.Lock()
	broken := watcher.broken
	watcher.mutex.Unlock()
	if broken != "" {
		t.Errorf("a chunk was not UTF-8 on its own: %q", broken[max(0, len(broken)-16):])
	}
	if drawn := strings.Count(said, "─"); drawn < rows*wide {
		t.Errorf("%d box characters arrived, want at least %d", drawn, rows*wide)
	}
}

func TestAShellThatCannotStartSaysWhyToTheWatcher(t *testing.T) {
	shells, dir := newShells(t)
	_, resumed, missed := shells.Attach(&recorder{}, Request{Session: "tab", Dir: dir + "/gone"})
	if resumed || !strings.Contains(missed, "could not start a shell") {
		t.Errorf("resumed %v, missed %q", resumed, missed)
	}
}

func TestStoppingLetsWatchersGoToComeBack(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	shells.Attach(watcher, Request{Session: "tab", Dir: dir})
	shells.Close()
	if !watcher.closedFor(Stopping) {
		t.Error("the watcher was not let go as stopping")
	}
}

func TestATerminalAgentRunsOnceAndLeavesAShellBehindThatResumingDoesNotRestart(t *testing.T) {
	shells, dir := newShells(t)
	first := &recorder{}
	id, _, _ := shells.Attach(first, Request{Session: "agent", Dir: dir, TypeOnceSettled: "echo launched-$((40+2))"})
	waitFor(t, first, "launched-42")
	shells.Write(id, "echo still-a-$((1+1))-shell\n")
	waitFor(t, first, "still-a-2-shell")

	shells.Detach(id, first)
	second := &recorder{}
	_, resumed, missed := shells.Attach(second, Request{Session: "agent", Dir: dir, TypeOnceSettled: "echo launched-$((40+2))"})
	time.Sleep(150 * time.Millisecond)
	if !resumed || strings.Count(missed+second.said(), "launched-42") != 1 {
		t.Errorf("resumed %v, said %q then %q", resumed, missed, second.said())
	}
}

func TestATerminalAgentIsTypedOnlyOnceTheStartupFilesHaveFinishedPrinting(t *testing.T) {
	shells, dir := newShells(t)
	profile := filepath.Join(dir, ".profile")
	if err := os.WriteFile(profile, []byte("PS1='$ '\necho startup-first\nsleep 0.1\necho startup-$((1+1))-done\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENV", profile)
	watcher := &recorder{}
	shells.Attach(watcher, Request{Dir: dir, TypeOnceSettled: "echo launched-$((40+2))"})
	said := waitFor(t, watcher, "launched-42")
	finished := strings.Index(said, "startup-2-done")
	if finished < 0 {
		t.Fatalf("the startup file never ran: %q", said)
	}
	if typed := strings.Index(said, "echo launched"); typed < finished {
		t.Errorf("the command was typed before the startup files finished: %q", said)
	}
}

func TestADarkShellIsToldItsGroundIsDark(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, Dark: true})
	shells.Write(id, "echo \"[$COLORFGBG]\"\n")
	waitFor(t, watcher, "[15;0]")
}

// catAsTerminalAgent is a shell whose agent is cat, which holds the terminal and says back each line typed to it.
func catAsTerminalAgent(t *testing.T) (*Shells, string, *recorder) {
	t.Helper()
	shells, dir := newShells(t)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, TypeOnceSettled: "cat", NudgeOnlyUnder: "cat"})
	waitFor(t, watcher, "$ cat\r\n")
	time.Sleep(300 * time.Millisecond)
	return shells, id, watcher
}

func TestANudgeIsTypedAfterTheTerminalAgentsLineIntoTheTerminalAgent(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, TypeOnceSettled: "cat", NudgeOnlyUnder: "cat"})
	shells.Nudge(id, "nudged", nil)
	said := waitFor(t, watcher, "nudged\r\nnudged")
	if typed := strings.Index(said, "cat"); typed < 0 || typed > strings.Index(said, "nudged") {
		t.Errorf("the nudge went before the agent's line: %q", said)
	}
}

func TestANudgeIsNotTypedAtTheShellsOwnPrompt(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, TypeOnceSettled: "echo launched-$((40+2))", NudgeOnlyUnder: "echo"})
	waitFor(t, watcher, "launched-42")
	shells.Nudge(id, "echo nudged-$((2+3))", nil)
	time.Sleep(time.Second)
	if strings.Contains(watcher.said(), "nudged") {
		t.Errorf("a nudge was typed at the prompt an exited agent left: %q", watcher.said())
	}
}

func TestANudgeIsNotTypedIntoAProgramALineStartsThatIsNotTheTerminalAgents(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, TypeOnceSettled: "cat", NudgeOnlyUnder: "claude"})
	waitFor(t, watcher, "$ cat\r\n")
	time.Sleep(300 * time.Millisecond)
	shells.Nudge(id, "nudged", nil)
	time.Sleep(time.Second)
	if strings.Contains(watcher.said(), "nudged") {
		t.Errorf("a nudge was typed into a program that is not the agent's: %q", watcher.said())
	}
}

func TestANewerNudgeReplacesOneStillWaiting(t *testing.T) {
	shells, id, watcher := catAsTerminalAgent(t)
	shells.Nudge(id, "first-nudge", nil)
	shells.Nudge(id, "second-nudge", nil)
	waitFor(t, watcher, "second-nudge\r\nsecond-nudge")
	time.Sleep(300 * time.Millisecond)
	if strings.Contains(watcher.said(), "first-nudge") {
		t.Errorf("the replaced nudge was typed: %q", watcher.said())
	}
}

func TestANudgeWaitsForThePersonToStopTyping(t *testing.T) {
	shells, id, watcher := catAsTerminalAgent(t)
	typed := time.Now()
	shells.Write(id, "typed-by-the-person\n")
	shells.Nudge(id, "nudged", nil)
	waitFor(t, watcher, "typed-by-the-person\r\ntyped-by-the-person")
	time.Sleep(time.Second)
	if strings.Contains(watcher.said(), "nudged") {
		t.Fatal("the nudge went while the person was typing")
	}
	waitFor(t, watcher, "nudged")
	if waited := time.Since(typed); waited < 4500*time.Millisecond {
		t.Errorf("the nudge went %v after the person typed", waited)
	}
}

func TestANudgeIsNotTypedIntoAProgramRunAfterTheTerminalAgentExited(t *testing.T) {
	shells, dir := newShells(t)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, TypeOnceSettled: "sleep 1", NudgeOnlyUnder: "sleep"})
	time.Sleep(1500 * time.Millisecond)
	shells.Write(id, "echo other-$((1+1)); tail -f /dev/null\n")
	waitFor(t, watcher, "other-2")
	shells.Nudge(id, "nudged", nil)
	time.Sleep(6500 * time.Millisecond)
	if strings.Contains(watcher.said(), "nudged") {
		t.Errorf("a nudge was typed into a program the person ran after the agent: %q", watcher.said())
	}
}

func TestATerminalAgentRunAgainByThePersonIsStillNudged(t *testing.T) {
	shells, id, watcher := catAsTerminalAgent(t)
	shells.Write(id, "\x04")
	time.Sleep(300 * time.Millisecond)
	shells.Write(id, "cat\n")
	shells.Nudge(id, "nudged", nil)
	time.Sleep(5500 * time.Millisecond)
	waitFor(t, watcher, "nudged\r\nnudged")
}

func TestANudgeNoLongerWantedIsNotTyped(t *testing.T) {
	shells, id, watcher := catAsTerminalAgent(t)
	shells.Nudge(id, "nudged", func() bool { return false })
	time.Sleep(time.Second)
	if strings.Contains(watcher.said(), "nudged") {
		t.Errorf("a nudge no longer wanted was typed: %q", watcher.said())
	}
}

func TestWorkingFoldersFollowAShellAndWhatItStartsWhereverTheyGo(t *testing.T) {
	shells, dir := newShells(t)
	dir, _ = filepath.EvalSymlinks(dir)
	shells.Attach(&recorder{}, Request{Dir: dir})
	away := filepath.Join(dir, "away")
	os.Mkdir(away, 0o755)
	child := filepath.Join(dir, "child")
	os.Mkdir(child, 0o755)
	id, _, _ := shells.Attach(&recorder{}, Request{Dir: dir})
	shells.Write(id, "cd "+away+" && (cd "+child+" && sleep 5)\n")
	for range 400 {
		folders, err := shells.WorkingFolders()
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(folders, dir) && slices.Contains(folders, away) && slices.Contains(folders, child) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	folders, err := shells.WorkingFolders()
	t.Errorf("the shells and the program one started should all be found: %v %v", folders, err)
}

func TestNoShellsWorkInNoFolders(t *testing.T) {
	shells, _ := newShells(t)
	if folders, err := shells.WorkingFolders(); folders != nil || err != nil {
		t.Errorf("with no shells there is nothing to look up: %v %v", folders, err)
	}
}

func waitForState(t *testing.T, shells *Shells, id string, want State) {
	t.Helper()
	for range 500 {
		if shells.States()[id] == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("the shell never became %s; it is %s", want, shells.States()[id])
}

// readyShell answers a shell whose startup has printed and gone quiet, so what it writes next can count.
func readyShell(t *testing.T, shells *Shells, request Request) string {
	t.Helper()
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, request)
	shells.Write(id, "echo ready-$((1+1))\n")
	waitFor(t, watcher, "ready-2")
	time.Sleep(600 * time.Millisecond)
	return id
}

type heardStates struct {
	mutex sync.Mutex
	heard map[string][]State
}

func listen(shells *Shells) *heardStates {
	listener := &heardStates{heard: map[string][]State{}}
	shells.OnStateChange(func(session string, state State) {
		listener.mutex.Lock()
		defer listener.mutex.Unlock()
		listener.heard[session] = append(listener.heard[session], state)
	})
	return listener
}

func (listener *heardStates) of(id string) []State {
	listener.mutex.Lock()
	defer listener.mutex.Unlock()
	return slices.Clone(listener.heard[id])
}

func TestAShellIsWorkingWhileItKeepsWritingAndIdleOnceItStops(t *testing.T) {
	shells, dir := newShells(t)
	listener := listen(shells)
	id := readyShell(t, shells, Request{Dir: dir})

	shells.Write(id, "while :; do echo spinning; sleep 0.1; done\n")
	waitForState(t, shells, id, Working)
	shells.Write(id, "\x03")
	waitForState(t, shells, id, Idle)

	if heard := listener.of(id); !slices.Equal(heard, []State{Idle, Working, Idle}) {
		t.Errorf("the listener heard %v", heard)
	}
}

func TestAShellThatStaysIdleIsHeardIdle(t *testing.T) {
	shells, dir := newShells(t)
	listener := listen(shells)
	id := readyShell(t, shells, Request{Dir: dir})

	waitForState(t, shells, id, Idle)
	if heard := listener.of(id); !slices.Equal(heard, []State{Idle}) {
		t.Errorf("the listener heard %v", heard)
	}
}

func TestWhatAShellPrintsAsItStartsIsNotWork(t *testing.T) {
	shells, dir := newShells(t)
	os.WriteFile(filepath.Join(dir, ".profile"), []byte("for i in 1 2 3 4 5 6 7 8; do echo starting; sleep 0.05; done\n"), 0o644)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, Env: map[string]string{"HOME": dir}})
	for range 100 {
		if state := shells.States()[id]; state == Working {
			t.Fatal("a shell starting up was taken for working")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(watcher.said(), "starting") {
		t.Fatalf("the startup file never ran: %q", watcher.said())
	}
}

func TestAShellThatRingsWaitsOnThePersonUntilTheyType(t *testing.T) {
	shells, dir := newShells(t)
	id := readyShell(t, shells, Request{Dir: dir})
	shells.Write(id, "sleep 0.5; printf 'needs you\\007\\n'\n")
	waitForState(t, shells, id, Waiting)
	shells.Write(id, "\x1b[I\x1b[O")
	time.Sleep(500 * time.Millisecond)
	if state := shells.States()[id]; state != Waiting {
		t.Fatalf("a ring was forgotten without anyone typing: %s", state)
	}

	shells.Write(id, "\n")
	waitForState(t, shells, id, Idle)
}

func TestABellAnsweringAKeyIsNotACall(t *testing.T) {
	shells, dir := newShells(t)
	id := readyShell(t, shells, Request{Dir: dir})
	shells.Write(id, "printf 'no match\\007\\n'\n")
	time.Sleep(600 * time.Millisecond)
	if state := shells.States()[id]; state == Waiting {
		t.Fatal("a bell straight after a key was taken for a call")
	}
}

func TestTypingQuicklyIsNotWork(t *testing.T) {
	shells, dir := newShells(t)
	id := readyShell(t, shells, Request{Dir: dir})
	for _, char := range "echo typed-by-hand" {
		shells.Write(id, string(char))
		time.Sleep(50 * time.Millisecond)
		if state := shells.States()[id]; state == Working {
			t.Fatal("the echo of typing was taken for work")
		}
	}
}

func TestAShellThatEndsIsSaidToBeGone(t *testing.T) {
	shells, dir := newShells(t)
	listener := listen(shells)
	id, _, _ := shells.Attach(&recorder{}, Request{Dir: dir})
	shells.Finish(id)
	if heard := listener.of(id); !slices.Equal(heard, []State{Gone}) {
		t.Errorf("the listener heard %v", heard)
	}
	if _, listed := shells.States()[id]; listed {
		t.Error("a finished shell is still listed")
	}
}

func TestATerminalAgentWhoseLauncherHandsOffToItsOwnBinaryIsNudged(t *testing.T) {
	shells, dir := newShells(t)
	launcher := filepath.Join(dir, "agentx")
	os.WriteFile(launcher, []byte("#!/bin/sh\nexec \"$(dirname \"$0\")/agentx-bin-1.0\" \"$@\"\n"), 0o755)
	os.Symlink("/bin/cat", filepath.Join(dir, "agentx-bin-1.0"))
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, TypeOnceSettled: launcher, NudgeOnlyUnder: "agentx"})
	shells.Nudge(id, "nudged", nil)
	waitFor(t, watcher, "nudged\r\nnudged")
}

func TestANudgeEndsAWaitOnThePersonAsTypingDoes(t *testing.T) {
	shells, dir := newShells(t)
	terminalAgent := filepath.Join(dir, "agentr")
	os.WriteFile(terminalAgent, []byte("#!/bin/sh\nsleep 0.5; printf 'needs you\\007\\n'\nwhile read line; do echo \"got $line\"; done\n"), 0o755)
	watcher := &recorder{}
	id, _, _ := shells.Attach(watcher, Request{Dir: dir, TypeOnceSettled: terminalAgent, NudgeOnlyUnder: "agentr"})
	waitForState(t, shells, id, Waiting)
	shells.Nudge(id, "nudged", nil)
	waitFor(t, watcher, "got nudged")
	waitForState(t, shells, id, Idle)
}
