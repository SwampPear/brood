// Package git runs the git CLI for brood: never prompting, never waiting on ssh for a passphrase, and never running past its timeout.
package git

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

const defaultTimeout = 60 * time.Second

type Result struct {
	Code   int
	Stdout string
	Stderr string
}

// run answers a non-zero exit as a refusal carrying what git said, since git's own words are the clearest account of what went wrong.
func run(timeout time.Duration, dir, input string, args []string) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = dir
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_SSH_COMMAND=ssh -oBatchMode=yes")
	command.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	result := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	if ctx.Err() == context.DeadlineExceeded {
		return result, apperr.Invalidf("git %s took longer than %s and was stopped.", args[0], timeout)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		result.Code = exit.ExitCode()
		return result, apperr.Invalidf("git %s failed: %s", args[0], gitMessage(result))
	}
	return result, err
}

func gitMessage(result Result) string {
	if message := strings.TrimSpace(result.Stderr); message != "" {
		return message
	}
	return strings.TrimSpace(result.Stdout)
}

func Run(dir string, args ...string) (Result, error) {
	return RunFor(defaultTimeout, dir, args...)
}

func RunFor(timeout time.Duration, dir string, args ...string) (Result, error) {
	return run(timeout, dir, "", args)
}

func Exec(dir string, args ...string) error {
	_, err := Run(dir, args...)
	return err
}

func Output(dir string, args ...string) (string, error) {
	result, err := Run(dir, args...)
	return strings.TrimSpace(result.Stdout), err
}
