package agents

import (
	"slices"
	"strings"
)

// The variables a run's shell is born with for its agent's line, and the one Muse's line takes its brief from.
const (
	modelVariable     = "BROOD_MODEL"
	taskVariable      = "BROOD_TASK"
	museBriefVariable = "BROOD_BRIEF_MUSE"
)

// Returns a terminal agent's line with an agent's model and task, which ends with what started the run, and the environment with both in it: each goes where the line names its variable, or else after it as every terminal agent takes it. Muse's first message is its brief, so its task goes after that. The shell exits with the agent, and with its status.
func CommandFor(line string, agent Agent, cause Cause, environment []string) (string, []string) {
	// name the model
	if agent.Model != nil {
		environment = append(environment, modelVariable+"="+*agent.Model)
		if !strings.Contains(line, modelVariable) {
			line += ` --model "$` + modelVariable + `"`
		}
	}

	// give the task
	task := agent.Instructions + cause.told()
	environment = append(environment, taskVariable+"="+task)
	museBrief := slices.IndexFunc(environment, func(one string) bool { return strings.HasPrefix(one, museBriefVariable+"=") })
	switch {
	case strings.Contains(line, taskVariable):
	case museBrief >= 0 && strings.Contains(line, museBriefVariable):
		environment[museBrief] += "\n\n## Your task\n\n" + task
	default:
		// behind --, so a task that starts with a dash is not taken for an option
		line += ` -- "$` + taskVariable + `"`
	}

	return line + "; exit", environment
}
