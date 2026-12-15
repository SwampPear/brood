// Package automation is a project's automations, each a markdown file under automations/ whose frontmatter is a graph of triggers and the saved agents they run, each node naming the nodes it comes after; and the runs brood has made of them.
package automation

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
	"github.com/SwampPear/brood/backend/internal/utils/fs"
	"github.com/SwampPear/brood/backend/internal/utils/markdown"
)

const Dir = "automations"

var store = fs.Named[Automation]{Dir: Dir, Noun: "automation", NounWithArticle: "an automation", Parse: Parse}

type Kind string

const (
	TriggerNode Kind = "trigger"
	AgentNode   Kind = "agent"
)

// A Node is one trigger or step of an automation: a trigger, or a step that runs a saved agent by name. A step whose agent is a decision is the one node more than one node may come after: it chooses those the run goes on to.
type Node struct {
	Name    string   `json:"name"`
	After   []string `json:"after"`
	Trigger *Trigger `json:"trigger,omitempty"`
	Agent   string   `json:"agent,omitempty"`
}

func (node Node) kinds() []Kind {
	kinds := []Kind{}
	if node.Trigger != nil {
		kinds = append(kinds, TriggerNode)
	}
	if node.Agent != "" {
		kinds = append(kinds, AgentNode)
	}
	return kinds
}

// Kind is what the node is, and empty when it is not exactly one thing.
func (node Node) Kind() Kind {
	if kinds := node.kinds(); len(kinds) == 1 {
		return kinds[0]
	}
	return ""
}

type Automation struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
	// Nodes are in the order the file gives them.
	Nodes []Node `json:"nodes"`
	// Notes is the file's body, kept as it is.
	Notes string `json:"notes"`
	// Problem is why the file cannot run as it stands, and empty when it can.
	Problem string `json:"problem"`
	// Notice is what keeps a trigger from firing though the file can run, filled in where automations are listed for the page.
	Notice string `json:"notice,omitempty"`
}

type header struct {
	Active bool      `yaml:"active"`
	Nodes  yaml.Node `yaml:"nodes"`
}

type nodeFields struct {
	After   []string  `yaml:"after"`
	Trigger yaml.Node `yaml:"trigger"`
	Agent   string    `yaml:"agent"`
	// Choose is how a file from before decisions had a step's agent choose what continues, read to say so and never written.
	Choose bool `yaml:"choose"`
}

func Parse(name, text string) Automation {
	automation := Automation{Name: name, Nodes: []Node{}}
	var read header
	body, err := markdown.ReadFrontmatter(text, &read)
	automation.Notes = body
	if errors.Is(err, markdown.ErrNoFrontmatter) {
		automation.Problem = "It has no frontmatter: start it with --- lines holding its nodes."
		return automation
	}
	if err != nil {
		automation.Problem = err.Error()
		return automation
	}
	automation.Active = read.Active
	nodes, err := nodesOf(read.Nodes)
	if err != nil {
		automation.Problem = err.Error()
		return automation
	}
	automation.Nodes = nodes
	automation.Problem = problemOf(automation)
	return automation
}

func nodesOf(mapping yaml.Node) ([]Node, error) {
	nodes := []Node{}
	if mapping.Kind == 0 {
		return nodes, nil
	}
	if mapping.Kind != yaml.MappingNode {
		return nil, errors.New("Its nodes are a map of each node's name to what it is, such as triage: { after: [nightly], agent: triage-issues }.")
	}
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		name := mapping.Content[index].Value
		var fields nodeFields
		if err := mapping.Content[index+1].Decode(&fields); err != nil {
			return nil, errors.New("Its node " + strconv.Quote(name) + " does not read: " + err.Error())
		}
		if fields.Choose {
			return nil, errors.New("Its node " + strconv.Quote(name) + " is set to choose, which only a step that runs a decision agent does now: put one after it and take choose out.")
		}
		node := Node{Name: name, After: fields.After, Agent: fields.Agent}
		if node.After == nil {
			node.After = []string{}
		}
		trigger, err := triggerOf(fields.Trigger)
		if err != nil {
			return nil, errors.New("Its trigger " + strconv.Quote(name) + " does not read: " + err.Error())
		}
		node.Trigger = trigger
		nodes = append(nodes, node)
	}
	return nodes, nil
}

