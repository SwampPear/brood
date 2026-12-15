package terminal

import (
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/process"
)

// A nudge waits this long after the person's last keystroke, so it does not land in the middle of what they are typing.
const typingPause = 5 * time.Second

// The return goes this long after a nudge's text: sent together, a TUI can take the two as one paste and keep the return as a newline.
const enterAfter = 100 * time.Millisecond

// programInFront is whether the program a nudge waits on holds the terminal: not the shell, and not some other program the person ran after it exited.
func (one *shell) programInFront() bool {
	front := process.Foreground(one.pty)
	return front != 0 && one.nudgeOnlyUnder != "" && process.RunningInGroup(front, one.nudgeOnlyUnder)
}

// settleThenType restarts the wait on every output, so what waits is typed once, after the last burst: the line to type once settled first, and a nudge only once its program is running. Either one's echo is typing, not work. Called with the shell's mutex held.
func (one *shell) settleThenType(now func() time.Time) {
	if one.settling != nil {
		one.settling.Reset(promptSettles)
		return
	}
	one.settling = time.AfterFunc(promptSettles, func() {
		one.mutex.Lock()
		if one.typeOnceSettled != "" {
			line := one.typeOnceSettled
			one.typeOnceSettled = ""
			one.typedAt = now()
			one.mutex.Unlock()
			one.pty.WriteString(line + "\r")
			return
		}
		if typing := one.lastInput.Add(typingPause).Sub(now()); one.nudge != "" && typing > 0 {
			one.settling.Reset(typing)
			one.mutex.Unlock()
			return
		}
		line, wanted := one.nudge, one.nudgeWanted
		one.nudge, one.nudgeWanted = "", nil
		one.mutex.Unlock()
		// A program that has exited leaves the shell's prompt, or whatever the person ran next, holding the terminal, where the line would run as a command.
		if line != "" && one.programInFront() && (wanted == nil || wanted()) {
			// A nudge sets the program to work as a person's typing does, so it ends a wait on the person as typing does.
			one.mutex.Lock()
			one.typedAt = now()
			one.called = false
			one.mutex.Unlock()
			one.pty.WriteString(line)
			time.AfterFunc(enterAfter, func() { one.pty.WriteString("\r") })
		}
	})
}

// Nudge types a line into a shell, then a return, once its output has settled and the person has stopped typing, only while the request's NudgeOnlyUnder program holds the terminal, and only if stillWanted says so as it goes; a newer line replaces one still waiting.
func (shells *Shells) Nudge(id, line string, stillWanted func() bool) {
	one := shells.shell(id)
	if one == nil {
		return
	}
	one.mutex.Lock()
	defer one.mutex.Unlock()
	one.nudge, one.nudgeWanted = line, stillWanted
	one.settleThenType(shells.now)
}
