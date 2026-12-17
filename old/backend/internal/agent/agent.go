// Package agent is a project's agents, each a markdown file under agents/ whose frontmatter says which terminal agent runs it, or that it is a decision, and whose body is what that terminal agent or the decision model is told; and the runs brood has made of them.
package agent

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
	"github.com/SwampPear/brood/backend/internal/utils/fs"
	"github.com/SwampPear/brood/backend/internal/utils/markdown"
)

const Dir = "agents"

// DecisionType is an agent that runs no terminal agent: as an automation's step it has the decision model choose which of the steps after it the run goes on to, by its instructions.
const DecisionType = "decision"

var store = fs.Named[Agent]{Dir: Dir, Noun: "agent", NounWithArticle: "an agent", Parse: Parse}

type Agent struct {
	Name string `json:"name"`
	// Type is DecisionType for a decision, and empty for an agent a terminal agent runs.
	Type          string `json:"type,omitempty"`
	TerminalAgent string `json:"terminalAgent"`
	// Model is the model the agent starts on, as its --model takes it, and empty for the agent's own.
	Model        string `json:"model,omitempty"`
	Instructions string `json:"instructions"`
	// Problem is why the file cannot run as it stands, and empty when it can.
	Problem string `json:"problem"`
}

// header is an agent's frontmatter. Triggers and Every are how a file from before automations held every schedule said its own, read to say so and never written.
type header struct {
	Type          string      `yaml:"type,omitempty"`
	TerminalAgent string      `yaml:"terminalAgent,omitempty"`
	Model         string      `yaml:"model,omitempty"`
	Triggers      []yaml.Node `yaml:"triggers,omitempty"`
	Every         string      `yaml:"every,omitempty"`
}

const scheduledProblem = "Its file gives it a schedule, which only an automation has now: make an automation whose trigger starts it, then save it here to take the schedule out of its file."

func (read header) isScheduled() bool {
	return read.Every != "" || slices.ContainsFunc(read.Triggers, func(trigger yaml.Node) bool {
		return trigger.Kind != yaml.ScalarNode || trigger.Value != ManualKind
	})
}

func Parse(name, text string) Agent {
	agent := Agent{Name: name}
	var read header
	body, err := markdown.ReadFrontmatter(text, &read)
	agent.Instructions = body
	if errors.Is(err, markdown.ErrNoFrontmatter) {
		agent.Problem = "It has no frontmatter: start it with --- lines naming its terminal agent."
		return agent
	}
	if err != nil {
		agent.Problem = err.Error()
		return agent
	}
	agent.Type, agent.TerminalAgent, agent.Model = read.Type, read.TerminalAgent, read.Model
	agent.Problem = problemOf(agent)
	if agent.Problem == "" && read.isScheduled() {
		agent.Problem = scheduledProblem
	}
	return agent
}

func problemOf(agent Agent) string {
	switch {
	case agent.Type == DecisionType:
		if agent.TerminalAgent != "" || agent.Model != "" {
			return "It is a decision, which the decision model answers: take its terminal agent and model out."
		}
		if agent.Instructions == "" {
			return "It has no instructions."
		}
		return ""
	case agent.Type != "":
		return "Its type " + strconv.Quote(agent.Type) + " is not one brood knows: leave it out, or make it " + DecisionType + "."
	}
	if _, known := terminal.AgentByID(agent.TerminalAgent); !known {
		return "Its terminal agent " + strconv.Quote(agent.TerminalAgent) + " is not one brood runs."
	}
	if strings.ContainsFunc(agent.Model, unicode.IsSpace) {
		return "Its model " + strconv.Quote(agent.Model) + " has a space in it: name one model."
	}
	if agent.Instructions == "" {
		return "It has no instructions."
	}
	return ""
}

func Format(agent Agent) (string, error) {
	var written strings.Builder
	encoder := yaml.NewEncoder(&written)
	encoder.SetIndent(2)
	if err := encoder.Encode(header{Type: agent.Type, TerminalAgent: agent.TerminalAgent, Model: agent.Model}); err != nil {
		return "", err
	}
	return "---\n" + written.String() + "---\n\n" + strings.TrimSpace(agent.Instructions) + "\n", nil
}

func Read(projectDir, name string) (Agent, error) {
	return store.Read(projectDir, name)
}

func List(projectDir string) ([]Agent, error) {
	return store.List(projectDir)
}

// Create saves a new agent, refusing a name whose file is there already, so a draft cannot overwrite one saved. On a disk that ignores case, a name that differs only in case finds the same file and is refused as well.
func Create(projectDir string, agent Agent) (Agent, error) {
	if err := store.RefuseTaken(projectDir, agent.Name); err != nil {
		return Agent{}, err
	}
	return Write(projectDir, agent)
}

// Write saves an agent as its file, refusing one that could not run.
func Write(projectDir string, agent Agent) (Agent, error) {
	if err := store.CheckName(agent.Name); err != nil {
		return Agent{}, err
	}
	agent.Instructions = strings.TrimSpace(agent.Instructions)
	if problem := problemOf(agent); problem != "" {
		return Agent{}, apperr.Invalidf("%s", problem)
	}
	text, err := Format(agent)
	if err != nil {
		return Agent{}, err
	}
	if err := store.Write(projectDir, agent.Name, text); err != nil {
		return Agent{}, err
	}
	return agent, nil
}

func Delete(projectDir, name string) error {
	return store.Delete(projectDir, name)
}
