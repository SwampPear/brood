package app

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/worktree"
)

const day = 24 * time.Hour

// SleepResult is a repo's branches after a sleep, which worktrees went to sleep, which could not and why, and the disk let go.
type SleepResult struct {
	BranchList
	Slept      []string        `json:"slept"`
	Blocked    []BlockedBranch `json:"blocked"`
	FreedBytes int64           `json:"freedBytes"`
}

// BlockedBranch is a worktree that could not sleep; its reason follows its name, as Branch.Blocked does.
type BlockedBranch struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

func (workspace *Workspace) busyFolders() ([]string, error) {
	if workspace.WorkingFolders == nil {
		return nil, nil
	}
	return workspace.WorkingFolders()
}

// sleepAfterDays is the open profile's, or the default with none open.
func (workspace *Workspace) sleepAfterDays() int {
	held := workspace.Store.Config()
	if held.Profile == nil {
		return config.DefaultSleepAfterDays
	}
	profile, err := workspace.readProfile(*held.Profile)
	if err != nil {
		return config.DefaultSleepAfterDays
	}
	return *profile.SleepAfterDays
}

// withDormancy marks each of a repo's own worktrees with when it was last worked in, whether that is longer ago than the profile lets one stay awake, and why it cannot sleep if it cannot. A worktree git cannot read, or a look at the terminals that fails, blocks only what it touches, and says why.
func (workspace *Workspace) withDormancy(repo worktree.Repo, branches []worktree.Branch) []worktree.Branch {
	busy, busyErr := workspace.busyFolders()
	days := workspace.sleepAfterDays()
	now := time.Now()
	for index := range branches {
		branch := &branches[index]
		if !branch.CheckedOut || branch.Primary || branch.Outside {
			continue
		}
		if busyErr != nil {
			branch.Blocked = "cannot be checked for a terminal working in it: " + busyErr.Error()
			continue
		}
		blocker, _, err := worktree.Sleepable(repo, *branch, busy)
		if err != nil {
			branch.Blocked = "could not be read by git: " + err.Error()
			continue
		}
		branch.Blocked = blocker
		if branch.Prunable {
			continue
		}
		last, err := worktree.LastActivity(repo, *branch)
		if err != nil {
			branch.Blocked = "could not be read by git: " + err.Error()
			continue
		}
		branch.LastActivity = &last
		branch.Dormant = days > 0 && now.Sub(last) > time.Duration(days)*day
	}
	return branches
}

// sleep puts each named worktree to sleep, under the repo's lock. One that cannot sleep is answered as blocked and the rest go on; any other failure stops there, since it is not a worktree's state but something broken, and is answered as it is.
func (workspace *Workspace) sleep(repo branchedRepo, names []string) (SleepResult, error) {
	result := SleepResult{Slept: []string{}, Blocked: []BlockedBranch{}}
	if len(names) == 0 {
		list, err := workspace.listOf(repo)
		result.BranchList = list
		return result, err
	}
	busy, err := workspace.busyFolders()
	if err != nil {
		return SleepResult{}, apperr.Invalidf("No worktree was put to sleep, since which folders terminals are working in could not be checked: %s", err)
	}
	var failed error
	for _, name := range names {
		slept, err := worktree.PutToSleep(repo.Repo, name, busy, time.Now())
		var blocked *worktree.Blocked
		if errors.As(err, &blocked) {
			result.Blocked = append(result.Blocked, BlockedBranch{Name: name, Reason: blocked.Reason})
			continue
		}
		if err != nil && len(result.Slept) > 0 {
			failed = apperr.Invalidf("%s went to sleep, then %s could not: %s", strings.Join(result.Slept, ", "), name, err)
			break
		}
		if err != nil {
			failed = err
			break
		}
		result.Slept = append(result.Slept, slept.Branch)
		result.FreedBytes += slept.FreedBytes
	}
	list, err := workspace.dropWorktree(repo, result.Slept...)
	result.BranchList = list
	return result, errors.Join(failed, err)
}

// SleepWorktree puts one of a repo's worktrees to sleep: off disk, its branch kept, and its ignored files set aside to come back when it is opened. One that cannot sleep is refused with why.
func (workspace *Workspace) SleepWorktree(root, name string) (SleepResult, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return SleepResult{}, err
	}
	defer workspace.lockRepo(repo.key)()
	result, err := workspace.sleep(repo, []string{name})
	if err == nil && len(result.Blocked) > 0 {
		return SleepResult{}, apperr.Invalidf("%s cannot sleep: it %s.", name, result.Blocked[0].Reason)
	}
	return result, err
}

// SleepDormant puts to sleep every worktree of a repo left longer than the profile lets one stay awake and free to sleep; any that cannot are left as they are.
func (workspace *Workspace) SleepDormant(root string) (SleepResult, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return SleepResult{}, err
	}
	defer workspace.lockRepo(repo.key)()
	list, err := workspace.listOf(repo)
	if err != nil {
		return SleepResult{}, err
	}
	dormant := []string{}
	for _, branch := range workspace.withDormancy(repo.Repo, list.Branches) {
		if branch.Dormant && branch.Blocked == "" {
			dormant = append(dormant, branch.Name)
		}
	}
	return workspace.sleep(repo, dormant)
}

// DiscardSetAside throws away what sleep kept for a branch.
func (workspace *Workspace) DiscardSetAside(root, name string) (BranchList, error) {
	repo, err := workspace.branchedRepo(root)
	if err != nil {
		return BranchList{}, err
	}
	defer workspace.lockRepo(repo.key)()
	if err := worktree.Discard(repo.Repo, name); err != nil {
		return BranchList{}, err
	}
	return workspace.listOf(repo)
}

// Sweep puts the dormant worktrees of every git repo of the open project to sleep, unless the open profile has turned sleeping off. It answers what it did by repo root, and every failure, rather than letting one repo's stop the rest.
func (workspace *Workspace) Sweep() (map[string]SleepResult, error) {
	swept := map[string]SleepResult{}
	if workspace.sleepAfterDays() == 0 {
		return swept, nil
	}
	project, err := workspace.ProjectDir()
	if isNotFound(err) {
		return swept, nil
	}
	if err != nil {
		return swept, err
	}
	repos, err := home.Repos(project)
	if err != nil {
		return swept, err
	}
	var failures error
	for _, name := range repos {
		if !isDir(filepath.Join(home.PrimaryOf(project, name), ".git")) {
			continue
		}
		result, err := workspace.SleepDormant(RepoRoot(name))
		if len(result.Slept) > 0 {
			swept[RepoRoot(name)] = result
		}
		failures = errors.Join(failures, err)
	}
	return swept, failures
}

// StartSweeping sweeps now and every so often after, telling slept what each sweep put to sleep and failed what went wrong. Stopping waits for a sweep under way to finish, so the server never exits halfway through setting files aside.
func (workspace *Workspace) StartSweeping(every time.Duration, slept func(root string, result SleepResult), failed func(err error)) (stop func()) {
	done := make(chan struct{})
	var running sync.WaitGroup
	sweep := func() {
		swept, err := workspace.Sweep()
		for root, result := range swept {
			slept(root, result)
		}
		if err != nil {
			failed(err)
		}
	}
	running.Go(func() {
		sweep()
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				sweep()
			}
		}
	})
	return func() {
		close(done)
		running.Wait()
	}
}
