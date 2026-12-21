package automations

import (
	"fmt"
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/github"
)

// Returns why the nodes as they are written do not make a graph, or nothing when they do: each is one thing, named as no other is, and comes after nodes of the graph that do not come after it.
func graphProblem(nodes []Node) string {
	// each is one thing
	for _, node := range nodes {
		if problem := nodeProblem(node); problem != "" {
			return problem
		}
	}

	// each is named as no other is
	names := map[string]bool{}
	for _, node := range nodes {
		// a step is told those before it as a list with commas
		if strings.TrimSpace(node.Name) == "" || strings.Contains(node.Name, ",") {
			return fmt.Sprintf("A node's name %q is empty or holds a comma.", node.Name)
		}
		if names[node.Name] {
			return fmt.Sprintf("Two nodes are named %q.", node.Name)
		}
		names[node.Name] = true
	}

	// each comes after nodes of the graph, and none after itself
	for _, node := range nodes {
		for _, after := range node.After {
			if !names[after] {
				return fmt.Sprintf("%q comes after %q, which is no node of this automation.", node.Name, after)
			}
		}
	}
	if loop := loopIn(nodes); loop != nil {
		return fmt.Sprintf("Its nodes come after each other in a loop: %s.", strings.Join(loop, " → "))
	}

	return ""
}

// Returns why a node is not one a graph can hold, or nothing when it is: one thing, and a trigger only when it comes after none and watches a repo that is one.
func nodeProblem(node Node) string {
	things := 0
	for _, is := range []bool{node.Trigger != nil, node.Agent != "", node.Automation != "", node.IsOutput} {
		if is {
			things++
		}
	}
	switch {
	case things != 1:
		return fmt.Sprintf("The node %q is not one thing: give it a trigger, an agent, an automation or output: true.", node.Name)
	case node.Trigger == nil:
		return ""
	case len(node.After) > 0:
		return fmt.Sprintf("The trigger %q comes after other nodes: a trigger starts an automation, so it comes after none.", node.Name)
	case node.Trigger.Kind == TriggerGitHub && !github.IsRepo(node.Trigger.Repo):
		return fmt.Sprintf("The trigger %q has %q, which is not a repo written as owner/name.", node.Name, node.Trigger.Repo)
	}

	return ""
}

// Returns a loop of nodes each coming after the next, the first one met, or none.
func loopIn(nodes []Node) []string {
	clear := map[string]bool{}
	for _, node := range nodes {
		if loop := loopFrom(node.Name, nodes, nil, clear); loop != nil {
			return loop
		}
	}

	return nil
}

// Returns a loop met by following what a node comes after, given the path that led to it and the nodes known to lead to none.
func loopFrom(name string, nodes []Node, path []string, clear map[string]bool) []string {
	if clear[name] {
		return nil
	}
	if start := slices.Index(path, name); start >= 0 {
		return append(slices.Clone(path[start:]), name)
	}
	path = append(slices.Clone(path), name)
	for _, after := range nodeNamed(nodes, name).After {
		if loop := loopFrom(after, nodes, path, clear); loop != nil {
			return loop
		}
	}
	clear[name] = true

	return nil
}

// Returns the node of that name, which must be one of them.
func nodeNamed(nodes []Node, name string) Node {
	return nodes[slices.IndexFunc(nodes, func(node Node) bool { return node.Name == name })]
}

// Returns the names of the nodes that come right after a node.
func followersOf(nodes []Node, name string) []string {
	return namesWhere(nodes, func(node Node) bool { return slices.Contains(node.After, name) })
}

// Returns the names of the nodes that are so, in the file's order.
func namesWhere(nodes []Node, isSo func(Node) bool) []string {
	names := []string{}
	for _, node := range nodes {
		if isSo(node) {
			names = append(names, node.Name)
		}
	}

	return names
}

// Returns why an automation's input and output do not make one way through it, or nothing when they do or it has neither: one of each, the output reached from the input, and nothing after the output.
func endsProblem(nodes []Node) string {
	// count them
	inputs := namesWhere(nodes, func(node Node) bool { return node.Trigger != nil && node.Trigger.Kind == TriggerInput })
	outputs := namesWhere(nodes, func(node Node) bool { return node.IsOutput })
	switch {
	case len(inputs) == 0 && len(outputs) == 0:
		return ""
	case len(inputs) > 1:
		return "It has more than one input: what it is handed comes in at one."
	case len(outputs) > 1:
		return "It has more than one output: what it hands back goes out at one."
	case len(outputs) == 0:
		return "It has an input and no output: add one for what it hands back."
	case len(inputs) == 0:
		return "It has an output and no input: add one for what it is handed."
	}

	// join them
	input, output := inputs[0], outputs[0]
	if after := followersOf(nodes, output); len(after) > 0 {
		return fmt.Sprintf("%q comes after the output %q: the output is where a run ends.", after[0], output)
	}
	if !reachedFrom(nodes, input)[output] {
		return fmt.Sprintf("Its output %q is not reached from its input %q: join them with steps.", output, input)
	}

	return ""
}

// Returns the nodes that come after a node, and those after them, with the node itself.
func reachedFrom(nodes []Node, start string) map[string]bool {
	reached := map[string]bool{start: true}
	for growing := true; growing; {
		growing = false
		for _, node := range nodes {
			comesAfterOne := slices.ContainsFunc(node.After, func(after string) bool { return reached[after] })
			if !reached[node.Name] && comesAfterOne {
				reached[node.Name] = true
				growing = true
			}
		}
	}

	return reached
}
