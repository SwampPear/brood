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

	"github.com/SwampPear/brood/backend/internal/apperr"
)

const DefaultTimeout = 60 * time.Second

type Result struct {
	Code   int
	Stdout string
	Stderr string
}

func environment() []string {
	return append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_SSH_COMMAND=ssh -oBatchMode=yes")
}

// Run is RunFor with the default timeout.
func Run(dir string, args ...string) (Result, error) {
	return RunFor(DefaultTimeout, dir, args...)
}

// RunFor answers a non-zero exit as a refusal carrying what git said, since git's own words are the clearest account of what went wrong.
func RunFor(timeout time.Duration, dir string, args ...string) (Result, error) {
	return run(timeout, dir, "", args)
}

// RunWithInput is Run with input on git's stdin.
func RunWithInput(dir, input string, args ...string) (Result, error) {
	return run(DefaultTimeout, dir, input, args)
}

func run(timeout time.Duration, dir, input string, args []string) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = dir
	command.Env = environment()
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
		return result, apperr.Invalidf("git %s failed: %s", args[0], said(result))
	}
	return result, err
}

func said(result Result) string {
	if message := strings.TrimSpace(result.Stderr); message != "" {
		return message
	}
	return strings.TrimSpace(result.Stdout)
}

// Identity is the name and email git signs commits with, empty where the machine has not set one.
func Identity(dir string) (name, email string) {
	read := func(key string) string {
		result, err := Run(dir, "config", "--get", key)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(result.Stdout)
	}
	return read("user.name"), read("user.email")
}
