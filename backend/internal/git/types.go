package git

type Result struct {
	Code   int
	Stdout string
	Stderr string
}

type Change string

const (
	Added      Change = "added"
	Modified   Change = "modified"
	Removed    Change = "removed"
	Renamed    Change = "renamed"
	Conflicted Change = "conflicted"
)

// Status is what the working tree has done to each path, and the paths git ignores: a file by its path, a folder with a trailing slash and nothing inside it listed.
type Status struct {
	// Branch is the branch checked out, empty when HEAD is detached.
	Branch  string
	Changes map[string]Change
	Ignored []string
}

// Worktree is one checkout of a repository as git lists it. Its branch is empty when its HEAD is detached, and its path has every link resolved.
type Worktree struct {
	Path     string
	Branch   string
	Detached bool
	Locked   bool
	Prunable bool
}
