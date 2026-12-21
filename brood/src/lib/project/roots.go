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
	Name   string // "project" for the notes, "repo:<repo>" for a repo's primary checkout
	Label  string // what the person reads: the project's or the repo's name
	Folder string
	Branch *string // what a repository's checkout is on, empty when that is no branch; nil for a folder of no repository
}

// Returns the roots of a project: its notes first, then each repo's primary checkout, by name.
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
