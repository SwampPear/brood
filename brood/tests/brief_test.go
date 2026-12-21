package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Returns what a shell was born with under the name, which the shell writes to a file in its home.
func bornWith(t *testing.T, page *terminalPage, home, name string) string {
	t.Helper()
	written := filepath.Join(home, name)
	page.typeIn(`printf '%s' "$` + name + `" > "$HOME/` + name + `"; echo wrote-` + name + `-$((1+1))`)
	page.says("wrote-" + name + "-2")
	content, err := os.ReadFile(written)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// Writes a file in the project, making the folders it is in.
func writeProjectFile(t *testing.T, project, path, content string) {
	t.Helper()
	file := filepath.Join(project, path)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Fails unless the brief holds each of these.
func wantInBrief(t *testing.T, brief string, wanted ...string) {
	t.Helper()
	for _, want := range wanted {
		if !strings.Contains(brief, want) {
			t.Fatalf("the brief does not say %q; it says:\n%s", want, brief)
		}
	}
}

// Fails if the brief holds any of these.
func wantNotInBrief(t *testing.T, brief string, unwanted ...string) {
	t.Helper()
	for _, not := range unwanted {
		if strings.Contains(brief, not) {
			t.Fatalf("the brief says %q; it says:\n%s", not, brief)
		}
	}
}

// Checks a plain shell is born with a brief that says where it stands, how to reach brood with curl and how to branch, and nothing of the tools it does not have.
func TestAPlainShellIsBornWithABriefOfWhereItStands(t *testing.T) {
	api, handbook, home := startAPIForShells(t)
	page := openTerminal(t, api, handbook, "tab")
	brief := bornWith(t, page, home, "BROOD_BRIEF")
	if !strings.HasPrefix(brief, "You are running in a terminal inside brood") || !strings.HasSuffix(brief, "the app is how it changes.") {
		t.Fatalf("the brief does not open and close as it should:\n%s", brief)
	}
	wantInBrief(t, brief,
		"## Where you are\n\n  profile  none yet\n  project  handbook — "+handbook+"\n  cwd      "+handbook+"\n\n",
		"## The trees\n\n  project    "+handbook+"   ← you are here\n  repo site  "+handbook+"/.repos/site\n\nThe project is the notes.",
		"The app's daemon is at "+api+": loopback",
		"  GET /api/config           what is open: the profile, the project, the projects opened lately\n",
		"  curl -s '"+api+"/api/config'",
		"  git -C '"+handbook+"/.repos/<repo>' worktree add -b <branch> '"+handbook+"/.brood/worktrees/<repo>/<folder>'",
		"## Answering\n\n",
	)
	wantNotInBrief(t, brief, "## Agents", "ask_person", "over MCP", "## Skills", "## Personas")
}

// Checks an agent whose line takes brood's tools is told of them and of the other agents, with its profile, its root and its home written as ~, and is handed the brief as a first message and as a TOML string too.
func TestAnAgentThatTakesBroodsToolsIsToldOfThem(t *testing.T) {
	api, _, _ := startAPIWithAgentLine(t, `echo launched-$((40+2)) "$BROOD_MCP_URL"`)
	home := ownFolder(t)
	t.Setenv("HOME", home)
	guide := makeProject(t, home, "guide")
	openProject(t, api, guide)
	page := openTerminal(t, api, guide, "tab", "agent=claude", "root=repo:site")
	page.says("launched-42")
	brief := bornWith(t, page, home, "BROOD_BRIEF")
	wantInBrief(t, brief,
		"  profile  Work\n  project  guide — ~/guide\n  cwd      ~/guide/.repos/site\n\n",
		"  project    ~/guide\n  repo site  ~/guide/.repos/site   ← you are here\n\n",
		"Brood's own tools reach you over MCP, as the server named `brood`.",
		"from one of these routes: `/api/config`, `/api/projects`, `/api/terminal-agents`.",
		"directly in ~/guide/.brood/worktrees/<repo>.",
		"  git -C '"+guide+"/.repos/<repo>' worktree add",
		"## Agents\n\nBrood may be running other agents",
		"call `ask_person` with your question",
	)
	wantNotInBrief(t, brief, "curl", "The app's daemon")

	// the other forms
	closing := "\n\nThat is the whole brief, given as your first message because this agent has no system prompt to hold it. Read it, say nothing about it, and wait for the person to tell you what they want."
	if first := bornWith(t, page, home, "BROOD_BRIEF_MUSE"); first != brief+closing {
		t.Fatalf("the first message is not the brief and its closing:\n%s", first)
	}
	var read string
	quoted := bornWith(t, page, home, "BROOD_BRIEF_TOML")
	if err := json.Unmarshal([]byte(quoted), &read); err != nil || read != brief {
		t.Fatalf("the TOML string does not read back as the brief (%v):\n%s", err, quoted)
	}
}

// Checks the brief lists the skills and personas a project carries, each with what its file says of it, and says nothing of branching in a project with no repo.
func TestTheBriefListsTheSkillsAndPersonasAProjectCarries(t *testing.T) {
	api, handbook, home := startAPIForShells(t)
	if err := os.RemoveAll(filepath.Join(handbook, ".repos", "site")); err != nil {
		t.Fatal(err)
	}
	writeProjectFile(t, handbook, ".tools/.skills/deploy/SKILL.md", "---\nname: deploy\ndescription: Ship the site.\n---\n\nHow to.\n")
	writeProjectFile(t, handbook, ".tools/.skills/deploy/scripts/inner/SKILL.md", "---\ndescription: Not a skill of its own.\n---\n")
	writeProjectFile(t, handbook, ".tools/.skills/ops/rotate/SKILL.md", "Rotate the keys.\n")
	writeProjectFile(t, handbook, ".tools/.skills/.drafts/later/SKILL.md", "---\ndescription: Hidden.\n---\n")
	writeProjectFile(t, handbook, ".tools/.skills/notes.md", "no skill")
	writeProjectFile(t, handbook, ".personas/editor/PERSONA.md", "---\ndescription: Cuts every third word.\n---\n")
	writeProjectFile(t, handbook, ".personas/editor/blunt/PERSONA.md", "---\r\ndescription:   Says it once.  \r\n---\r\n")
	page := openTerminal(t, api, handbook, "tab")
	brief := bornWith(t, page, home, "BROOD_BRIEF")
	wantInBrief(t, brief,
		"filed under "+handbook+"/.tools/.skills, one folder per skill",
		"never from a file.\n\n  deploy      Ship the site.\n  ops/rotate  no description — read its SKILL.md\n\n## Personas",
		"each a PERSONA.md under "+handbook+"/.personas:\n\n  editor        Cuts every third word.\n  editor/blunt  Says it once.\n\n## Asking the app",
	)
	wantNotInBrief(t, brief, "inner", "later", "git -C", "repo site")
}
