package automation

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/connector"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

// A Trigger is one way an automation starts: a kind, and that kind's settings as the file writes them, such as every: 30m, or the kind alone for one with no settings, as manual is.
type Trigger struct {
	Kind   string `json:"kind"`
	Config any    `json:"config"`
}

func (trigger Trigger) MarshalYAML() (any, error) {
	if trigger.Kind == agent.ManualKind {
		return agent.ManualKind, nil
	}
	return map[string]any{trigger.Kind: trigger.Config}, nil
}

func (trigger *Trigger) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode && node.Value == agent.ManualKind {
		*trigger = Trigger{Kind: agent.ManualKind}
		return nil
	}
	if node.Kind != yaml.MappingNode || len(node.Content) != 2 {
		return errors.New("each trigger is one kind and its settings, such as every: 30m, or manual")
	}
	trigger.Kind = node.Content[0].Value
	return node.Content[1].Decode(&trigger.Config)
}

// Armed is a trigger that can fire: one of an active automation's, in the open project.
type Armed struct {
	// Automation is what the trigger starts, so two of its triggers due at once start it once.
	Automation string
	ProjectDir string
	Node       string
	Trigger    Trigger
	// Running is an automation whose latest run has not ended, which its triggers pass over.
	Running bool
	// LastStartedAt is when the automation's latest run by its schedule or by hand started, and nil before its first. One a connector started is passed over, so steady news does not put a schedule off for good.
	LastStartedAt *time.Time
	// Start runs the automation from this trigger, answering a refusal taken while it runs already or, for a connector's trigger, while the agent of a step right after it does: what a connector saw does not come round again, as a schedule does.
	Start func(event agent.Event) error
}

// Standing is the open project's automations as they were read at one moment, and their armed triggers of the kinds asked for.
type Standing struct {
	ProjectDir  string
	Automations []Automation
	Armed       []Armed
}

// Watch is what the clock and the connectors are watched with.
type Watch struct {
	// Standing is empty while no project is open.
	Standing func(kinds ...string) (Standing, error)
	Now      func() time.Time
	Failed   func(err error)
}

// CheckTrigger says whether a trigger is one brood knows, with settings its kind takes.
func CheckTrigger(trigger Trigger) error {
	switch trigger.Kind {
	case EveryKind:
		return checkEvery(trigger)
	case agent.ManualKind:
		if trigger.Config != nil {
			return apperr.Invalidf("Its manual trigger takes no settings: write it as manual.")
		}
		return nil
	default:
		if slices.Contains(connector.Kinds(), trigger.Kind) {
			return connector.CheckTrigger(trigger.Kind, trigger.Config)
		}
		known := append([]string{EveryKind, agent.ManualKind}, connector.Kinds()...)
		return apperr.Invalidf("Its trigger %q is not one brood knows: use %s.", trigger.Kind, strings.Join(known, " or "))
	}
}

// Watch arms the triggers of the open project: the clock and the connectors, polled every pollEvery, are watched until the answer is called.
func (runner *Runner) Watch(openProject func() (name, dir string, open bool), pollEvery time.Duration, failed func(err error)) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	watch := runner.WatchOf(openProject, failed)
	var watching sync.WaitGroup
	watching.Go(func() { watchClock(ctx, watch) })
	watching.Go(func() { watchConnectors(ctx, watch, pollEvery) })
	return func() {
		cancel()
		watching.Wait()
	}
}

// WatchOf is what the open project's triggers are watched with.
func (runner *Runner) WatchOf(openProject func() (name, dir string, open bool), failed func(err error)) Watch {
	return Watch{
		Standing: func(kinds ...string) (Standing, error) {
			name, dir, open := openProject()
			if !open {
				return Standing{}, nil
			}
			return runner.standing(name, dir, kinds)
		},
		Now:    runner.now,
		Failed: failed,
	}
}

// isByConnector says whether a run was started by what a connector saw.
func isByConnector(run Run) bool { return slices.Contains(connector.Kinds(), run.Event.Kind) }

// refuseBusyAgents refuses with taken when the agent of a step right after a trigger is running already, for another automation or by hand.
func (runner *Runner) refuseBusyAgents(projectDir string, nodes []Node, trigger string) error {
	runs, err := runner.agents.Runs(projectDir)
	if err != nil {
		return err
	}
	for _, node := range nodes {
		if slices.Contains(node.After, trigger) && slices.ContainsFunc(runs, func(run agent.Run) bool { return run.Agent == node.Agent && run.Outcome == agent.Running }) {
			return apperr.Takenf("%s is already running.", node.Agent)
		}
	}
	return nil
}

// standing is a project's automations, with the triggers of the kinds named armed of each active one that can run.
func (runner *Runner) standing(project, projectDir string, kinds []string) (Standing, error) {
	automations, err := List(projectDir)
	if err != nil {
		return Standing{}, err
	}
	runs, err := runner.Runs(projectDir)
	if err != nil {
		return Standing{}, err
	}
	armed := []Armed{}
	for _, automation := range automations {
		if !automation.Active || automation.Problem != "" {
			continue
		}
		target := Armed{Automation: automation.Name, ProjectDir: projectDir}
		if last := slices.IndexFunc(runs, func(run Run) bool { return run.Automation == automation.Name }); last >= 0 {
			target.Running = runs[last].Outcome == agent.Running
		}
		if last := slices.IndexFunc(runs, func(run Run) bool { return run.Automation == automation.Name && !isByConnector(run) }); last >= 0 {
			target.LastStartedAt = &runs[last].StartedAt
		}
		for _, node := range automation.Nodes {
			if node.Kind() != TriggerNode || !slices.Contains(kinds, node.Trigger.Kind) {
				continue
			}
			one := target
			one.Node, one.Trigger = node.Name, *node.Trigger
			one.Start = func(event agent.Event) error {
				if slices.Contains(connector.Kinds(), node.Trigger.Kind) {
					if err := runner.refuseBusyAgents(projectDir, automation.Nodes, node.Name); err != nil {
						return err
					}
				}
				_, err := runner.Run(project, projectDir, automation.Name, event, []string{node.Name})
				return err
			}
			armed = append(armed, one)
		}
	}
	return Standing{ProjectDir: projectDir, Automations: automations, Armed: armed}, nil
}

// fire starts an armed trigger's automation and says whether it did, passing over one that is running already or whose agent is.
func fire(armed Armed, event agent.Event) (started bool, err error) {
	err = armed.Start(event)
	if refusal, isOne := errors.AsType[*apperr.Error](err); isOne && refusal.Kind == apperr.Taken {
		return false, nil
	}
	return err == nil, err
}
