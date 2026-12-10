package automation_test

import (
	. "github.com/SwampPear/brood/backend/internal/automation"

	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/terminal"
)

func TestAnAutomationReadsBackAsItWasWritten(t *testing.T) {
	project := t.TempDir()
	written := Automation{Name: "triage", Active: true, Agent: "claude", Every: "24h", Instructions: "Read the tickets.\n\nWrite a summary."}
	if _, err := Write(project, written); err != nil {
		t.Fatal(err)
	}
	text, _ := os.ReadFile(filepath.Join(project, "automations", "triage.md"))
	if !strings.HasPrefix(string(text), "---\nactive: true\nagent: claude\nevery: 24h\n---\n\nRead the tickets.") {
		t.Errorf("wrote %q", text)
	}
	read, err := Read(project, "triage")
	if err != nil || read != written {
		t.Errorf("read %+v, %v", read, err)
	}
}

func TestAFileWrittenByHandSaysWhyItCannotRun(t *testing.T) {
	cases := map[string]string{
		"no frontmatter":  "just words",
		"unknown agent":   "---\nagent: nobody\n---\nhi",
		"no instructions": "---\nagent: claude\n---\n",
		"bad interval":    "---\nagent: claude\nevery: 10s\n---\nhi",
	}
	for name, text := range cases {
		if Parse(name, text).Problem == "" {
			t.Errorf("%s: no problem found", name)
		}
	}
	if problem := Parse("fine", "---\nagent: claude\nevery: 30m\n---\nhi").Problem; problem != "" {
		t.Errorf("a sound file: %s", problem)
	}
}

func TestAFileThatStillNamesARootRunsInTheProjectAllTheSame(t *testing.T) {
	read := Parse("triage", "---\nactive: true\nroot: repo:brood\nagent: claude\nevery: 24h\n---\n\nRead the tickets.\n")
	if read.Problem != "" || Format(read) != "---\nactive: true\nagent: claude\nevery: 24h\n---\n\nRead the tickets.\n" {
		t.Errorf("read %+v, which writes back as %q", read, Format(read))
	}
}

func TestWritingRefusesWhatCouldNotRunAndANameWithASlash(t *testing.T) {
	project := t.TempDir()
	if _, err := Write(project, Automation{Name: "a", Agent: "nobody", Instructions: "hi"}); err == nil {
		t.Error("an unknown agent was written")
	}
	if _, err := Write(project, Automation{Name: "a/b", Agent: "claude", Instructions: "hi"}); err == nil {
		t.Error("a name with a slash was written")
	}
	if _, err := Write(project, Automation{Name: "a", Agent: "claude", Every: "24h\nactive: true", Instructions: "hi"}); err == nil {
		t.Error("an every that writes another line of frontmatter was written")
	}
}

func TestListingSkipsWhatIsNotAnAutomation(t *testing.T) {
	project := t.TempDir()
	os.MkdirAll(filepath.Join(project, "automations", "folder.md"), 0o755)
	os.WriteFile(filepath.Join(project, "automations", "notes.txt"), []byte("x"), 0o644)
	Write(project, Automation{Name: "b", Agent: "claude", Instructions: "hi"})
	Write(project, Automation{Name: "a", Agent: "codex", Instructions: "hi"})
	listed, err := List(project)
	if err != nil || len(listed) != 2 || listed[0].Name != "a" || listed[1].Name != "b" {
		t.Errorf("listed %+v, %v", listed, err)
	}
	if listed, err := List(t.TempDir()); err != nil || len(listed) != 0 {
		t.Errorf("a project with no automations listed %+v, %v", listed, err)
	}
}

type fakeShells struct {
	mutex    sync.Mutex
	launched []string
	failWith error
	runner   *Runner
}

func (fake *fakeShells) launch(_, _ string, automation Automation) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if fake.failWith != nil {
		return fake.failWith
	}
	fake.launched = append(fake.launched, automation.Name)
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
	Write(project, Automation{Name: "a", Agent: "claude", Instructions: "hi"})
	run, err := runner.Run("p", project, "a", Manual)
	if err != nil || run.Session == "" || run.Outcome != Running {
		t.Fatalf("run %+v, %v", run, err)
	}
	return run.Session
}

func TestARunIsLoggedUntilItsShellEnds(t *testing.T) {
	runner, _, project := newRunner(t, time.Hour, time.Hour)
	session := startOne(t, runner, project)
	if _, err := runner.Run("p", project, "a", Manual); err == nil {
		t.Error("a second run started while the first was running")
	}
	runner.Exited(session, 0)
	runner.Ended(session)
	if outcome := outcomeOf(t, runner, project); outcome != Ended {
		t.Errorf("outcome %s", outcome)
	}
}

func TestAnAgentThatExitsWithAnErrorFailsItsRun(t *testing.T) {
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

func TestARunEndsOnceItsAgentSitsIdleAfterWorkingButNotWhileItWaitsOnThePerson(t *testing.T) {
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
	Write(project, Automation{Name: "a", Agent: "claude", Instructions: "hi"})
	if _, err := runner.Run("p", project, "a", Manual); err == nil {
		t.Error("the failure was not answered")
	}
	if run := latestOf(t, runner, project); run.Outcome != Failed || run.Error != "no folder" {
		t.Errorf("logged %+v", run)
	}
	fake.failWith = nil
	if _, err := runner.Run("p", project, "a", Manual); err != nil {
		t.Errorf("a failed launch still blocks the next: %v", err)
	}
}

func TestOnlyActiveScheduledAutomationsRunWhenDue(t *testing.T) {
	runner, fake, project, at := newClockedRunner(t, time.Hour, time.Hour)
	Write(project, Automation{Name: "due", Active: true, Agent: "claude", Every: "1h", Instructions: "hi"})
	Write(project, Automation{Name: "inactive", Agent: "claude", Every: "1h", Instructions: "hi"})
	Write(project, Automation{Name: "manual", Active: true, Agent: "claude", Instructions: "hi"})
	if err := runner.RunDue("p", project); err != nil {
		t.Fatal(err)
	}
	runner.Ended(latestOf(t, runner, project).Session)
	at.pass(59 * time.Minute)
	runner.RunDue("p", project)
	if len(fake.launched) != 1 || fake.launched[0] != "due" {
		t.Errorf("launched %v before the hour was up", fake.launched)
	}
}

func TestAScheduledRunStartsOnTheCheckNearestItsTime(t *testing.T) {
	runner, fake, project, at := newClockedRunner(t, time.Hour, time.Hour)
	Write(project, Automation{Name: "due", Active: true, Agent: "claude", Every: "1h", Instructions: "hi"})
	runner.RunDue("p", project)
	runner.Ended(latestOf(t, runner, project).Session)
	at.pass(time.Hour - time.Second)
	runner.RunDue("p", project)
	if len(fake.launched) != 2 {
		t.Errorf("launched %v: the second run waited a further check", fake.launched)
	}
}
