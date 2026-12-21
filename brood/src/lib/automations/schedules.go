package automations

import (
	"slices"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/agents"
)

// When an automation's schedules start it next, and how long after each start the one after comes.
type Schedule struct {
	NextDueAt uint64 `json:"nextDueAt"` // milliseconds since 1970; now for one overdue, which starts within moments
	EveryMs   uint64 `json:"everyMs"`
}

// Returns when an automation's schedules start it next, which is by the shortest of them, since each counts from the same last run. There is none for one that no schedule starts, that is not active or cannot run, or that is running, which a schedule waits for.
func ScheduleOf(automation Automation, runs []Run) *Schedule {
	// leave one that is running
	isGoing := func(run Run) bool { return run.Automation == automation.Name && run.Outcome == agents.OutcomeRunning }
	if slices.ContainsFunc(runs, isGoing) {
		return nil
	}

	// find its shortest schedule
	var shortest *time.Duration
	for _, armed := range triggersIn([]Automation{automation}) {
		if every := armed.trigger.Every; armed.trigger.Kind == TriggerEvery && (shortest == nil || every < *shortest) {
			shortest = &every
		}
	}
	if shortest == nil {
		return nil
	}

	at := now()

	return &Schedule{NextDueAt: max(dueAt(automation.Name, *shortest, runs, at), at), EveryMs: waitOf(*shortest)}
}

// Returns when a schedule of an automation is due, counted from the last run nothing on GitHub and no other automation started, so steady news does not put one off for good. One that has never run is due at once.
func dueAt(automation string, every time.Duration, runs []Run, at uint64) uint64 {
	for _, run := range runs {
		if run.Automation == automation && run.StartedBy == nil {
			return run.StartedAt + waitOf(every)
		}
	}

	return at
}

// Returns how many milliseconds after its last run a schedule starts its automation again.
func waitOf(every time.Duration) uint64 {
	return uint64(max(every-slack, 0).Milliseconds())
}
