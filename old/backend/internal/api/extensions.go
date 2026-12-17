package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/extension"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

var noSuchFile = map[string]string{"error": "There is no such file."}

// sdkServedSince is when this server started, the SDK's last change as a browser revalidating it sees it.
var sdkServedSince = time.Now()

type extensionsView struct {
	Extensions []extension.Listed `json:"extensions"`
}

type extensionSettingsView struct {
	Settings map[string]json.RawMessage `json:"settings"`
}

type extensionSettingsWrite struct {
	Source   string                     `json:"source"`
	Name     string                     `json:"name"`
	Settings map[string]json.RawMessage `json:"settings"`
}

// installedOf refuses an extension that is not installed, so nothing is saved for a name made up, and answers its manifest and the open project a project's extension is in.
func installedOf(workspace *app.Workspace, userDataDir, source, name string) (extension.Manifest, string, error) {
	project, dir, err := installedDirOf(workspace, userDataDir, source, name)
	if err != nil {
		return extension.Manifest{}, "", err
	}
	manifest, err := extension.Read(dir, name)
	return manifest, project, err
}

func installedDirOf(workspace *app.Workspace, userDataDir, source, name string) (string, string, error) {
	if source == extension.BuiltinSource {
		dir, err := extension.BuiltinDir(workspace.BuiltinExtensionsDir, name)
		return "", dir, err
	}
	if source != extension.ProjectSource {
		dir, err := extension.Dir(userDataDir, "", source, name)
		return "", dir, err
	}
	open := workspace.Store.Config().OpenProjectName()
	if open == nil {
		return "", "", apperr.NotFoundf("No project is open, so there is no project extension named %s.", name)
	}
	projectDir, err := workspace.ProjectDir()
	if err != nil {
		return "", "", err
	}
	dir, err := extension.Dir(userDataDir, projectDir, source, name)
	return *open, dir, err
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
	mux.HandleFunc("GET /api/extensions/settings", answer(func(request *http.Request) (extensionSettingsView, error) {
		source, name := request.URL.Query().Get("source"), request.URL.Query().Get("name")
		manifest, project, err := installedOf(workspace, userDataDir, source, name)
		if err != nil {
			return extensionSettingsView{}, err
		}
		settings, err := extension.ReadSettings(userDataDir, source, project, manifest)
		return extensionSettingsView{Settings: settings}, err
	}))
	mux.HandleFunc("PUT /api/extensions/settings", withBody(func(body extensionSettingsWrite) (done, error) {
		manifest, project, err := installedOf(workspace, userDataDir, body.Source, body.Name)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, extension.WriteSettings(userDataDir, body.Source, project, manifest, body.Settings)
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
	// Last-Modified counts whole seconds, so a page saved twice in one second would be answered as unchanged; the tag holds the time to the nanosecond.
	writer.Header().Set("ETag", fmt.Sprintf(`"%x-%x"`, info.ModTime().UnixNano(), info.Size()))
	http.ServeContent(writer, request, info.Name(), info.ModTime(), file)
}
