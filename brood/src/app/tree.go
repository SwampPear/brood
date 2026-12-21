package app

import (
	"github.com/SwampPear/brood/brood/src/lib/project"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// The files of the open project, a root at a time.
type Tree struct {
	Project *string    `json:"project"` // the project's folder, so a page can drop an answer for a project it has left
	Roots   []RootTree `json:"roots"`
}

// One root of a project and its files.
type RootTree struct {
	Root    string          `json:"root"`
	Label   string          `json:"label"`
	Branch  *string         `json:"branch"` // what a repository's checkout is on, empty when that is no branch; null for a folder of no repository
	Entries []project.Entry `json:"entries"`
}

// Returns every root of the open project, read whole, or no roots when no project is open.
func (a *App) Tree(_ users.User, _ struct{}) (Tree, error) {
	// find the open project
	tree := Tree{Project: a.state.Config().OpenProject, Roots: []RootTree{}}
	if tree.Project == nil {
		return tree, nil
	}
	if err := project.Check(*tree.Project); err != nil {
		return Tree{}, err
	}

	// read each of its roots
	roots, err := project.Roots(*tree.Project)
	if err != nil {
		return Tree{}, err
	}
	for _, root := range roots {
		entries, err := project.ReadRoot(root)
		if err != nil {
			return Tree{}, err
		}
		tree.Roots = append(tree.Roots, RootTree{Root: root.Name, Label: root.Label, Branch: root.Branch, Entries: entries})
	}

	return tree, nil
}
