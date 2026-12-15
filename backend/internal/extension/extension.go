// Package extension is the extensions brood offers: each a folder holding brood.json and its pages, found in the user data directory and in the open project.
package extension

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/project"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

const (
	Folder       = "extensions"
	ManifestFile = "brood.json"

	BuiltinSource = "builtin"
	UserSource    = "user"
	ProjectSource = "project"

	ServesProject  = "project"
	ServesCheckout = "checkout"
)

const FilePermission = "file"

var Permissions = []string{"docs:read", "docs:write", "tabs", "events", FilePermission, "decide", "generate"}

type View struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Icon   string `json:"icon"`
	Entry  string `json:"entry"`
	Serves string `json:"serves"`
}

// FileHandler is a page shown in place of brood's editor for every file with one of its extensions.
type FileHandler struct {
	Extensions []string `json:"extensions"`
	Entry      string   `json:"entry"`
	Icon       string   `json:"icon"`
}

type Manifest struct {
	Name        string        `json:"name"`
	Title       string        `json:"title"`
	Permissions []string      `json:"permissions"`
	Views       []View        `json:"views"`
	Files       []FileHandler `json:"files,omitempty"`
	Settings    []Setting     `json:"settings,omitempty"`
}

type Listed struct {
	Source string `json:"source"`
	Manifest
	BaseURL string `json:"baseUrl"`
	Error   string `json:"error,omitempty"`
}

func Parse(folderName string, text []byte) (Manifest, error) {
	var manifest Manifest
	if err := json.Unmarshal(text, &manifest); err != nil {
		return Manifest{}, apperr.Invalidf("brood.json is not JSON that parses: %s.", err)
	}
	if manifest.Name != folderName {
		return Manifest{}, apperr.Invalidf("brood.json names the extension %q, but its folder is %q: the two must match.", manifest.Name, folderName)
	}
	if err := project.AssertName("extension", manifest.Name); err != nil {
		return Manifest{}, err
	}
	for _, permission := range manifest.Permissions {
		if !slices.Contains(Permissions, permission) {
			return Manifest{}, apperr.Invalidf("brood.json asks for the permission %q, which brood does not have.", permission)
		}
	}
	if len(manifest.Views) == 0 && len(manifest.Files) == 0 {
		return Manifest{}, apperr.Invalidf("brood.json names no views.")
	}
	if manifest.Views == nil {
		manifest.Views = []View{}
	}
	if manifest.Title == "" {
		manifest.Title = manifest.Name
	}
	if manifest.Permissions == nil {
		manifest.Permissions = []string{}
	}
	seenViewIDs := map[string]bool{}
	for index, view := range manifest.Views {
		if err := assertView(view, seenViewIDs); err != nil {
			return Manifest{}, err
		}
		seenViewIDs[view.ID] = true
		if view.Title == "" {
			manifest.Views[index].Title = manifest.Title
		}
	}
	if len(manifest.Files) > 0 && !slices.Contains(manifest.Permissions, FilePermission) {
		return Manifest{}, apperr.Invalidf("brood.json has a file handler but does not ask for the permission %q, which a file handler needs.", FilePermission)
	}
	for _, handler := range manifest.Files {
		if err := assertFileHandler(handler); err != nil {
			return Manifest{}, err
		}
	}
	seenSettingIDs := map[string]bool{}
	for index, setting := range manifest.Settings {
		if err := assertSetting(setting, seenSettingIDs); err != nil {
			return Manifest{}, err
		}
		seenSettingIDs[setting.ID] = true
		if setting.Title == "" {
			manifest.Settings[index].Title = setting.ID
		}
	}
	return manifest, nil
}

func assertFileHandler(handler FileHandler) error {
	if len(handler.Extensions) == 0 {
		return apperr.Invalidf("brood.json has a file handler with no extensions.")
	}
	for _, fileExtension := range handler.Extensions {
		if fileExtension == "" || fileExtension != strings.ToLower(fileExtension) || strings.ContainsAny(fileExtension, "./") {
			return apperr.Invalidf("A file handler names the extension %q, which must be lower case with no dot or slash, such as %q.", fileExtension, "ipynb")
		}
	}
	return assertEntry("file handler for "+strings.Join(handler.Extensions, ", "), handler.Entry)
}

func assertEntry(owner, entry string) error {
	switch {
	case entry == "":
		return apperr.Invalidf("The %s has no entry.", owner)
	case path.IsAbs(entry) || !filepath.IsLocal(entry):
		return apperr.Invalidf("The %s has the entry %q, which must be a path inside the extension's folder.", owner, entry)
	}
	return nil
}

