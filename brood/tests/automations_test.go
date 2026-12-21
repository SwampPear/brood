package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/automations"
	"github.com/SwampPear/brood/brood/src/lib/github"
)

// An agent's file that can run.
const agentThatRuns = "---\nterminalAgent: claude\n---\nDo it.\n"

// An agent's file the decision model answers.
const agentThatDecides = "---\ntype: decision\n---\nRoute it.\n"

// An automation another can run as a step, which also runs on a schedule of its own.
const innerNodes = "  daily: {trigger: {every: 24h}}\n  in: {trigger: input}\n  work: {after: [in], agent: two}\n  out: {after: [work], output: true}\n"

// Asks for a project's automations and their runs, and returns the status code and what brood answered.
func readAutomations(t *testing.T, api, project string) (int, app.Automations) {
	t.Helper()
	code, answer := send(t, http.MethodGet, api+"/api/automations?project="+url.QueryEscape(project), "")
	var found app.Automations
	if err := json.Unmarshal([]byte(answer), &found); err != nil {
		t.Fatalf("the automations answered %d %s", code, answer)
	}
	return code, found
}

// Writes an automation of a project whose frontmatter holds these nodes, each on a line of its own indented by two.
func writeAutomation(t *testing.T, project, name, nodes string) {
	t.Helper()
	writeProjectFile(t, project, "automations/"+name+".md", "---\nnodes:\n"+nodes+"---\n")
}

// Writes agents of a project that can run, by name.
func writeAgentsThatRun(t *testing.T, project string, names ...string) {
	t.Helper()
	for _, name := range names {
		writeProjectFile(t, project, "agents/"+name+".md", agentThatRuns)
	}
}

// Returns the project's automation of that name as brood lists it, which it must.
func automationListed(t *testing.T, api, project, name string) automations.Automation {
	t.Helper()
	code, found := readAutomations(t, api, project)
	for _, automation := range found.Automations {
		if automation.Name == name {
			return automation.Automation
		}
	}
	t.Fatalf("the automations answered %d %+v, want %s among them", code, found, name)
	return automations.Automation{}
}

// Returns why the project's automation of that name cannot run, or nothing when it can.
func problemOf(t *testing.T, api, project, name string) string {
	t.Helper()
	if problem := automationListed(t, api, project, name).Problem; problem != nil {
		return *problem
	}
	return ""
}

// Fails unless the project's automation of that name cannot run for a reason that holds these words.
func wantProblem(t *testing.T, api, project, name, why string) {
	t.Helper()
	if problem := problemOf(t, api, project, name); !strings.Contains(problem, why) {
		t.Fatalf("%s says %q, want it to hold %q", name, problem, why)
	}
}

// Returns the nodes of the one automation a project has, read from its files.
func nodesRead(t *testing.T, project string) []automations.Node {
	t.Helper()
	found, err := automations.ReadAll(project)
	if err != nil || len(found) != 1 || found[0].Problem != nil {
		t.Fatalf("the automations read as %+v, %v, want one that can run", found, err)
	}
	return found[0].Nodes
}

// Returns a step that runs the agent of its own name after these nodes.
func stepNode(name string, after ...string) automations.Node {
	return automations.Node{Name: name, After: after, Agent: name}
}

// Returns a run's steps, one for each name, that all stand one way.
func stepsStanding(outcome automations.StepOutcome, names ...string) []automations.StepRun {
	steps := []automations.StepRun{}
	for _, name := range names {
		steps = append(steps, automations.StepRun{Node: name, Outcome: outcome})
	}
	return steps
}

// Returns how each step of a run stands and the steps made ready, each as words.
func standings(steps []automations.StepRun, ready []automations.Start) (string, string) {
	outcomes, names := []string{}, []string{}
	for _, step := range steps {
		outcomes = append(outcomes, string(step.Outcome))
	}
	for _, start := range ready {
		names = append(names, start.Node.Name)
	}
	return strings.Join(outcomes, ", "), strings.Join(names, ", ")
}

// Checks a project with no automations folder has no automations and no runs, each an empty list.
func TestAProjectWithNoAutomationsFolderHasNone(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	code, answer := send(t, http.MethodGet, api+"/api/automations?project="+url.QueryEscape(handbook), "")
	if want := `{"automations":[],"runs":[]}`; code != http.StatusOK || strings.TrimSpace(answer) != want {
		t.Fatalf("the automations answered %d %s, want %s", code, answer, want)
	}
}

