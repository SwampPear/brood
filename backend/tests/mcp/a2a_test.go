package mcp_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
)

func TestTwoTerminalAgentsTalkThroughTheToolsAndMotherSeesIt(t *testing.T) {
	tools := newTools(t)
	if _, err := tools.workspace.UpdateProfile("you", app.ProfileChanges{Mother: &app.MotherChanges{Passphrase: ptr("correct horse battery staple")}}); err != nil {
		t.Fatal(err)
	}
	codex := tools.as("codex-token", a2a.Card{ID: "a1", TerminalAgent: "codex"})
	muse := tools.as("muse-token", a2a.Card{ID: "b2", TerminalAgent: "muse"})
	mother := tools.as("mother-token", a2a.Card{ID: "m0", TerminalAgent: "claude"})

	mother.refused("a2a_rule", map[string]any{"dispute": "x", "ruling": "y", "reasoning": "z"}, "Only mother can do that")
	mother.ok("a2a_claim_mother", map[string]any{"passphrase": "correct horse battery staple"})
	if said := codex.ok("a2a_hello", map[string]any{"model": "GPT-5 Codex"}); said != "You are gpt-5-codex#2." {
		t.Errorf("got %q", said)
	}
	if listed := codex.ok("a2a_agents", nil); !strings.Contains(listed, "claude#4  m0  mother") || !strings.Contains(listed, "gpt-5-codex#2  a1  worker  (you)") {
		t.Errorf("got %q", listed)
	}

	codex.ok("a2a_send", map[string]any{"to": "muse#3", "text": "I have notes/sync.md"})
	if got := muse.ok("a2a_inbox", map[string]any{"wait_seconds": 1}); !strings.Contains(got, "from gpt-5-codex#2 to muse#3:\nI have notes/sync.md") {
		t.Errorf("got %q", got)
	}
	if got := mother.ok("a2a_inbox", nil); !strings.Contains(got, "cc m1") {
		t.Errorf("got %q", got)
	}

	raised := muse.ok("a2a_raise_dispute", map[string]any{"title": "Who has sync", "position": "me", "parties": []string{"codex#2"}})
	id := strings.TrimSuffix(strings.Fields(raised)[1], ",")
	if _, err := os.Stat(filepath.Join(tools.projectsDir, "p", a2a.DisputesFolder, id+".md")); err != nil {
		t.Errorf("the dispute is not in the project: %v", err)
	}
	mother.ok("a2a_rule", map[string]any{"dispute": id, "ruling": "codex has it", "reasoning": "first"})
	if got := codex.ok("a2a_inbox", nil); !strings.Contains(got, "ruling "+id) {
		t.Errorf("got %q", got)
	}
}

func TestAPlainShellsTerminalAgentToolsRefuse(t *testing.T) {
	tools := newTools(t)
	tools.refused("a2a_send", map[string]any{"to": "all", "text": "hi"}, "This shell is not one of brood's agents")
	tools.refused("a2a_inbox", nil, "This shell is not one of brood's agents")
}

func TestATokenReachesOnlyItsOwnProject(t *testing.T) {
	tools := newTools(t)
	if _, err := tools.workspace.CreateProject("q", tools.projectsDir); err != nil {
		t.Fatal(err)
	}
	if status := post(t, tools.url+"/mcp/test-token/q", ""); status != http.StatusNotFound {
		t.Errorf("a token on another project's path got %d", status)
	}
}

func ptr[T any](value T) *T { return &value }