func assertView(view View, seenViewIDs map[string]bool) error {
	switch {
	case view.ID == "":
		return apperr.Invalidf("brood.json has a view with no id.")
	case seenViewIDs[view.ID]:
		return apperr.Invalidf("brood.json has two views with the id %q.", view.ID)
	}
	if err := assertEntry(fmt.Sprintf("view %q", view.ID), view.Entry); err != nil {
		return err
	}
	if view.Serves != ServesProject && view.Serves != ServesCheckout {
		return apperr.Invalidf("The view %q serves %q, which must be %q or %q.", view.ID, view.Serves, ServesProject, ServesCheckout)
	}
	return nil
}

// ListBuiltin is the extensions brood ships with, each a folder of builtinExtensionsDir; an empty builtinExtensionsDir lists none.
func ListBuiltin(builtinExtensionsDir string) ([]Listed, error) {
	if builtinExtensionsDir == "" {
		return []Listed{}, nil
	}
	return listSource(builtinExtensionsDir, BuiltinSource, "/extensions/builtin/")
}

// BuiltinDir is the folder of one extension brood ships with, for serving its files.
func BuiltinDir(builtinExtensionsDir, name string) (string, error) {
	if builtinExtensionsDir == "" {
		return "", apperr.NotFoundf("There is no extension named %s.", name)
	}
	return find(builtinExtensionsDir, name)
}

// List is the user's extensions, then the open project's; with no project open, projectDir is empty and the user's are listed alone.
func List(userDataDir, projectName, projectDir string) ([]Listed, error) {
	listed, err := listSource(filepath.Join(userDataDir, Folder), UserSource, "/extensions/user/")
	if err != nil || projectDir == "" {
		return listed, err
	}
	if err := assertNoLink(filepath.Join(projectDir, Folder)); err != nil {
		return nil, err
	}
	fromProject, err := listSource(filepath.Join(projectDir, Folder), ProjectSource, "/extensions/project/"+url.PathEscape(projectName)+"/")
	return append(listed, fromProject...), err
}

// A project can come from somebody else, and a link for its extensions folder would have brood serve whatever it points at to any page that asks.
func assertNoLink(projectExtensions string) error {
	info, err := os.Lstat(projectExtensions)
	if err == nil && info.Mode()&fs.ModeSymlink != 0 {
		return apperr.Invalidf("This project's extensions folder is a link, and brood reads a project's extensions only from a folder of its own.")
	}
	return nil
}

func listSource(parent, source, baseURLPrefix string) ([]Listed, error) {
	names, err := folders(parent)
	if err != nil {
		return nil, err
	}
	listed := []Listed{}
	for _, name := range names {
		manifest, err := Read(filepath.Join(parent, name), name)
		entry := Listed{Source: source, Manifest: manifest, BaseURL: baseURLPrefix + url.PathEscape(name) + "/"}
		var refusal *apperr.Error
		if errors.As(err, &refusal) {
			entry.Manifest = Manifest{Name: name, Title: name, Permissions: []string{}, Views: []View{}}
			entry.Error = refusal.Message
		} else if err != nil {
			return nil, err
		}
		listed = append(listed, entry)
	}
	return listed, nil
}

// Read is the manifest of the extension in dir, whose folder is named folderName.
func Read(dir, folderName string) (Manifest, error) {
	text, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if errors.Is(err, fs.ErrNotExist) {
		return Manifest{}, apperr.Invalidf("The folder has no brood.json.")
	}
	if err != nil {
		return Manifest{}, err
	}
	return Parse(folderName, text)
}

// Dir is one extension's folder, for serving its files; projectDir is the folder of the project the extension is in, and unused for the user's own.
func Dir(userDataDir, projectDir, source, name string) (string, error) {
	switch source {
	case UserSource:
		return find(filepath.Join(userDataDir, Folder), name)
	case ProjectSource:
		if err := assertNoLink(filepath.Join(projectDir, Folder)); err != nil {
			return "", err
		}
		return find(filepath.Join(projectDir, Folder), name)
	}
	return "", apperr.NotFoundf("There is no extension source %q.", source)
}

func folders(dir string) ([]string, error) {
	found, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, item := range found {
		if item.IsDir() && !strings.HasPrefix(item.Name(), ".") {
			names = append(names, item.Name())
		}
	}
	return names, nil
}

func find(parent, name string) (string, error) {
	if err := project.AssertName("extension", name); err != nil {
		return "", err
	}
	names, err := folders(parent)
	if err != nil {
		return "", err
	}
	if !slices.Contains(names, name) {
		return "", apperr.NotFoundf("There is no extension named %s.", name)
	}
	return filepath.Join(parent, name), nil
}
