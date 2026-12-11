package api

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
)

// ServingSite answers a GET for a file or a page of the built site in dir, and leaves every other request to next. A page is found by its name (/settings is settings.html) or as a folder's index.html.
func ServingSite(dir string, next http.Handler) http.Handler {
	site := onlyLoopback(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		file, err := os.Open(fileOf(dir, request.URL.Path))
		if err != nil {
			write(writer, http.StatusNotFound, map[string]string{"error": "There is no such page."})
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			writeFailure(writer, err)
			return
		}
		http.ServeContent(writer, request, info.Name(), info.ModTime(), file)
	}))
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if (request.Method == http.MethodGet || request.Method == http.MethodHead) && fileOf(dir, request.URL.Path) != "" {
			site.ServeHTTP(writer, request)
			return
		}
		next.ServeHTTP(writer, request)
	})
}

// fileOf is the file in dir that answers urlPath, or "" when none does.
func fileOf(dir, urlPath string) string {
	clean := path.Clean("/" + urlPath)
	for _, candidate := range []string{clean, clean + ".html", path.Join(clean, "index.html")} {
		full := filepath.Join(dir, filepath.FromSlash(candidate))
		if info, err := os.Stat(full); err == nil && info.Mode().IsRegular() {
			return full
		}
	}
	return ""
}
