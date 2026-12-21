package git

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// How long a fetch may take before it is given up on.
const fetchTimeLimit = 30 * time.Second

// Runs git in the folder and returns what it printed. It never prompts for a login, and what it refuses is told in its own words.
func Run(folder string, arguments ...string) (string, error) {
	// build the command
	var printed, refused bytes.Buffer
	command := exec.Command("git", arguments...)
	command.Dir = folder
	command.Env = environment()
	command.Stdout = &printed
	command.Stderr = &refused

	// run it
	if err := command.Run(); err != nil {
		if _, exited := err.(*exec.ExitError); !exited {
			return "", err
		}

		return "", fmt.Errorf("git refused: %s", strings.TrimSpace(refused.String()))
	}

	return printed.String(), nil
}

// Returns what git runs with, so it never prompts for a login.
func environment() []string {
	return append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_SSH_COMMAND=ssh -oBatchMode=yes", "GIT_OPTIONAL_LOCKS=0")
}

// Brings a branch up to date from origin, given up on after a while. Whether it worked shows in what the repository then has, so a fetch that fails says nothing.
func Fetch(folder, branch string) {
	limited, cancel := context.WithTimeout(context.Background(), fetchTimeLimit)
	defer cancel()

	command := exec.CommandContext(limited, "git", "fetch", "--quiet", "origin", branch)
	command.Dir = folder
	command.Env = environment()
	_ = command.Run()
}

// Refuses a name git does not take for a branch, or would read as an option.
func CheckBranchName(folder, name string) error {
	read, err := Run(folder, "check-ref-format", "--branch", name)
	if strings.HasPrefix(name, "-") || err != nil || strings.TrimSpace(read) != name {
		return fmt.Errorf("%q is not a name git takes for a branch", name)
	}

	return nil
}

// Reports whether the folder is a repository's own checkout, whose .git is a folder. A worktree's is a file.
func IsRepository(folder string) bool {
	info, err := os.Stat(filepath.Join(folder, ".git"))

	return err == nil && info.IsDir()
}

// Reports whether the ref, such as HEAD or refs/heads/main, names a commit.
func HasRef(folder, ref string) bool {
	_, err := Run(folder, "rev-parse", "--verify", "--quiet", ref)

	return err == nil
}

// Returns the branch the checkout in the folder is on, or nothing when it is on none.
func Branch(folder string) string {
	branch, err := Run(folder, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return ""
	}

	return strings.TrimSpace(branch)
}

// Returns each path in the checkout in the folder that git ignores, from the folder and with slashes. A folder ignored whole is one path.
func Ignored(folder string) ([]string, error) {
	// ask git
	listed, err := Run(folder, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z")
	if err != nil {
		return nil, err
	}

	// read its paths, a folder's without its closing slash
	var paths []string
	for _, path := range strings.Split(listed, "\x00") {
		if path != "" {
			paths = append(paths, strings.TrimSuffix(path, "/"))
		}
	}

	return paths, nil
}
