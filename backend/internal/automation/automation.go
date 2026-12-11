// Package automation is a project's automations, each a markdown file under automations/ whose frontmatter is a graph of triggers and the saved agents they run, each node naming the nodes it comes after; and the runs brood has made of them.
package automation

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/file"
)

const Dir = "automations"

var store = file.Named[Automation]{Dir: Dir, Noun: "automation", NounWithArticle: "an automation", Parse: Parse}

type Kind string

const (
	TriggerNode Kind = "trigger"
	AgentNode   Kind = "agent"
)

// A Node is one trigger or step of an automation: a trigger, or a step that runs a saved agent by name.
type Node struct {
	Name    string   `json:"name"`
	After   []string `json:"after"`
	Trigger *Trigger `json:"trigger,omitempty"`
	Agent   string   `json:"agent,omitempty"`
	// Choose is a step whose agent chooses which of the steps after it continue.
	Choose bool `json:"choose,omitempty"`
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
}

type header struct {
	Active bool      `yaml:"active"`
	Nodes  yaml.Node `yaml:"nodes"`
}

// nodeFields is a node as its file holds it. AgentBeforeRename is agent as a file from before agents were renamed from automations named it, read and never written.
type nodeFields struct {
	After             []string  `yaml:"after"`
	Trigger           yaml.Node `yaml:"trigger"`
	Agent             string    `yaml:"agent"`
	AgentBeforeRename string    `yaml:"automation"`
	Choose            bool      `yaml:"choose"`
}

func Parse(name, text string) Automation {
	automation := Automation{Name: name, Nodes: []Node{}}
	var read header
	body, err := file.ReadFrontmatter(text, &read)
	automation.Notes = body
	if errors.Is(err, file.ErrNoFrontmatter) {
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
		node := Node{Name: name, After: fields.After, Agent: cmp.Or(fields.Agent, fields.AgentBeforeRename), Choose: fields.Choose}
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
		if node.Choose {
			return "The trigger " + quoted + " is set to choose: only a step's agent chooses which steps continue."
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
	if node.Choose {
		add("choose", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
	}
	return fields
}

func Read(projectDir, name string) (Automation, error) {
	return store.Read(projectDir, name)
}

func List(projectDir string) ([]Automation, error) {
	return store.List(projectDir)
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
	automation.Problem = ""
	if problem := problemOf(automation); problem != "" {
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