// Checks the automations of a project brood has not opened are not read.
func TestTheAutomationsOfAnUnknownProjectAreNotFound(t *testing.T) {
	api, _ := startAPIWithProject(t)
	code, _ := send(t, http.MethodGet, api+"/api/automations?project="+url.QueryEscape(t.TempDir()), "")
	if code != http.StatusNotFound {
		t.Fatalf("the automations of an unknown project answered %d, want 404", code)
	}
}

// Checks each markdown file in the automations folder or a folder in it is an automation named for its path, by name, and that a hidden file, a hidden folder and a file of another kind are not.
func TestTheAutomationsAreTheMarkdownFilesByName(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	for _, path := range []string{"automations/review.md", "automations/ops/nightly.md", "automations/.hidden.md", "automations/.drafts/draft.md", "automations/notes.txt", "review.md"} {
		writeProjectFile(t, handbook, path, "---\nactive: true\nnodes:\n  go: {trigger: manual}\n---\n")
	}
	code, answer := send(t, http.MethodGet, api+"/api/automations?project="+url.QueryEscape(handbook), "")
	want := `{"automations":[{"name":"ops/nightly","active":true,"problem":null,"runsAsStep":false,"notice":null,"steps":[],"schedule":null},{"name":"review","active":true,"problem":null,"runsAsStep":false,"notice":null,"steps":[],"schedule":null}],"runs":[]}`
	if code != http.StatusOK || strings.TrimSpace(answer) != want {
		t.Fatalf("the automations answered %d %s, want %s", code, answer, want)
	}
}

// Checks a file reads as its graph, the nodes in the file's order whatever comes after what, and that where the page puts the nodes is no part of it.
func TestAnAutomationReadsAsItsGraphInItsOrder(t *testing.T) {
	_, handbook := startAPIWithProject(t)
	writeAgentsThatRun(t, handbook, "PR Review", "PR Fix")
	nodes := "  review: {after: [trigger], agent: PR Review}\n  fix: {after: [review], agent: PR Fix}\n  nest: {after: [fix], automation: review}\n  trigger: {trigger: {github: {\"on\": pull_request, repo: swamppear/brood}}}\n"
	want := []automations.Node{
		{Name: "review", After: []string{"trigger"}, Agent: "PR Review"},
		{Name: "fix", After: []string{"review"}, Agent: "PR Fix"},
		{Name: "nest", After: []string{"fix"}, Automation: "review"},
		{Name: "trigger", Trigger: &automations.Trigger{Kind: automations.TriggerGitHub, Repo: "swamppear/brood", On: github.OpenedPullRequest}},
	}
	for _, layout := range []string{"", "layout:\n  fix: [320, -16]\n"} {
		writeProjectFile(t, handbook, "automations/review.md", "---\nactive: true\nnodes:\n"+nodes+layout+"---\nWhat it is for.\n")
		found, err := automations.ReadAll(handbook)
		if err != nil || len(found) != 1 || !found[0].Active || !reflect.DeepEqual(found[0].Nodes, want) {
			t.Fatalf("with %q the automations read as %+v, %v, want %+v", layout, found, err, want)
		}
	}
}

// Checks a node named with a question mark is read in a list, at its end or before another, as YAML and the page that writes it have it.
func TestANodeNamedWithAQuestionMarkIsReadInAList(t *testing.T) {
	_, project := startAPIForAgents(t)
	writeProjectFile(t, project, "agents/one.md", agentThatDecides)
	writeAgentsThatRun(t, project, "a?b", "two")
	writeAutomation(t, project, "review", "  go: {trigger: manual}\n  Fix?: {after: [go], agent: one}\n  a: {after: [Fix?], agent: 'a?b'}\n  b: {after: [Fix?, \"a\"], agent: two}\n")
	nodes := nodesRead(t, project)
	if nodes[1].Name != "Fix?" || !reflect.DeepEqual(nodes[2].After, []string{"Fix?"}) || nodes[2].Agent != "a?b" || !reflect.DeepEqual(nodes[3].After, []string{"Fix?", "a"}) {
		t.Fatalf("the nodes are %+v, want each question mark as it was written", nodes)
	}
}

