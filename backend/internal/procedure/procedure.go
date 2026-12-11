// Package procedure is a project's procedures, each a markdown file under procedures/ whose frontmatter is a graph of triggers and the saved automations they run, each node naming the nodes it comes after; and the runs brood has made of them.
package procedure

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/automation"
)

const Dir = "procedures"

const fileSuffix = ".md"

type Kind string

const (
	TriggerNode    Kind = "trigger"
	AutomationNode Kind = "automation"
)

// A Node is one trigger or step of a procedure: a trigger, or a step that runs a saved automation by name.
type Node struct {
	Name       string              `json:"name"`
	After      []string            `json:"after"`
	Trigger    *automation.Trigger `json:"trigger,omitempty"`
	Automation string              `json:"automation,omitempty"`
	// Choose is a step whose agent chooses which of the steps after it continue.
	Choose bool `json:"choose,omitempty"`
}

func (node Node) kinds() []Kind {
	kinds := []Kind{}
	if node.Trigger != nil {
		kinds = append(kinds, TriggerNode)
	}
	if node.Automation != "" {
		kinds = append(kinds, AutomationNode)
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

type Procedure struct {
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

type nodeFields struct {
	After      []string  `yaml:"after"`
	Trigger    yaml.Node `yaml:"trigger"`
	Automation string    `yaml:"automation"`
	Choose     bool      `yaml:"choose"`
}

var frontmatter = regexp.MustCompile(`(?s)\A---\r?\n(.*?)\r?\n---[ \t]*(?:\r?\n|\z)`)

func Parse(name, text string) Procedure {
	procedure := Procedure{Name: name, Nodes: []Node{}}
	found := frontmatter.FindStringSubmatch(text)
	if found == nil {
		procedure.Problem = "It has no frontmatter: start it with --- lines holding its nodes."
		procedure.Notes = strings.TrimSpace(text)
		return procedure
	}
	procedure.Notes = strings.TrimSpace(text[len(found[0]):])
	var read header
	if err := yaml.Unmarshal([]byte(found[1]), &read); err != nil {
		procedure.Problem = "Its frontmatter does not read: " + err.Error()
		return procedure
	}
	procedure.Active = read.Active
	nodes, err := nodesOf(read.Nodes)
	if err != nil {
		procedure.Problem = err.Error()
		return procedure
	}
	procedure.Nodes = nodes
	procedure.Problem = problemOf(procedure)
	return procedure
}

func nodesOf(mapping yaml.Node) ([]Node, error) {
	nodes := []Node{}
	if mapping.Kind == 0 {
		return nodes, nil
	}
	if mapping.Kind != yaml.MappingNode {
		return nil, errors.New("Its nodes are a map of each node's name to what it is, such as triage: { after: [nightly], automation: triage-issues }.")
	}
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		name := mapping.Content[index].Value
		var fields nodeFields
		if err := mapping.Content[index+1].Decode(&fields); err != nil {
			return nil, errors.New("Its node " + strconv.Quote(name) + " does not read: " + err.Error())
		}
		node := Node{Name: name, After: fields.After, Automation: fields.Automation, Choose: fields.Choose}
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

func triggerOf(written yaml.Node) (*automation.Trigger, error) {
	if written.Kind == 0 {
		return nil, nil
	}
	var trigger automation.Trigger
	if err := written.Decode(&trigger); err != nil {
		return nil, err
	}
	return &trigger, nil
}

func problemOf(procedure Procedure) string {
	names := map[string]Node{}
	for _, node := range procedure.Nodes {
		if strings.TrimSpace(node.Name) == "" || strings.Contains(node.Name, ",") {
			return "A node's name " + strconv.Quote(node.Name) + " is empty or holds a comma."
		}
		if _, taken := names[node.Name]; taken {
			return "Two nodes are named " + strconv.Quote(node.Name) + "."
		}
		names[node.Name] = node
	}
	for _, node := range procedure.Nodes {
		if problem := nodeProblemOf(node); problem != "" {
			return problem
		}
		for _, after := range node.After {
			if _, known := names[after]; !known {
				return strconv.Quote(node.Name) + " comes after " + strconv.Quote(after) + ", which is no node of this procedure."
			}
		}
	}
	if cycle := cycleOf(procedure.Nodes); cycle != nil {
		return "Its nodes come after each other in a loop: " + strings.Join(cycle, " → ") + "."
	}
	return ""
}

func nodeProblemOf(node Node) string {
	quoted := strconv.Quote(node.Name)
	switch node.Kind() {
	case TriggerNode:
		if len(node.After) > 0 {
			return "The trigger " + quoted + " comes after other nodes: a trigger starts a procedure, so it comes after none."
		}
		if node.Choose {
			return "The trigger " + quoted + " is set to choose: only a step's agent chooses which steps continue."
		}
		if err := automation.CheckTrigger(*node.Trigger); err != nil {
			return "The trigger " + quoted + ": " + err.Error()
		}
	case AutomationNode:
	default:
		return "The node " + quoted + " is not one thing: give it a trigger or an automation."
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

func Format(procedure Procedure) (string, error) {
	nodes := &yaml.Node{Kind: yaml.MappingNode}
	for _, node := range procedure.Nodes {
		nodes.Content = append(nodes.Content, scalar(node.Name), nodeOf(node))
	}
	document := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar("active"), {Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(procedure.Active)}, scalar("nodes"), nodes}}
	var written strings.Builder
	encoder := yaml.NewEncoder(&written)
	encoder.SetIndent(2)
	if err := encoder.Encode(document); err != nil {
		return "", err
	}
	text := "---\n" + written.String() + "---\n"
	if notes := strings.TrimSpace(procedure.Notes); notes != "" {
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
	if node.Automation != "" {
		add("automation", scalar(node.Automation))
	}
	if node.Choose {
		add("choose", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
	}
	return fields
}

func fileOf(projectDir, name string) (string, error) {
	if name == "" || strings.ContainsAny(name, `/\:`) || strings.HasPrefix(name, ".") || strings.TrimSpace(name) != name {
		return "", apperr.Invalidf("%q cannot name a procedure: use no slash, colon or leading dot.", name)
	}
	return filepath.Join(projectDir, Dir, name+fileSuffix), nil
}

func Read(projectDir, name string) (Procedure, error) {
	file, err := fileOf(projectDir, name)
	if err != nil {
		return Procedure{}, err
	}
	text, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return Procedure{}, apperr.NotFoundf("There is no procedure named %s.", name)
	}
	if err != nil {
		return Procedure{}, err
	}
	return Parse(name, string(text)), nil
}

func List(projectDir string) ([]Procedure, error) {
	items, err := os.ReadDir(filepath.Join(projectDir, Dir))
	if errors.Is(err, fs.ErrNotExist) {
		return []Procedure{}, nil
	}
	if err != nil {
		return nil, err
	}
	procedures := []Procedure{}
	for _, item := range items {
		name, isOne := strings.CutSuffix(item.Name(), fileSuffix)
		if !isOne || item.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		procedure, err := Read(projectDir, name)
		if err != nil {
			return nil, err
		}
		procedures = append(procedures, procedure)
	}
	slices.SortFunc(procedures, func(a, b Procedure) int { return strings.Compare(a.Name, b.Name) })
	return procedures, nil
}

// Create saves a new procedure, refusing a name whose file is there already, in any case on a disk that ignores case.
func Create(projectDir string, procedure Procedure) (Procedure, error) {
	file, err := fileOf(projectDir, procedure.Name)
	if err != nil {
		return Procedure{}, err
	}
	if _, err := os.Stat(file); err == nil {
		return Procedure{}, apperr.Takenf("%s is taken.", procedure.Name)
	}
	return Write(projectDir, procedure)
}

// Write saves a procedure as its file, refusing one that could not run.
func Write(projectDir string, procedure Procedure) (Procedure, error) {
	file, err := fileOf(projectDir, procedure.Name)
	if err != nil {
		return Procedure{}, err
	}
	if procedure.Nodes == nil {
		procedure.Nodes = []Node{}
	}
	for index := range procedure.Nodes {
		if procedure.Nodes[index].After == nil {
			procedure.Nodes[index].After = []string{}
		}
	}
	procedure.Notes = strings.TrimSpace(procedure.Notes)
	procedure.Problem = ""
	if problem := problemOf(procedure); problem != "" {
		return Procedure{}, apperr.Invalidf("%s", problem)
	}
	text, err := Format(procedure)
	if err != nil {
		return Procedure{}, err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return Procedure{}, err
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		return Procedure{}, err
	}
	return procedure, nil
}

func Delete(projectDir, name string) error {
	file, err := fileOf(projectDir, name)
	if err != nil {
		return err
	}
	if err := os.Remove(file); errors.Is(err, fs.ErrNotExist) {
		return apperr.NotFoundf("There is no procedure named %s.", name)
	} else {
		return err
	}
}
