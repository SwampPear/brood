package app

import (
	"errors"

	"github.com/SwampPear/brood/brood/src/lib/project"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/httpserver"
)

// A file or folder in a root of the open project.
type FilePlace struct {
	Root string `json:"root"` // "project" for the notes, "repo:<repo>" for a repo
	Path string `json:"path"` // from the root's folder, with slashes
}

// A file and the text to give it.
type FileText struct {
	Root string `json:"root"`
	Path string `json:"path"`
	Text string `json:"text"`
}

// A file or folder to move within its root.
type FileMove struct {
	Root string `json:"root"`
	From string `json:"from"`
	To   string `json:"to"`
}

// A file's text.
type Text struct {
	Text string `json:"text"`
}

// Returns a file's text.
func (a *App) ReadFile(_ users.User, file FilePlace) (Text, error) {
	folder, err := a.rootFolder(file.Root)
	if err != nil {
		return Text{}, err
	}
	text, err := project.ReadText(folder, file.Path)

	return Text{Text: text}, err
}

// Replaces the text of a file that is there.
func (a *App) WriteFile(_ users.User, file FileText) (struct{}, error) {
	folder, err := a.rootFolder(file.Root)
	if err != nil {
		return struct{}{}, err
	}

	return struct{}{}, project.WriteText(folder, file.Path, file.Text)
}

// Makes a file. One already there is refused, not written over.
func (a *App) CreateFile(_ users.User, file FileText) (struct{}, error) {
	folder, err := a.rootFolder(file.Root)
	if err != nil {
		return struct{}{}, err
	}

	return struct{}{}, project.CreateText(folder, file.Path, file.Text)
}

// Deletes a file.
func (a *App) DeleteFile(_ users.User, file FilePlace) (struct{}, error) {
	folder, err := a.rootFolder(file.Root)
	if err != nil {
		return struct{}{}, err
	}

	return struct{}{}, project.DeleteFile(folder, file.Path)
}

// Deletes a folder from a root.
func (a *App) DeleteFolder(_ users.User, folder FilePlace) (struct{}, error) {
	root, err := a.rootFolder(folder.Root)
	if err != nil {
		return struct{}{}, err
	}

	return struct{}{}, project.DeleteFolder(root, folder.Path)
}

// Moves a file or folder within its root, which is how one is renamed.
func (a *App) MoveFile(_ users.User, move FileMove) (struct{}, error) {
	folder, err := a.rootFolder(move.Root)
	if err != nil {
		return struct{}{}, err
	}

	return struct{}{}, project.MoveFile(folder, move.From, move.To)
}

// Makes a folder. One already there is refused.
func (a *App) CreateFolder(_ users.User, made FilePlace) (struct{}, error) {
	folder, err := a.rootFolder(made.Root)
	if err != nil {
		return struct{}{}, err
	}

	return struct{}{}, project.CreateFolder(folder, made.Path)
}

// Returns an image's bytes, for a page to show. A file that is not an image is refused.
func (a *App) FileImage(_ users.User, file FilePlace) (httpserver.Content, error) {
	folder, err := a.rootFolder(file.Root)
	if err != nil {
		return httpserver.Content{}, err
	}
	mediaType, content, err := project.ReadImage(folder, file.Path)

	return httpserver.Content{Type: mediaType, Bytes: content}, err
}

// Returns the folder of a root of the open project.
func (a *App) rootFolder(root string) (string, error) {
	// find the open project
	open := a.state.Config().OpenProject
	if open == nil {
		return "", errors.New("no project is open")
	}
	if err := project.Check(*open); err != nil {
		return "", err
	}

	// find its root
	return project.RootFolder(*open, root)
}
