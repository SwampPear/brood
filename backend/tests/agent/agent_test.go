package agent_test

import (
	. "github.com/SwampPear/brood/backend/internal/agent"

	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/terminal"
)

func TestAnAgentReadsBackAsItWasWritten(t *testing.T) {
	project := t.TempDir()
	written := Agent{Name: "triage", TerminalAgent: "claude", Instructions: "Read the tickets.\n\nWrite a summary."}
	if _, err := Write(project, written); err != nil {
		t.Fatal(err)
	}
	text, _ := os.ReadFile(filepath.Join(project, "agents", "triage.md"))
	if !strings.HasPrefix(string(text), "---\nterminalAgent: claude\n---\n\nRead the tickets.") {
		t.Errorf("wrote %q", text)
	}
	read, err := Read(project, "triage")
	if err != nil || !reflect.DeepEqual(read, written) {
		t.Errorf("read %+v, %v", read, err)
	}
}

func TestAnAgentThatNamesAModelWritesItAfterItsTerminalAgentAndOneWithoutWritesNone(t *testing.T) {
	project := t.TempDir()
	written := Agent{Name: "triage", TerminalAgent: "claude", Model: "opus", Instructions: "Read the tickets."}
	if _, err := Write(project, written); err != nil {
		t.Fatal(err)
	}
	text, _ := os.ReadFile(filepath.Join(project, "agents", "triage.md"))
	if string(text) != "---\nterminalAgent: claude\nmodel: opus\n---\n\nRead the tickets.\n" {
		t.Errorf("wrote %q", text)
	}
	if read, err := Read(project, "triage"); err != nil || !reflect.DeepEqual(read, written) {
		t.Errorf("read %+v, %v", read, err)
	}
	if read := Parse("newer", "---\nterminalAgent: claude\nmodel: one-brood-does-not-list\n---\nhi"); read.Problem != "" || read.Model != "one-brood-does-not-list" {
		t.Errorf("a model that is not listed read as %+v", read)
	}
}

func TestAFileWrittenByHandSaysWhyItCannotRun(t *testing.T) {
	cases := map[string]string{
		"no frontmatter":  "just words",
		"unknown agent":   "---\nterminalAgent: nobody\n---\nhi",
		"no instructions": "---\nterminalAgent: claude\n---\n",
		"two models":      "---\nterminalAgent: claude\nmodel: opus sonnet\n---\nhi",
		"bad interval":    "---\nterminalAgent: claude\nevery: 10s\n---\nhi",
		"short trigger":   "---\nterminalAgent: claude\ntriggers:\n  - every: 10s\n---\nhi",
		"unknown trigger": "---\nterminalAgent: claude\ntriggers:\n  - hourly: true\n---\nhi",
		"two kinds":       "---\nterminalAgent: claude\ntriggers:\n  - every: 1h\n    hourly: true\n---\nhi",
		"retired cron":    "---\nterminalAgent: claude\ntriggers:\n  - cron: 0 9 * * *\n---\nhi",
		"settings":        "---\nterminalAgent: claude\ntriggers:\n  - every: {by: 1h}\n---\nhi",
		"not yaml":        "---\nterminalAgent: [claude\n---\nhi",
	}
	for name, text := range cases {
		if Parse(name, text).Problem == "" {
			t.Errorf("%s: no problem found", name)
		}
	}
	if problem := Parse("fine", "---\nterminalAgent: claude\n---\nhi").Problem; problem != "" {
		t.Errorf("a sound file: %s", problem)
	}
}

func TestAFileThatStillNamesARootRunsInTheProjectAllTheSame(t *testing.T) {
	read := Parse("triage", "---\nactive: true\nroot: repo:brood\nterminalAgent: claude\ntriggers: []\n---\n\nRead the tickets.\n")
	if text, _ := Format(read); read.Problem != "" || text != "---\nterminalAgent: claude\n---\n\nRead the tickets.\n" {
		t.Errorf("read %+v, which writes back as %q", read, text)
	}
}

