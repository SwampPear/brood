package automations

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/project"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// Where a project's runs are logged, in its context folder. Not runs.json, which the old app writes in a form of its own in the same projects.
const runLogFile = "automations/run-log.json"

// How many runs of each automation a project's log keeps, so a busy one does not push out the run another's schedule counts from.
const keptRuns = 50

// One run of an automation.
type Run struct {
	Automation string         `json:"automation"`
	ID         string         `json:"id"`
	StartedAt  uint64         `json:"startedAt"` // milliseconds since 1970
	EndedAt    *uint64        `json:"endedAt"`
	Outcome    agents.Outcome `json:"outcome"`
	StartedBy  *string        `json:"startedBy"` // what was opened on GitHub, or the step of the automation that runs this one; null for a run by hand or by a schedule
	Steps      []StepRun      `json:"steps"`     // one for each node, in the file's order
}

// Returns an automation's run as it starts from the trigger that fired, or from all of them.
func newRun(automation Automation, fired *Firing) Run {
	run := Run{Automation: automation.Name, ID: "automation-" + rand.Text(), StartedAt: now(), Outcome: agents.OutcomeRunning, Steps: []StepRun{}}
	for _, node := range automation.Nodes {
		run.Steps = append(run.Steps, firstStep(node, fired, run.StartedAt))
	}
	if fired != nil {
		run.StartedBy = fired.StartedBy
	}

	return run
}

// Returns a project's runs, newest first, as they were logged, or none when none was.
func readRuns(projectFolder string) ([]Run, error) {
	// read the log
	log := runLogOf(projectFolder)
	content, err := os.ReadFile(log)
	if errors.Is(err, fs.ErrNotExist) {
		return []Run{}, nil
	}
	if err != nil {
		return nil, failure.Internal("brood could not read the automations' runs: %w", err)
	}

	// read its runs
	runs := []Run{}
	if err := json.Unmarshal(content, &runs); err != nil {
		return nil, failure.Internal("%s: %w", log, err)
	}

	return runs, nil
}

// Logs a run in place of what was logged of it before, and lets the oldest of its automation past the limit go.
func writeRun(projectFolder string, run Run) error {
	// put the run among those logged
	runs, err := readRuns(projectFolder)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(runs, func(one Run) bool { return one.ID == run.ID })
	if at < 0 {
		runs = slices.Insert(runs, 0, run)
	} else {
		runs[at] = run
	}
	kept := map[string]int{}
	runs = slices.DeleteFunc(runs, func(one Run) bool {
		kept[one.Automation]++

		return kept[one.Automation] > keptRuns
	})

	// write the log whole, in place of the old one
	log := runLogOf(projectFolder)
	content, err := json.MarshalIndent(runs, "", "  ")
	if err == nil {
		err = os.MkdirAll(filepath.Dir(log), 0o755)
	}
	if err == nil {
		err = os.WriteFile(log+".new", append(content, '\n'), 0o644)
	}
	if err == nil {
		err = os.Rename(log+".new", log)
	}
	if err != nil {
		return failure.Internal("brood could not log the run: %w", err)
	}

	return nil
}

// Returns where a project's runs are logged.
func runLogOf(projectFolder string) string {
	return filepath.Join(projectFolder, project.ContextFolder, filepath.FromSlash(runLogFile))
}

// Makes a run the one a brood that stopped left: interrupted, as are its steps that were running, with those that waited skipped. When that brood stopped is not known, so what was going ends at the last moment the log holds.
func interrupt(run *Run) {
	// find the last moment logged
	last := run.StartedAt
	for _, step := range run.Steps {
		for _, at := range []*uint64{step.StartedAt, step.EndedAt} {
			if at != nil {
				last = max(last, *at)
			}
		}
	}

	// end what was going then
	run.Outcome = agents.OutcomeInterrupted
	if run.EndedAt == nil {
		run.EndedAt = &last
	}
	for i := range run.Steps {
		switch run.Steps[i].Outcome {
		case StepPending:
			run.Steps[i].Outcome = StepSkipped
		case StepRunning:
			run.Steps[i].Outcome = StepOutcome(agents.OutcomeInterrupted)
			if run.Steps[i].EndedAt == nil {
				run.Steps[i].EndedAt = &last
			}
		}
	}
}

// Returns how a run whose steps are all over went.
func outcomeOf(steps []StepRun) agents.Outcome {
	has := func(outcome agents.Outcome) bool {
		return slices.ContainsFunc(steps, func(step StepRun) bool { return step.Outcome == StepOutcome(outcome) })
	}
	switch {
	case has(agents.OutcomeInterrupted):
		return agents.OutcomeInterrupted
	case has(agents.OutcomeFailed) || has(agents.OutcomeTimedOut):
		return agents.OutcomeFailed
	}

	return agents.OutcomeEnded
}
