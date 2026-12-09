package worktree

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/home"
)

// repair tells git, from a repo's primary checkout, where each of its worktrees now is. A path that holds no checkout is left out: there is nothing there to repair, and git refuses the whole repair for one path it cannot use.
func repair(primary string, linked []string) error {
	present := slices.DeleteFunc(slices.Clone(linked), func(path string) bool { return !isFile(filepath.Join(path, ".git")) })
	if len(present) == 0 {
		return nil
	}
	_, err := git.Run(primary, append([]string{"worktree", "repair"}, present...)...)
	return err
}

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
			if relative, inside := within(from, checkout.Path); inside {
				linked = append(linked, filepath.Join(to, relative))
			} else if !checkout.Prunable {
				linked = append(linked, checkout.Path)
			}
		}
		if err := repair(primary, linked); err != nil {
			return err
		}
	}
	return nil
}

// within answers where path is relative to folder, and whether it is inside it at all.
func within(folder, path string) (string, bool) {
	relative, err := filepath.Rel(folder, path)
	return relative, err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
