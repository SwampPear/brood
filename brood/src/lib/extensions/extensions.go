package extensions

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The name of the file in an extension's folder that says what it shows.
const manifestFileName = "brood.json"

// What an extension's page imports to reach brood.
//
//go:embed sdk.js
var SDK []byte

// An extension: a folder of web files brood shows in place of its editor.
type Extension struct {
	Name     string        `json:"name"` // its folder's name too
	Files    []FileHandler `json:"files"`
	Settings []Setting     `json:"settings"`
}

// A page shown in place of the editor for every file with one of its extensions.
type FileHandler struct {
	Extensions []string `json:"extensions"` // lower case, with no dot
	Entry      string   `json:"entry"`      // from the extension's folder
}

// A setting of an extension, and what it is until changed.
type Setting struct {
	ID      string `json:"id"`
	Default any    `json:"default"`
}

// Returns every extension in the folder, by name, or none when the folder is not there. One whose manifest is missing or wrong fails the whole read.
func ReadAll(folder string) ([]Extension, error) {
	// list the folder
	items, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return []Extension{}, nil
	}
	if err != nil {
		return nil, failure.Internal("brood could not read its extensions: %w", err)
	}

	// read each extension
	extensions := []Extension{}
	for _, item := range items {
		if !item.IsDir() {
			continue
		}
		extension, err := read(filepath.Join(folder, item.Name()))
		if err != nil {
			return nil, err
		}
		extensions = append(extensions, extension)
	}

	return extensions, nil
}

// Returns the extension in a folder, from its manifest.
func read(folder string) (Extension, error) {
	// read the manifest
	manifest := filepath.Join(folder, manifestFileName)
	extension := Extension{Settings: []Setting{}}
	content, err := os.ReadFile(manifest)
	if err == nil {
		err = json.Unmarshal(content, &extension)
	}
	if err != nil {
		return Extension{}, failure.Internal("%s: %w", manifest, err)
	}

	// check it
	if extension.Name != filepath.Base(folder) {
		return Extension{}, failure.Internal("%s: it is named %q, which is not its folder's name", manifest, extension.Name)
	}
	if extension.Files == nil {
		return Extension{}, failure.Internal("%s: it has no files", manifest)
	}

	return extension, nil
}

// Returns the media type and the bytes of one file of an extension in the folder, its path starting with the extension's name. A path that leaves the folder, by a link too, is refused.
func ReadFile(folder, path string) (string, []byte, error) {
	// open the folder, which nothing read through it leaves
	root, err := os.OpenRoot(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil, failure.NotFound("there are no extensions")
	}
	if err != nil {
		return "", nil, failure.Internal("brood could not read its extensions: %w", err)
	}
	defer root.Close()

	// read the file
	content, err := root.ReadFile(filepath.FromSlash(path))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil, failure.NotFound("%s is not there", path)
	}
	if err != nil {
		return "", nil, fmt.Errorf("%s is not a file of an extension", path)
	}

	return mediaType(path), content, nil
}

// Returns the media type of a web file, by its extension.
func mediaType(file string) string {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".json":
		return "application/json"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	case ".ttf":
		return "font/ttf"
	}

	return "application/octet-stream"
}
