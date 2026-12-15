package automation_test

import (
	. "github.com/SwampPear/brood/backend/internal/automation"

	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SwampPear/brood/backend/internal/agent"
)

const handWritten = `---
active: true
nodes:
  nightly:  { trigger: { every: 24h } }
  triage:   { after: [nightly], agent: triage-issues }
  route:    { after: [triage], agent: route-issues }
  fix:      { after: [route], agent: fix-top-issue }
  report:   { after: [route, fix], agent: summarise }
---

Runs every night.
`

func TestAAutomationWrittenByHandReadsAsItsGraphInItsOrder(t *testing.T) {
	read := Parse("nightly", handWritten)
	if read.Problem != "" {
		t.Fatalf("problem: %s", read.Problem)
	}
	want := []Node{
		{Name: "nightly", After: []string{}, Trigger: &Trigger{Kind: "every", Config: "24h"}},
		{Name: "triage", After: []string{"nightly"}, Agent: "triage-issues"},
		{Name: "route", After: []string{"triage"}, Agent: "route-issues"},
		{Name: "fix", After: []string{"route"}, Agent: "fix-top-issue"},
		{Name: "report", After: []string{"route", "fix"}, Agent: "summarise"},
	}
	if !read.Active || !reflect.DeepEqual(read.Nodes, want) || read.Notes != "Runs every night." {
		t.Errorf("read %+v", read)
	}
}

func TestAAutomationReadsBackAsItWasWritten(t *testing.T) {
	project := t.TempDir()
	if _, err := agent.Write(project, agent.Agent{Name: "route-issues", Type: agent.DecisionType, Instructions: "Fix what is worth fixing tonight."}); err != nil {
		t.Fatal(err)
	}
	written := Parse("nightly", handWritten)
	written.Nodes = append(written.Nodes, Node{Name: "by hand", After: []string{}, Trigger: &Trigger{Kind: agent.ManualKind}}, Node{Name: "when asked", After: []string{"by hand"}, Agent: "triage-issues"})
	if _, err := Write(project, written); err != nil {
		t.Fatal(err)
	}
	text, _ := os.ReadFile(filepath.Join(project, "automations", "nightly.md"))
	if !strings.Contains(string(text), "  triage: {after: [nightly], agent: triage-issues}\n") || !strings.Contains(string(text), "  by hand: {trigger: manual}\n") {
		t.Errorf("wrote %s", text)
	}
	read, err := Read(project, "nightly")
	if err != nil || !reflect.DeepEqual(read, written) {
		t.Errorf("read %+v, %v\nwanted %+v", read, err, written)
	}
}

func TestAAutomationThatCannotRunSaysWhy(t *testing.T) {
	cases := map[string]string{
		"no frontmatter":  "just words",
		"unknown after":   "---\nnodes:\n  a: { after: [ghost], agent: b }\n---\n",
		"cycle":           "---\nnodes:\n  a: { after: [c], agent: x }\n  b: { after: [a], agent: x }\n  c: { after: [b], agent: x }\n---\n",
		"self":            "---\nnodes:\n  a: { after: [a], agent: x }\n---\n",
		"two things":      "---\nnodes:\n  a: { trigger: manual, agent: b }\n---\n",
		"nothing":         "---\nnodes:\n  a: { after: [] }\n---\n",
		"trigger after":   "---\nnodes:\n  a: { trigger: manual }\n  b: { after: [a], trigger: { every: 1h } }\n---\n",
		"bad trigger":     "---\nnodes:\n  a: { trigger: { every: 10s } }\n---\n",
		"unknown trigger": "---\nnodes:\n  a: { trigger: { hourly: true } }\n---\n",
		"twice":           "---\nnodes:\n  a: { trigger: manual }\n  a: { trigger: manual }\n---\n",
		"not a map":       "---\nnodes: [a, b]\n---\n",
		"set to choose":   "---\nnodes:\n  a: { agent: x, choose: true }\n  b: { after: [a], agent: x }\n---\n",
	}
	for name, text := range cases {
		if Parse(name, text).Problem == "" {
			t.Errorf("%s: no problem found", name)
		}
	}
	if chooses := Parse("p", cases["set to choose"]).Problem; !strings.Contains(chooses, `"a" is set to choose, which only a step that runs a decision agent does now`) {
		t.Errorf("a step set to choose was told as %q", chooses)
	}
	if cycle := Parse("p", cases["cycle"]).Problem; !strings.Contains(cycle, "a → c → b → a") {
		t.Errorf("the loop was told as %q", cycle)
	}
}

