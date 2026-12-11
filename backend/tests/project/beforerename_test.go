package project_test

import (
	. "github.com/SwampPear/brood/backend/internal/project"

	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/automation"
)

func write(t *testing.T, project, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(project, path)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, path), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func layOutBeforeRename(t *testing.T, project string) {
	t.Helper()
	write(t, project, "automations/triage.md", "---\nagent: codex\n---\nSort the tickets.\n")
	write(t, project, "procedures/nightly.md", "---\nactive: false\nnodes:\n  start: { trigger: manual }\n  sort: { after: [start], automation: triage }\n---\n")
	write(t, project, ".brood/automations/runs.json", `[{"automation":"triage","session":"s","event":{"kind":"procedure","options":[{"step":"b","automation":"close"}]},"agent":"codex","startedAt":"2026-01-01T00:00:00Z","endedAt":null,"outcome":"ended"}]`)
	write(t, project, ".brood/procedures/runs.json", `[{"procedure":"nightly","id":"procedure-1","event":{"kind":"manual"},"startedAt":"2026-01-01T00:00:00Z","endedAt":null,"outcome":"ended","steps":[]}]`)
}

func TestAProjectFromBeforeTheRenamesHasItsAgentsAndAutomationsMovedWithTheirRuns(t *testing.T) {
	project := t.TempDir()
	layOutBeforeRename(t, project)
	if err := Prepare(project); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, "procedures")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("procedures/ should be gone: %v", err)
	}
	if read, err := agent.Read(project, "triage"); err != nil || read.TerminalAgent != "codex" || read.Problem != "" {
		t.Errorf("agent %+v, %v", read, err)
	}
	if read, err := automation.Read(project, "nightly"); err != nil || read.Problem != "" || read.Nodes[1].Agent != "triage" {
		t.Errorf("automation %+v, %v", read, err)
	}
	agentRuns := agent.NewRunner(agent.Hooks{}, agent.TimeLimit, agent.IdleLimit)
	if runs, err := agentRuns.Runs(project); err != nil || len(runs) != 1 || runs[0].Agent != "triage" || runs[0].TerminalAgent != "codex" || runs[0].Event.Kind != automation.EventKind || runs[0].Event.Options[0].Agent != "close" {
		t.Errorf("agent runs %+v, %v", runs, err)
	}
	automationRuns := automation.NewRunner(agentRuns, func() {}, func(error) {}, time.Now)
	if runs, err := automationRuns.Runs(project); err != nil || len(runs) != 1 || runs[0].Automation != "nightly" {
		t.Errorf("automation runs %+v, %v", runs, err)
	}
	write(t, project, "procedures/notes.md", "# a folder of the person's own\n")
	if err := Prepare(project); err != nil {
		t.Errorf("a project already moved should be left as it is: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "procedures", "notes.md")); err != nil {
		t.Errorf("a procedures folder made after the move is the person's own: %v", err)
	}
}

func TestAProjectWhoseAgentsFolderIsTakenIsRefusedAndKeepsItsFolders(t *testing.T) {
	project := t.TempDir()
	layOutBeforeRename(t, project)
	write(t, project, "agents/mine.md", "# notes\n")
	var refusal *apperr.Error
	if err := Prepare(project); !errors.As(err, &refusal) {
		t.Errorf("got %v", err)
	}
	for _, path := range []string{"automations/triage.md", "procedures/nightly.md"} {
		if _, err := os.Stat(filepath.Join(project, path)); err != nil {
			t.Errorf("%s should stay where it was: %v", path, err)
		}
	}
}
