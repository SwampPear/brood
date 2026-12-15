package automation_test

import (
	. "github.com/SwampPear/brood/backend/internal/automation"

	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/connector"
)

// fakeConnector has seen so many things, and its cursor is how many had been seen.
type fakeConnector struct {
	seen []string
	down bool
	// polling is called while a poll is out.
	polling func()
}

func (*fakeConnector) ID() string                                    { return "fake" }
func (*fakeConnector) Title() string                                 { return "Fake" }
func (*fakeConnector) Check(context.Context, string) (string, error) { return "tester", nil }
func (*fakeConnector) CheckTrigger(any) error                        { return nil }
func (fake *fakeConnector) sees(things ...string)                    { fake.seen = append(fake.seen, things...) }
func (fake *fakeConnector) Poll(_ context.Context, _ string, _ any, cursor string) ([]agent.Event, string, error) {
	if fake.polling != nil {
		fake.polling()
	}
	if fake.down {
		return nil, "", errors.New("fake is down")
	}
	events := []agent.Event{}
	if cursor != "" {
		from, _ := strconv.Atoi(cursor)
		for _, thing := range fake.seen[from:] {
			events = append(events, agent.Event{Kind: "fake", Subject: thing})
		}
	}
	return events, strconv.Itoa(len(fake.seen)), nil
}

type polling struct {
	t       *testing.T
	fake    *fakeConnector
	runner  *Runner
	shells  *fakeShells
	project string
	at      *clock
	cursors Cursors
	failed  []string
	// pollEvery is none unless a test sets it, so that each check polls.
	pollEvery time.Duration
}

func (one *polling) check() {
	watch := one.runner.WatchOf(func() (string, string, bool) { return "p", one.project, true }, func(err error) { one.failed = append(one.failed, err.Error()) })
	one.cursors = CheckConnectors(one.t.Context(), watch, one.pollEvery, one.cursors)
}

// end has the shell of the latest run's step exit.
func (one *polling) end() {
	latest := one.shells.launched[len(one.shells.launched)-1]
	one.shells.runner.Exited(latest.session, 0)
	one.shells.runner.Ended(latest.session)
}

// subjects is what started each run, oldest first.
func (one *polling) subjects() []string {
	runs, err := one.runner.Runs(one.project)
	if err != nil {
		one.t.Fatal(err)
	}
	subjects := []string{}
	for _, run := range slices.Backward(runs) {
		subjects = append(subjects, run.Event.Subject)
	}
	return subjects
}

func onFake(name string, config any) Automation {
	return Automation{Name: name, Active: true, Nodes: []Node{{Name: "seen", Trigger: &Trigger{Kind: "fake", Config: config}}, step(name, "seen")}}
}

func newPolling(t *testing.T) *polling {
	t.Helper()
	fake := &fakeConnector{}
	connector.Open(t.TempDir(), nil, fake)
	t.Cleanup(func() { connector.Open("", nil) })
	if _, err := connector.Connect(t.Context(), "fake", "fake-token"); err != nil {
		t.Fatal(err)
	}
	runner, shells, project, at := newClockedRunner(t)
	return &polling{t: t, fake: fake, runner: runner, shells: shells, project: project, at: at}
}

func TestAConnectorTriggerStartsOnceOnEachThingThatCameSinceItsFirstPollAndHandsItToTheFirstStep(t *testing.T) {
	one := newPolling(t)
	write(t, one.project, onFake("review", "a"))
	one.fake.sees("history")
	one.check()
	if names := one.shells.names(); len(names) != 0 {
		t.Fatalf("the first poll launched %v", names)
	}
	one.fake.sees("#1 new", "#2 newer")
	one.check()
	run := latestOf(t, one.runner, one.project)
	if run.Event.Kind != "fake" || run.Event.Subject != "#1 new" {
		t.Errorf("the run was started by %+v", run.Event)
	}
	if told := one.shells.launched[0].event.Handoffs; !slices.Equal(told, []agent.Handoff{{Step: "seen", Note: "#1 new"}}) {
		t.Errorf("the step was handed %+v", told)
	}
	one.end()
	one.check()
	one.end()
	one.check()
	if subjects := one.subjects(); !slices.Equal(subjects, []string{"#1 new", "#2 newer"}) || len(one.failed) != 0 {
		t.Errorf("runs were started by %v, failed %v", subjects, one.failed)
	}
}

func TestWhatCameWhilePollsFailedStartsARunOnceOneWorks(t *testing.T) {
	one := newPolling(t)
	write(t, one.project, onFake("review", "a"))
	one.check()
	one.fake.sees("#1 new")
	one.fake.down = true
	one.check()
	one.check()
	if !slices.Equal(one.failed, []string{"fake is down", "fake is down"}) || len(one.shells.names()) != 0 {
		t.Errorf("failed %v, launched %v", one.failed, one.shells.names())
	}
	one.fake.down = false
	one.check()
	if run := latestOf(t, one.runner, one.project); run.Event.Subject != "#1 new" {
		t.Errorf("the run was started by %+v", run.Event)
	}
}

