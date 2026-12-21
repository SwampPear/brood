package automations

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/github"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// How often GitHub is asked what was opened, by the triggers watched from now on.
var DefaultPollEvery = time.Minute

// How often the automations are looked over between polls, so a trigger just written is polled, and what waits is started, soon after it can be.
const lookEvery = 5 * time.Second

// How early a schedule may start, so one written for each day does not drift later by the moments each start takes.
const slack = 30 * time.Second

// A schedule whose time has come.
type due struct {
	automation string
	fired      Firing
}

// Starts the open project's active automations, by their schedules and on what is opened on GitHub.
type Triggers struct {
	gitHub *github.GitHub
	runner *Runner
	events *events.Feed
	lock   sync.Mutex
	places map[watched]*place // in memory alone, so what is opened while brood is off starts nothing
	stop   chan struct{}      // closed once brood is stopping
	ended  chan struct{}      // closed once the watch has stopped
}

// Returns triggers that watch nothing yet, which ask GitHub what was opened, start runs with the runner, and tell the events when a repo can no longer be watched, or can again.
func NewTriggers(gitHub *github.GitHub, runner *Runner, feed *events.Feed) *Triggers {
	return &Triggers{gitHub: gitHub, runner: runner, events: feed, places: map[watched]*place{}, stop: make(chan struct{}), ended: make(chan struct{})}
}

// Starts what is due, then polls and starts what was opened, again and again until the triggers are closed. Schedules go first, so steady news does not keep one waiting. The open project is the one whose folder openProject returns, or none when it returns nothing, and each step's agent is started by startAgent.
func (t *Triggers) Watch(openProject func() string, startAgent StartAgent) {
	defer close(t.ended)

	pollEvery := DefaultPollEvery
	lastFailure := ""
	for {
		// start what is due, and ask GitHub
		err := t.startDue(openProject(), startAgent)
		if polled := t.poll(pollEvery, openProject); err == nil {
			err = polled
		}

		// say so once when that fails, and start what was opened when it does not
		said := ""
		if err != nil {
			said = err.Error()
		}
		if said != lastFailure && said != "" {
			fmt.Fprintf(os.Stderr, "brood: the automations' triggers did not all work: %s\n", said)
		}
		lastFailure = said
		if lastFailure == "" {
			t.startWaiting(startAgent)
		}

		select {
		case <-time.After(min(pollEvery, lookEvery)):
		case <-t.stop:
			return
		}
	}
}

// Ends the watch and waits for it to stop.
func (t *Triggers) Close() {
	close(t.stop)
	<-t.ended
}

// Starts each automation of a project whose schedule is due. One running already is passed over, and is due still at the next look.
func (t *Triggers) startDue(projectFolder string, startAgent StartAgent) error {
	if projectFolder == "" {
		return nil
	}
	automations, err := ReadAll(projectFolder)
	if err != nil {
		return err
	}
	runs, err := t.runner.Runs(projectFolder)
	if err != nil {
		return err
	}
	for _, one := range dueIn(automations, runs, now()) {
		if _, err := t.runner.Run(projectFolder, one.automation, &one.fired, startAgent); err != nil && failure.KindOf(err) != failure.KindTaken {
			return err
		}
	}

	return nil
}

// Returns the schedules whose time has come, counted from the last run nothing on GitHub and no other automation started, so steady news does not put one off for good. One that has never run is due, and any number of times missed is one.
func dueIn(automations []Automation, runs []Run, at uint64) []due {
	found := []due{}
	for _, armed := range triggersIn(automations) {
		if armed.trigger.Kind != TriggerEvery {
			continue
		}
		isDue := true
		for _, run := range runs {
			if run.Automation == armed.automation && run.StartedBy == nil {
				wait := max(armed.trigger.Every-slack, 0).Milliseconds()
				isDue = at >= run.StartedAt+uint64(wait)
				break
			}
		}
		if isDue {
			found = append(found, due{automation: armed.automation, fired: Firing{Trigger: armed.node}})
		}
	}

	return found
}

// Starts a run on the first thing that waits for each trigger. One whose automation or first agent is running already goes on waiting; any other refusal lets it go, since the same would come of every try.
func (t *Triggers) startWaiting(startAgent StartAgent) {
	for _, trigger := range t.watchedInOrder() {
		number, waits := t.firstWaiting(trigger)
		if !waits {
			continue
		}
		opened := subjectOf(trigger, number)
		_, err := t.runner.Run(trigger.project, trigger.automation, &Firing{Trigger: trigger.node, Subject: &opened, StartedBy: &opened}, startAgent)
		if err != nil && failure.KindOf(err) == failure.KindTaken {
			continue
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "brood: %s was not started on %s: %v\n", trigger.automation, opened, err)
		}
		t.change(func() {
			if place, armed := t.places[trigger]; armed && len(place.waiting) > 0 {
				place.waiting = place.waiting[1:]
			}
		})
	}
}

// Returns what the first agent is told was opened: the number and the link alone, since a stranger could have written the rest.
func subjectOf(trigger watched, number uint64) string {
	page := "issues"
	if trigger.opened == github.OpenedPullRequest {
		page = "pull"
	}

	return fmt.Sprintf("%s#%d — https://github.com/%s/%s/%d", trigger.repo, number, trigger.repo, page, number)
}