func TestAFileThatStillGivesItselfAScheduleSaysToMakeAAutomationAndWritesBackWithoutIt(t *testing.T) {
	for name, text := range map[string]string{
		"every":    "---\nactive: true\nterminalAgent: claude\nevery: 24h\n---\n\nRead the tickets.\n",
		"triggers": "---\nactive: true\nterminalAgent: claude\ntriggers:\n  - every: 24h\n  - manual\n---\n\nRead the tickets.\n",
	} {
		read := Parse("triage", text)
		if !strings.Contains(read.Problem, "make an automation") {
			t.Errorf("%s: read %+v", name, read)
		}
		if text, _ := Format(read); text != "---\nterminalAgent: claude\n---\n\nRead the tickets.\n" {
			t.Errorf("%s: wrote back %q", name, text)
		}
	}
	for name, text := range map[string]string{
		"an empty every": "---\nterminalAgent: claude\nevery: \n---\nhi",
		"no triggers":    "---\nactive: true\nterminalAgent: claude\ntriggers: []\n---\nhi",
		"only manual":    "---\nterminalAgent: claude\ntriggers:\n  - manual\n---\nhi",
	} {
		if read := Parse("by hand", text); read.Problem != "" {
			t.Errorf("%s: read %+v", name, read)
		}
	}
}

func TestWritingRefusesWhatCouldNotRunAndANameWithASlash(t *testing.T) {
	project := t.TempDir()
	if _, err := Write(project, Agent{Name: "a", TerminalAgent: "nobody", Instructions: "hi"}); err == nil {
		t.Error("an unknown agent was written")
	}
	if _, err := Write(project, Agent{Name: "a/b", TerminalAgent: "claude", Instructions: "hi"}); err == nil {
		t.Error("a name with a slash was written")
	}
	terminalAgent := "claude\nactive: true"
	if written, err := Write(project, Agent{Name: "a", TerminalAgent: terminalAgent, Instructions: "hi"}); err == nil {
		t.Errorf("an agent that is no agent was written as %+v", written)
	}
}

func TestListingSkipsWhatIsNotAnAgent(t *testing.T) {
	project := t.TempDir()
	os.MkdirAll(filepath.Join(project, "agents", "folder.md"), 0o755)
	os.WriteFile(filepath.Join(project, "agents", "notes.txt"), []byte("x"), 0o644)
	Write(project, Agent{Name: "b", TerminalAgent: "claude", Instructions: "hi"})
	Write(project, Agent{Name: "a", TerminalAgent: "codex", Instructions: "hi"})
	listed, err := List(project)
	if err != nil || len(listed) != 2 || listed[0].Name != "a" || listed[1].Name != "b" {
		t.Errorf("listed %+v, %v", listed, err)
	}
	if listed, err := List(t.TempDir()); err != nil || len(listed) != 0 {
		t.Errorf("a project with no agents listed %+v, %v", listed, err)
	}
}

type fakeShells struct {
	mutex    sync.Mutex
	launched []string
	failWith error
	runner   *Runner
}

func (fake *fakeShells) launch(_, _ string, agent Agent, _ Event) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if fake.failWith != nil {
		return fake.failWith
	}
	fake.launched = append(fake.launched, agent.Name)
	return nil
}

func (fake *fakeShells) finish(session string) bool {
	go fake.runner.Ended(session)
	return true
}

type clock struct {
	mutex sync.Mutex
	at    time.Time
}

func (clock *clock) now() time.Time {
	clock.mutex.Lock()
	defer clock.mutex.Unlock()
	return clock.at
}

func (clock *clock) pass(by time.Duration) {
	clock.mutex.Lock()
	defer clock.mutex.Unlock()
	clock.at = clock.at.Add(by)
}

