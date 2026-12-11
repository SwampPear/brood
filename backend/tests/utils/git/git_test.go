package git_test

import (
	. "github.com/SwampPear/brood/backend/internal/utils/git"

	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

func withIdentity(t *testing.T, config string) {
	t.Helper()
	global := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(global, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

func TestAFailureIsARefusalCarryingWhatGitSaid(t *testing.T) {
	_, err := Run(t.TempDir(), "rev-parse", "--git-dir")
	var refusal *apperr.Error
	if !errors.As(err, &refusal) || refusal.Kind != apperr.Invalid || !strings.Contains(refusal.Message, "not a git repository") {
		t.Errorf("got %v", err)
	}
}

func TestGitNeverPromptsForCredentials(t *testing.T) {
	result, err := Run(t.TempDir(), "-c", "alias.environment=!env", "environment")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"GIT_TERMINAL_PROMPT=0", "GIT_SSH_COMMAND=ssh -oBatchMode=yes"} {
		if !strings.Contains(result.Stdout, want+"\n") {
			t.Errorf("%s is not in git's environment", want)
		}
	}
}

func TestACommandPastItsTimeoutIsStopped(t *testing.T) {
	_, err := RunFor(time.Nanosecond, t.TempDir(), "--version")
	if err == nil || !strings.Contains(err.Error(), "took longer") {
		t.Errorf("got %v", err)
	}
}

func TestAnIdentityWithNoEmailIsRefused(t *testing.T) {
	withIdentity(t, "[user]\n\tname = Ada\n")
	if err := AssertIdentity(t.TempDir()); err == nil || !strings.Contains(err.Error(), "user.email") {
		t.Errorf("got %v", err)
	}
	withIdentity(t, "[user]\n\tname = Ada\n\temail = ada@example.com\n")
	if err := AssertIdentity(t.TempDir()); err != nil {
		t.Errorf("got %v", err)
	}
}

func TestARepositoryStartsWithAFirstCommitAndClonesFromItsRemote(t *testing.T) {
	withIdentity(t, "[user]\n\tname = Ada\n\temail = ada@example.com\n")
	remote := t.TempDir()
	if cloned, err := CloneUnlessEmpty(remote, remote, "", filepath.Join(t.TempDir(), "none")); err == nil || cloned {
		t.Errorf("a folder that is no repository: %v %v", cloned, err)
	}
	os.WriteFile(filepath.Join(remote, "README.md"), []byte("# remote\n"), 0o644)
	if err := InitWithFirstCommit(remote, "dev", "", "first"); err != nil {
		t.Fatal(err)
	}
	if branch, _ := Output(remote, "branch", "--show-current"); branch != "dev" {
		t.Errorf("started on %q", branch)
	}
	checkout := filepath.Join(t.TempDir(), "clone")
	if cloned, err := CloneUnlessEmpty(remote, remote, "", checkout); err != nil || !cloned {
		t.Fatalf("a remote with a commit: %v %v", cloned, err)
	}
	if _, err := os.Stat(filepath.Join(checkout, "README.md")); err != nil {
		t.Errorf("the clone has no README: %v", err)
	}
	started := t.TempDir()
	os.WriteFile(filepath.Join(started, "README.md"), []byte("# started\n"), 0o644)
	if err := InitWithFirstCommit(started, "", remote, "first"); err != nil {
		t.Fatal(err)
	}
	if branch, _ := Output(started, "branch", "--show-current"); branch != "main" {
		t.Errorf("with no branch given it started on %q", branch)
	}
	if origin, _ := Output(started, "remote", "get-url", "origin"); origin != remote {
		t.Errorf("origin is %q", origin)
	}
}

func TestIgnoredReadsNegationAndUnmatchedPaths(t *testing.T) {
	dir := t.TempDir()
	if _, err := Run(dir, "init"); err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{"node_modules", "keep", "src", "web/node_modules"} {
		os.MkdirAll(filepath.Join(dir, folder), 0o755)
	}
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("node_modules/\nkeep/\n!keep/\n"), 0o644)
	got, err := Ignored(dir, []string{"node_modules", "keep", "src", "web/node_modules"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"node_modules": true, "keep": false, "src": false, "web/node_modules": true}
	if !maps.Equal(got, want) {
		t.Errorf("got %v", got)
	}
	if none, err := Ignored(dir, []string{"src"}); err != nil || none["src"] {
		t.Errorf("a path matching nothing: %v %v", none, err)
	}
}