// Checks a schedule is written as a duration, as Go writes one.
func TestAScheduleIsWrittenAsADuration(t *testing.T) {
	_, handbook := startAPIWithProject(t)
	for written, every := range map[string]time.Duration{"1m": time.Minute, "1h30m": 90 * time.Minute, "1.5h": 90 * time.Minute, "24h": 24 * time.Hour} {
		writeAutomation(t, handbook, "nightly", "  a: {trigger: {every: "+written+"}}\n  b: {trigger: manual}\n")
		want := []automations.Node{{Name: "a", Trigger: &automations.Trigger{Kind: automations.TriggerEvery, Every: every}}, {Name: "b", Trigger: &automations.Trigger{Kind: automations.TriggerManual}}}
		if nodes := nodesRead(t, handbook); !reflect.DeepEqual(nodes, want) {
			t.Fatalf("every %s reads as %+v, want %+v", written, nodes, want)
		}
	}
}

// Checks a file with no nodes yet has no problem and is not active.
func TestAnAutomationWithNoNodesYetHasNoProblemAndIsNotActive(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	for _, text := range []string{"---\n---\n", "---\nnodes:\n---\n", "---\nnodes: {}\n---\n", "---\nactive:\n---\n"} {
		writeProjectFile(t, handbook, "automations/empty.md", text)
		if read := automationListed(t, api, handbook, "empty"); read.Problem != nil || read.Active || read.RunsAsStep {
			t.Fatalf("%q reads as %+v, want no problem and not active", text, read)
		}
	}
}

// Checks a file that cannot run says why, and is still listed.
func TestAnAutomationThatCannotRunSaysWhy(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeAgentsThatRun(t, handbook, "x")
	for written, why := range map[string]string{
		"a: {after: [ghost], agent: x}": `"ghost", which is no node`,
		"a: {after: [a], agent: x}":     "a → a",
		"a: {after: [c], agent: x}\n  b: {after: [a], agent: x}\n  c: {after: [b], agent: x}": "a → c → b → a",
		"a: {trigger: manual, agent: x}": "not one thing",
		"a: {after: []}":                 "not one thing",
		"a:":                             "not one thing",
		"a: {trigger: manual}\n  b: {after: [a], trigger: {every: 1h}}": "comes after none",
		"a: {trigger: {every: 10s}}":                                    "a minute or more",
		"a: {trigger: {every: soon}}":                                   "a minute or more",
		"a: {trigger: {every: 5é}}":                                     "a minute or more",
		"a: {trigger: {hourly: true}}":                                  "hourly",
		"a: {trigger: sometimes}":                                       "sometimes",
		"a: {trigger: {github: {on: issue, repo: o/r/x}}}":              "owner/name",
		"a: {trigger: {github: {on: push, repo: o/r}}}":                 "push",
		"a: {agnet: x}":                                                 "agnet",
		"a: {trigger: manual}\n  a: {agent: x}":                         "Two nodes",
		"a,b: {agent: x}":                                               "a comma",
		"a: {agent: nobody}":                                            "no agent of that name",
		"a: [agent, x]":                                                 "line 3",
	} {
		writeAutomation(t, handbook, "p", "  "+written+"\n")
		wantProblem(t, api, handbook, "p", why)
	}
	for text, why := range map[string]string{"just words": "no frontmatter", "---\nnodes: {}\n": "no frontmatter", "---\nactive: true\nnodes: [a]\n---\n": "line 3", "---\nactive: often\n---\n": "line 2", "---\nnodes: {a: [}\n---\n": "does not read"} {
		writeProjectFile(t, handbook, "automations/p.md", text)
		wantProblem(t, api, handbook, "p", why)
	}
}

// Checks only a step that runs a decision is followed by more than one node.
func TestOnlyADecisionIsFollowedByTwo(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeAgentsThatRun(t, handbook, "triage", "route", "plan", "quick")
	writeAutomation(t, handbook, "suggestions", "  go: {trigger: manual}\n  first: {after: [go], agent: triage}\n  second: {after: [first], agent: route}\n  third: {after: [second], agent: plan}\n  fourth: {after: [second], agent: quick}\n")
	wantProblem(t, api, handbook, "suggestions", `"second" is followed by "third" and "fourth"`)
	writeProjectFile(t, handbook, "agents/route.md", agentThatDecides)
	if problem := problemOf(t, api, handbook, "suggestions"); problem != "" {
		t.Fatalf("after a decision the automation says %q, want no problem", problem)
	}
}

