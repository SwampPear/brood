package automations

import (
	"fmt"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// The line that opens a file's frontmatter, and the one that closes it.
const frontmatterFence = "---"

// What stands in for a question mark while the YAML is parsed: a character kept for private use, which no file has.
const heldMark = '\uE000'

// The keys an automation's frontmatter may hold, and those of a node in it.
const (
	activeKey     = "active"
	nodesKey      = "nodes"
	afterKey      = "after"
	triggerKey    = "trigger"
	agentKey      = "agent"
	automationKey = "automation"
	outputKey     = "output"
)

// Returns what a markdown file holds between the two --- lines it opens with, and whether it opens with any.
func frontmatterOf(text string) (string, bool) {
	lines := strings.Split(text, "\n")
	if !isFence(lines[0]) {
		return "", false
	}
	for i, line := range lines[1:] {
		if isFence(line) {
			return strings.Join(lines[1:i+1], "\n"), true
		}
	}

	return "", false
}

// Reports whether a line is one that opens or closes a frontmatter.
func isFence(line string) bool {
	return strings.TrimRightFunc(line, unicode.IsSpace) == frontmatterFence
}

// Returns whether a frontmatter says its triggers start the automation, and its nodes in the file's order, or why it does not read. A key brood does not know is passed over, such as where the page puts each node.
func readWritten(frontmatter string) (bool, []Node, error) {
	// read the YAML under its first line again, so a line number in a refusal is the file's
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(frontmatterFence+"\n"+withMarksHeld(frontmatter)), &document); err != nil {
		return false, nil, err
	}
	putMarksBack(&document)
	if len(document.Content) == 0 || isNull(document.Content[0]) {
		return false, []Node{}, nil
	}
	keys := document.Content[0]
	if keys.Kind != yaml.MappingNode {
		return false, nil, fmt.Errorf("line %d: it is not a map of keys", keys.Line)
	}

	// read the keys brood knows
	active, nodes := false, []Node{}
	for i := 0; i+1 < len(keys.Content); i += 2 {
		var err error
		switch value := keys.Content[i+1]; keys.Content[i].Value {
		case activeKey:
			err = value.Decode(&active)
		case nodesKey:
			nodes, err = nodesWritten(value)
		}
		if err != nil {
			return false, nil, err
		}
	}

	return active, nodes, nil
}

// Returns the YAML with a stand-in for each question mark that ends or is inside a word, as in [Needs Fix?], which is YAML the parser refuses. One that starts a word is left, since it can be YAML's own.
func withMarksHeld(written string) string {
	var held strings.Builder
	before := ' '
	for _, char := range written {
		if char == '?' && !unicode.IsSpace(before) && !strings.ContainsRune("[{,", before) {
			held.WriteRune(heldMark)
		} else {
			held.WriteRune(char)
		}
		before = char
	}

	return held.String()
}

// Puts the question marks back in what was read.
func putMarksBack(read *yaml.Node) {
	read.Value = strings.ReplaceAll(read.Value, string(heldMark), "?")
	for _, inside := range read.Content {
		putMarksBack(inside)
	}
}

// Returns the nodes as they are written, in order, with a name written twice in it twice.
func nodesWritten(written *yaml.Node) ([]Node, error) {
	nodes := []Node{}
	if isNull(written) {
		return nodes, nil
	}
	if written.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("line %d: %s is not a map of each node's name to what it is", written.Line, nodesKey)
	}
	for i := 0; i+1 < len(written.Content); i += 2 {
		name := written.Content[i].Value
		node, err := nodeWritten(name, written.Content[i+1])
		if err != nil {
			return nil, fmt.Errorf("node %q: %w", name, err)
		}
		nodes = append(nodes, node)
	}

	return nodes, nil
}

// Returns a node as it is written, which may be no one thing, or several.
func nodeWritten(name string, written *yaml.Node) (Node, error) {
	node := Node{Name: name}
	if written.Kind != yaml.MappingNode && !isNull(written) {
		return node, fmt.Errorf("line %d: it is not a map of what the node is", written.Line)
	}
	for i := 0; i+1 < len(written.Content); i += 2 {
		var err error
		switch key, value := written.Content[i], written.Content[i+1]; key.Value {
		case afterKey:
			err = value.Decode(&node.After)
		case triggerKey:
			node.Trigger, err = triggerWritten(value)
		case agentKey:
			err = value.Decode(&node.Agent)
		case automationKey:
			err = value.Decode(&node.Automation)
		case outputKey:
			err = value.Decode(&node.IsOutput)
		default:
			err = fmt.Errorf("line %d: it has %s, which brood does not know: a node has a %s, an %s, an %s or %s: true, and may come %s others", key.Line, key.Value, triggerKey, agentKey, automationKey, outputKey, afterKey)
		}
		if err != nil {
			return node, err
		}
	}

	return node, nil
}

// Reports whether a value is written as nothing.
func isNull(written *yaml.Node) bool {
	return written.Kind == yaml.ScalarNode && written.Tag == "!!null"
}
