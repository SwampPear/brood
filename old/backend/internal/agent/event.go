package agent

// An Event is what started a run: its trigger's kind, or manual, and what about it fired, such as the schedule that came due.
type Event struct {
	Kind    string `json:"kind"`
	Subject string `json:"subject,omitempty"`
	// Handoffs are the notes handed on by the steps an automation's step comes after.
	Handoffs []Handoff `json:"handoffs,omitempty"`
}

// A Handoff is the note a step's agent handed to whatever comes next.
type Handoff struct {
	Step string `json:"step"`
	Note string `json:"note"`
}

// ManualKind is the event of a run started by hand, and the trigger that fires only then.
const ManualKind = "manual"

var ManualEvent = Event{Kind: ManualKind}
