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

// A Trigger is one way an automation starts on its own: a kind, and that kind's settings as the file writes them, such as every: 30m.
type Trigger struct {
	Kind   string `json:"kind"`
	Config any    `json:"config"`
}

func (trigger Trigger) MarshalYAML() (any, error) {
	return map[string]any{trigger.Kind: trigger.Config}, nil
}

func (trigger *Trigger) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode || len(node.Content) != 2 {
		return errors.New("each trigger is one kind and its settings, such as every: 30m")
	}
	trigger.Kind = node.Content[0].Value
	return node.Content[1].Decode(&trigger.Config)
}

// An Event is what started a run: its trigger's kind, or manual, and what about it fired, such as the schedule that came due.
type Event struct {
	Kind    string `json:"kind"`
	Subject string `json:"subject,omitempty"`
}

var ManualEvent = Event{Kind: "manual"}

// A Provider is a family of trigger kinds: it says whether a trigger's settings are sound, and watches for the moments its triggers fire, by a clock, the project's files or a service it asks.
type Provider interface {
	Check(trigger Trigger) error
	Watch(ctx context.Context, watch Watch)
}

// providers is each trigger kind brood knows, by the name a file gives it.
var providers = map[string]Provider{EveryKind: Clock{}}

// Armed is a trigger that can fire: one of an active automation's, in the open project.
type Armed struct {
	Project    string
	ProjectDir string
	Automation Automation
	Trigger    Trigger
	// LastRun is the automation's latest run, by any trigger or by hand, and nil before its first.
	LastRun *Run
}

// Watch is what a provider watches with.
type Watch struct {
	// Armed is the open project's armed triggers of the kinds named.
	Armed func(kinds ...string) ([]Armed, error)
	// Fire starts an armed trigger's automation, passing over one that is already running.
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
			return runner.armed(name, dir, kinds)
		},
		Fire:   runner.fire,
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
		var lastRun *Run
		if last := slices.IndexFunc(runs, func(run Run) bool { return run.Automation == automation.Name }); last >= 0 {
			lastRun = &runs[last]
		}
		for _, trigger := range automation.Triggers {
			if slices.Contains(kinds, trigger.Kind) {
				armed = append(armed, Armed{Project: project, ProjectDir: projectDir, Automation: automation, Trigger: trigger, LastRun: lastRun})
			}
		}
	}
	return armed, nil
}

func (runner *Runner) fire(armed Armed, event Event) error {
	_, err := runner.Run(armed.Project, armed.ProjectDir, armed.Automation.Name, event)
	if refusal, isOne := errors.AsType[*apperr.Error](err); isOne && refusal.Kind == apperr.Taken {
		return nil
	}
	return err
}
