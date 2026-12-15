package mcp_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/SwampPear/brood/backend/internal/a2a"
)

func TestTwoTerminalAgentsTalkThroughTheTools(t *testing.T) {
	tools := newTools(t)
	codex := tools.as("codex-token", a2a.Card{ID: "a1", TerminalAgent: "codex"})
	muse := tools.as("muse-token", a2a.Card{ID: "b2", TerminalAgent: "muse"})

	if said := codex.ok("a2a_hello", map[string]any{"model": "GPT-5 Codex"}); said != "You are gpt-5-codex#2." {
		t.Errorf("got %q", said)
	}
	if listed := codex.ok("a2a_agents", nil); !strings.Contains(listed, "muse#3  b2") || !strings.Contains(listed, "gpt-5-codex#2  a1  (you)") {
		t.Errorf("got %q", listed)
	}

	codex.ok("a2a_send", map[string]any{"to": "muse#3", "text": "I have notes/sync.md"})
	if got := muse.ok("a2a_inbox", map[string]any{"wait_seconds": 1}); !strings.Contains(got, "from gpt-5-codex#2 to muse#3:\nI have notes/sync.md") {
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