// Checks a step whose agent cannot run is a problem with the automation, which says the agent's own.
func TestAStepWhoseAgentCannotRunIsAProblemWithTheAutomation(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeAutomation(t, handbook, "p", "  a: {agent: x}\n")
	for file, why := range map[string]string{"---\nterminalAgent: vim\n---\nDo it.\n": `"vim"`, "---\nterminalAgent: claude\n---\n": "no instructions"} {
		writeProjectFile(t, handbook, "agents/x.md", file)
		wantProblem(t, api, handbook, "p", why)
	}
}

// Checks an automation runs as a step only through one input and one output joined by steps, and that one which cannot makes those that run it unable to as well.
func TestAnAutomationRunsAsAStepOnlyThroughOneInputAndOneOutput(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeAgentsThatRun(t, handbook, "one", "two", "three")
	writeAutomation(t, handbook, "p", "  go: {trigger: manual}\n  first: {after: [go], agent: one}\n  nest: {after: [first], automation: ops/inner}\n  last: {after: [nest], agent: three}\n")
	writeAutomation(t, handbook, "ops/inner", innerNodes)
	outer, inner := automationListed(t, api, handbook, "p"), automationListed(t, api, handbook, "ops/inner")
	if outer.Problem != nil || outer.RunsAsStep || inner.Problem != nil || !inner.RunsAsStep {
		t.Fatalf("the automations read as %+v and %+v, want the inner alone to run as a step", outer, inner)
	}

	for nodes, why := range map[string]string{
		"  in: {trigger: input}\n  work: {after: [in], agent: two}\n":                                                                "an input and no output",
		"  work: {agent: two}\n  out: {after: [work], output: true}\n":                                                               "an output and no input",
		"  in: {trigger: input}\n  in 2: {trigger: input}\n  out: {after: [in], output: true}\n":                                     "more than one input",
		"  in: {trigger: input}\n  out: {after: [in], output: true}\n  out 2: {output: true}\n":                                      "more than one output",
		"  in: {trigger: input}\n  go: {trigger: manual}\n  work: {after: [go], agent: two}\n  out: {after: [work], output: true}\n": "not reached from its input",
		"  in: {trigger: input}\n  out: {after: [in], output: true}\n  more: {after: [out], agent: two}\n":                           "comes after the output",
		"  in: {trigger: input}\n  gone: {after: [in], automation: missing}\n  out: {after: [gone], output: true}\n":                 "no automation of that name",
	} {
		writeAutomation(t, handbook, "ops/inner", nodes)
		wantProblem(t, api, handbook, "ops/inner", why)
		wantProblem(t, api, handbook, "p", "no input and output")
	}

	if err := os.Remove(filepath.Join(handbook, "automations/ops/inner.md")); err != nil {
		t.Fatal(err)
	}
	wantProblem(t, api, handbook, "p", "no automation of that name")
}

// Checks an automation that runs itself through the automations it has as steps says the way round.
func TestAnAutomationNeverRunsItself(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeAutomation(t, handbook, "ops/inner", "  in: {trigger: input}\n  back: {after: [in], automation: p}\n  out: {after: [back], output: true}\n")
	writeAutomation(t, handbook, "p", "  in: {trigger: input}\n  nest: {after: [in], automation: ops/inner}\n  out: {after: [nest], output: true}\n")
	if problem, want := problemOf(t, api, handbook, "p"), "It runs itself: p → ops/inner → p."; problem != want {
		t.Fatalf("p says %q, want %q", problem, want)
	}
}

// Checks a decision goes on to steps that run agents and to the output, and never to a step that runs an automation.
func TestADecisionNeverGoesOnToAStepThatRunsAnAutomation(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeAgentsThatRun(t, handbook, "two")
	writeProjectFile(t, handbook, "agents/router.md", agentThatDecides)
	writeAutomation(t, handbook, "ops/inner", innerNodes)
	writeAutomation(t, handbook, "routed", "  go: {trigger: manual}\n  route: {after: [go], agent: router}\n  nest: {after: [route], automation: ops/inner}\n")
	wantProblem(t, api, handbook, "routed", "a decision goes on only to steps that run agents")
	writeAutomation(t, handbook, "routed", "  in: {trigger: input}\n  route: {after: [in], agent: router}\n  work: {after: [route], agent: two}\n  out: {after: [route], output: true}\n")
	if routed := automationListed(t, api, handbook, "routed"); routed.Problem != nil || !routed.RunsAsStep {
		t.Fatalf("the automation reads as %+v, want one that runs as a step", routed)
	}
}

