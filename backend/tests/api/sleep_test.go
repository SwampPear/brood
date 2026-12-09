package api_test

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// monthOld makes a worktree look a month untouched: its last commit made then, and git's own files in it last written then.
func monthOld(t *testing.T, checkout string) {
	t.Helper()
	monthAgo := time.Now().Add(-30 * 24 * time.Hour)
	t.Setenv("GIT_COMMITTER_DATE", monthAgo.Format(time.RFC3339))
	gitIn(t, checkout, "-c", "user.name=Ada", "-c", "user.email=ada@example.com", "commit", "--allow-empty", "-m", "a month ago")
	gitDir := gitIn(t, checkout, "rev-parse", "--absolute-git-dir")
	for _, name := range []string{"index", "HEAD"} {
		os.Chtimes(filepath.Join(gitDir, name), monthAgo, monthAgo)
	}
}

func TestAWorktreePutToSleepIsListedAsleepAndOpeningItWakesItWithItsEnv(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	checkout := filepath.Join(worktrees, "feature")
	os.WriteFile(filepath.Join(checkout, ".gitignore"), []byte(".env\n"), 0o644)
	gitIn(t, checkout, "add", ".gitignore")
	gitIn(t, checkout, "-c", "user.name=Ada", "-c", "user.email=ada@example.com", "commit", "-m", "ignore")
	os.WriteFile(filepath.Join(checkout, ".env"), []byte("TOKEN=1\n"), 0o600)

	slept := c.ok("POST", "/api/branches/sleep", `{"root":"repo:api","name":"feature"}`)
	if !slices.Equal(slept["slept"].([]any), []any{"feature"}) || len(slept["blocked"].([]any)) != 0 || slept["freedBytes"].(float64) == 0 || len(slept["open"].([]any)) != 0 {
		t.Errorf("the worktree should be slept and out of the tree: %v", slept)
	}
	branches, _ := branchesOf(c, "repo:api")
	if exists(checkout) || branches["feature"]["asleep"] != true || rootNamed(c, "repo:api:feature") != nil {
		t.Errorf("the worktree should be off disk and listed asleep: %v", branches["feature"])
	}

	c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"feature"}`)
	if body, err := os.ReadFile(filepath.Join(checkout, ".env")); err != nil || string(body) != "TOKEN=1\n" {
		t.Errorf("waking should bring .env back: %q %v", body, err)
	}
	if branches, _ := branchesOf(c, "repo:api"); branches["feature"]["asleep"] != nil || rootNamed(c, "repo:api:feature") == nil {
		t.Errorf("the worktree should be awake and in the tree: %v", branches["feature"])
	}
}

func TestSleepingDormantWorktreesTakesOnlyTheDormantThatAreFreeToSleep(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	for _, name := range []string{"old", "busy", "fresh"} {
		c.ok("POST", "/api/branches", `{"root":"repo:api","name":"`+name+`"}`)
	}
	monthOld(t, filepath.Join(worktrees, "old"))
	monthOld(t, filepath.Join(worktrees, "busy"))
	os.WriteFile(filepath.Join(worktrees, "busy", "draft.md"), []byte("x"), 0o644)

	branches, _ := branchesOf(c, "repo:api")
	if branches["old"]["dormant"] != true || branches["fresh"]["dormant"] != nil || branches["busy"]["blocked"] != "has changes not in a commit" {
		t.Errorf("old should be dormant, fresh not, and busy blocked: %v", branches)
	}
	swept := c.ok("POST", "/api/branches/sleep-dormant", `{"root":"repo:api"}`)
	if !slices.Equal(swept["slept"].([]any), []any{"old"}) || exists(filepath.Join(worktrees, "old")) || !exists(filepath.Join(worktrees, "busy")) || !exists(filepath.Join(worktrees, "fresh")) {
		t.Errorf("only old should sleep: %v", swept)
	}
}

func TestSleepIsRefusedWithItsReasonAndDiscardThrowsAwayWhatIsSetAside(t *testing.T) {
	c, local, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	checkout := filepath.Join(worktrees, "feature")
	os.WriteFile(filepath.Join(checkout, "draft.md"), []byte("x"), 0o644)
	c.refused("POST", "/api/branches/sleep", `{"root":"repo:api","name":"feature"}`, http.StatusBadRequest)
	os.Remove(filepath.Join(checkout, "draft.md"))
	c.ok("POST", "/api/branches/sleep", `{"root":"repo:api","name":"feature"}`)
	gitIn(t, local, "branch", "-D", "feature")
	if branches, _ := branchesOf(c, "repo:api"); branches["feature"]["gone"] != true {
		t.Errorf("an asleep branch deleted meanwhile should be listed gone: %v", branches["feature"])
	}
	c.ok("DELETE", "/api/branches/asleep?root=repo:api&name=feature", "")
	if branches, _ := branchesOf(c, "repo:api"); branches["feature"] != nil {
		t.Errorf("once discarded, nothing of it should be listed: %v", branches["feature"])
	}
	c.refused("DELETE", "/api/branches/asleep?root=repo:api&name=feature", "", http.StatusNotFound)
}

func TestAProfileSleepsWorktreesAfterFourteenDaysUntilItChooses(t *testing.T) {
	c := newClientWithProfile(t)
	daysOf := func() any {
		return c.ok("GET", "/api/profiles", "")["profiles"].([]any)[0].(map[string]any)["sleepAfterDays"]
	}
	if days := daysOf(); days != float64(14) {
		t.Errorf("a new profile should sleep worktrees after 14 days: %v", days)
	}
	c.ok("PUT", "/api/profiles", `{"from":"you","sleepAfterDays":0}`)
	if days := daysOf(); days != float64(0) {
		t.Errorf("0 should turn sleeping off and stay 0: %v", days)
	}
	c.refused("PUT", "/api/profiles", `{"from":"you","sleepAfterDays":-1}`, http.StatusBadRequest)
	c.refused("PUT", "/api/profiles", `{"from":"you","sleepAfterDays":366}`, http.StatusBadRequest)
}

func TestSleepingOneWorktreeThatCannotSleepIsRefusedWithWhy(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	os.WriteFile(filepath.Join(worktrees, "feature", "draft.md"), []byte("x"), 0o644)
	status, answer := c.call("POST", "/api/branches/sleep", `{"root":"repo:api","name":"feature"}`)
	if status != http.StatusBadRequest || answer["error"] != "feature cannot sleep: it has changes not in a commit." {
		t.Errorf("got %d %v", status, answer)
	}
}

func TestTwoSleepsOfOneWorktreeAtOnceLoseNothing(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	checkout := filepath.Join(worktrees, "feature")
	os.WriteFile(filepath.Join(checkout, ".gitignore"), []byte(".env\n"), 0o644)
	gitIn(t, checkout, "add", ".gitignore")
	gitIn(t, checkout, "-c", "user.name=Ada", "-c", "user.email=ada@example.com", "commit", "-m", "ignore")
	os.WriteFile(filepath.Join(checkout, ".env"), []byte("TOKEN=1\n"), 0o600)

	var both sync.WaitGroup
	for range 2 {
		both.Go(func() { c.call("POST", "/api/branches/sleep", `{"root":"repo:api","name":"feature"}`) })
	}
	both.Wait()
	c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"feature"}`)
	if body, err := os.ReadFile(filepath.Join(checkout, ".env")); err != nil || string(body) != "TOKEN=1\n" {
		t.Errorf("the .env should survive two sleeps at once: %q %v", body, err)
	}
}

