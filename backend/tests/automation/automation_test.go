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
  fix:      { after: [triage], agent: fix-top-issue }
  report:   { after: [triage, fix], agent: summarise }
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
		{Name: "fix", After: []string{"triage"}, Agent: "fix-top-issue"},
		{Name: "report", After: []string{"triage", "fix"}, Agent: "summarise"},
	}
	if !read.Active || !reflect.DeepEqual(read.Nodes, want) || read.Notes != "Runs every night." {
		t.Errorf("read %+v", read)
	}
}

func TestAAutomationReadsBackAsItWasWritten(t *testing.T) {
	project := t.TempDir()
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
	}
	for name, text := range cases {
		if Parse(name, text).Problem == "" {
			t.Errorf("%s: no problem found", name)
		}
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

func TestAChoosingStepIsWrittenAndReadBackAndATriggerCannotChoose(t *testing.T) {
	project := t.TempDir()
	written := Automation{Name: "p", Nodes: []Node{
		{Name: "go", After: []string{}, Trigger: &Trigger{Kind: agent.ManualKind}},
		{Name: "triage", After: []string{"go"}, Agent: "triage-issues", Choose: true},
		{Name: "fix", After: []string{"triage"}, Agent: "fix-top-issue"},
	}}
	if _, err := Write(project, written); err != nil {
		t.Fatal(err)
	}
	text, _ := os.ReadFile(filepath.Join(project, "automations", "p.md"))
	if !strings.Contains(string(text), "  triage: {after: [go], agent: triage-issues, choose: true}\n") || strings.Contains(string(text), "fix-top-issue, choose") {
		t.Errorf("wrote %s", text)
	}
	if read, err := Read(project, "p"); err != nil || !reflect.DeepEqual(read, written) {
		t.Errorf("read %+v, %v\nwanted %+v", read, err, written)
	}
	if problem := Parse("p", "---\nnodes:\n  a: { trigger: manual, choose: true }\n---\n").Problem; !strings.Contains(problem, "set to choose") {
		t.Errorf("a trigger that chooses was told as %q", problem)
	}
}

func TestAStepFromBeforeAgentsWereRenamedFromAutomationsReadsItsAgentAndIsWrittenBackUnderTheNewKey(t *testing.T) {
	read := Parse("p", "---\nactive: true\nnodes:\n  start: { trigger: manual }\n  triage: { after: [start], automation: triage-issues }\n---\n")
	if read.Problem != "" || read.Nodes[1].Agent != "triage-issues" {
		t.Fatalf("read %+v", read)
	}
	if text, err := Format(read); err != nil || !strings.Contains(text, "agent: triage-issues") || strings.Contains(text, "automation") {
		t.Errorf("wrote %q, %v", text, err)
	}
}
