package automations

import (
	"fmt"
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/agents"
)

// Returns why a graph cannot run in a project with these agents, or nothing when it can: only a decision is followed by more than one node, none of them a step that runs an automation, and each step's agent can run.
func stepsProblem(known []agents.Agent, nodes []Node) string {
	// a decision goes on to agents and the output alone
	for _, node := range nodes {
		if !isDecision(known, node) {
			continue
		}
		for _, follower := range followersOf(nodes, node.Name) {
			if nodeNamed(nodes, follower).Automation != "" {
				return fmt.Sprintf("%q comes right after the decision %q: a decision goes on only to steps that run agents and to the output.", follower, node.Name)
			}
		}
	}

	// any other node goes on to one
	for _, node := range nodes {
		followers := followersOf(nodes, node.Name)
		if isDecision(known, node) || len(followers) < 2 {
			continue
		}
		for i, follower := range followers {
			followers[i] = fmt.Sprintf("%q", follower)
		}
		return fmt.Sprintf("%q is followed by %s: only a step that runs a decision goes on to more than one node, so put one after it.", node.Name, strings.Join(followers, " and "))
	}

	// each step's agent can run
	for _, node := range nodes {
		if problem := agentProblem(known, node); problem != "" {
			return problem
		}
	}

	return ""
}

// Reports whether a node is a step that runs a decision.
func isDecision(known []agents.Agent, node Node) bool {
	return slices.ContainsFunc(known, func(agent agents.Agent) bool { return agent.Name == node.Agent && agent.IsDecision })
}

// Returns why the agent a step runs cannot run, or nothing when it can or the node runs none.
func agentProblem(known []agents.Agent, node Node) string {
	if node.Agent == "" {
		return ""
	}
	at := slices.IndexFunc(known, func(agent agents.Agent) bool { return agent.Name == node.Agent })
	if at < 0 {
		return fmt.Sprintf("Its step %q runs %q, and the project has no agent of that name.", node.Name, node.Agent)
	}
	if refusal := known[at].Refusal(); refusal != "" {
		return fmt.Sprintf("Its step %q runs %q, which cannot run. %s", node.Name, node.Agent, refusal)
	}

	return ""
}
