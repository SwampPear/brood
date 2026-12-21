package automations

import (
	"fmt"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/github"
	"go.yaml.in/yaml/v3"
)

// The shortest time a schedule may leave between two runs.
const shortestInterval = time.Minute

// How a trigger is written, said in a refusal of one that is written another way.
const triggerForms = "a trigger is manual, input, {every: 1h} or {github: {on: issue, repo: owner/name}}"

// What starts an automation.
type TriggerKind string

const (
	TriggerManual TriggerKind = "manual" // the person, by hand
	TriggerInput  TriggerKind = "input"  // another automation, as a step of it, with what that step was handed
	TriggerEvery  TriggerKind = "every"  // a schedule
	TriggerGitHub TriggerKind = "github" // something opened in a GitHub repo
)

// One trigger of an automation, as its file writes it: manual, input, {every: 1h} or {github: {on: issue, repo: owner/name}}.
type Trigger struct {
	Kind  TriggerKind
	Every time.Duration // how long a schedule leaves between two runs
	Repo  string        // the GitHub repo watched, as owner/name
	On    github.Opened // what opened there starts the automation
}

// Returns the trigger a node's file writes, or none when it writes none.
func triggerWritten(written *yaml.Node) (*Trigger, error) {
	switch {
	case isNull(written):
		return nil, nil
	case written.Kind == yaml.ScalarNode:
		switch kind := TriggerKind(written.Value); kind {
		case TriggerManual, TriggerInput:
			return &Trigger{Kind: kind}, nil
		}
		return nil, unknownTrigger(written)
	case written.Kind == yaml.MappingNode && len(written.Content) == 2:
		key, value := written.Content[0], written.Content[1]
		switch TriggerKind(key.Value) {
		case TriggerEvery:
			return scheduleWritten(value)
		case TriggerGitHub:
			return gitHubWritten(value)
		}
		return nil, unknownTrigger(key)
	}

	return nil, fmt.Errorf("line %d: %s", written.Line, triggerForms)
}

// Returns a refusal of a trigger of a kind brood does not know.
func unknownTrigger(written *yaml.Node) error {
	return fmt.Errorf("line %d: its trigger is %s, which brood does not know: %s", written.Line, written.Value, triggerForms)
}

// Returns the schedule written as a duration of a minute or more, as Go writes one, such as 1h30m.
func scheduleWritten(written *yaml.Node) (*Trigger, error) {
	every, err := time.ParseDuration(written.Value)
	if err != nil || every < shortestInterval {
		return nil, fmt.Errorf("line %d: every %q is not a duration of a minute or more, such as 30m or 24h", written.Line, written.Value)
	}

	return &Trigger{Kind: TriggerEvery, Every: every}, nil
}

// Returns the trigger written as what is opened in a GitHub repo. Whether the repo is one is said of the node, by its name.
func gitHubWritten(written *yaml.Node) (*Trigger, error) {
	var watched struct {
		On   string `yaml:"on"`
		Repo string `yaml:"repo"`
	}
	if err := written.Decode(&watched); err != nil {
		return nil, err
	}
	opened := github.Opened(watched.On)
	if opened != github.OpenedPullRequest && opened != github.OpenedIssue {
		return nil, fmt.Errorf("line %d: on %q is not %s or %s", written.Line, watched.On, github.OpenedPullRequest, github.OpenedIssue)
	}

	return &Trigger{Kind: TriggerGitHub, Repo: watched.Repo, On: opened}, nil
}
