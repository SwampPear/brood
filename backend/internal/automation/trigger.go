package automation

import (
	"context"
	"errors"
	"slices"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/apperr"
)

// A Trigger is one way an automation starts: a kind, and that kind's settings as the file writes them, such as every: 30m, or the kind alone for one with no settings, as manual is.
type Trigger struct {
	Kind   string `json:"kind"`
	Config any    `json:"config"`
}

func (trigger Trigger) MarshalYAML() (any, error) {
	if trigger.Kind == ManualKind {
		return ManualKind, nil
	}
	return map[string]any{trigger.Kind: trigger.Config}, nil
}

func (trigger *Trigger) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode && node.Value == ManualKind {
		*trigger = Trigger{Kind: ManualKind}
		return nil
	}
	if node.Kind != yaml.MappingNode || len(node.Content) != 2 {
		return errors.New("each trigger is one kind and its settings, such as every: 30m, or manual")
	}
	trigger.Kind = node.Content[0].Value
	return node.Content[1].Decode(&trigger.Config)
}

// An Event is what started a run: its trigger's kind, or manual, and what about it fired, such as the schedule that came due.
type Event struct {
	Kind    string `json:"kind"`
	Subject string `json:"subject,omitempty"`
	// Handoffs are the notes handed on by the steps a procedure's step comes after.
	Handoffs []Handoff `json:"handoffs,omitempty"`
	// Options are the steps a procedure's step chooses among as it hands off: those it names continue, and the rest do not.
	Options []Option `json:"options,omitempty"`
}

// An Option is a step that continues when the step before it chooses it, and the automation it runs.
type Option struct {
	Step       string `json:"step"`
	Automation string `json:"automation"`
}

// A Handoff is the note a step's agent handed to whatever comes next.
type Handoff struct {
	Step string `json:"step"`
	Note string `json:"note"`
}

// ManualKind is the trigger that fires only when what it starts is run by hand.
const ManualKind = "manual"

var ManualEvent = Event{Kind: ManualKind}

// Armed is a trigger that can fire: one of an active automation's or procedure's, in the open project.
type Armed struct {
	// Target is what the trigger starts, such as automation:triage, so two triggers due at once start it once.
	Target  string
	Trigger Trigger
	// Running is a target whose latest run has not ended, which its triggers pass over.
	Running bool
	// LastStartedAt is when the target's latest run started, by any trigger or by hand, and nil before its first.
	LastStartedAt *time.Time
	// Start runs the target, answering a refusal taken while it runs already.
	Start func(event Event) error
}

// Arming is the armed triggers of the kinds named in a project, from automations or anything else a trigger can start.
type Arming func(project, projectDir string, kinds []string) ([]Armed, error)

// Watch is what the clock watches with.
type Watch struct {
	// Armed is the open project's armed triggers of the kinds named.
	Armed func(kinds ...string) ([]Armed, error)
	// Fire starts an armed trigger's target, passing over one that is already running.
	Fire   func(armed Armed, event Event) error
	Now    func() time.Time
	Failed func(err error)
}

// CheckTrigger says whether a trigger is one brood knows, with settings its kind takes.
func CheckTrigger(trigger Trigger) error {
	switch trigger.Kind {
	case EveryKind:
		return checkEvery(trigger)
	case ManualKind:
		if trigger.Config != nil {
			return apperr.Invalidf("Its manual trigger takes no settings: write it as manual.")
		}
		return nil
	default:
		return apperr.Invalidf("Its trigger %q is not one brood knows: use %s or %s.", trigger.Kind, EveryKind, ManualKind)
	}
}

// Arm adds what else triggers can start, beside the project's automations, such as its procedures.
func (runner *Runner) Arm(arming Arming) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	runner.armings = append(runner.armings, arming)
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
			runner.mutex.Lock()
			armings := append([]Arming{runner.armed}, runner.armings...)
			runner.mutex.Unlock()
			armed, failures := []Armed{}, []error{}
			for _, arming := range armings {
				some, err := arming(name, dir, kinds)
				armed, failures = append(armed, some...), append(failures, err)
			}
			return armed, errors.Join(failures...)
		},
		Fire:   Fire,
		Now:    runner.now,
		Failed: failed,
	}
}

func (runner *Runner) armed(project, projectDir string, kinds []string) ([]Armed, error) {
	automations, err := List(projectDir)
	if err != nil {
		return nil, err
	}
	runs, err := runner.Runs(projectDir)
	if err != nil {
		return nil, err
	}
	armed := []Armed{}
	for _, automation := range automations {
		if !automation.Active || automation.Problem != "" {
			continue
		}
		target := Armed{Target: "automation:" + automation.Name}
		if last := slices.IndexFunc(runs, func(run Run) bool { return run.Automation == automation.Name }); last >= 0 {
			target.LastStartedAt, target.Running = &runs[last].StartedAt, runs[last].Outcome == Running
		}
		target.Start = func(event Event) error {
			_, err := runner.Run(project, projectDir, automation.Name, event)
			return err
		}
		for _, trigger := range automation.Triggers {
			if slices.Contains(kinds, trigger.Kind) {
				one := target
				one.Trigger = trigger
				armed = append(armed, one)
			}
		}
	}
	return armed, nil
}

// Fire starts an armed trigger's target, passing over one that is running already.
func Fire(armed Armed, event Event) error {
	err := armed.Start(event)
	if refusal, isOne := errors.AsType[*apperr.Error](err); isOne && refusal.Kind == apperr.Taken {
		return nil
	}
	return err
}
