package httpserver

import (
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The file a site's root names. A site is a single page, so no other path names a file without its file name.
const SiteHomePage = "index.html"

// Where Next keeps the files it names for what they hold, which a browser may keep for good.
const hashedSiteFiles = "_next/static/"

// Serves the files of the built site in the folder, each at its path from there. With no folder there is no site, and no path is found. A path that leaves the folder, by a link too, is refused.
func Site(folder string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// a site's files are only read
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			refuse(w, http.StatusMethodNotAllowed, errors.New("a file of the site is only read"))
			return
		}

		// find the file the path names
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = SiteHomePage
		}

		// read it
		content, err := siteFile(folder, path)
		if err != nil {
			refuse(w, statusOf(err), err)
			return
		}

		// answer with it, kept by the browser only when its name says what it holds
		cache := "no-cache"
		if strings.HasPrefix(path, hashedSiteFiles) {
			cache = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Content-Type", siteMediaType(path))
		w.Header().Set("Cache-Control", cache)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(content)
	}
}

// Returns the bytes of one file of the site in the folder.
func siteFile(folder, path string) ([]byte, error) {
	// open the folder, which nothing read through it leaves
	if folder == "" {
		return nil, failure.NotFound("there is no such route")
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, failure.Internal("brood could not read its site: %w", err)
	}
	defer root.Close()

	// read the file
	content, err := root.ReadFile(filepath.FromSlash(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, failure.NotFound("there is no such route")
	}
	if err != nil {
		return nil, fmt.Errorf("%s is not a file of the site", path)
	}

	return content, nil
}

// Returns the media type of a site's file, by its extension.
func siteMediaType(file string) string {
	if known := mime.TypeByExtension(filepath.Ext(file)); known != "" {
		return known
	}

	return "application/octet-stream"
}
