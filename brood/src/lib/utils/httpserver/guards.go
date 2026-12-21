package httpserver

import (
	"errors"
	"net"
	"net/http"
	"slices"
	"strings"
)

// Refuses a request whose Host is not this computer. A page whose own name was pointed at 127.0.0.1 after it loaded would otherwise read every answer.
func OnlyThisComputer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isThisComputer(r.Host) {
			refuse(w, http.StatusForbidden, errors.New("brood answers only to localhost"))
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Refuses a page on an origin not listed. CORS alone only hides the answer: the route would still run. A request with no origin is answered unless its browser says it is cross-site, so curl and an agent get through.
func OnlyKnownPages(origins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// a page says its origin, and an <img> says only that it is cross-site
		known := r.Header.Get("Sec-Fetch-Site") != "cross-site"
		if origin, named := r.Header["Origin"]; named {
			known = slices.Contains(origins, origin[0])
		}

		if !known {
			refuse(w, http.StatusForbidden, errors.New("this page cannot reach brood"))
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Lets a page on a listed origin read the answers, and answers the question its browser asks before a request.
func CORS(origins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// answer a request with no listed origin as it is
		w.Header().Add("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if !slices.Contains(origins, origin) {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)

		// answer the browser's question
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Reports whether a Host header names this computer: localhost or a loopback address, with or without a port.
func isThisComputer(host string) bool {
	// drop the port
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")

	address := net.ParseIP(host)

	return host == "localhost" || (address != nil && address.IsLoopback())
}
