package agents

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The folder among a project's notes that holds its agents.
const Folder = "agents"

// The keys an agent's frontmatter may hold, and the one type it may name.
const (
	terminalAgentKey = "terminalAgent"
	modelKey         = "model"
	typeKey          = "type"
	decisionType     = "decision"
)

// An agent of a project: a markdown file whose frontmatter says which terminal agent runs it, or that the decision model answers it.
type Agent struct {
	Name          string  `json:"name"`          // its path in the agents folder without .md, such as ops/tidy
	TerminalAgent string  `json:"terminalAgent"` // empty for a decision
	IsDecision    bool    `json:"isDecision"`    // the decision model answers it, as a step of an automation
	Model         *string `json:"model"`         // as the terminal agent's --model takes it; null starts it on its own
	Instructions  string  `json:"-"`             // what it is told: the text under its frontmatter
	Problem       *string `json:"problem"`       // why the file cannot run as it stands
}

// Returns a project's agents by name: each markdown file in its agents folder or a folder in it, or none when it has no such folder. A hidden file or folder is left out.
func ReadAll(projectFolder string) ([]Agent, error) {
	agents, err := readFolder(filepath.Join(projectFolder, Folder), "")
	if err != nil {
		return nil, failure.Internal("brood could not read the agents: %w", err)
	}
	slices.SortFunc(agents, func(a, b Agent) int { return strings.Compare(a.Name, b.Name) })

	return agents, nil
}

// Returns the project's agent of that name.
func Read(projectFolder, name string) (Agent, error) {
	agents, err := ReadAll(projectFolder)
	if err != nil {
		return Agent{}, err
	}
	for _, agent := range agents {
		if agent.Name == name {
			return agent, nil
		}
	}

	return Agent{}, failure.NotFound("there is no agent named %s", name)
}

// Returns why the agent is not run, or nothing when it can be. Having no instructions is not a problem with the file, which is only not written yet.
func (a Agent) Refusal() string {
	if a.Problem != nil {
		return *a.Problem
	}
	if a.Instructions == "" {
		return a.Name + " has no instructions."
	}

	return ""
}

// Returns the agents in a folder and the folders in it, each named with the prefix before its path.
func readFolder(folder, prefix string) ([]Agent, error) {
	items, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return []Agent{}, nil
	}
	if err != nil {
		return nil, err
	}

	agents := []Agent{}
	for _, item := range items {
		// follow a link to what it names
		path := filepath.Join(folder, item.Name())
		info, err := os.Stat(path)
		if err != nil || strings.HasPrefix(item.Name(), ".") {
			continue
		}

		// read a folder's own agents, or a markdown file as one
		name, isMarkdown := strings.CutSuffix(item.Name(), ".md")
		switch {
		case info.IsDir():
			inside, err := readFolder(path, prefix+item.Name()+"/")
			if err != nil {
				return nil, err
			}
			agents = append(agents, inside...)
		case isMarkdown && info.Mode().IsRegular():
			text, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			agents = append(agents, parse(prefix+name, string(text)))
		}
	}

	return agents, nil
}

// Returns the agent a file's text makes, with what is wrong with it when it cannot run.
func parse(name, text string) Agent {
	// read the frontmatter
	keys, body, opens := frontmatterOf(text)
	if !opens {
		problem := fmt.Sprintf("It has no frontmatter: start it with --- lines naming its %s.", terminalAgentKey)
		return Agent{Name: name, Instructions: strings.TrimSpace(text), Problem: &problem}
	}
	agent := Agent{Name: name, TerminalAgent: keys[terminalAgentKey], IsDecision: keys[typeKey] == decisionType, Instructions: strings.TrimSpace(body)}
	if model := keys[modelKey]; model != "" {
		agent.Model = &model
	}

	// say what is wrong with it
	if problem := problemOf(agent, keys); problem != "" {
		agent.Problem = &problem
	}

	return agent
}

// Returns why an agent cannot run as its frontmatter stands, or nothing when it can.
func problemOf(agent Agent, keys map[string]string) string {
	// refuse a key brood does not know, and a decision that names what runs it
	if key := unknownKeyIn(keys); key != "" {
		return fmt.Sprintf("Its frontmatter has %s, which brood does not know: an agent has a %s and may have a %s, or else has %s: %s.", key, terminalAgentKey, modelKey, typeKey, decisionType)
	}
	if agent.IsDecision {
		if agent.TerminalAgent != "" || agent.Model != nil {
			return fmt.Sprintf("It is a decision, which the decision model answers: take out its %s and %s.", terminalAgentKey, modelKey)
		}
		return ""
	}

	// refuse a type, a terminal agent or a model that is not one
	if kind := keys[typeKey]; kind != "" {
		return fmt.Sprintf("Its type %q is not one brood knows: leave it out, or make it %s.", kind, decisionType)
	}
	if _, known := terminal.AgentByID(agent.TerminalAgent); !known {
		return fmt.Sprintf("Its terminal agent %q is not one brood runs.", agent.TerminalAgent)
	}
	if agent.Model != nil && strings.ContainsFunc(*agent.Model, unicode.IsSpace) {
		return fmt.Sprintf("Its model %q has a space in it: name one model.", *agent.Model)
	}

	return ""
}

// Returns the first key, by name, that an agent's frontmatter may not hold, or nothing when it holds none.
func unknownKeyIn(keys map[string]string) string {
	unknown := []string{}
	for key := range keys {
		if key != terminalAgentKey && key != modelKey && key != typeKey {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) == 0 {
		return ""
	}

	return slices.Min(unknown)
}
