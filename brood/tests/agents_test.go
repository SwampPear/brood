package tests

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/agents"
)

// Asks for a project's agents and their runs, and returns the status code and what brood answered.
func readAgents(t *testing.T, api, project string) (int, app.Agents) {
	t.Helper()
	code, answer := send(t, http.MethodGet, api+"/api/agents?project="+url.QueryEscape(project), "")
	var found app.Agents
	if err := json.Unmarshal([]byte(answer), &found); err != nil {
		t.Fatalf("the agents answered %d %s", code, answer)
	}
	return code, found
}

// Returns the one agent of a project whose file in its agents folder holds this text, which must be listed.
func agentWritten(t *testing.T, api, project, text string) agents.Agent {
	t.Helper()
	writeProjectFile(t, project, "agents/tidy.md", text)
	code, found := readAgents(t, api, project)
	if code != http.StatusOK || len(found.Agents) != 1 || found.Agents[0].Name != "tidy" {
		t.Fatalf("the agents answered %d %+v, want tidy alone", code, found)
	}
	return found.Agents[0]
}

// Checks a project with no agents folder has no agents and no runs, each an empty list.
func TestAProjectWithNoAgentsFolderHasNone(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	code, answer := send(t, http.MethodGet, api+"/api/agents?project="+url.QueryEscape(handbook), "")
	if want := `{"agents":[],"runs":[]}`; code != http.StatusOK || strings.TrimSpace(answer) != want {
		t.Fatalf("the agents answered %d %s, want %s", code, answer, want)
	}
}

// Checks the agents of a project brood has not opened are not read.
func TestTheAgentsOfAnUnknownProjectAreNotFound(t *testing.T) {
	api, _ := startAPIWithProject(t)
	code, _ := send(t, http.MethodGet, api+"/api/agents?project="+url.QueryEscape(t.TempDir()), "")
	if code != http.StatusNotFound {
		t.Fatalf("the agents of an unknown project answered %d, want 404", code)
	}
}

// Checks each markdown file in the agents folder or a folder in it is an agent named for its path, by name, and that a hidden file, a hidden folder and a file of another kind are not.
func TestTheAgentsAreTheMarkdownFilesByName(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	for _, path := range []string{"agents/tidy.md", "agents/ops/deploy.md", "agents/ops/deep/audit.md", "agents/.hidden.md", "agents/.drafts/draft.md", "agents/notes.txt", "tidy.md"} {
		writeProjectFile(t, handbook, path, "---\nterminalAgent: claude\n---\nDo it.\n")
	}
	code, found := readAgents(t, api, handbook)
	names := []string{}
	for _, agent := range found.Agents {
		names = append(names, agent.Name)
	}
	if want := "ops/deep/audit ops/deploy tidy"; code != http.StatusOK || strings.Join(names, " ") != want {
		t.Fatalf("the agents answered %d %v, want %s", code, names, want)
	}
}

// Checks an agent says which terminal agent runs it and on which model, quoted or not, and passes over what belongs to another key.
func TestAnAgentSaysWhatRunsIt(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	agent := agentWritten(t, api, handbook, "---\nterminalAgent: \"claude\"\nmodel: 'opus'\n# a comment\n  indented: line\n- item\n---\nTidy the notes.\n")
	if agent.TerminalAgent != "claude" || agent.Model == nil || *agent.Model != "opus" || agent.IsDecision || agent.Problem != nil {
		t.Fatalf("the agent is %+v, want claude on opus with no problem", agent)
	}
	agent = agentWritten(t, api, handbook, "---\nterminalAgent: codex\nmodel:\n---\n")
	if agent.TerminalAgent != "codex" || agent.Model != nil || agent.Problem != nil {
		t.Fatalf("the agent is %+v, want codex on no model with no problem", agent)
	}
}

// Checks a decision is an agent the decision model answers, with no terminal agent.
func TestADecisionNamesNoTerminalAgent(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	agent := agentWritten(t, api, handbook, "---\ntype: decision\n---\nIs it ready?\n")
	if !agent.IsDecision || agent.TerminalAgent != "" || agent.Problem != nil {
		t.Fatalf("the agent is %+v, want a decision with no problem", agent)
	}
}