func TestWritingRefusesWhatCouldNotRunAndCreatingRefusesANameTaken(t *testing.T) {
	project := t.TempDir()
	cyclic := Automation{Name: "p", Nodes: []Node{{Name: "a", After: []string{"a"}, Agent: "x"}}}
	if _, err := Write(project, cyclic); err == nil {
		t.Error("a loop was written")
	}
	if _, err := Write(project, Automation{Name: "a/b"}); err == nil {
		t.Error("a name with a slash was written")
	}
	if _, err := Create(project, Automation{Name: "empty"}); err != nil {
		t.Fatalf("an empty automation was refused: %v", err)
	}
	if _, err := Create(project, Automation{Name: "empty", Active: true}); err == nil {
		t.Error("created over a saved automation")
	}
	listed, err := List(project)
	if err != nil || len(listed) != 1 || listed[0].Name != "empty" || listed[0].Active {
		t.Errorf("listed %+v, %v", listed, err)
	}
	if err := Delete(project, "empty"); err != nil {
		t.Fatal(err)
	}
	if err := Delete(project, "empty"); err == nil {
		t.Error("deleted an automation that is not there")
	}
}

func TestOnlyAStepWhoseAgentIsADecisionGoesOnToMoreThanOneNode(t *testing.T) {
	project := t.TempDir()
	for _, saved := range []agent.Agent{
		{Name: "router", Type: agent.DecisionType, Instructions: "Send bugs to fix and the rest to plan."},
		{Name: "worker", TerminalAgent: "claude", Instructions: "Do the work."},
	} {
		if _, err := agent.Write(project, saved); err != nil {
			t.Fatal(err)
		}
	}
	fanned := func(first Node) Automation {
		return Automation{Name: "p", Nodes: []Node{first, {Name: "fix", After: []string{first.Name}, Agent: "worker"}, {Name: "plan", After: []string{first.Name}, Agent: "worker"}}}
	}
	for name, first := range map[string]Node{
		"a step":                 {Name: "a", After: []string{}, Agent: "worker"},
		"a trigger":              {Name: "a", After: []string{}, Trigger: &Trigger{Kind: agent.ManualKind}},
		"a step naming no agent": {Name: "a", After: []string{}, Agent: "nobody"},
	} {
		if _, err := Write(project, fanned(first)); err == nil || err.Error() != `"a" is followed by "fix" and "plan": only a step that runs a decision agent goes on to more than one node, so put one after it.` {
			t.Errorf("%s with two nodes after it was answered %v", name, err)
		}
	}
	written := fanned(Node{Name: "route", After: []string{}, Agent: "router"})
	if _, err := Write(project, written); err != nil {
		t.Fatal(err)
	}
	text, _ := os.ReadFile(filepath.Join(project, "automations", "p.md"))
	if !strings.Contains(string(text), "  route: {agent: router}\n") {
		t.Errorf("wrote %s", text)
	}
	if read, err := Read(project, "p"); err != nil || !reflect.DeepEqual(read, written) {
		t.Errorf("read %+v, %v\nwanted %+v", read, err, written)
	}

	if _, err := agent.Write(project, agent.Agent{Name: "router", TerminalAgent: "claude", Instructions: "No longer a decision."}); err != nil {
		t.Fatal(err)
	}
	read, err := Read(project, "p")
	if err != nil || !strings.Contains(read.Problem, `"route" is followed by "fix" and "plan"`) {
		t.Errorf("once its agent is no decision it read with the problem %q, %v", read.Problem, err)
	}
	if listed, err := List(project); err != nil || len(listed) != 1 || listed[0].Problem != read.Problem {
		t.Errorf("listed %+v, %v", listed, err)
	}
}