func triggerOf(written yaml.Node) (*Trigger, error) {
	if written.Kind == 0 {
		return nil, nil
	}
	var trigger Trigger
	if err := written.Decode(&trigger); err != nil {
		return nil, err
	}
	return &trigger, nil
}

func problemOf(automation Automation) string {
	names := map[string]Node{}
	for _, node := range automation.Nodes {
		if strings.TrimSpace(node.Name) == "" || strings.Contains(node.Name, ",") {
			return "A node's name " + strconv.Quote(node.Name) + " is empty or holds a comma."
		}
		if _, taken := names[node.Name]; taken {
			return "Two nodes are named " + strconv.Quote(node.Name) + "."
		}
		names[node.Name] = node
	}
	for _, node := range automation.Nodes {
		if problem := nodeProblemOf(node); problem != "" {
			return problem
		}
		for _, after := range node.After {
			if _, known := names[after]; !known {
				return strconv.Quote(node.Name) + " comes after " + strconv.Quote(after) + ", which is no node of this automation."
			}
		}
	}
	if cycle := cycleOf(automation.Nodes); cycle != nil {
		return "Its nodes come after each other in a loop: " + strings.Join(cycle, " → ") + "."
	}
	return ""
}

func nodeProblemOf(node Node) string {
	quoted := strconv.Quote(node.Name)
	switch node.Kind() {
	case TriggerNode:
		if len(node.After) > 0 {
			return "The trigger " + quoted + " comes after other nodes: a trigger starts an automation, so it comes after none."
		}
		if err := CheckTrigger(*node.Trigger); err != nil {
			return "The trigger " + quoted + ": " + err.Error()
		}
	case AgentNode:
	default:
		return "The node " + quoted + " is not one thing: give it a trigger or an agent."
	}
	return ""
}

// followersOf is the names of the nodes that come straight after the one named, in the file's order.
func followersOf(nodes []Node, name string) []string {
	followers := []string{}
	for _, node := range nodes {
		if slices.Contains(node.After, name) {
			followers = append(followers, node.Name)
		}
	}
	return followers
}

func quotedList(names []string) string {
	quoted := make([]string, len(names))
	for index, name := range names {
		quoted[index] = strconv.Quote(name)
	}
	return strings.Join(quoted, " and ")
}

// fanOutProblemOf is why the graph cannot run with the decisions it has, those of its steps whose agent is a decision: only such a step goes on to more than one node.
func fanOutProblemOf(nodes []Node, decisions map[string]agent.Agent) string {
	for _, node := range nodes {
		followers := followersOf(nodes, node.Name)
		if _, decides := decisions[node.Name]; !decides && len(followers) > 1 {
			return strconv.Quote(node.Name) + " is followed by " + quotedList(followers) + ": only a step that runs a decision agent goes on to more than one node, so put one after it."
		}
	}
	return ""
}

// decisionsOf is the steps among the nodes whose agent is a decision as the project's agents stand, each by its node's name.
func decisionsOf(projectDir string, nodes []Node) (map[string]agent.Agent, error) {
	agents, err := agentsOf(projectDir, nodes)
	maps.DeleteFunc(agents, func(_ string, one agent.Agent) bool { return one.Type != agent.DecisionType || one.Problem != "" })
	return agents, err
}

// agentsOf is the saved agent each step among the nodes runs as the project's agents stand, by its node's name.
func agentsOf(projectDir string, nodes []Node) (map[string]agent.Agent, error) {
	agents, err := agent.List(projectDir)
	if err != nil {
		return nil, err
	}
	run := map[string]agent.Agent{}
	for _, node := range nodes {
		if index := slices.IndexFunc(agents, func(one agent.Agent) bool { return one.Name == node.Agent }); index >= 0 {
			run[node.Name] = agents[index]
		}
	}
	return run, nil
}

// cycleOf is a loop of nodes each coming after the next, the first one met, and nil when there is none.
func cycleOf(nodes []Node) []string {
	after := map[string][]string{}
	for _, node := range nodes {
		after[node.Name] = node.After
	}
	const (
		unseen = iota
		onPath
		done
	)
	state := map[string]int{}
	path := []string{}
	var visit func(name string) []string
	visit = func(name string) []string {
		state[name] = onPath
		path = append(path, name)
		for _, next := range after[name] {
			switch state[next] {
			case onPath:
				start := slices.Index(path, next)
				return append(slices.Clone(path[start:]), next)
			case unseen:
				if cycle := visit(next); cycle != nil {
					return cycle
				}
			}
		}
		path = path[:len(path)-1]
		state[name] = done
		return nil
	}
	for _, node := range nodes {
		if state[node.Name] == unseen {
			if cycle := visit(node.Name); cycle != nil {
				return cycle
			}
		}
	}
	return nil
}