func newRunner(t *testing.T, limit, idle time.Duration) (*Runner, *fakeShells, string) {
	t.Helper()
	runner, fake, project, _ := newClockedRunner(t, limit, idle)
	return runner, fake, project
}

func newClockedRunner(t *testing.T, limit, idle time.Duration) (*Runner, *fakeShells, string, *clock) {
	t.Helper()
	fake, at := &fakeShells{}, &clock{at: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	fake.runner = NewRunner(Hooks{Launch: fake.launch, Finish: fake.finish, Now: at.now}, limit, idle)
	return fake.runner, fake, t.TempDir(), at
}

func latestOf(t *testing.T, runner *Runner, project string) Run {
	t.Helper()
	runs, err := runner.Runs(project)
	if err != nil || len(runs) == 0 {
		t.Fatalf("runs %+v, %v", runs, err)
	}
	return runs[0]
}

func outcomeOf(t *testing.T, runner *Runner, project string) Outcome {
	t.Helper()
	return latestOf(t, runner, project).Outcome
}

func waitForOutcome(t *testing.T, runner *Runner, project string, want Outcome) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for outcomeOf(t, runner, project) != want {
		if time.Now().After(deadline) {
			t.Fatalf("the run never became %s", want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func startOne(t *testing.T, runner *Runner, project string) string {
	t.Helper()
	Write(project, Agent{Name: "a", TerminalAgent: "claude", Instructions: "hi"})
	run, err := runner.Run("p", project, "a", ManualEvent)
	if err != nil || run.Session == "" || run.Outcome != Running {
		t.Fatalf("run %+v, %v", run, err)
	}
	return run.Session
}

func TestARunIsLoggedUntilItsShellEnds(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, time.Hour)
	session := startOne(t, runner, project)
	if _, err := runner.Run("p", project, "a", ManualEvent); err == nil {
		t.Error("a second run started while the first was running")
	}
	runner.Exited(session, 0)
	runner.Ended(session)
	if outcome := outcomeOf(t, runner, project); outcome != Ended {
		t.Errorf("outcome %s", outcome)
	}
}

func TestATerminalAgentThatExitsWithAnErrorFailsItsRun(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, time.Hour)
	session := startOne(t, runner, project)
	runner.Exited(session, 127)
	runner.Ended(session)
	if run := latestOf(t, runner, project); run.Outcome != Failed || run.Error != "The agent exited with status 127." {
		t.Errorf("logged %+v", run)
	}
}

func TestARunPastItsTimeLimitIsEnded(t *testing.T) {
	runner, _, project := newRunner(t, 50*time.Millisecond, time.Hour)
	startOne(t, runner, project)
	waitForOutcome(t, runner, project, TimedOut)
}

func TestARunEndsOnceItsTerminalAgentSitsIdleAfterWorkingButNotWhileItWaitsOnThePerson(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, 50*time.Millisecond)
	session := startOne(t, runner, project)
	runner.StateChanged(session, terminal.Idle)
	runner.StateChanged(session, terminal.Working)
	runner.StateChanged(session, terminal.Waiting)
	time.Sleep(150 * time.Millisecond)
	if outcome := outcomeOf(t, runner, project); outcome != Running {
		t.Fatalf("a run waiting on the person became %s", outcome)
	}
	runner.StateChanged(session, terminal.Idle)
	waitForOutcome(t, runner, project, Ended)
}

func startAsking(t *testing.T, runner *Runner, project string) (string, chan string) {
	t.Helper()
	Write(project, Agent{Name: "a", TerminalAgent: "claude", Instructions: "hi"})
	asked := make(chan string, 1)
	run, err := runner.RunThen("p", project, "a", ManualEvent, Told{Asked: func(question string) { asked <- question }})
	if err != nil {
		t.Fatal(err)
	}
	return run.Session, asked
}

func TestARunWhoseTerminalAgentAsksThePersonIsNotEndedForSittingIdleUntilTheyAnswer(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, 50*time.Millisecond)
	session, asked := startAsking(t, runner, project)
	runner.StateChanged(session, terminal.Working)
	if err := runner.Ask(session, "  Drop the old table?  "); err != nil {
		t.Fatal(err)
	}
	if question := <-asked; question != "Drop the old table?" {
		t.Errorf("whoever started the run was told %q", question)
	}
	if err := runner.Ask(session, "And the new one?"); err == nil {
		t.Error("a second question was taken while the first waited")
	}
	runner.StateChanged(session, terminal.Idle)
	time.Sleep(150 * time.Millisecond)
	if outcome := outcomeOf(t, runner, project); outcome != Running {
		t.Fatalf("a run waiting on the person's answer became %s", outcome)
	}
	runner.Answered(session)
	waitForOutcome(t, runner, project, Ended)
}

