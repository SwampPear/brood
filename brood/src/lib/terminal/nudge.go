package terminal

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A nudge waits this long after the person's last key, so it does not land in the middle of what they are typing.
const typingPause = 5 * time.Second

// The return goes this long after a nudge's text: sent together, a TUI can take the two as one paste and keep the return as a newline.
const enterAfter = 100 * time.Millisecond

// A line that waits to be typed into a shell's agent.
type nudge struct {
	line        string
	stillWanted func() bool // asked as the line is typed, which can be long after it was left
}

// Leaves a line to be typed into a shell's agent once its output has settled and the person has stopped typing, if it is still wanted then. A newer line replaces one still waiting.
func (s *Shells) Nudge(session, line string, stillWanted func() bool) {
	if shell := s.shellOf(session); shell != nil {
		shell.lock.Lock()
		shell.nudge = &nudge{line: line, stillWanted: stillWanted}
		shell.lock.Unlock()
	}
}

// Types a nudge into the shell's agent. An agent that has exited leaves the shell's prompt, or whatever the person ran next, holding the terminal, where the line would run as a command.
func (s *Shell) typeNudge(waiting nudge) {
	if !s.agentIsInFront() || !waiting.stillWanted() {
		return
	}

	// it sets the agent to work as the person's typing does, so it ends a wait on them too
	s.lock.Lock()
	s.work.typedAt = time.Now()
	s.work.called = false
	s.lock.Unlock()

	// type the line, then the return
	s.pty.write(waiting.line)
	time.Sleep(enterAfter)
	s.pty.write("\r")
}

// Reports whether the shell's agent is running in the group that holds its terminal. It is not when the processes cannot be listed.
func (s *Shell) agentIsInFront() bool {
	// list every process: its id, its group, the group that holds its terminal, and what it was started with
	listed, err := exec.Command("ps", "-axo", "pid=,pgid=,tpgid=,args=").Output()
	if err != nil || s.Agent == "" {
		return false
	}
	processes := [][]string{}
	for line := range strings.Lines(string(listed)) {
		if words := strings.Fields(line); len(words) > 3 {
			processes = append(processes, words)
		}
	}

	// find the group that holds the shell's terminal
	inFront := ""
	for _, process := range processes {
		if process[0] == strconv.Itoa(s.pty.shell.Process.Pid) {
			inFront = process[2]
		}
	}

	// look for the agent in it
	for _, process := range processes {
		if process[1] == inFront && runs(process[3:], s.Agent) {
			return true
		}
	}

	return false
}

// Reports whether a process started with these words runs the program, which a launcher may run as its first argument, as node does, or hand to a binary of its own named for it, as muse does with muse-bin-<version>.
func runs(words []string, program string) bool {
	for _, word := range words[:min(2, len(words))] {
		rest, named := strings.CutPrefix(filepath.Base(word), program)
		if named && (rest == "" || strings.HasPrefix(rest, "-")) {
			return true
		}
	}

	return false
}