// Checks a file that cannot run as it stands is still listed, and says why.
func TestAFileThatCannotRunSaysWhy(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	for text, why := range map[string]string{
		"Tidy the notes.\n":                               "It has no frontmatter",
		"---\nterminalAgent: claude\nTidy the notes.\n":   "It has no frontmatter",
		"---\nterminalAgent: claude\ntools: all\n---\n":   "Its frontmatter has tools, which brood does not know",
		"---\ntype: decision\nterminalAgent: claude\n---": "It is a decision, which the decision model answers",
		"---\ntype: decision\nmodel: opus\n---\n":         "It is a decision, which the decision model answers",
		"---\ntype: step\nterminalAgent: claude\n---\n":   `Its type "step" is not one brood knows`,
		"---\nterminalAgent: vim\n---\n":                  `Its terminal agent "vim" is not one brood runs.`,
		"---\nmodel: opus\n---\n":                         `Its terminal agent "" is not one brood runs.`,
		"---\nterminalAgent: claude\nmodel: a b\n---\n":   `Its model "a b" has a space in it`,
	} {
		agent := agentWritten(t, api, handbook, text)
		if agent.Problem == nil || !strings.Contains(*agent.Problem, why) {
			t.Fatalf("the file %q is %+v, want the problem %q", text, agent, why)
		}
	}
}

// Checks the runs are read from the project's log as they were logged, newest first, and that one logged as running, which no brood is running, was interrupted.
func TestTheRunsAreReadFromTheLogAndARunLeftRunningWasInterrupted(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	log := `[{"agent":"tidy","session":"s2","terminalAgent":"claude","model":"opus","startedAt":2000,"endedAt":null,"outcome":"running","error":null,"note":null,"startedBy":null},
{"agent":"tidy","session":"s1","terminalAgent":"claude","model":null,"startedAt":1000,"endedAt":1500,"outcome":"timed out","error":"It ran past its limit.","note":"Half done.","startedBy":"nightly/tidy"}]`
	writeProjectFile(t, handbook, ".brood/agents/run-log.json", log)
	code, answer := send(t, http.MethodGet, api+"/api/agents?project="+url.QueryEscape(handbook), "")
	want := `{"agents":[],"runs":[` + strings.Replace(strings.ReplaceAll(log[1:len(log)-1], "\n", ""), `"running"`, `"interrupted"`, 1) + `]}`
	if code != http.StatusOK || strings.TrimSpace(answer) != want {
		t.Fatalf("the agents answered %d %s, want %s", code, answer, want)
	}
}

// Checks a log that is broken fails the read with the log's path, and is left as it is.
func TestABrokenRunLogIsRefusedByName(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeProjectFile(t, handbook, ".brood/agents/run-log.json", "{")
	code, answer := send(t, http.MethodGet, api+"/api/agents?project="+url.QueryEscape(handbook), "")
	if code != http.StatusInternalServerError || !strings.Contains(answer, "run-log.json") {
		t.Fatalf("a broken log answered %d %s, want a 500 that names it", code, answer)
	}
}

// Checks a page hears the agents changed when an agent's file is made, when what it says changes with the tree as it was, and when it goes, and nothing of the agents when another note changes.
func TestAPageHearsTheAgentsChanged(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	heard := listenForEvents(t, api)
	writeFiles(t, handbook, "agents/")
	wantEvents(t, heard, "tree project")
	writeProjectFile(t, handbook, "agents/tidy.md", "---\nterminalAgent: claude\n---\n")
	wantEvents(t, heard, "agents", "tree project")
	writeProjectFile(t, handbook, "agents/tidy.md", "---\nterminalAgent: codex\n---\n")
	wantEvents(t, heard, "agents")
	writeProjectFile(t, handbook, "other.md", "x")
	wantEvents(t, heard, "tree project")
	if err := os.Remove(filepath.Join(handbook, "agents", "tidy.md")); err != nil {
		t.Fatal(err)
	}
	wantEvents(t, heard, "agents", "tree project")
}
