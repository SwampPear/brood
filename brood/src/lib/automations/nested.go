package automations

import (
	"fmt"
	"slices"
	"strings"
)

// Says of each automation that cannot run the automations it has as steps why not, until none is left to say it of, since one that cannot run makes those that run it unable to as well.
func refuseNested(automations []Automation) {
	for changed := true; changed; {
		// find each one's problem as they all stand, before any is told its own
		problems := make([]string, len(automations))
		for i, automation := range automations {
			if automation.Problem == nil {
				problems[i] = nestedProblem(automations, automation)
			}
		}

		// tell them
		changed = false
		for i, problem := range problems {
			if problem != "" {
				automations[i] = refused(automations[i], problem)
				changed = true
			}
		}
	}
}

// Returns why an automation cannot run the automations it has as steps, among the project's, or nothing when it can.
func nestedProblem(automations []Automation, automation Automation) string {
	// each is one that runs as a step
	for _, node := range automation.Nodes {
		if node.Automation == "" {
			continue
		}
		at := slices.IndexFunc(automations, func(one Automation) bool { return one.Name == node.Automation })
		if at < 0 {
			return fmt.Sprintf("Its step %q runs %q, and the project has no automation of that name.", node.Name, node.Automation)
		}
		if !automations[at].RunsAsStep {
			return fmt.Sprintf("Its step %q runs %q, which has no input and output to run as a step by.", node.Name, node.Automation)
		}
	}

	// none leads back to it
	if way := wayBack(automations, automation.Name, automation.Name, nil); way != nil {
		return fmt.Sprintf("It runs itself: %s.", strings.Join(way, " → "))
	}

	return ""
}

// Returns a way back to an automation through the automations another runs as steps, the first one met, or none. The path is the automations that led here.
func wayBack(automations []Automation, start, from string, path []string) []string {
	at := slices.IndexFunc(automations, func(one Automation) bool { return one.Name == from })
	if at < 0 || slices.Contains(path, from) {
		return nil
	}
	path = append(slices.Clone(path), from)
	for _, node := range automations[at].Nodes {
		switch {
		case node.Automation == "":
		case node.Automation == start:
			return append(path, start)
		default:
			if way := wayBack(automations, start, node.Automation, path); way != nil {
				return way
			}
		}
	}

	return nil
}
