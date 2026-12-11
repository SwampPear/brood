package terminal

import (
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/creack/pty"
)

const term = "xterm-256color"

// What TUIs that read COLORFGBG take the ground to be; one inherited from the terminal the server was started in would describe that terminal instead.
const (
	lightGround = "0;15"
	darkGround  = "15;0"
)

const (
	defaultCols = 80
	defaultRows = 24
)

// A server started from inside a Claude Code session hands these down, and a claude run in the shell would then think it is a nested child.
var inheritedSession = []string{
	"CLAUDECODE",
	"CLAUDE_CODE_CHILD_SESSION",
	"CLAUDE_CODE_ENTRYPOINT",
	"CLAUDE_CODE_EXECPATH",
	"CLAUDE_CODE_SESSION_ID",
	"CLAUDE_EFFORT",
	"CLAUDE_PID",
}

// Request is the shell to open. Cols and Rows are the size of the terminal that will show it: it draws its first prompt before a resize can arrive.
type Request struct {
	Session string
	Dir     string
	Cols    int
	Rows    int
	// TypeOnceSettled, when given, is typed into a new shell once it has drawn its prompt, so the shell is still there when the program exits and ^C and ^Z reach the program as they would any other.
	TypeOnceSettled string
	// NudgeOnlyUnder is the program, such as claude, that must hold the terminal for a nudge to go. It is not read from TypeOnceSettled, since a line can start with a launcher, a runtime or a shell.
	NudgeOnlyUnder string
	Dark           bool
	// Env is added to the shell's own environment, over anything it inherits under the same name.
	Env map[string]string
}

// shellPath is the person's login shell, or macOS's default when the server was started without one.
func shellPath() string {
	if login := os.Getenv("SHELL"); login != "" {
		return login
	}
	return "/bin/zsh"
}

func (shells *Shells) spawn(request Request, id string) *shell {
	command := exec.Command(shellPath(), "-l")
	command.Dir = request.Dir
	ground := lightGround
	if request.Dark {
		ground = darkGround
	}
	command.Env = append(Ambient(), "TERM="+term, "COLORFGBG="+ground)
	for name, value := range request.Env {
		command.Env = append(command.Env, name+"="+value)
	}
	cols, rows := request.Cols, request.Rows
	if cols <= 0 {
		cols = defaultCols
	}
	if rows <= 0 {
		rows = defaultRows
	}
	one := &shell{id: id, cmd: command, typeOnceSettled: request.TypeOnceSettled, nudgeOnlyUnder: request.NudgeOnlyUnder, state: Idle, lastWriteAt: shells.now()}
	file, err := pty.StartWithSize(command, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		// Filed anyway so the tab asking is answered; the message says why, and it reaps like any other.
		one.pty, _ = os.Open(os.DevNull)
		one.backlog = []byte("brood could not start a shell: " + err.Error() + "\r\n")
		one.startErr = err
		shells.held[id] = one
		return one
	}
	one.pty = file
	shells.held[id] = one
	go shells.pump(one)
	return one
}

// Ambient is the server's environment without what a Claude Code session it was started from hands down.
func Ambient() []string {
	return slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(inheritedSession, name)
	})
}
