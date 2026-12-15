package automation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/connector"
)

// PollEvery is how often the connectors are asked what is new, unless the server is told otherwise.
const PollEvery = time.Minute

// lookEvery is how often the triggers are looked over between polls, so one newly armed is polled for its first time, and what waits is started, soon after it can be.
const lookEvery = 5 * time.Second

// watchConnectors fires the triggers whose connectors saw something new. It runs apart from the clock, so a service slow to answer holds up no schedule.
func watchConnectors(ctx context.Context, watch Watch, pollEvery time.Duration) {
	look := min(pollEvery, lookEvery)
	ticker := time.NewTicker(look)
	defer ticker.Stop()
	cursors := Cursors{}
	for {
		// Half a look early, since a poll is stamped a moment after the look that made it.
		cursors = CheckConnectors(ctx, watch, pollEvery-look/2, cursors)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// A polledTrigger is one trigger as its file has it: a change to its settings makes it another, with a first poll of its own.
type polledTrigger struct {
	projectDir, automation, node, kind, config string
}

func polledOf(armed Armed) polledTrigger {
	return polledTrigger{projectDir: armed.ProjectDir, automation: armed.Automation, node: armed.Node, kind: armed.Trigger.Kind, config: fmt.Sprint(armed.Trigger.Config)}
}

type place struct {
	cursor   string
	polledAt time.Time
	// waiting is what was seen and has started no run yet, oldest first.
	waiting []agent.Event
}

// Cursors is where the last poll of each armed connector trigger left off, and what it saw that still waits for a run.
type Cursors map[polledTrigger]place

// armedPlaces is the connector triggers armed now, the places among cursors that still stand, and the automations whose schedule is due, which the clock is about to start. A trigger switched off, changed, in a project no longer open, or whose connector is not connected loses its place, so nothing from before it is armed again fires. One whose automation has a problem keeps it until the file says otherwise, and one renamed, or whose automation was, takes it along.
func armedPlaces(watch Watch, cursors Cursors) (armed []Armed, places Cursors, due map[string]bool, err error) {
	connected, err := connector.ConnectedKinds()
	if err != nil || len(connected) == 0 {
		return nil, Cursors{}, nil, err
	}
	standing, err := watch.Standing(append(connected, EveryKind)...)
	if err != nil {
		return nil, nil, nil, err
	}
	places, due = Cursors{}, map[string]bool{}
	unplaced := []polledTrigger{}
	for _, one := range standing.Armed {
		if one.Trigger.Kind == EveryKind {
			due[one.Automation] = due[one.Automation] || isDue(one, watch.Now())
			continue
		}
		armed = append(armed, one)
		polled := polledOf(one)
		if last, isPlaced := cursors[polled]; isPlaced {
			places[polled] = last
		} else {
			unplaced = append(unplaced, polled)
		}
	}
	for polled, last := range cursors {
		if _, isPlaced := places[polled]; isPlaced || polled.projectDir != standing.ProjectDir || !slices.Contains(connected, polled.kind) {
			continue
		}
		index := slices.IndexFunc(standing.Automations, func(one Automation) bool { return one.Name == polled.automation })
		if index >= 0 && standing.Automations[index].Problem != "" {
			// A file that could not be read as far as its nodes does not say whether it is active.
			if automation := standing.Automations[index]; automation.Active || len(automation.Nodes) == 0 {
				places[polled] = last
			}
			continue
		}
		if index >= 0 && slices.ContainsFunc(standing.Automations[index].Nodes, func(node Node) bool { return node.Name == polled.node }) {
			continue
		}
		renamed := slices.IndexFunc(unplaced, func(one polledTrigger) bool {
			return one.kind == polled.kind && one.config == polled.config && (index < 0 || one.automation == polled.automation)
		})
		if renamed >= 0 {
			places[unplaced[renamed]] = last
			unplaced = slices.Delete(unplaced, renamed, renamed+1)
		}
	}
	return armed, places, due, nil
}

// CheckConnectors polls each armed connector trigger not polled for pollEvery, starts each automation on the first thing waiting for it unless its schedule is due, which the clock would otherwise seldom find it free for, and answers the cursors for the next check. An automation runs once at a time, so what else is new waits for a later check. A poll that failed keeps its place, so nothing is missed.
func CheckConnectors(ctx context.Context, watch Watch, pollEvery time.Duration, cursors Cursors) Cursors {
	armed, places, due, err := armedPlaces(watch, cursors)
	if err != nil {
		watch.Failed(err)
		return cursors
	}
	now, failures, hasPolled := watch.Now(), []error{}, false
	for _, one := range armed {
		polled := polledOf(one)
		last := places[polled]
		if now.Sub(last.polledAt) < pollEvery {
			continue
		}
		events, cursor, err := connector.Poll(ctx, one.Trigger.Kind, one.Trigger.Config, last.cursor)
		if err == nil {
			last.cursor, last.waiting = cursor, slices.Concat(last.waiting, events)
		}
		last.polledAt, hasPolled = now, true
		places[polled] = last
		failures = append(failures, err)
	}
	// A poll can take a while, in which a trigger may have been switched off or its connector disconnected.
	if hasPolled {
		stillArmed, stillPlaced, stillDue, err := armedPlaces(watch, places)
		if err != nil {
			watch.Failed(errors.Join(append(failures, err)...))
			return places
		}
		armed, places, due = stillArmed, stillPlaced, stillDue
	}
	fired := map[string]bool{}
	for _, one := range armed {
		last := places[polledOf(one)]
		if len(last.waiting) == 0 || fired[one.Automation] || due[one.Automation] || ctx.Err() != nil {
			continue
		}
		started, err := fire(one, last.waiting[0])
		if started {
			fired[one.Automation], last.waiting = true, last.waiting[1:]
			places[polledOf(one)] = last
		}
		failures = append(failures, err)
	}
	if err := errors.Join(failures...); err != nil && ctx.Err() == nil {
		watch.Failed(err)
	}
	return places
}

// NoticeOf is what keeps an automation's connector triggers from firing though its file is sound: a connector not connected, or, while the automation is active, a latest poll that failed. It is empty when nothing does.
func NoticeOf(automation Automation) string {
	if automation.Problem != "" {
		return ""
	}
	notices := []string{}
	for _, node := range automation.Nodes {
		if node.Kind() != TriggerNode || !slices.Contains(connector.Kinds(), node.Trigger.Kind) {
			continue
		}
		notice := ""
		if err := connector.CheckConnected(node.Trigger.Kind); err != nil {
			notice = err.Error()
		} else if automation.Active {
			notice = connector.Failure(node.Trigger.Kind, node.Trigger.Config)
		}
		if notice != "" {
			notices = append(notices, "The trigger "+strconv.Quote(node.Name)+": "+notice)
		}
	}
	return strings.Join(notices, " ")
}
