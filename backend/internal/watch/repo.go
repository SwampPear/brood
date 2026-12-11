package watch

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/git"
)

const poll = 200 * time.Millisecond

// repo polls a checkout's git state, which the tree watch never looks at. A few files say all of it, git.StateFiles. They are polled rather than watched for events because git renames a lock file over the index, and an event watch follows the old file into silence after the first commit. The folders are asked of git, since a worktree's .git is a file pointing elsewhere and its refs live in the repository it was cut from.
type repo struct {
	checkout string
	stop     chan struct{}
	once     sync.Once
}

func watchRepo(checkout string, onChange func()) *repo {
	dir, err := git.GitDir(checkout)
	if err != nil {
		return nil
	}
	commonDir, err := git.CommonDir(checkout)
	if err != nil {
		return nil
	}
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
	var said strings.Builder
	for _, path := range git.StateFiles(dir, common) {
		info, err := os.Stat(path)
		if err != nil {
			said.WriteString(path + ":gone;")
			continue
		}
		said.WriteString(path + ":" + info.ModTime().String() + ":" + strconv.FormatInt(info.Size(), 10) + ";")
	}
	return said.String()
}

func (watched *repo) close() {
	watched.once.Do(func() { close(watched.stop) })
}
