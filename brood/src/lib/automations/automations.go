package automations

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The folder among a project's notes that holds its automations.
const Folder = "automations"

// One node of an automation's graph: a trigger, a step that runs an agent or another automation, or the output.
type Node struct {
	Name       string
	After      []string // the nodes it waits for
	Trigger    *Trigger // what starts the automation here
	Agent      string   // the agent the step runs, by name
	Automation string   // the automation the step runs from its input, by name
	IsOutput   bool     // where what is handed back to an automation that runs this one comes out
}

// An automation of a project: a markdown file whose frontmatter is a graph of triggers and the agents they run.
type Automation struct {
	Name       string  `json:"name"`       // its path in the automations folder without .md, such as ops/review
	Active     bool    `json:"active"`     // its triggers start it; it can be run by hand either way
	Nodes      []Node  `json:"-"`          // in the file's order
	Problem    *string `json:"problem"`    // why the file cannot run as it stands
	RunsAsStep bool    `json:"runsAsStep"` // it has an input and an output, so another automation can run it as a step
}

// A markdown file in the automations folder, named for its path there without .md.
type file struct {
	name string
	text string
}

// Returns a project's automations by name: each markdown file in its automations folder or a folder in it, or none when it has no such folder. A hidden file or folder is left out. Each is read as the project's agents and its other automations stand.
func ReadAll(projectFolder string) ([]Automation, error) {
	// read the agents and the files
	known, err := agents.ReadAll(projectFolder)
	if err != nil {
		return nil, err
	}
	files, err := readFolder(filepath.Join(projectFolder, Folder), "")
	if err != nil {
		return nil, failure.Internal("brood could not read the automations: %w", err)
	}
	slices.SortFunc(files, func(a, b file) int { return strings.Compare(a.name, b.name) })

	// read each as an automation
	automations := []Automation{}
	for _, one := range files {
		automations = append(automations, parse(one.name, one.text, known))
	}
	refuseNested(automations)

	return automations, nil
}

// Returns the project's automation of that name.
func Read(projectFolder, name string) (Automation, error) {
	automations, err := ReadAll(projectFolder)
	if err != nil {
		return Automation{}, err
	}
	for _, automation := range automations {
		if automation.Name == name {
			return automation, nil
		}
	}

	return Automation{}, failure.NotFound("there is no automation named %s", name)
}

// Returns the markdown files in a folder and the folders in it, each named with the prefix before its path.
func readFolder(folder, prefix string) ([]file, error) {
	items, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	files := []file{}
	for _, item := range items {
		// follow a link to what it names
		path := filepath.Join(folder, item.Name())
		info, err := os.Stat(path)
		if err != nil || strings.HasPrefix(item.Name(), ".") {
			continue
		}

		// read a folder's own files, or a markdown file
		name, isMarkdown := strings.CutSuffix(item.Name(), ".md")
		switch {
		case info.IsDir():
			inside, err := readFolder(path, prefix+item.Name()+"/")
			if err != nil {
				return nil, err
			}
			files = append(files, inside...)
		case isMarkdown && info.Mode().IsRegular():
			text, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			files = append(files, file{name: prefix + name, text: string(text)})
		}
	}

	return files, nil
}

// Returns the automation a file's text makes as the project's agents stand, with what is wrong with it when it cannot run. Whether the automations it runs as steps can run is not looked at here.
func parse(name, text string, known []agents.Agent) Automation {
	automation := Automation{Name: name, Nodes: []Node{}}

	// read the frontmatter
	written, opens := frontmatterOf(text)
	if !opens {
		return refused(automation, "It has no frontmatter: start it with --- lines holding its nodes.")
	}
	active, nodes, err := readWritten(written)
	if err != nil {
		return refused(automation, fmt.Sprintf("Its frontmatter does not read: %s.", strings.TrimPrefix(err.Error(), "yaml: ")))
	}
	automation.Active = active

	// say what is wrong with its graph, which is not kept when it is not one
	if problem := graphProblem(nodes); problem != "" {
		return refused(automation, problem)
	}
	automation.Nodes = nodes
	if problem := cmp.Or(stepsProblem(known, nodes), endsProblem(nodes)); problem != "" {
		return refused(automation, problem)
	}
	automation.RunsAsStep = slices.ContainsFunc(nodes, func(node Node) bool { return node.IsOutput })

	return automation
}

// Returns an automation as one that cannot run, for this reason.
func refused(automation Automation, problem string) Automation {
	automation.Problem = &problem
	automation.RunsAsStep = false

	return automation
}
