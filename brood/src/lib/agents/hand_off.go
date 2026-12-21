package agents

import (
	"errors"
	"fmt"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The most bytes a hand-off's note holds: more belongs in a file that it names.
const NoteBytes = 8 * 1024

// What a run's agent says as it ends the run.
type HandOff struct {
	Note   string // what it did, and what whoever comes next needs
	Failed bool   // it could not do the work
}

// Ends a run on its agent's word. The shell is ended a moment later, so the agent hears that this was taken.
func (r *Runner) HandOff(session string, said HandOff) error {
	// refuse a note that says nothing or too much
	said.Note = strings.TrimSpace(said.Note)
	if said.Note == "" {
		return errors.New("say in note what you did and what whoever comes next needs")
	}
	if len(said.Note) > NoteBytes {
		return fmt.Errorf("a note is at most %d bytes and this one is %d: write the rest to a file and name it in the note", NoteBytes, len(said.Note))
	}

	// keep it with the run
	r.lock.Lock()
	defer r.lock.Unlock()
	one, isRun := r.going[session]
	if !isRun {
		return failure.NotFound("no agent's run started you, so there is nothing to hand off")
	}
	if one.handedOff != nil {
		return failure.Taken("you have handed off already, and brood is closing this terminal")
	}
	one.handedOff = &said

	return nil
}