// Checks a step after two waits for both, and is told which went before it and what each handed off.
func TestAStepAfterTwoWaitsForBothAndIsToldWhatEachHandedOff(t *testing.T) {
	nodes := []automations.Node{stepNode("left"), stepNode("right"), stepNode("join", "left", "right")}
	run := stepsStanding(automations.StepPending, "left", "right", "join")
	if outcomes, ready := standings(run, automations.Settle("p", nodes, run)); ready != "left, right" || outcomes != "running, running, pending" {
		t.Fatalf("the run starts %s and stands %s, want left and right alone", ready, outcomes)
	}
	note := "from left"
	run[0].Outcome, run[0].Note = automations.StepEnded, &note
	if ready := automations.Settle("p", nodes, run); len(ready) != 0 || run[2].Outcome != automations.StepPending {
		t.Fatalf("with right still running the run starts %+v, want none", ready)
	}
	run[1].Outcome = automations.StepEnded
	ready := automations.Settle("p", nodes, run)
	wantHanded := []agents.Handoff{{Step: "left", Note: "from left"}}
	if len(ready) != 1 || ready[0].StartedBy != "p, step join, after left, right" || !reflect.DeepEqual(ready[0].Handoffs, wantHanded) || run[2].StartedAt == nil {
		t.Fatalf("the run starts %+v, want join after left and right with the note of left", ready)
	}
}

// Checks a step that did not end well skips what follows it, and not a branch apart.
func TestAFailedStepSkipsWhatFollowsItAndNotABranchApart(t *testing.T) {
	nodes := []automations.Node{stepNode("broken"), stepNode("next", "broken"), stepNode("further", "next"), stepNode("apart"), stepNode("after apart", "apart")}
	run := stepsStanding(automations.StepPending, "broken", "next", "further", "apart", "after apart")
	run[0].Outcome, run[3].Outcome = automations.StepOutcome(agents.OutcomeTimedOut), automations.StepRunning
	if outcomes, ready := standings(run, automations.Settle("p", nodes, run)); ready != "" || outcomes != "timed out, skipped, skipped, running, pending" {
		t.Fatalf("the run starts %q and stands %s, want what follows the broken step skipped", ready, outcomes)
	}
	run[3].Outcome = automations.StepEnded
	if _, ready := standings(run, automations.Settle("p", nodes, run)); ready != "after apart" {
		t.Fatalf("the run starts %q, want after apart", ready)
	}
}

// Checks a decision goes on only to what it chose and hands that its share, and that a step after only steps not chosen is not chosen either.
func TestADecisionGoesOnOnlyToWhatItChoseAndHandsThatItsShare(t *testing.T) {
	nodes := []automations.Node{stepNode("triage"), stepNode("route", "triage"), stepNode("quick", "route"), stepNode("plan", "route"), stepNode("build", "plan"), stepNode("report", "quick", "build", "triage")}
	run := stepsStanding(automations.StepPending, "triage", "route", "quick", "plan", "build", "report")
	whole, share := "all of it", agents.Handoff{Step: "triage", Note: "a typo"}
	run[0].Outcome, run[0].Note = automations.StepEnded, &whole
	run[1].Outcome, run[1].Chose = automations.StepEnded, []automations.Chosen{{Step: "quick", Handed: []agents.Handoff{share}}}
	ready := automations.Settle("p", nodes, run)
	if outcomes, names := standings(run, ready); names != "quick" || outcomes != "ended, ended, running, not chosen, not chosen, pending" || !reflect.DeepEqual(ready[0].Handoffs, []agents.Handoff{share}) {
		t.Fatalf("the run starts %+v and stands %s, want quick alone with its share", ready, outcomes)
	}
	run[2].Outcome = automations.StepEnded
	ready = automations.Settle("p", nodes, run)
	if len(ready) != 1 || ready[0].StartedBy != "p, step report, after quick, triage" || ready[0].Handoffs[0].Note != whole {
		t.Fatalf("the run starts %+v, want report after quick and triage with what triage handed off", ready)
	}
}

