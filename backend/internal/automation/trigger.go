package automation

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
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

// A Provider is a family of trigger kinds: it says whether a trigger's settings are sound, and watches for the moments its triggers fire, by a clock, the project's files or a service it asks.
type Provider interface {
	Check(trigger Trigger) error
	Watch(ctx context.Context, watch Watch)
}

// providers is each trigger kind brood knows, by the name a file gives it.
var providers = map[string]Provider{EveryKind: Clock{}, ManualKind: Manual{}}

// Manual is the provider of the manual trigger, which watches for nothing since only the person fires it.
type Manual struct{}

func (Manual) Check(trigger Trigger) error {
	if trigger.Config != nil {
		return apperr.Invalidf("Its manual trigger takes no settings: write it as manual.")
	}
	return nil
}

func (Manual) Watch(context.Context, Watch) {}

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

// Watch is what a provider watches with.
type Watch struct {
	// Armed is the open project's armed triggers of the kinds named.
	Armed func(kinds ...string) ([]Armed, error)
	// Fire starts an armed trigger's target, passing over one that is already running.
	Fire   func(armed Armed, event Event) error
	Now    func() time.Time
	Failed func(err error)
}

func checkTrigger(trigger Trigger) error {
	provider, known := providers[trigger.Kind]
	if !known {
		return apperr.Invalidf("Its trigger %q is not one brood knows: use %s.", trigger.Kind, strings.Join(slices.Sorted(maps.Keys(providers)), " or "))
	}
	return provider.Check(trigger)
}

// Arm adds what else triggers can start, beside the project's automations, such as its procedures.
func (runner *Runner) Arm(arming Arming) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	runner.armings = append(runner.armings, arming)
}

// Watch arms the triggers of the open project: each provider watches until the answer is called.
func (runner *Runner) Watch(openProject func() (name, dir string, open bool), failed func(err error)) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	watch := runner.WatchOf(openProject, failed)
	watching := []Provider{}
	for _, provider := range providers {
		if !slices.Contains(watching, provider) {
			watching = append(watching, provider)
		}
	}
	done := make(chan struct{}, len(watching))
	for _, provider := range watching {
		go func() {
			provider.Watch(ctx, watch)
			done <- struct{}{}
		}()
	}
	return func() {
		cancel()
		for range watching {
			<-done
		}
	}
}

// WatchOf is what the providers watch the open project with.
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

// CheckTrigger says whether a trigger is one brood knows, with settings its kind takes.
func CheckTrigger(trigger Trigger) error {
	return checkTrigger(trigger)
}
