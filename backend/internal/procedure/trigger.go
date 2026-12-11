package procedure

import (
	"context"
	"errors"
	"slices"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/automation"
)

// A Trigger is one way a procedure starts: a kind, and that kind's settings as the file writes them, such as every: 30m, or the kind alone for one with no settings, as manual is.
type Trigger struct {
	Kind   string `json:"kind"`
	Config any    `json:"config"`
}

func (trigger Trigger) MarshalYAML() (any, error) {
	if trigger.Kind == automation.ManualKind {
		return automation.ManualKind, nil
	}
	return map[string]any{trigger.Kind: trigger.Config}, nil
}

func (trigger *Trigger) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode && node.Value == automation.ManualKind {
		*trigger = Trigger{Kind: automation.ManualKind}
		return nil
	}
	if node.Kind != yaml.MappingNode || len(node.Content) != 2 {
		return errors.New("each trigger is one kind and its settings, such as every: 30m, or manual")
	}
	trigger.Kind = node.Content[0].Value
	return node.Content[1].Decode(&trigger.Config)
}

// Armed is a trigger that can fire: one of an active procedure's, in the open project.
type Armed struct {
	// Procedure is what the trigger starts, so two of its triggers due at once start it once.
	Procedure string
	Trigger   Trigger
	// Running is a procedure whose latest run has not ended, which its triggers pass over.
	Running bool
	// LastStartedAt is when the procedure's latest run started, by any trigger or by hand, and nil before its first.
	LastStartedAt *time.Time
	// Start runs the procedure from this trigger, answering a refusal taken while it runs already.
	Start func(event automation.Event) error
}

// Watch is what the clock watches with.
type Watch struct {
	// Armed is the open project's armed triggers of the kinds named.
	Armed  func(kinds ...string) ([]Armed, error)
	Now    func() time.Time
	Failed func(err error)
}

// CheckTrigger says whether a trigger is one brood knows, with settings its kind takes.
func CheckTrigger(trigger Trigger) error {
	switch trigger.Kind {
	case EveryKind:
		return checkEvery(trigger)
	case automation.ManualKind:
		if trigger.Config != nil {
			return apperr.Invalidf("Its manual trigger takes no settings: write it as manual.")
		}
		return nil
	default:
		return apperr.Invalidf("Its trigger %q is not one brood knows: use %s or %s.", trigger.Kind, EveryKind, automation.ManualKind)
	}
}

// Watch arms the triggers of the open project: the clock watches until the answer is called.
func (runner *Runner) Watch(openProject func() (name, dir string, open bool), failed func(err error)) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		watchClock(ctx, runner.WatchOf(openProject, failed))
		close(done)
	}()
	return func() {
		cancel()
		<-done
	}
}

// WatchOf is what the clock watches the open project with.
func (runner *Runner) WatchOf(openProject func() (name, dir string, open bool), failed func(err error)) Watch {
	return Watch{
		Armed: func(kinds ...string) ([]Armed, error) {
			name, dir, open := openProject()
			if !open {
				return nil, nil
			}
			return runner.armed(name, dir, kinds)
		},
		Now:    runner.now,
		Failed: failed,
	}
}

// armed is the triggers of the kinds named of each active procedure that can run.
func (runner *Runner) armed(project, projectDir string, kinds []string) ([]Armed, error) {
	procedures, err := List(projectDir)
	if err != nil {
		return nil, err
	}
	runs, err := runner.Runs(projectDir)
	if err != nil {
		return nil, err
	}
	armed := []Armed{}
	for _, procedure := range procedures {
		if !procedure.Active || procedure.Problem != "" {
			continue
		}
		target := Armed{Procedure: procedure.Name}
		if last := slices.IndexFunc(runs, func(run Run) bool { return run.Procedure == procedure.Name }); last >= 0 {
			target.LastStartedAt, target.Running = &runs[last].StartedAt, runs[last].Outcome == automation.Running
		}
		for _, node := range procedure.Nodes {
			if node.Kind() != TriggerNode || !slices.Contains(kinds, node.Trigger.Kind) {
				continue
			}
			one := target
			one.Trigger = *node.Trigger
			one.Start = func(event automation.Event) error {
				_, err := runner.Run(project, projectDir, procedure.Name, event, []string{node.Name})
				return err
			}
			armed = append(armed, one)
		}
	}
	return armed, nil
}

// fire starts an armed trigger's procedure, passing over one that is running already.
func fire(armed Armed, event automation.Event) error {
	err := armed.Start(event)
	if refusal, isOne := errors.AsType[*apperr.Error](err); isOne && refusal.Kind == apperr.Taken {
		return nil
	}
	return err
}
