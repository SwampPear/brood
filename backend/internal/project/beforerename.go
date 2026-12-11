package project

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/utils/fs"
)

// movedMarker is made once a project's folders are laid out as they are since automations became agents and procedures became automations; a project without it is moved from the layout before.
const movedMarker = ContextFolder + "/agents"

func renameRawKey(object map[string]json.RawMessage, from, to string) {
	if value, found := object[from]; found {
		object[to] = value
		delete(object, from)
	}
}

// rewriteRuns hands each run in a log of runs to rename, and writes the log back. A log that is not there is left so.
func rewriteRuns(file string, rename func(run map[string]json.RawMessage)) error {
	body, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var runs []map[string]json.RawMessage
	if err := json.Unmarshal(body, &runs); err != nil {
		return err
	}
	for _, run := range runs {
		rename(run)
	}
	return fs.WriteJSON(file, runs)
}

// renameAgentRun gives a run of what were automations the keys an agent's run has: automation is agent, agent is terminalAgent, an option's automation is its agent, and a step's event kind procedure is automation.
func renameAgentRun(run map[string]json.RawMessage) {
	renameRawKey(run, "agent", "terminalAgent")
	renameRawKey(run, "automation", "agent")
	var event map[string]json.RawMessage
	if json.Unmarshal(run["event"], &event) != nil || event == nil {
		return
	}
	var options []map[string]json.RawMessage
	if json.Unmarshal(event["options"], &options) == nil && options != nil {
		for _, option := range options {
			renameRawKey(option, "automation", "agent")
		}
		event["options"], _ = json.Marshal(options)
	}
	if string(event["kind"]) == `"procedure"` {
		event["kind"] = json.RawMessage(`"automation"`)
	}
	run["event"], _ = json.Marshal(event)
}

func renameAutomationRun(run map[string]json.RawMessage) {
	renameRawKey(run, "procedure", "automation")
}

func moveFolder(projectDir, from, to string) error {
	if _, err := os.Lstat(filepath.Join(projectDir, from)); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(projectDir, to)); err == nil {
		return apperr.Takenf("Brood keeps what was in %s in %s now, and %s is taken: move it aside, and brood moves %s there when the project opens.", from, to, to, from)
	}
	return os.Rename(filepath.Join(projectDir, from), filepath.Join(projectDir, to))
}

// MoveFromBeforeRename lays out a project kept before automations became agents and procedures became automations as brood keeps it now: automations/ to agents/ and procedures/ to automations/, the same for their logs of runs under .brood, each run given its new keys. A project already moved is left as it is.
func MoveFromBeforeRename(projectDir string) error {
	if _, err := os.Lstat(filepath.Join(projectDir, movedMarker)); err == nil {
		return nil
	}
	steps := []func() error{
		func() error { return moveFolder(projectDir, "automations", "agents") },
		func() error { return moveFolder(projectDir, "procedures", "automations") },
		func() error {
			return rewriteRuns(filepath.Join(projectDir, ContextFolder, "automations", "runs.json"), renameAgentRun)
		},
		func() error {
			return moveFolder(projectDir, filepath.Join(ContextFolder, "automations"), filepath.Join(ContextFolder, "agents"))
		},
		func() error {
			return rewriteRuns(filepath.Join(projectDir, ContextFolder, "procedures", "runs.json"), renameAutomationRun)
		},
		func() error {
			return moveFolder(projectDir, filepath.Join(ContextFolder, "procedures"), filepath.Join(ContextFolder, "automations"))
		},
		func() error { return os.MkdirAll(filepath.Join(projectDir, movedMarker), 0o755) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}
