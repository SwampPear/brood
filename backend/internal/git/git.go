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

const (
	defaultTimeout = 60 * time.Second
	fetchTimeout   = 30 * time.Second
)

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

// Identity is the name and email git signs commits with, empty where the machine has not set one.
func Identity(dir string) (name, email string) {
	configValue := func(key string) string {
		value, _ := Output(dir, "config", "--get", key)
		return value
	}
	return configValue("user.name"), configValue("user.email")
}

// HasRef answers whether a full ref, such as refs/heads/main, names a commit.
func HasRef(dir, ref string) bool {
	return Exec(dir, "rev-parse", "--verify", "--quiet", ref) == nil
}

// CheckBranchName refuses a name git does not take for a branch, and one starting with a dash, which git would read as an option.
func CheckBranchName(dir, name string) error {
	if Exec(dir, "check-ref-format", "--branch", name) != nil || strings.HasPrefix(name, "-") {
		return apperr.Invalidf("%q is not a name git takes for a branch.", name)
	}
	return nil
}

func Refs(dir string, patterns ...string) ([]string, error) {
	result, err := Run(dir, append([]string{"for-each-ref", "--sort=refname", "--format=%(refname)"}, patterns...)...)
	if err != nil {
		return nil, err
	}
	return strings.Fields(result.Stdout), nil
}

func OriginHead(dir string) (string, error) {
	head, err := Output(dir, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	return strings.TrimPrefix(head, "origin/"), err
}

func FetchFromOrigin(dir, branch string) error {
	_, err := RunFor(fetchTimeout, dir, "fetch", "origin", branch)
	return err
}