func TestARunWhoseTerminalAgentAsksThePersonIsNotTimedOutUntilTheyAnswer(t *testing.T) {
	runner, _, project := newRunner(t, 50*time.Millisecond, time.Hour)
	session, _ := startAsking(t, runner, project)
	if err := runner.Ask(session, "Drop the old table?"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if outcome := outcomeOf(t, runner, project); outcome != Running {
		t.Fatalf("a run waiting on the person's answer became %s", outcome)
	}
	runner.Answered(session)
	waitForOutcome(t, runner, project, TimedOut)
}

func TestARunAnsweredGoesOnFromWhatWasLeftOfItsTimeLimit(t *testing.T) {
	runner, _, project, clock := newClockedRunner(t, 2*time.Second, time.Hour)
	session, _ := startAsking(t, runner, project)
	clock.pass(2*time.Second - 50*time.Millisecond)
	if err := runner.Ask(session, "Drop the old table?"); err != nil {
		t.Fatal(err)
	}
	runner.Answered(session)
	time.Sleep(500 * time.Millisecond)
	if outcome := outcomeOf(t, runner, project); outcome != TimedOut {
		t.Errorf("a run with 50ms of its limit left when it asked was %s half a second after its answer", outcome)
	}
}

func TestAskingIsRefusedWithNoQuestionAndForARunNobodyCanAnswerFor(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, time.Hour)
	session := startOne(t, runner, project)
	if err := runner.Ask(session, "Drop the old table?"); err == nil || !strings.Contains(err.Error(), "No automation started you") {
		t.Errorf("a run started with nobody to ask answered %v", err)
	}
	runner.Ended(session)
	asking, _ := startAsking(t, runner, project)
	if err := runner.Ask(asking, "  "); err == nil {
		t.Error("an empty question was taken")
	}
	if err := runner.Ask(asking, strings.Repeat("a", NoteLimit+1)); err == nil {
		t.Error("a question past the limit was taken")
	}
}

func TestARunLeftByAServerThatCrashedIsInterrupted(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, time.Hour)
	startOne(t, runner, project)
	restarted := NewRunner(Hooks{}, time.Hour, time.Hour)
	if outcome := outcomeOf(t, restarted, project); outcome != Interrupted {
		t.Errorf("outcome %s", outcome)
	}
}

func TestARunWhoseShellEndsAsTheServerStopsIsInterrupted(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, time.Hour)
	session := startOne(t, runner, project)
	runner.Stop()
	runner.Exited(session, 1)
	runner.Ended(session)
	if outcome := outcomeOf(t, runner, project); outcome != Interrupted {
		t.Errorf("outcome %s", outcome)
	}
}

