package agents

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/SwampPear/brood/brood/src/lib/project"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// How many runs a project's log keeps: the oldest past that go.
const keptRuns = 200

// Where a project's runs are logged, in its context folder. Not runs.json, which the old app writes in a form of its own in the same projects.
const runLogFile = "agents/run-log.json"

// How a run stands.
type Outcome string

const (
	OutcomeRunning     Outcome = "running"
	OutcomeEnded       Outcome = "ended"
	OutcomeFailed      Outcome = "failed"
	OutcomeTimedOut    Outcome = "timed out"
	OutcomeInterrupted Outcome = "interrupted" // its shell went with a brood that stopped before it ended
)

// One run of an agent, in a shell of its own.
type Run struct {
	Agent         string  `json:"agent"`
	Session       string  `json:"session"` // its shell
	TerminalAgent string  `json:"terminalAgent"`
	Model         *string `json:"model"`
	StartedAt     uint64  `json:"startedAt"` // milliseconds since 1970
	EndedAt       *uint64 `json:"endedAt"`
	Outcome       Outcome `json:"outcome"`
	Error         *string `json:"error"`
	Note          *string `json:"note"`      // what the agent handed off as it ended the run
	StartedBy     *string `json:"startedBy"` // the automation's step it is; null for a run by hand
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
		return nil, failure.Internal("brood could not read the agents' runs: %w", err)
	}

	// read its runs
	runs := []Run{}
	if err := json.Unmarshal(content, &runs); err != nil {
		return nil, failure.Internal("%s: %w", log, err)
	}

	return runs, nil
}

// Logs a run in place of what was logged of it before, and lets the oldest past the limit go.
func writeRun(projectFolder string, run Run) error {
	// put the run among those logged
	runs, err := readRuns(projectFolder)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(runs, func(one Run) bool { return one.Session == run.Session })
	if at < 0 {
		runs = slices.Insert(runs, 0, run)
	} else {
		runs[at] = run
	}
	runs = runs[:min(len(runs), keptRuns)]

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
