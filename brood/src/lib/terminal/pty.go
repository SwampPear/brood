package terminal

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	creack "github.com/creack/pty"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// What a shell is told its terminal is.
const term = "xterm-256color"

// What TUIs that read COLORFGBG take the ground to be. One inherited from the terminal brood was started in would describe that terminal instead.
const (
	lightGround = "0;15"
	darkGround  = "15;0"
)

// How long a shell that was hung up on has to go before it is killed.
const goesWithin = 250 * time.Millisecond

// A brood started from inside a Claude Code session hands these down, and a claude run in the shell would then think it is a nested child.
var inheritedSession = []string{
	"NO_COLOR",
	"CLAUDECODE",
	"CLAUDE_CODE_CHILD_SESSION",
	"CLAUDE_CODE_ENTRYPOINT",
	"CLAUDE_CODE_EXECPATH",
	"CLAUDE_CODE_SESSION_ID",
	"CLAUDE_EFFORT",
	"CLAUDE_PID",
}

// How large the terminal showing a shell is. A zero is a terminal that is not on show.
type Size struct {
	Cols uint16
	Rows uint16
}

// A new shell, as it is to be opened.
type Opening struct {
	Project string // the project's folder, which the shell is listed and ended with
	Folder  string // where it starts: the folder of one of the project's roots
	Agent   string // the terminal agent it opens as, or none
	Command string // typed once the shell has drawn its prompt, so the shell is still there when the program exits
	Dark    bool
	Env     []string // what it is born with beyond brood's own environment, each as name=value
}

// A running shell's pty.
type pty struct {
	terminal *os.File      // what the shell says is read from it, and what is typed is written to it
	shell    *exec.Cmd     // the person's login shell
	exited   chan struct{} // closed once the shell has exited
}

// Starts the person's login shell in the opening's folder, at the size it is shown at, since it draws its first prompt before a resize can arrive.
func openPty(opening Opening, size Size) (*pty, error) {
	// check the folder, since a shell would not start in one that is gone
	if info, err := os.Stat(opening.Folder); err != nil || !info.IsDir() {
		return nil, failure.Internal("brood could not start a shell: %s is not there", opening.Folder)
	}

	// start the shell as a login shell, which a dash before its name asks for
	program := loginShell()
	shell := exec.Command(program)
	shell.Args = []string{"-" + filepath.Base(program)}
	shell.Dir = opening.Folder
	shell.Env = environmentOf(opening)
	terminal, err := creack.StartWithSize(shell, winsizeOf(size))
	if err != nil {
		return nil, failure.Internal("brood could not start a shell: %v", err)
	}

	// follow its exit
	opened := &pty{terminal: terminal, shell: shell, exited: make(chan struct{})}
	go func() {
		_ = shell.Wait()
		close(opened.exited)
	}()

	return opened, nil
}

// Returns the person's shell, or sh when the environment names none.
func loginShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}

	return "/bin/sh"
}

// Returns what a new shell is born with: brood's own environment without the session it was started in, what its terminal is, and what its opening adds.
func environmentOf(opening Opening) []string {
	// drop the inherited session
	environment := slices.DeleteFunc(os.Environ(), func(variable string) bool {
		name, _, _ := strings.Cut(variable, "=")

		return slices.Contains(inheritedSession, name)
	})

	// say what the terminal is
	ground := lightGround
	if opening.Dark {
		ground = darkGround
	}

	environment = append(environment, "TERM="+term, "COLORTERM=truecolor", "COLORFGBG="+ground)

	return append(environment, opening.Env...)
}

// Returns the size a pty is given, which is 80 by 24 for a terminal that is not on show.
func winsizeOf(size Size) *creack.Winsize {
	if size.Cols == 0 {
		size.Cols = 80
	}
	if size.Rows == 0 {
		size.Rows = 24
	}

	return &creack.Winsize{Cols: size.Cols, Rows: size.Rows}
}

// Types into the shell. This blocks while the program is not reading, and a write to a shell that has ended is dropped.
func (p *pty) write(data string) {
	_, _ = p.terminal.WriteString(data)
}

// Resizes the terminal. A zero is ignored, which a terminal that is hidden reports.
func (p *pty) resize(size Size) {
	if size.Cols > 0 && size.Rows > 0 {
		_ = creack.Setsize(p.terminal, winsizeOf(size))
	}
}

// Hangs up on the shell, kills it if it does not go, and closes its terminal, so nothing reads or types any more. What it ran in front is hung up on as it goes, since the terminal was the shell's.
func (p *pty) kill() {
	// hang up
	_ = p.shell.Process.Signal(syscall.SIGHUP)

	// kill what stays
	select {
	case <-p.exited:
	case <-time.After(goesWithin):
		_ = p.shell.Process.Kill()
	}
	_ = p.terminal.Close()
}

// Waits for the shell to exit and returns its code, which is 1 for a shell a signal ended.
func (p *pty) exitCode() int {
	<-p.exited
	if code := p.shell.ProcessState.ExitCode(); code >= 0 {
		return code
	}

	return 1
}
