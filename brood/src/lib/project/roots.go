package project

import (
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/git"
)

// The name of the root that is the project's own notes.
const ProjectRoot = "project"

// A folder the sidebar shows the files of: the project's notes, or a checkout of a repo.
type Root struct {
	Name   string // "project" for the notes, "repo:<repo>" for a repo's primary checkout, "repo:<repo>:<folder>" for a worktree
	Label  string // what the person reads: the project's or the repo's name, or a worktree's branch
	Folder string
	Branch *string // what a repository's checkout is on, empty when that is no branch; nil for a folder of no repository
}

// Returns the roots of a project: its notes first, then each repo's primary checkout, by name, with its worktrees after it. A repo git cannot list the checkouts of shows its own alone.
func Roots(projectFolder string) ([]Root, error) {
	// start with the notes
	roots := []Root{{Name: ProjectRoot, Label: filepath.Base(projectFolder), Folder: projectFolder}}

	// add each repo, a hidden folder being none
	primaries, err := foldersIn(filepath.Join(projectFolder, ReposFolder))
	if err != nil {
		return nil, err
	}
	for _, primary := range primaries {
		repo := filepath.Base(primary)
		if strings.HasPrefix(repo, ".") {
			continue
		}
		roots = append(roots, repoRootOf(repo, primary))
		roots = append(roots, worktreeRootsOf(projectFolder, repo, primary)...)
	}

	return roots, nil
}

// Returns the root that is a repo's primary checkout, with its branch when it is a repository.
func repoRootOf(repo, primary string) Root {
	root := Root{Name: RepoRoot(repo), Label: repo, Folder: primary}
	if git.IsRepository(primary) {
		branch := git.Branch(primary)
		root.Branch = &branch
	}

	return root
}

// Returns a root for each worktree of a repo, or none when it is no repository or git cannot list them.
func worktreeRootsOf(projectFolder, repo, primary string) []Root {
	if !git.IsRepository(primary) {
		return nil
	}
	checkouts, err := checkoutsOf(projectFolder, repo, primary)
	if err != nil {
		return nil
	}

	roots := []Root{}
	for _, worktree := range checkouts[1:] {
		roots = append(roots, Root{Name: worktree.Root, Label: worktree.Name(), Folder: worktree.Folder, Branch: &worktree.Branch})
	}

	return roots
}
