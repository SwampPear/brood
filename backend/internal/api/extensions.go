package api

import (
	"bytes"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/extension"
)

var noSuchFile = map[string]string{"error": "There is no such file."}

// sdkServedSince is when this server started, the SDK's last change as a browser revalidating it sees it.
var sdkServedSince = time.Now()

type extensionsView struct {
	Extensions []extension.Listed `json:"extensions"`
}

func extensionRoutes(mux *http.ServeMux, workspace *app.Workspace, userDataDir string) {
	mux.HandleFunc("GET /api/extensions", answer(func(*http.Request) (extensionsView, error) {
		project, projectDir := "", ""
		if open := workspace.Store.Config().OpenProjectName(); open != nil {
			dir, err := workspace.ProjectDir()
			if err != nil {
				return extensionsView{}, err
			}
			project, projectDir = *open, dir
		}
		builtin, err := extension.ListBuiltin(workspace.BuiltinExtensionsDir)
		if err != nil {
			return extensionsView{}, err
		}
		listed, err := extension.List(userDataDir, project, projectDir)
		return extensionsView{Extensions: append(builtin, listed...)}, err
	}))
}

// servingExtensionFiles answers for /extensions.js and every path under /extensions/ ahead of next. A sandboxed extension page has the origin null, so these routes check the host alone and never the origin.
func servingExtensionFiles(workspace *app.Workspace, userDataDir string, next http.Handler) http.Handler {
	files := http.NewServeMux()
	files.HandleFunc("GET /extensions.js", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		http.ServeContent(writer, request, "extensions.js", sdkServedSince, bytes.NewReader(extension.SDK))
	})
	files.HandleFunc("GET /extensions/builtin/{name}/{path...}", func(writer http.ResponseWriter, request *http.Request) {
		dir, err := extension.BuiltinDir(workspace.BuiltinExtensionsDir, request.PathValue("name"))
		serveFileIn(writer, request, dir, err)
	})
	files.HandleFunc("GET /extensions/user/{name}/{path...}", func(writer http.ResponseWriter, request *http.Request) {
		serveExtensionFile(writer, request, userDataDir, "", extension.UserSource)
	})
	files.HandleFunc("GET /extensions/project/{project}/{name}/{path...}", func(writer http.ResponseWriter, request *http.Request) {
		projectDir, err := workspace.ProjectDirOf(request.PathValue("project"))
		if err != nil {
			write(writer, http.StatusNotFound, noSuchFile)
			return
		}
		serveExtensionFile(writer, request, userDataDir, projectDir, extension.ProjectSource)
	})
	files.HandleFunc("/", func(writer http.ResponseWriter, _ *http.Request) { write(writer, http.StatusNotFound, noSuchFile) })
	sandboxed := onlyLoopback(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Security-Policy", "sandbox allow-scripts")
		writer.Header().Set("Access-Control-Allow-Origin", "null")
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("Cache-Control", "no-cache")
		// The mux would answer a path holding .. with a redirect to where it climbs to; a path that climbs is refused outright instead.
		if path.Clean(request.URL.Path) != strings.TrimSuffix(request.URL.Path, "/") {
			write(writer, http.StatusNotFound, noSuchFile)
			return
		}
		files.ServeHTTP(writer, request)
	}))
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/extensions.js" || strings.HasPrefix(request.URL.Path, "/extensions/") {
			sandboxed.ServeHTTP(writer, request)
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func serveExtensionFile(writer http.ResponseWriter, request *http.Request, userDataDir, projectDir, source string) {
	dir, err := extension.Dir(userDataDir, projectDir, source, request.PathValue("name"))
	serveFileIn(writer, request, dir, err)
}

// serveFileIn opens the file through a root on the extension's folder, so neither a path nor a link inside the folder can reach a file outside it.
func serveFileIn(writer http.ResponseWriter, request *http.Request, dir string, err error) {
	if err != nil {
		write(writer, http.StatusNotFound, noSuchFile)
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		write(writer, http.StatusNotFound, noSuchFile)
		return
	}
	defer root.Close()
	file, err := root.Open(request.PathValue("path"))
	if err != nil {
		write(writer, http.StatusNotFound, noSuchFile)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		write(writer, http.StatusNotFound, noSuchFile)
		return
	}
	http.ServeContent(writer, request, info.Name(), info.ModTime(), file)
}
