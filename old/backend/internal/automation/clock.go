package automation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

const EveryKind = "every"

// CheckEvery is how often the clock looks for triggers that are due.
const CheckEvery = time.Minute

// Shortest is the least time between runs of an every trigger, since the clock looks only once a minute.
const Shortest = CheckEvery

// dueSlack lets a run start on the check nearest its time: a run's start is stamped a moment after the check that started it, so held to its interval exactly, the next would wait a whole further check.
const dueSlack = CheckEvery / 2

func checkEvery(trigger Trigger) error {
	text, isText := trigger.Config.(string)
	if !isText {
		return apperr.Invalidf("Its every trigger takes one duration, such as every: 30m.")
	}
	_, err := intervalOf(text)
	return err
}

func intervalOf(every string) (time.Duration, error) {
	interval, err := time.ParseDuration(every)
	if err != nil || interval < Shortest {
		return 0, apperr.Invalidf("Every %q is not a duration of a minute or more, such as 30m or 24h.", every)
	}
	return interval, nil
}

// watchClock fires the triggers that come due by the time: every, a while after the automation's last run.
func watchClock(ctx context.Context, watch Watch) {
	ticker := time.NewTicker(CheckEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			CheckClock(watch, watch.Now())
		}
	}
}

// CheckClock fires each clock trigger that came due since the last check. Times missed while brood was not running are not made up: a trigger overdue by any number of them fires once.
func CheckClock(watch Watch, now time.Time) {
	standing, err := watch.Standing(EveryKind)
	failures := []error{err}
	fired := map[string]bool{}
	for _, one := range standing.Armed {
		if fired[one.Automation] || !isDue(one, now) {
			continue
		}
		fired[one.Automation] = true
		_, err := fire(one, agent.Event{Kind: one.Trigger.Kind, Subject: fmt.Sprint(one.Trigger.Config)})
		failures = append(failures, err)
	}
	if err := errors.Join(failures...); err != nil {
		watch.Failed(err)
	}
}

func isDue(armed Armed, now time.Time) bool {
	if armed.Running {
		return false
	}
	text, _ := armed.Trigger.Config.(string)
	interval, err := intervalOf(text)
	return err == nil && (armed.LastStartedAt == nil || now.Sub(*armed.LastStartedAt) >= interval-dueSlack)
}
