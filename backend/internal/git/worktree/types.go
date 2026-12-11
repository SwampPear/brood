package worktree

import (
	"fmt"
	"time"
)

// Branch is a branch, a checkout, or both. Folder is where its checkout is or would be made: a path inside the project, or an absolute path for a worktree made elsewhere. A detached checkout is named by its folder.
type Branch struct {
	Name       string `json:"name"`
	Folder     string `json:"folder"`
	CheckedOut bool   `json:"checkedOut"`
	Primary    bool   `json:"primary"`
	Outside    bool   `json:"outside"`
	Detached   bool   `json:"detached"`
	Locked     bool   `json:"locked"`
	Prunable   bool   `json:"prunable"`
	// RemoteOnly is a branch on origin with no local branch yet; opening it makes one that tracks it.
	RemoteOnly bool `json:"remoteOnly"`
	// Asleep is a worktree taken off disk to be woken by opening it. Gone is one asleep whose branch has since been deleted.
	Asleep  bool       `json:"asleep,omitempty"`
	SleptAt *time.Time `json:"sleptAt,omitempty"`
	Gone    bool       `json:"gone,omitempty"`
	// SetAside is the files kept for it that are not in its checkout: an asleep branch's, or a woken one's that could not go back. SleepProblem is what git said when it cut a sleep short, and they stay until discarded.
	SetAside     []string `json:"setAside,omitempty"`
	SleepProblem string   `json:"sleepProblem,omitempty"`
	// LastActivity, Dormant and Blocked are a checkout's as a candidate for sleep; Blocked is why it cannot sleep.
	LastActivity *time.Time `json:"lastActivity,omitempty"`
	Dormant      bool       `json:"dormant,omitempty"`
	Blocked      string     `json:"blocked,omitempty"`
}

// Repo is a repository of a project, named by its folder in .repos.
type Repo struct {
	Project string
	Name    string
}

// Sleep is what is recorded beside the ignored files set aside from a worktree put to sleep. Failed is what git said when it removed part of the worktree and could not finish.
type Sleep struct {
	SleptAt time.Time `json:"sleptAt"`
	Failed  string    `json:"failed,omitempty"`
}

// Blocked is a worktree that cannot be put to sleep, and why, said so it follows the branch's name.
type Blocked struct {
	Branch string `json:"name"`
	Reason string `json:"reason"`
}

func (blocked *Blocked) Error() string {
	return fmt.Sprintf("%s cannot sleep: it %s.", blocked.Branch, blocked.Reason)
}

// Slept is a worktree put to sleep and the disk its checkout held.
type Slept struct {
	Branch     string
	FreedBytes int64
}

// setAsideRecord is a branch's record of sleep, with the files kept for it.
type setAsideRecord struct {
	Sleep
	Branch string
	Files  []string
}

// GitWorktree is one checkout of a repository as git lists it. Its branch is empty when its HEAD is detached, and its path has every link resolved.
type GitWorktree struct {
	Path     string
	Branch   string
	Detached bool
	Locked   bool
	Prunable bool
}