func Format(automation Automation) (string, error) {
	nodes := &yaml.Node{Kind: yaml.MappingNode}
	for _, node := range automation.Nodes {
		nodes.Content = append(nodes.Content, scalar(node.Name), nodeOf(node))
	}
	document := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar("active"), {Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(automation.Active)}, scalar("nodes"), nodes}}
	var written strings.Builder
	encoder := yaml.NewEncoder(&written)
	encoder.SetIndent(2)
	if err := encoder.Encode(document); err != nil {
		return "", err
	}
	text := "---\n" + written.String() + "---\n"
	if notes := strings.TrimSpace(automation.Notes); notes != "" {
		text += "\n" + notes + "\n"
	}
	return text, nil
}

func scalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Value: value}
}

// nodeOf writes a node on one line, as a person would by hand.
func nodeOf(node Node) *yaml.Node {
	fields := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
	add := func(key string, value *yaml.Node) { fields.Content = append(fields.Content, scalar(key), value) }
	if len(node.After) > 0 {
		after := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
		for _, name := range node.After {
			after.Content = append(after.Content, scalar(name))
		}
		add("after", after)
	}
	if node.Trigger != nil {
		trigger := &yaml.Node{}
		trigger.Encode(node.Trigger)
		trigger.Style = yaml.FlowStyle
		add("trigger", trigger)
	}
	if node.Agent != "" {
		add("agent", scalar(node.Agent))
	}
	return fields
}

// Read is an automation as its file and the project's agents stand: a problem its file alone does not show, such as two nodes after a step whose agent is no decision, is told with the rest.
func Read(projectDir, name string) (Automation, error) {
	automation, err := store.Read(projectDir, name)
	if err != nil || automation.Problem != "" {
		return automation, err
	}
	decisions, err := decisionsOf(projectDir, automation.Nodes)
	automation.Problem = fanOutProblemOf(automation.Nodes, decisions)
	return automation, err
}

func List(projectDir string) ([]Automation, error) {
	automations, err := store.List(projectDir)
	if err != nil {
		return nil, err
	}
	for index, automation := range automations {
		if automation.Problem != "" {
			continue
		}
		decisions, err := decisionsOf(projectDir, automation.Nodes)
		if err != nil {
			return nil, err
		}
		automations[index].Problem = fanOutProblemOf(automation.Nodes, decisions)
	}
	return automations, nil
}

// Create saves a new automation, refusing a name whose file is there already, in any case on a disk that ignores case.
func Create(projectDir string, automation Automation) (Automation, error) {
	if err := store.RefuseTaken(projectDir, automation.Name); err != nil {
		return Automation{}, err
	}
	return Write(projectDir, automation)
}

// Write saves an automation as its file, refusing one that could not run.
func Write(projectDir string, automation Automation) (Automation, error) {
	if err := store.CheckName(automation.Name); err != nil {
		return Automation{}, err
	}
	if automation.Nodes == nil {
		automation.Nodes = []Node{}
	}
	for index := range automation.Nodes {
		if automation.Nodes[index].After == nil {
			automation.Nodes[index].After = []string{}
		}
	}
	automation.Notes = strings.TrimSpace(automation.Notes)
	automation.Problem, automation.Notice = "", ""
	if problem := problemOf(automation); problem != "" {
		return Automation{}, apperr.Invalidf("%s", problem)
	}
	decisions, err := decisionsOf(projectDir, automation.Nodes)
	if err != nil {
		return Automation{}, err
	}
	if problem := fanOutProblemOf(automation.Nodes, decisions); problem != "" {
		return Automation{}, apperr.Invalidf("%s", problem)
	}
	text, err := Format(automation)
	if err != nil {
		return Automation{}, err
	}
	if err := store.Write(projectDir, automation.Name, text); err != nil {
		return Automation{}, err
	}
	return automation, nil
}

func Delete(projectDir, name string) error {
	return store.Delete(projectDir, name)
}
