package automations

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/github"
)

// A trigger that can fire, with its automation and its node.
type armed struct {
	automation string
	node       string
	trigger    Trigger
}

// One thing on GitHub that starts an automation, as its file has it: a change to the trigger makes it another, with a first poll of its own.
type watched struct {
	project    string
	automation string
	node       string
	opened     github.Opened
	repo       string
}

// Where a trigger's polls have come to.
type place struct {
	highest  *uint64   // the highest number seen; nil until a poll has worked
	waiting  []uint64  // what was opened and has started no run yet, oldest first
	polledAt time.Time // zero until it has been polled
	failure  string    // why the latest poll failed
}

// Returns the triggers that can fire: those of the automations that are active and can run.
func triggersIn(automations []Automation) []armed {
	found := []armed{}
	for _, automation := range automations {
		if !automation.Active || automation.Problem != nil {
			continue
		}
		for _, node := range automation.Nodes {
			if node.Trigger != nil {
				found = append(found, armed{automation: automation.Name, node: node.Name, trigger: *node.Trigger})
			}
		}
	}

	return found
}

// Returns why nothing on GitHub starts a project's automation though it can be run by hand: why the latest poll failed, of the first of its triggers that did, or nothing.
func (t *Triggers) Notice(projectFolder, automation string) *string {
	for _, trigger := range t.watchedInOrder() {
		t.lock.Lock()
		place, isArmed := t.places[trigger]
		failure := ""
		if isArmed {
			failure = place.failure
		}
		t.lock.Unlock()
		if trigger.project == projectFolder && trigger.automation == automation && failure != "" {
			notice := trigger.repo + " is not being watched. " + failure

			return &notice
		}
	}

	return nil
}

// Asks GitHub what is new for each trigger of the open project not polled for a while. A trigger's first poll only marks its place, and one that fails leaves it where it was.
func (t *Triggers) poll(pollEvery time.Duration, openProject func() string) error {
	if err := t.arm(openProject()); err != nil {
		return err
	}
	for _, trigger := range t.watchedInOrder() {
		t.pollOne(trigger, pollEvery)
	}

	// a poll can take a while, in which a trigger may have gone
	return t.arm(openProject())
}

// Asks GitHub what is new for one trigger, unless it was polled a moment ago, and moves its place on.
func (t *Triggers) pollOne(trigger watched, pollEvery time.Duration) {
	// ask for what is new since its place, off the lock
	t.lock.Lock()
	place, isArmed := t.places[trigger]
	isDue := isArmed && (place.polledAt.IsZero() || time.Since(place.polledAt) >= pollEvery)
	var highest *uint64
	if isDue {
		highest = place.highest
	}
	t.lock.Unlock()
	if !isDue {
		return
	}
	polledAt := time.Now()
	news, err := t.gitHub.OpenedSince(trigger.repo, trigger.opened, highest)

	// move its place on
	t.change(func() {
		place, isArmed := t.places[trigger]
		switch {
		case !isArmed:
		case err != nil:
			place.polledAt, place.failure = polledAt, err.Error()
		default:
			place.polledAt, place.failure, place.highest = polledAt, "", &news.Highest
			place.waiting = append(place.waiting, news.Numbers...)
		}
	})
}

// Keeps the places of the triggers a project has now, and makes one for each that is new. No project has none.
func (t *Triggers) arm(projectFolder string) error {
	// find what the project has on GitHub
	armedNow := map[watched]bool{}
	if projectFolder != "" {
		automations, err := ReadAll(projectFolder)
		if err != nil {
			return err
		}
		for _, one := range triggersIn(automations) {
			if one.trigger.Kind == TriggerGitHub {
				armedNow[watched{project: projectFolder, automation: one.automation, node: one.node, opened: one.trigger.On, repo: one.trigger.Repo}] = true
			}
		}
	}

	// keep those places alone
	t.change(func() {
		maps.DeleteFunc(t.places, func(trigger watched, _ *place) bool { return !armedNow[trigger] })
		for trigger := range armedNow {
			if _, known := t.places[trigger]; !known {
				t.places[trigger] = &place{}
			}
		}
	})

	return nil
}

// Returns what is watched, in an order that stays the same.
func (t *Triggers) watchedInOrder() []watched {
	t.lock.Lock()
	defer t.lock.Unlock()

	return slices.SortedFunc(maps.Keys(t.places), func(a, b watched) int {
		return cmp.Or(cmp.Compare(a.project, b.project), cmp.Compare(a.automation, b.automation), cmp.Compare(a.node, b.node), cmp.Compare(a.opened, b.opened), cmp.Compare(a.repo, b.repo))
	})
}

// Returns the first thing that waits for a trigger, and whether anything does.
func (t *Triggers) firstWaiting(trigger watched) (uint64, bool) {
	t.lock.Lock()
	defer t.lock.Unlock()

	place, isArmed := t.places[trigger]
	if !isArmed || len(place.waiting) == 0 {
		return 0, false
	}

	return place.waiting[0], true
}

// Changes the places, and tells the pages when that changes what is failing.
func (t *Triggers) change(work func()) {
	t.lock.Lock()
	defer t.lock.Unlock()

	before := t.failures()
	work()
	if !maps.Equal(before, t.failures()) {
		t.events.Publish(events.Event{Type: events.KindAutomations})
	}
}

// Returns why the latest poll of each trigger failed, of those whose did. The lock is held.
func (t *Triggers) failures() map[watched]string {
	failing := map[watched]string{}
	for trigger, place := range t.places {
		if place.failure != "" {
			failing[trigger] = place.failure
		}
	}

	return failing
}
