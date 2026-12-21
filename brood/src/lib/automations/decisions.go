package automations

import (
	"errors"
	"slices"
	"sync"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/models"
)

// How many parts the decision model is asked about at once.
const askedAtOnce = 8

// What a part of a note is for, when it is for no one step: a step's own is its place among the options.
const (
	forEveryStep = -1
	forNoStep    = -2
)

// A node a decision can go on to, and what it does.
type stepOption struct {
	step         string
	agent        string // the agent it runs; none for the output
	instructions string // that agent's
}

// A step whose agent is a decision: the decision model chooses which of the steps after it, or the output after it, the run goes on to.
type decision struct {
	automation   string
	step         string
	instructions string
	options      []stepOption // in the file's order
}

// Returns the decisions among an automation's nodes, as the project's agents stand.
func decisionsOf(automation string, nodes []Node, known []agents.Agent) []decision {
	decisions := []decision{}
	for _, node := range nodes {
		agent, runsOne := agentOf(known, node)
		if !runsOne || !agent.IsDecision {
			continue
		}
		deciding := decision{automation: automation, step: node.Name, instructions: agent.Instructions}
		for _, follower := range followersOf(nodes, node.Name) {
			after := nodeNamed(nodes, follower)
			if next, runsOne := agentOf(known, after); runsOne {
				deciding.options = append(deciding.options, stepOption{step: follower, agent: next.Name, instructions: next.Instructions})
			} else if after.IsOutput {
				deciding.options = append(deciding.options, stepOption{step: follower})
			}
		}
		decisions = append(decisions, deciding)
	}

	return decisions
}

// Returns the agent a node runs, and whether it runs one the project has.
func agentOf(known []agents.Agent, node Node) (agents.Agent, bool) {
	at := slices.IndexFunc(known, func(agent agents.Agent) bool { return agent.Name == node.Agent })
	if node.Agent == "" || at < 0 {
		return agents.Agent{}, false
	}

	return known[at], true
}

// Splits what the step was handed among those after it: the run goes on to each step a part is for, handed its parts and those for every step. With no part for one step alone it goes on to every step if a part is for them all, and else to none.
func (d decision) decide(asked *models.Models, handoffs []agents.Handoff) ([]Chosen, error) {
	chose := []Chosen{}
	if len(d.options) == 0 {
		return chose, nil
	}

	// ask what each part is for, or with none which step the run goes on to
	parts := partsOf(handoffs)
	routes, err := d.routesOf(asked, parts)
	if err != nil {
		return nil, err
	}

	// hand each step chosen its parts
	isSplit := slices.ContainsFunc(routes, func(route int) bool { return route >= 0 })
	for index, option := range d.options {
		if !slices.Contains(routes, index) && (isSplit || !slices.Contains(routes, forEveryStep)) {
			continue
		}
		handed := []agents.Handoff{}
		for i, part := range parts {
			switch last := len(handed) - 1; {
			case routes[i] != index && routes[i] != forEveryStep:
			case last >= 0 && handed[last].Step == part.from:
				handed[last].Note += "\n\n" + part.text
			default:
				handed = append(handed, agents.Handoff{Step: part.from, Note: part.text})
			}
		}
		chose = append(chose, Chosen{Step: option.step, Handed: handed})
	}

	return chose, nil
}

// Asks about each of these, several at once, and returns what each is for and whether the model would say, or the first failure.
func (d decision) askAbout(asked *models.Models, about []*part) ([]int, []bool, error) {
	routes, said, errs := make([]int, len(about)), make([]bool, len(about)), make([]error, len(about))
	choices, limit := d.choices(), make(chan struct{}, askedAtOnce)
	var asking sync.WaitGroup
	for i, one := range about {
		asking.Go(func() {
			limit <- struct{}{}
			routes[i], said[i], errs[i] = d.ask(asked, choices, one)
			<-limit
		})
	}
	asking.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, nil, err
		}
	}

	return routes, said, nil
}

// Returns what each part is for, or with no parts what the run as a whole is. An answer the model would not give counts as every step, unless it would give none.
func (d decision) routesOf(asked *models.Models, parts []part) ([]int, error) {
	// ask about each part, or once about none
	about := []*part{nil}
	if len(parts) > 0 {
		about = about[:0]
		for i := range parts {
			about = append(about, &parts[i])
		}
	}
	routes, said, err := d.askAbout(asked, about)
	if err != nil {
		return nil, err
	}

	// read the answers
	if !slices.Contains(said, true) {
		return nil, errors.New("the decision model would not say which step the run goes on to")
	}
	for i := range routes {
		if !said[i] {
			routes[i] = forEveryStep
		}
	}

	return routes, nil
}