func TestATriggerArmedAgainOrPointedElsewhereStartsFromAFreshFirstPoll(t *testing.T) {
	one := newPolling(t)
	write(t, one.project, onFake("review", "a"))
	one.check()
	one.fake.sees("#1 while pointed elsewhere")
	write(t, one.project, onFake("review", "b"))
	one.check()
	if err := connector.Disconnect("fake"); err != nil {
		t.Fatal(err)
	}
	one.fake.sees("#2 while disconnected")
	one.check()
	if _, err := connector.Connect(t.Context(), "fake", "fake-token"); err != nil {
		t.Fatal(err)
	}
	one.check()
	if names := one.shells.names(); len(names) != 0 || len(one.failed) != 0 {
		t.Errorf("launched %v, failed %v", names, one.failed)
	}
}

func TestWhatComesWhileAnAutomationRunsStartsItsOwnRunOnceThatOneEnds(t *testing.T) {
	one := newPolling(t)
	write(t, one.project, onFake("review", "a"))
	one.check()
	one.fake.sees("#1")
	one.check()
	one.fake.sees("#2")
	one.check()
	if subjects := one.subjects(); !slices.Equal(subjects, []string{"#1"}) {
		t.Errorf("while the first ran, runs were started by %v", subjects)
	}
	one.end()
	one.check()
	one.end()
	one.check()
	if subjects := one.subjects(); !slices.Equal(subjects, []string{"#1", "#2"}) || len(one.failed) != 0 {
		t.Errorf("runs were started by %v, failed %v", subjects, one.failed)
	}
}

func TestWhatCouldNotStartARunIsTriedAgain(t *testing.T) {
	one := newPolling(t)
	write(t, one.project, onFake("review", "a"))
	one.check()
	// A folder nothing can be written in refuses the run, which is logged there before it starts.
	blocked := filepath.Join(one.project, ".brood")
	if err := os.Mkdir(blocked, 0o500); err != nil {
		t.Fatal(err)
	}
	one.fake.sees("#1")
	one.check()
	if len(one.subjects()) != 0 || len(one.failed) != 1 {
		t.Errorf("with nowhere to log it, runs were started by %v, failed %v", one.subjects(), one.failed)
	}
	if err := os.Chmod(blocked, 0o700); err != nil {
		t.Fatal(err)
	}
	one.check()
	if subjects := one.subjects(); !slices.Equal(subjects, []string{"#1"}) {
		t.Errorf("runs were started by %v, failed %v", subjects, one.failed)
	}
}

func TestTwoTriggersOfOneAutomationFiringAtOnceEachStartARun(t *testing.T) {
	one := newPolling(t)
	both := onFake("review", "a")
	both.Nodes = append(both.Nodes, Node{Name: "other", Trigger: &Trigger{Kind: "fake", Config: "b"}})
	write(t, one.project, both)
	one.check()
	one.fake.sees("#1")
	one.check()
	one.end()
	one.check()
	if subjects := one.subjects(); !slices.Equal(subjects, []string{"#1", "#1"}) || len(one.failed) != 0 {
		t.Errorf("runs were started by %v, failed %v", subjects, one.failed)
	}
}

func TestAConnectorTriggerIsWrittenAndReadBackAndIsNoProblemOnceItsConnectorIsNotConnected(t *testing.T) {
	one := newPolling(t)
	written := onFake("review", map[string]any{"repo": "o/r", "on": "pull_request"})
	write(t, one.project, written)
	read, err := Read(one.project, "review")
	if err != nil || read.Problem != "" {
		t.Fatalf("read %+v, %v", read, err)
	}
	if config := read.Nodes[0].Trigger.Config.(map[string]any); config["repo"] != "o/r" || config["on"] != "pull_request" {
		t.Errorf("read back as %v", config)
	}
	byHand := Parse("by hand", "---\nnodes:\n  seen: { trigger: { fake: { repo: o/r, on: pull_request } } }\n---\n")
	if config := byHand.Nodes[0].Trigger.Config.(map[string]any); byHand.Problem != "" || config["on"] != "pull_request" {
		t.Errorf("a file written by hand read as %v, %q", config, byHand.Problem)
	}
	if err := connector.Disconnect("fake"); err != nil {
		t.Fatal(err)
	}
	if read, _ := Read(one.project, "review"); read.Problem != "" || !strings.Contains(NoticeOf(read), "Fake is not connected") {
		t.Errorf("its problem is %q, its notice %q", read.Problem, NoticeOf(read))
	}
}