// Checks the output ends as soon as what it comes after has, with what it was handed as its note, and that a decision which chose nothing leaves it not chosen.
func TestTheOutputEndsAtOnceWithWhatItWasHanded(t *testing.T) {
	nodes := []automations.Node{stepNode("left"), stepNode("right"), {Name: "out", After: []string{"left", "right"}, IsOutput: true}}
	run := stepsStanding(automations.StepEnded, "left", "right", "out")
	first, second := "one thing", "another"
	run[0].Note, run[1].Note, run[2].Outcome = &first, &second, automations.StepPending
	ready := automations.Settle("p", nodes, run)
	if out := run[2]; len(ready) != 0 || out.Outcome != automations.StepEnded || out.EndedAt == nil || out.Note == nil || *out.Note != "one thing\n\nanother" {
		t.Fatalf("the output stands %+v and the run starts %+v, want it ended with both notes", out, ready)
	}

	run = stepsStanding(automations.StepEnded, "left", "right", "out")
	run[0].Chose, run[1].Chose, run[2].Outcome = []automations.Chosen{}, []automations.Chosen{}, automations.StepPending
	automations.Settle("p", nodes, run)
	if run[2].Outcome != automations.StepNotChosen {
		t.Fatalf("the output stands %s, want it not chosen", run[2].Outcome)
	}
}

// Checks the runs are read as the old app logged them, newest first, and that one logged as running reads as interrupted, its running step interrupted and its waiting step skipped, since it went with a brood that stopped.
func TestTheRunsAreReadAsTheyWereLogged(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	step := `{"node":"%s","session":null,"startedAt":null,"endedAt":null,"outcome":"%s","error":null,"note":null}`
	run := `{"automation":"%s","id":"%s","startedAt":%d,"endedAt":null,"outcome":"%s","startedBy":null,"steps":[%s]}`
	going := fmt.Sprintf(run, "nightly", "b", 2, "running", fmt.Sprintf(step, "go", "ended")+","+fmt.Sprintf(step, "work", "running")+","+fmt.Sprintf(step, "report", "pending"))
	done := fmt.Sprintf(run, "review", "a", 1, "failed", strings.Replace(fmt.Sprintf(step, "route", "ended"), `"note":null`, `"note":null,"chose":[{"step":"fix","handed":[{"step":"go","note":"#12"}]}]`, 1))
	writeProjectFile(t, handbook, ".brood/automations/run-log.json", "["+going+","+done+"]")

	code, found := readAutomations(t, api, handbook)
	if code != http.StatusOK || len(found.Runs) != 2 || found.Runs[0].ID != "b" || found.Runs[1].ID != "a" {
		t.Fatalf("the automations answered %d %+v, want the runs b and a", code, found)
	}
	outcomes, _ := standings(found.Runs[0].Steps, nil)
	if found.Runs[0].Outcome != agents.OutcomeInterrupted || outcomes != "ended, interrupted, skipped" {
		t.Fatalf("the run left running reads as %s with steps %s, want it interrupted", found.Runs[0].Outcome, outcomes)
	}
	chose := found.Runs[1].Steps[0].Chose
	if found.Runs[1].Outcome != agents.OutcomeFailed || len(chose) != 1 || chose[0].Step != "fix" || chose[0].Handed[0].Note != "#12" || found.Runs[0].Steps[0].Chose != nil {
		t.Fatalf("the run that failed reads as %+v, want it as it was logged", found.Runs[1])
	}
}

// Checks runs that do not read are an error of brood's own, and not an empty list.
func TestRunsThatDoNotReadAreNotTakenForNone(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeProjectFile(t, handbook, ".brood/automations/run-log.json", "[{")
	if code, _ := send(t, http.MethodGet, api+"/api/automations?project="+url.QueryEscape(handbook), ""); code != http.StatusInternalServerError {
		t.Fatalf("runs that do not read answered %d, want 500", code)
	}
}

// Checks a page hears that the automations changed when a file of theirs does, and when an agent's file changes whether one can run, and nothing of them when a file changes and reads the same.
func TestAPageHearsThatTheAutomationsChanged(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	heard := listenForEvents(t, api)
	writeAgentsThatRun(t, handbook, "x")
	wantEvents(t, heard, "agents", "tree project")

	writeAutomation(t, handbook, "p", "  go: {trigger: manual}\n  work: {after: [go], agent: x}\n")
	wantEvents(t, heard, "automations", "tree project")
	writeProjectFile(t, handbook, "automations/p.md", "---\nnodes:\n  go: {trigger: manual}\n  work: {after: [go], agent: x}\n---\nWhat it is for.\n")
	wantNoEvents(t, heard)
	writeProjectFile(t, handbook, "agents/x.md", "---\nterminalAgent: claude\n---\n")
	wantEvents(t, heard, "agents", "automations")
	if err := os.Remove(filepath.Join(handbook, "automations/p.md")); err != nil {
		t.Fatal(err)
	}
	wantEvents(t, heard, "automations", "tree project")
}
