package agents

import "strings"

// A note a step of an automation handed to those after it.
type Handoff struct {
	Step string `json:"step"` // the step that handed it off
	Note string `json:"note"`
}

// Why an agent is run. A run by hand has none.
type Cause struct {
	StartedBy *string   // the automation's step the run is; nil for a run by hand
	Handoffs  []Handoff // what the steps before that one handed it
}

// Returns the end of an agent's task, which says what started its run and what it was handed, or nothing for a run by hand.
func (c Cause) told() string {
	if c.StartedBy == nil {
		return ""
	}
	var told strings.Builder
	told.WriteString("\n\n## What started this run\n\n" + *c.StartedBy)
	for _, handed := range c.Handoffs {
		told.WriteString("\n\n### What " + handed.Step + " handed off\n\n" + handed.Note)
	}

	return told.String()
}
