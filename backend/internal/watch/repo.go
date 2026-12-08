package watch

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SwampPear/brood/backend/internal/git"
)

const poll = 200 * time.Millisecond

// repo polls a checkout's git state, which the tree watch never looks at. A few files say all of it: the index moves on every stage and commit, HEAD when the checkout changes branch, the branch HEAD names on a commit or reset, packed-refs where that branch goes once packed, and the worktrees and refs/heads folders when a worktree or branch is made or removed. They are polled rather than watched for events because git renames a lock file over the index, and an event watch follows the old file into silence after the first commit. The folders are asked of git, since a worktree's .git is a file pointing elsewhere and its refs live in the repository it was cut from.
type repo struct {
	checkout string
	stop     chan struct{}
	once     sync.Once
}

func watchRepo(checkout string, onChange func()) *repo {
	gitDir, err := git.Run(checkout, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return nil
	}
	common, err := git.Run(checkout, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return nil
	}
	dir, commonDir := strings.TrimSpace(gitDir.Stdout), strings.TrimSpace(common.Stdout)
	watched := &repo{checkout: checkout, stop: make(chan struct{})}
	go func() {
		ticker := time.NewTicker(poll)
		defer ticker.Stop()
		seen := stamps(dir, commonDir)
		for {
			select {
			case <-watched.stop:
				return
			case <-ticker.C:
				if now := stamps(dir, commonDir); now != seen {
					seen = now
					onChange()
				}
			}
		}
	}()
	return watched
}

func stamps(dir, common string) string {
	paths := []string{
		filepath.Join(dir, "index"),
		filepath.Join(dir, "HEAD"),
		filepath.Join(common, "packed-refs"),
		filepath.Join(common, "worktrees"),
		filepath.Join(common, "refs", "heads"),
	}
	if ref := headRef(dir); ref != "" {
		paths = append(paths, filepath.Join(common, ref))
	}
	var said strings.Builder
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			said.WriteString(path + ":gone;")
			continue
		}
		said.WriteString(path + ":" + info.ModTime().String() + ":" + strconv.FormatInt(info.Size(), 10) + ";")
	}
	return said.String()
}

// headRef is the branch HEAD names, read off the file since this runs five times a second; empty on a detached HEAD.
func headRef(dir string) string {
	body, err := os.ReadFile(filepath.Join(dir, "HEAD"))
	if err != nil {
		return ""
	}
	ref, named := strings.CutPrefix(strings.TrimSpace(string(body)), "ref: ")
	if !named {
		return ""
	}
	return filepath.FromSlash(ref)
}

func (watched *repo) close() {
	watched.once.Do(func() { close(watched.stop) })
}