func TestNoWorktreeSleepsWhenTheTerminalsCannotBeChecked(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.workspace.WorkingFolders = func() ([]string, error) { return nil, errors.New("lsof could not run") }
	c.refused("POST", "/api/branches/sleep", `{"root":"repo:api","name":"feature"}`, http.StatusBadRequest)
	if branches, _ := branchesOf(c, "repo:api"); !strings.Contains(branches["feature"]["blocked"].(string), "lsof could not run") || !exists(filepath.Join(worktrees, "feature")) {
		t.Errorf("the worktree should stay, blocked with why: %v", branches["feature"])
	}
}

func TestOneBrokenWorktreeBlocksOnlyItself(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"broken"}`)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"fine"}`)
	if err := os.WriteFile(filepath.Join(worktrees, "broken", ".git"), []byte("gitdir: /nowhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	branches, _ := branchesOf(c, "repo:api")
	if branches["fine"]["blocked"] != nil || branches["fine"]["lastActivity"] == nil {
		t.Errorf("a sound worktree should be listed as it is: %v", branches["fine"])
	}
	if branches["broken"] != nil && branches["broken"]["checkedOut"] == true && branches["broken"]["blocked"] == nil {
		t.Errorf("a worktree git cannot read should be blocked with why: %v", branches["broken"])
	}
}

func TestTheSweepPutsTheDormantToSleepUnlessTheProfileTurnedItOff(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"old"}`)
	monthOld(t, filepath.Join(worktrees, "old"))

	c.ok("PUT", "/api/profiles", `{"from":"you","sleepAfterDays":0}`)
	if swept, err := c.workspace.Sweep(); len(swept) != 0 || err != nil || !exists(filepath.Join(worktrees, "old")) {
		t.Errorf("with sleeping off, nothing should sleep: %v %v", swept, err)
	}
	c.ok("PUT", "/api/profiles", `{"from":"you","sleepAfterDays":14}`)
	swept, err := c.workspace.Sweep()
	if err != nil || !slices.Equal(swept["repo:api"].Slept, []string{"old"}) || exists(filepath.Join(worktrees, "old")) {
		t.Errorf("the month-old worktree should sleep: %v %v", swept, err)
	}
}
