package tests

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/automations"
)

// An automation that a new issue in a repo starts at one step, and a run by hand at another too.
const watchingNodes = "  opened: {trigger: {github: {on: issue, repo: o/r}}}\n  hand: {trigger: manual}\n  triage: {after: [opened], agent: one}\n  other: {after: [hand], agent: two}\n"

// Starts a fresh API with a handbook project open, as startAPIForRuns does, whose triggers look every moment and reach GitHub through the repo's fake gh.
func startAPIForTriggers(t *testing.T, repo *gitHubRepo) (string, string) {
	t.Helper()
	before := automations.DefaultPollEvery
	t.Cleanup(func() { automations.DefaultPollEvery = before })
	automations.DefaultPollEvery = 50 * time.Millisecond
	t.Setenv("PATH", repo.folder+string(os.PathListSeparator)+os.Getenv("PATH"))
	return startAPIForRuns(t, agents.Limits{})
}

// Writes an automation of a project whose triggers start it, with these nodes.
func writeActiveAutomation(t *testing.T, project, name, nodes string) {
	t.Helper()
	writeProjectFile(t, project, "automations/"+name+".md", "---\nactive: true\nnodes:\n"+nodes+"---\n")
}

// Waits until this is so.
func waitUntil(t *testing.T, what string, isSo func() bool) {
	t.Helper()
	deadline := time.Now().Add(patience)
	for !isSo() {
		if time.Now().After(deadline) {
			t.Fatal(what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Returns why nothing on GitHub starts a project's automation, or nothing.
func noticeOf(t *testing.T, api, project, name string) string {
	t.Helper()
	_, found := readAutomations(t, api, project)
	for _, automation := range found.Automations {
		if automation.Name == name && automation.Notice != nil {
			return *automation.Notice
		}
	}
	return ""
}

// Checks an active automation is started by its schedule when it has never run, from that trigger alone, and not again until the schedule's time has passed, and that one which is not active is not started.
func TestAScheduleStartsAnActiveAutomationOnceItIsDue(t *testing.T) {
	api, handbook := startAPIForTriggers(t, newGitHubRepo(t))
	nodes := "  tick: {trigger: {every: 1m}}\n  hand: {trigger: manual}\n"
	writeAutomation(t, handbook, "idle", nodes)
	writeActiveAutomation(t, handbook, "nightly", nodes)
	wantAutomationStarted(t, api, handbook, "nightly")
	if run := wantAutomationOver(t, api, handbook, "nightly", agents.OutcomeEnded); stepsOf(run) != "ended, skipped" || run.StartedBy != nil {
		t.Fatalf("the run is %+v, want it from its schedule alone", run)
	}
	time.Sleep(400 * time.Millisecond)
	if again, idle := runsOf(t, api, handbook, "nightly"), runsOf(t, api, handbook, "idle"); len(again) != 1 || len(idle) != 0 {
		t.Fatalf("the runs are %+v and %+v, want the active one run once and the other never", again, idle)
	}
}

// Checks an automation is listed with its steps and when the shortest of its schedules starts it next, counted from its last run by hand or by a schedule, and with no schedule when it is not active.
func TestAnAutomationIsListedWithItsStepsAndWhenItIsNextDue(t *testing.T) {
	api, handbook := startAPIForAgents(t)
	writeAgentsThatRun(t, handbook, "one")
	nodes := "  slow: {trigger: {every: 2h}}\n  tick: {trigger: {every: 1h}}\n  work: {after: [tick, slow], agent: one}\n"
	writeAutomation(t, handbook, "idle", nodes)
	writeActiveAutomation(t, handbook, "hourly", nodes)
	last := uint64(time.Now().Add(-30 * time.Minute).UnixMilli())
	log := `[{"automation":"hourly","id":"b","startedAt":%d,"endedAt":%d,"outcome":"ended","startedBy":"o/r#1","steps":[]},{"automation":"hourly","id":"a","startedAt":%d,"endedAt":%d,"outcome":"ended","startedBy":null,"steps":[]}]`
	writeProjectFile(t, handbook, ".brood/automations/run-log.json", fmt.Sprintf(log, last+1000, last+2000, last, last+1000))

	_, found := readAutomations(t, api, handbook)
	hourly, idle := found.Automations[0], found.Automations[1]
	if len(hourly.Steps) != 1 || hourly.Steps[0].Name != "work" || hourly.Steps[0].Runs != "one" {
		t.Fatalf("the steps are %+v, want work, which runs one", hourly.Steps)
	}
	wait := uint64((time.Hour - 30*time.Second).Milliseconds())
	if hourly.Schedule == nil || hourly.Schedule.NextDueAt != last+wait || hourly.Schedule.EveryMs != wait {
		t.Fatalf("the schedule is %+v, want it due at %d", hourly.Schedule, last+wait)
	}
	if idle.Schedule != nil {
		t.Fatalf("one that is not active has the schedule %+v", idle.Schedule)
	}
}

// Checks what is opened on GitHub starts an active automation from the trigger that watches for it, its first step told what was opened, that what was opened before the first poll starts nothing, and that what is opened while a run is going waits for it.
func TestWhatIsOpenedOnGitHubStartsTheBranchOfItsTrigger(t *testing.T) {
	repo := newGitHubRepo(t)
	repo.openIssue(3)
	api, handbook := startAPIForTriggers(t, repo)
	writeAgentsThatStay(t, handbook, "one", "two")
	writeActiveAutomation(t, handbook, "review", watchingNodes)
	waitUntil(t, "GitHub was never asked", func() bool {
		_, err := os.Stat(filepath.Join(repo.folder, "asked"))
		return err == nil
	})
	time.Sleep(300 * time.Millisecond)
	if runs := runsOf(t, api, handbook, "review"); len(runs) != 0 {
		t.Fatalf("the runs are %+v, want none for what was opened before the first poll", runs)
	}

	repo.openIssue(7)
	repo.openIssue(8)
	opened := "o/r#7 — https://github.com/o/r/issues/7"
	if run := wantAutomationStarted(t, api, handbook, "review"); run.StartedBy == nil || *run.StartedBy != opened {
		t.Fatalf("the run is %+v, want it started by %s", run, opened)
	}
	if told, want := handOffAs(t, handbook, "one", "triaged"), "review, step triage, after opened\n\n### What opened handed off\n\n"+opened; !strings.HasSuffix(told, want) {
		t.Fatalf("one was told %q, want it to end with %q", told, want)
	}

	waitUntil(t, "what was opened meanwhile never started a run", func() bool { return len(runsOf(t, api, handbook, "review")) == 2 })
	runs := runsOf(t, api, handbook, "review")
	if first := runs[1]; first.Outcome != agents.OutcomeEnded || stepsOf(first) != "ended, skipped, ended, skipped" || *first.Steps[0].Note != opened || !strings.Contains(*runs[0].StartedBy, "o/r#8 ") {
		t.Fatalf("the runs are %+v, want the first over from its trigger alone and the second started by #8", runs)
	}
	handOffAs(t, handbook, "one", "triaged again")
	wantAutomationOver(t, api, handbook, "review", agents.OutcomeEnded)
	time.Sleep(300 * time.Millisecond)
	if runs := runsOf(t, api, handbook, "review"); len(runs) != 2 {
		t.Fatalf("there are %d runs, want each thing opened to start one", len(runs))
	}
}

// Checks an automation says why nothing on GitHub starts it while its repo cannot be asked, without what GitHub wrote, that the pages hear of it, and that it says nothing once the repo can be asked again.
func TestAnAutomationSaysWhyNothingOnGitHubStartsIt(t *testing.T) {
	repo := newGitHubRepo(t)
	repo.refuse("echo '" + writtenByGitHub + " (HTTP 404)' >&2; exit 1")
	api, handbook := startAPIForTriggers(t, repo)
	writeAgentsThatStay(t, handbook, "one", "two")
	time.Sleep(600 * time.Millisecond)
	heard := listenForEvents(t, api)
	writeActiveAutomation(t, handbook, "review", watchingNodes)
	wantEvents(t, heard, "automations", "tree project")
	waitUntil(t, "the automation never said why it is not watched", func() bool { return noticeOf(t, api, handbook, "review") != "" })
	if notice := noticeOf(t, api, handbook, "review"); !strings.HasPrefix(notice, "o/r is not being watched. ") || !strings.Contains(notice, "no such repo") || strings.Contains(notice, writtenByGitHub) {
		t.Fatalf("the notice is %q, want it to say the repo is not watched and why, in brood's words", notice)
	}

	if err := os.Remove(filepath.Join(repo.folder, "refusal")); err != nil {
		t.Fatal(err)
	}
	wantEvents(t, heard, "automations")
	if notice := noticeOf(t, api, handbook, "review"); notice != "" {
		t.Fatalf("the notice is still %q, want none once the repo can be asked", notice)
	}
}

func TestClosingTriggersWaitsForTheirWatchToStop(t *testing.T) {
	triggers := automations.NewTriggers(nil, nil, nil)
	entered, resume := make(chan struct{}), make(chan struct{})
	first := true
	go triggers.Watch(func() string {
		if first {
			first = false
			close(entered)
			<-resume
		}
		return ""
	}, nil)
	<-entered

	closed := make(chan struct{})
	go func() {
		triggers.Close()
		close(closed)
	}()
	select {
	case <-closed:
		t.Fatal("Close returned while Watch was still running")
	case <-time.After(20 * time.Millisecond):
	}

	close(resume)
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Close did not return after Watch stopped")
	}
}