func TestAFailedLaunchIsLoggedAndAnswered(t *testing.T) {
	runner, fake, project := newRunner(t, time.Hour, time.Hour)
	fake.failWith = errors.New("no folder")
	Write(project, Agent{Name: "a", TerminalAgent: "claude", Instructions: "hi"})
	if _, err := runner.Run("p", project, "a", ManualEvent); err == nil {
		t.Error("the failure was not answered")
	}
	if run := latestOf(t, runner, project); run.Outcome != Failed || run.Error != "no folder" {
		t.Errorf("logged %+v", run)
	}
	fake.failWith = nil
	if _, err := runner.Run("p", project, "a", ManualEvent); err != nil {
		t.Errorf("a failed launch still blocks the next: %v", err)
	}
}

func TestRenamingMovesTheFileAndItsRunsButNotWhileItRunsNorOntoANameTaken(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, time.Hour)
	session := startOne(t, runner, project)
	Write(project, Agent{Name: "b", TerminalAgent: "claude", Instructions: "hi"})
	if err := runner.Rename(project, "a", "c"); err == nil {
		t.Error("renamed an agent while it ran")
	}
	runner.Exited(session, 0)
	runner.Ended(session)
	if err := runner.Rename(project, "a", "b"); err == nil {
		t.Error("renamed onto a name taken")
	}
	if err := runner.Rename(project, "a", "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(project, "a"); err == nil {
		t.Error("the old file is still there")
	}
	if read, err := Read(project, "c"); err != nil || read.Instructions != "hi" {
		t.Errorf("read %+v, %v", read, err)
	}
	if run := latestOf(t, runner, project); run.Agent != "c" {
		t.Errorf("the run is filed under %s", run.Agent)
	}
}

func TestCreatingRefusesANameTakenSoADraftCannotOverwriteOneSaved(t *testing.T) {
	project := t.TempDir()
	if _, err := Create(project, Agent{Name: "triage", TerminalAgent: "claude", Instructions: "first"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(project, Agent{Name: "triage", TerminalAgent: "claude", Instructions: "second"}); err == nil {
		t.Error("created over a saved agent")
	}
	if read, _ := Read(project, "triage"); read.Instructions != "first" {
		t.Errorf("the saved agent now says %q", read.Instructions)
	}
}

func TestARunThatCannotBeLoggedAsEndedIsToldToFailed(t *testing.T) {
	fake := &fakeShells{}
	var told []error
	runner := NewRunner(Hooks{Launch: fake.launch, Finish: fake.finish, Failed: func(err error) { told = append(told, err) }}, time.Hour, time.Hour)
	fake.runner = runner
	project := t.TempDir()
	session := startOne(t, runner, project)
	os.Remove(filepath.Join(project, ".brood", "agents", "runs.json"))
	runner.Ended(session)
	if len(told) != 1 {
		t.Errorf("told %v", told)
	}
}

func TestARunStillHeldStartedWhenAFreshReadOfItsFileSaysSoWithNoMonotonicReading(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, time.Hour)
	startOne(t, runner, project)
	if held := latestOf(t, runner, project).StartedAt; held != held.Round(0) {
		t.Errorf("held %v", held)
	}
}

func TestADecisionIsAnAgentWithInstructionsAndNoTerminalAgent(t *testing.T) {
	project := t.TempDir()
	written := Agent{Name: "router", Type: DecisionType, Instructions: "Send bugs to fix."}
	if _, err := Write(project, written); err != nil {
		t.Fatal(err)
	}
	if read, err := Read(project, "router"); err != nil || read != written {
		t.Errorf("read %+v, %v", read, err)
	}
	for name, refused := range map[string]Agent{
		"with a terminal agent": {Name: "router", Type: DecisionType, TerminalAgent: "claude", Instructions: "Send bugs to fix."},
		"with a model":          {Name: "router", Type: DecisionType, Model: "opus", Instructions: "Send bugs to fix."},
		"with no instructions":  {Name: "router", Type: DecisionType},
		"of an unknown type":    {Name: "router", Type: "oracle", TerminalAgent: "claude", Instructions: "Send bugs to fix."},
	} {
		if _, err := Write(project, refused); err == nil {
			t.Errorf("a decision %s was written", name)
		}
	}
}
