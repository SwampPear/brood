package automation_test

import (
	. "github.com/SwampPear/brood/backend/internal/automation"

	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newBenchRunner(b *testing.B) (*Runner, *fakeShells, string, *clock) {
	b.Helper()
	fake, at := &fakeShells{}, &clock{at: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	fake.runner = NewRunner(Hooks{Launch: fake.launch, Finish: fake.finish, Now: at.now}, time.Hour, time.Hour)
	return fake.runner, fake, b.TempDir(), at
}

func BenchmarkCheckingTheClockAcross200ActiveAutomations(b *testing.B) {
	runner, fake, project, at := newBenchRunner(b)
	for index := range 200 {
		hourly := Automation{Name: fmt.Sprintf("hourly %03d", index), Active: true, TerminalAgent: "claude", Triggers: []Trigger{{Kind: EveryKind, Config: "1h"}}, Instructions: "hi"}
		if _, err := Write(project, hourly); err != nil {
			b.Fatal(err)
		}
	}
	watch := runner.WatchOf(func() (string, string, bool) { return "p", project, true }, func(err error) { b.Error(err) })
	CheckClock(watch, at.now())
	runs, err := runner.Runs(project)
	if err != nil || len(runs) != 200 {
		b.Fatalf("the first check started %d runs, %v", len(runs), err)
	}
	for _, run := range runs {
		runner.Ended(run.Session)
	}
	at.pass(time.Minute)
	b.ResetTimer()
	for range b.N {
		CheckClock(watch, at.now())
	}
	b.StopTimer()
	if len(fake.launched) != 200 {
		b.Errorf("launched %d runs: a check started automations not due", len(fake.launched))
	}
}

func BenchmarkAPlainRunFromStartToEndWithItsLogAt200Runs(b *testing.B) {
	runner, _, project, at := newBenchRunner(b)
	if _, err := Write(project, Automation{Name: "a", TerminalAgent: "claude", Instructions: "hi"}); err != nil {
		b.Fatal(err)
	}
	earlier := []Run{}
	for index := range 200 {
		started := at.now().Add(-time.Duration(index+1) * time.Hour)
		ended := started.Add(time.Minute)
		earlier = append(earlier, Run{Automation: "earlier", Session: fmt.Sprintf("automation-earlier-%d", index), Event: ManualEvent, TerminalAgent: "claude", StartedAt: started, EndedAt: &ended, Outcome: Ended, Note: "done"})
	}
	file := filepath.Join(project, ".brood", "automations", "runs.json")
	body, err := json.Marshal(earlier)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(file), 0o755)
	}
	if err == nil {
		err = os.WriteFile(file, body, 0o644)
	}
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for range b.N {
		run, err := runner.Run("p", project, "a", ManualEvent)
		if err != nil {
			b.Fatal(err)
		}
		runner.Exited(run.Session, 0)
		runner.Ended(run.Session)
		b.StopTimer()
		runs, err := runner.Runs(project)
		if err != nil || len(runs) != 200 || runs[0].Session != run.Session || runs[0].Outcome != Ended {
			b.Fatalf("the log holds %d runs, newest first %+v, %v", len(runs), runs, err)
		}
		b.StartTimer()
	}
}