func TestAnAutomationWhoseConnectorIsNotConnectedSavesRunsByHandAndFiresItsOtherTriggers(t *testing.T) {
	one := newPolling(t)
	if err := connector.Disconnect("fake"); err != nil {
		t.Fatal(err)
	}
	both := onFake("review", "a")
	both.Nodes = append(both.Nodes, Node{Name: "hourly", Trigger: &Trigger{Kind: "every", Config: "1h"}}, step("tidy", "hourly"))
	both.Active = false
	write(t, one.project, both)
	both.Active = true
	write(t, one.project, both)
	one.check()
	watch := watchOf(t, one.runner, one.project)
	CheckClock(watch, watch.Now())
	if names := one.shells.names(); !slices.Equal(names, []string{"tidy"}) {
		t.Fatalf("the clock launched %v", names)
	}
	one.end()
	if _, err := one.runner.Run("p", one.project, "review", agent.ManualEvent, nil); err != nil {
		t.Errorf("running it by hand answered %v", err)
	}
	if len(one.failed) != 0 {
		t.Errorf("failed %v", one.failed)
	}
}

func TestAFailedPollIsTheNoticeOfEachActiveAutomationItHoldsUpUntilOneWorks(t *testing.T) {
	one := newPolling(t)
	failing := onFake("review", "a")
	write(t, one.project, failing)
	one.fake.down = true
	one.check()
	if notice := NoticeOf(failing); notice != `The trigger "seen": fake is down` {
		t.Errorf("its notice is %q", notice)
	}
	off := failing
	off.Active = false
	if notices := NoticeOf(off) + NoticeOf(onFake("other", "b")); notices != "" {
		t.Errorf("one switched off or on something else has the notice %q", notices)
	}
	one.fake.down = false
	one.check()
	if notice := NoticeOf(failing); notice != "" {
		t.Errorf("once a poll worked its notice is %q", notice)
	}
}

func TestATriggerJustArmedIsPolledAtTheNextCheckWhileOnePolledWaitsItsTurn(t *testing.T) {
	one := newPolling(t)
	one.pollEvery = time.Hour
	write(t, one.project, onFake("review", "a"))
	one.check()
	write(t, one.project, onFake("other", "b"))
	one.fake.sees("#1")
	one.check()
	if len(one.shells.names()) != 0 || len(one.cursors) != 2 {
		t.Errorf("launched %v, with %d places", one.shells.names(), len(one.cursors))
	}
	one.at.pass(time.Hour)
	one.check()
	if subjects := one.subjects(); !slices.Equal(subjects, []string{"#1"}) {
		t.Errorf("runs were started by %v, where only the trigger armed before #1 saw it", subjects)
	}
}

func TestWhatWaitsIsKeptThroughARenameOfItsAutomationAndItsTriggerAndWhileItsFileIsBroken(t *testing.T) {
	one := newPolling(t)
	write(t, one.project, onFake("review", "a"))
	one.check()
	one.fake.sees("#1", "#2", "#3", "#4")
	one.check()
	one.end()
	if err := one.runner.Rename(one.project, "review", "renamed"); err != nil {
		t.Fatal(err)
	}
	one.check()
	one.end()
	renamed := onFake("renamed", "a")
	renamed.Nodes[0].Name, renamed.Nodes[1].After = "came", []string{"came"}
	renamed.Nodes[1].Agent = "review"
	write(t, one.project, renamed)
	one.check()
	one.end()
	file := filepath.Join(one.project, "automations", "renamed.md")
	sound, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"", string(sound)} {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		one.check()
	}
	if subjects := one.subjects(); !slices.Equal(subjects, []string{"#1", "#2", "#3", "#4"}) || len(one.failed) != 0 {
		t.Errorf("runs were started by %v, failed %v", subjects, one.failed)
	}
}

func TestWhatComesWhileTheAgentIsBusyElsewhereWaitsForIt(t *testing.T) {
	one := newPolling(t)
	first, second := onFake("first", "a"), onFake("second", "b")
	first.Nodes[1], second.Nodes[1] = step("review", "seen"), step("review", "seen")
	write(t, one.project, first)
	write(t, one.project, second)
	one.check()
	one.fake.sees("#1")
	one.check()
	if subjects := one.subjects(); len(subjects) != 1 {
		t.Errorf("with one agent between them, runs were started by %v", subjects)
	}
	one.end()
	one.check()
	one.end()
	runs, err := one.runner.Runs(one.project)
	if err != nil || len(runs) != 2 || runs[0].Outcome != agent.Ended || runs[1].Outcome != agent.Ended || runs[0].Automation == runs[1].Automation || len(one.failed) != 0 {
		t.Errorf("the runs are %+v, %v, failed %v", runs, err, one.failed)
	}
}

