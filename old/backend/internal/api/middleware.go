package api

import (
	"net"
	"net/http"
	"net/url"
	"slices"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/watch"
)

// refreshingWatches has the watcher catch up with whatever a request changed before its answer goes out.
func refreshingWatches(events *watch.Hub, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		next.ServeHTTP(writer, request)
		if request.Method != http.MethodGet {
			events.Refresh()
		}
	})
}

// A page whose name was pointed at 127.0.0.1 after it loaded reaches this server under its own name, and same-origin rules then let it read every answer and open a shell.
func onlyLoopback(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		hostname := request.Host
		if host, _, err := net.SplitHostPort(request.Host); err == nil {
			hostname = host
		}
		if hostname != "localhost" && !isLoopbackIP(hostname) {
			write(writer, http.StatusForbidden, map[string]string{"error": "This server answers only to localhost."})
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func isLoopbackIP(hostname string) bool {
	ip := net.ParseIP(hostname)
	return ip != nil && ip.IsLoopback()
}

// An <img> sends no Origin, yet another site's page can still learn from one whether an image exists and how large it is, so it must come from this site or name a brood page as its referrer.
func fromBroodPage(request *http.Request, webOrigins []string) bool {
	if request.Header.Get("Sec-Fetch-Site") != "cross-site" {
		return true
	}
	referrer, err := url.Parse(request.Referer())
	return err == nil && slices.Contains(webOrigins, referrer.Scheme+"://"+referrer.Host)
}

// A browser sends a POST as text/plain from any page without asking first, so withholding the CORS headers hides the answer but the route still runs. An agent sends no Origin.
func onlyKnownOrigins(webOrigins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		origin := request.Header.Get("Origin")
		if origin != "" && !slices.Contains(webOrigins, origin) {
			write(writer, http.StatusForbidden, map[string]string{"error": "This page cannot reach brood."})
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func allowOrigins(webOrigins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		origin := request.Header.Get("Origin")
		if origin != "" && slices.Contains(webOrigins, origin) {
			writer.Header().Set("Access-Control-Allow-Origin", origin)
			writer.Header().Set("Vary", "Origin")
			if request.Method == http.MethodOptions {
				writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
				writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				writer.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(writer, request)
	})
}

// onlyTerminalAgents lets in the shells brood launched, each by the token it was born with and only onto its own project; no browser page gets in, since a page always sends an Origin and an agent never does.
func onlyTerminalAgents(workspace *app.Workspace, broker *a2a.Broker, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Origin") != "" {
			write(writer, http.StatusForbidden, map[string]string{"error": "A page cannot reach brood's tools."})
			return
		}
		card, known := broker.Card(request.PathValue("token"))
		if !known || card.Project != request.PathValue("project") {
			write(writer, http.StatusNotFound, map[string]string{"error": "There are no tools here."})
			return
		}
		if _, err := workspace.ProjectDirOf(request.PathValue("project")); err != nil {
			writeFailure(writer, err)
			return
		}
		next.ServeHTTP(writer, request)
	})
}
