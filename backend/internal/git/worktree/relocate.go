package worktree

import (
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/home"
)

// Relocated tells git where every checkout of a project went when its folder moved: each one that was inside the old folder is at the same place in the new one, and one made outside it stays where it is. from is the old folder with its links resolved, as git recorded it.
func Relocated(from, to string) error {
	to = home.Real(to)
	repos, err := home.Repos(to)
	if err != nil {
		return err
	}
	for _, name := range repos {
		primary := home.PrimaryOf(to, name)
		if !isDir(filepath.Join(primary, ".git")) {
			continue
		}
		checkouts, err := git.Worktrees(primary)
		if err != nil {
			return err
		}
		linked := []string{}
		for _, checkout := range checkouts[1:] {
			if relative, inside := Within(from, checkout.Path); inside {
				linked = append(linked, filepath.Join(to, relative))
			} else if !checkout.Prunable {
				linked = append(linked, checkout.Path)
			}
		}
		if err := git.RepairWorktrees(primary, linked); err != nil {
			return err
		}
	}
	return nil
}

// Within answers where path is relative to folder, and whether it is inside it at all.
func Within(folder, path string) (string, bool) {
	relative, err := filepath.Rel(folder, path)
	return relative, err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