func TestNothingStartsOnceItsTriggerIsSwitchedOffOrDisconnectedWhileAPollIsOut(t *testing.T) {
	for name, stop := range map[string]func(one *polling){
		"switched off": func(one *polling) {
			off := onFake("review", "a")
			off.Active = false
			write(one.t, one.project, off)
		},
		"disconnected": func(one *polling) {
			if err := connector.Disconnect("fake"); err != nil {
				one.t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			one := newPolling(t)
			write(t, one.project, onFake("review", "a"))
			one.check()
			one.fake.sees("#1")
			one.fake.polling = func() { stop(one) }
			one.check()
			if names := one.shells.names(); len(names) != 0 || len(one.cursors) != 0 {
				t.Errorf("launched %v, with %d places", names, len(one.cursors))
			}
		})
	}
}

func TestWhatWaitsStartsThoughPollsFail(t *testing.T) {
	one := newPolling(t)
	write(t, one.project, onFake("review", "a"))
	one.check()
	one.fake.sees("#1", "#2")
	one.check()
	one.fake.down = true
	one.end()
	one.check()
	if subjects := one.subjects(); !slices.Equal(subjects, []string{"#1", "#2"}) {
		t.Errorf("runs were started by %v", subjects)
	}
}

func TestAScheduleIsMeasuredPastTheRunsAConnectorStartedHoweverMany(t *testing.T) {
	one := newPolling(t)
	both := onFake("review", "a")
	both.Nodes = append(both.Nodes, Node{Name: "daily", Trigger: &Trigger{Kind: "every", Config: "24h"}}, step("tidy", "daily"))
	write(t, one.project, both)
	watch := watchOf(t, one.runner, one.project)
	CheckClock(watch, one.at.now())
	one.end()
	one.check()
	one.at.pass(23 * time.Hour)
	for number := range 205 {
		one.fake.sees(strconv.Itoa(number))
		one.check()
		one.end()
	}
	CheckClock(watch, one.at.now())
	if names := one.shells.names(); len(names) != 206 || slices.Contains(names[1:], "tidy") {
		t.Fatalf("before a day was out, launched %d, the last %s", len(names), names[len(names)-1])
	}
	one.at.pass(time.Hour)
	CheckClock(watch, one.at.now())
	if names := one.shells.names(); names[len(names)-1] != "tidy" {
		t.Errorf("after a day, the last launched was %s", names[len(names)-1])
	}
}

func TestWhatCameWhileAnotherProjectWasOpenStartsNothingThoughThatOneHasABrokenAutomationOfTheName(t *testing.T) {
	one := newPolling(t)
	write(t, one.project, onFake("review", "a"))
	one.check()
	home, other := one.project, t.TempDir()
	if err := os.MkdirAll(filepath.Join(other, "automations"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "automations", "review.md"), []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	one.project = other
	one.check()
	one.fake.sees("#1")
	one.project = home
	one.check()
	if names := one.shells.names(); len(names) != 0 {
		t.Errorf("launched %v", names)
	}
}

func TestABrokenAutomationSwitchedOffInItsFileLosesItsPlace(t *testing.T) {
	one := newPolling(t)
	write(t, one.project, onFake("review", "a"))
	one.check()
	off := "---\nactive: false\nnodes:\n  seen: {trigger: {fake: a}}\n  agent: {after: [nowhere], agent: review}\n---\n"
	if err := os.WriteFile(filepath.Join(one.project, "automations", "review.md"), []byte(off), 0o600); err != nil {
		t.Fatal(err)
	}
	one.check()
	one.fake.sees("#1")
	write(t, one.project, onFake("review", "a"))
	one.check()
	if names := one.shells.names(); len(names) != 0 {
		t.Errorf("launched %v", names)
	}
}

func TestAScheduleComeDueGoesBeforeWhatWaits(t *testing.T) {
	one := newPolling(t)
	both := onFake("review", "a")
	both.Nodes = append(both.Nodes, Node{Name: "hourly", Trigger: &Trigger{Kind: "every", Config: "1h"}}, step("tidy", "hourly"))
	write(t, one.project, both)
	watch := watchOf(t, one.runner, one.project)
	CheckClock(watch, one.at.now())
	one.end()
	one.check()
	one.fake.sees("#1", "#2")
	one.check()
	one.at.pass(time.Hour)
	one.end()
	one.check()
	CheckClock(watch, one.at.now())
	one.end()
	one.check()
	if names := one.shells.names(); !slices.Equal(names, []string{"tidy", "review", "tidy", "review"}) {
		t.Errorf("launched %v", names)
	}
}
