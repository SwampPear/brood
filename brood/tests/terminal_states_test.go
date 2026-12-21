package tests

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
)

// Waits until the shell is doing this, or one of these.
func wantTerminalState(t *testing.T, api, session string, want ...terminal.State) {
	t.Helper()
	deadline := time.Now().Add(patience)
	for !slices.Contains(want, listTerminals(t, api)[session].State) {
		if time.Now().After(deadline) {
			t.Fatalf("the shell is %q, never %q", listTerminals(t, api)[session].State, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Fails if the shell is doing this at any moment of the span.
func wantNeverTerminalState(t *testing.T, api, session string, never terminal.State, span time.Duration) {
	t.Helper()
	for deadline := time.Now().Add(span); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if listTerminals(t, api)[session].State == never {
			t.Fatalf("the shell is %q", never)
		}
	}
}

// Opens a shell whose startup has printed and gone quiet, so what it writes next can count.
func openSettledTerminal(t *testing.T, api, project, session string) *terminalPage {
	t.Helper()
	page := openTerminal(t, api, project, session)
	page.typeIn("echo ready-$((1+1))")
	page.says("ready-2")
	time.Sleep(600 * time.Millisecond)
	return page
}

// Writes the startup file the plain shell reads as it opens.
func writeStartupFile(t *testing.T, home, script string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(home, ".profile"), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Starts a fresh API for shells whose user's open profile runs this line as claude.
func startAPIWithAgentLine(t *testing.T, line string) (string, string, string) {
	t.Helper()
	api, handbook, home := startAPIForShells(t)
	if code, _ := sendConfig(t, http.MethodPost, api+"/api/profiles", `{"name": "Work", "color": "#111111"}`); code != http.StatusOK {
		t.Fatalf("making a profile answered %d, want 200", code)
	}
	body := jsonOf(t, map[string]string{"claude": line})
	if code, _ := sendConfig(t, http.MethodPut, api+"/api/profiles/Work", `{"terminalAgentCommands": `+body+`}`); code != http.StatusOK {
		t.Fatalf("writing the agent's line answered %d, want 200", code)
	}
	return api, handbook, home
}

// Checks an agent's line runs once in a shell that stays when it exits, and that coming back does not run it again.
func TestAnAgentRunsOnceAndLeavesAShellBehind(t *testing.T) {
	api, handbook, _ := startAPIWithAgentLine(t, "echo launched-$((40+2))")
	first := openTerminal(t, api, handbook, "tab", "agent=claude")
	first.says("launched-42")
	if listed := listTerminals(t, api)["tab"]; listed.Agent == nil || *listed.Agent != "claude" {
		t.Fatalf("the shell is listed as %+v, want claude as its agent", listed)
	}
	first.typeIn("echo still-a-$((1+1))-shell")
	first.says("still-a-2-shell")
	again := openTerminal(t, api, handbook, "tab", "agent=claude")
	if said := again.listensFor(600 * time.Millisecond); !again.resumed || strings.Count(said, "launched-42") != 1 {
		t.Fatalf("coming back was resumed: %v and said %q, want the agent launched once", again.resumed, said)
	}
}

// Checks an agent's line is typed only once the startup files have finished printing.
func TestAnAgentsLineWaitsForTheStartupFilesToFinishPrinting(t *testing.T) {
	api, handbook, home := startAPIWithAgentLine(t, "echo launched-$((40+2))")
	writeStartupFile(t, home, "echo startup-first\nsleep 0.1\necho startup-$((1+1))-done\n")
	page := openTerminal(t, api, handbook, "tab", "agent=claude")
	said := page.says("launched-42")
	finished := strings.Index(said, "startup-2-done")
	if finished < 0 || strings.Contains(said[:finished], "launched") {
		t.Fatalf("the shell said %q, want the agent's line after the startup file's last", said)
	}
}

// Checks a shell is working while it keeps writing and idle once it stops, and that the pages are told.
func TestAShellIsWorkingWhileItKeepsWritingAndThePagesAreTold(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	page := openSettledTerminal(t, api, handbook, "tab")
	heard := listenForEvents(t, api)
	page.typeIn("while :; do echo spinning; sleep 0.1; done")
	wantTerminalState(t, api, "tab", terminal.StateWorking)
	select {
	case event := <-heard:
		if event.Type != events.KindTerminals {
			t.Fatalf("the page heard %+v, want terminals", event)
		}
	case <-time.After(patience):
		t.Fatal("the page never heard the shells changed")
	}
	page.send("\x03")
	wantTerminalState(t, api, "tab", terminal.StateIdle)
}

// Checks what a shell prints as it starts is not work.
func TestWhatAShellPrintsAsItStartsIsNotWork(t *testing.T) {
	api, handbook, home := startAPIForShells(t)
	writeStartupFile(t, home, "for i in 1 2 3 4 5 6 7 8; do echo starting; sleep 0.05; done\n")
	page := openTerminal(t, api, handbook, "tab")
	wantNeverTerminalState(t, api, "tab", terminal.StateWorking, 800*time.Millisecond)
	page.says("starting")
}

// Checks a shell that rings waits on the person until they type, and that what their terminal sends by itself is not typing.
func TestAShellThatRingsWaitsOnThePersonUntilTheyType(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	page := openSettledTerminal(t, api, handbook, "tab")
	page.typeIn(`sleep 0.5; printf 'needs you\007\n'`)
	wantTerminalState(t, api, "tab", terminal.StateWaiting)
	page.send("\x1b[I\x1b[O")
	time.Sleep(400 * time.Millisecond)
	wantTerminalState(t, api, "tab", terminal.StateWaiting)
	page.typeIn("")
	wantTerminalState(t, api, "tab", terminal.StateIdle)
}

// Checks a bell that answers a key is not a call, as a shell rings on a completion that found nothing.
func TestABellAnsweringAKeyIsNotACall(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	page := openSettledTerminal(t, api, handbook, "tab")
	page.typeIn(`printf 'no match\007\n'`)
	wantNeverTerminalState(t, api, "tab", terminal.StateWaiting, 600*time.Millisecond)
}

// Checks a notification calls the person, and a progress report or a title, which end in a bell too, does not.
func TestANotificationIsACallAndAReportIsNot(t *testing.T) {
	api, handbook, _ := startAPIForShells(t)
	page := openSettledTerminal(t, api, handbook, "tab")
	page.typeIn(`sleep 0.5; printf '\033]9;4;1;50\007\033]0;a title\007\033]777;other\033\\'`)
	wantNeverTerminalState(t, api, "tab", terminal.StateWaiting, 1200*time.Millisecond)
	page.typeIn(`sleep 0.5; printf '\033]9;the build is done\033\\'`)
	wantTerminalState(t, api, "tab", terminal.StateWaiting)
	page.typeIn(`sleep 0.5; printf '\033]777;notify;brood;done\007'`)
	wantTerminalState(t, api, "tab", terminal.StateIdle, terminal.StateWorking)
	wantTerminalState(t, api, "tab", terminal.StateWaiting)
}
