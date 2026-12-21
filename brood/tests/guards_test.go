package tests

import (
	"net/http"
	"strings"
	"testing"
)

// Sends a request with no body to a fresh API, with the Host when there is one and the headers, and returns the answer.
func request(t *testing.T, method, path, host string, headers map[string]string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, startAPI(t, t.TempDir())+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		request.Host = host
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return response
}

// Checks brood answers a request that names this computer and refuses one that names any other host.
func TestOnlyNamesOfThisComputerAreAnswered(t *testing.T) {
	for _, host := range []string{"127.0.0.1:4100", "localhost:4100", "localhost", "[::1]:4100", "[::1]"} {
		if response := request(t, http.MethodGet, "/api/status", host, nil); response.StatusCode != http.StatusOK {
			t.Fatalf("host %s was answered %s, want 200", host, response.Status)
		}
	}
	for _, host := range []string{"evil.example:4100", "127.0.0.1.evil.example", "localhost.evil.example", "192.168.1.5:4100", "brood"} {
		if response := request(t, http.MethodGet, "/api/status", host, nil); response.StatusCode != http.StatusForbidden {
			t.Fatalf("host %s was answered %s, want 403", host, response.Status)
		}
	}
}

// Checks a page on an origin not listed runs no route, nor does a cross-site request that names no origin.
func TestAPageElsewhereRunsNoRoute(t *testing.T) {
	for _, origin := range []string{"http://evil.example", "null", "http://127.0.0.1:3001"} {
		for _, method := range []string{http.MethodGet, http.MethodDelete, http.MethodOptions} {
			response := request(t, method, "/api/config", "", map[string]string{"Origin": origin, "Access-Control-Request-Method": "GET"})
			if response.StatusCode != http.StatusForbidden {
				t.Fatalf("%s from %s was answered %s, want 403", method, origin, response.Status)
			}
			if allowed := response.Header.Get("Access-Control-Allow-Origin"); allowed != "" {
				t.Fatalf("%s from %s was allowed as %q", method, origin, allowed)
			}
		}
	}
	if response := request(t, http.MethodGet, "/api/config", "", map[string]string{"Sec-Fetch-Site": "cross-site"}); response.StatusCode != http.StatusForbidden {
		t.Fatalf("a cross-site request with no origin was answered %s, want 403", response.Status)
	}
}

// Checks the site is answered, and so is a request that names no origin, as curl and an agent send.
func TestTheSiteAndAnAgentAreAnswered(t *testing.T) {
	for _, headers := range []map[string]string{
		{"Origin": site},
		{"Origin": site, "Sec-Fetch-Site": "cross-site"},
		{"Sec-Fetch-Site": "same-site"},
		{},
	} {
		if response := request(t, http.MethodGet, "/api/config", "", headers); response.StatusCode != http.StatusOK {
			t.Fatalf("a request with %v was answered %s, want 200", headers, response.Status)
		}
	}
}

// Checks the site's browser is told the site may read an answer and send a change.
func TestTheSiteMayReadAndChange(t *testing.T) {
	response := request(t, http.MethodGet, "/api/config", "", map[string]string{"Origin": site})
	if allowed := response.Header.Get("Access-Control-Allow-Origin"); allowed != site {
		t.Fatalf("the origin allowed is %q, want %q", allowed, site)
	}
	asked := request(t, http.MethodOptions, "/api/users", "", map[string]string{"Origin": site, "Access-Control-Request-Method": "DELETE", "Access-Control-Request-Headers": "content-type"})
	if asked.StatusCode != http.StatusNoContent {
		t.Fatalf("the browser's question was answered %s, want 204", asked.Status)
	}
	if allowed := asked.Header.Get("Access-Control-Allow-Origin"); allowed != site {
		t.Fatalf("the origin allowed is %q, want %q", allowed, site)
	}
	if methods := asked.Header.Get("Access-Control-Allow-Methods"); !strings.Contains(methods, "DELETE") {
		t.Fatalf("the methods allowed are %q, want DELETE among them", methods)
	}
	if headers := asked.Header.Get("Access-Control-Allow-Headers"); headers != "Content-Type" {
		t.Fatalf("the headers allowed are %q, want Content-Type", headers)
	}
}

// Checks brood serve lets in the pages on the origins it is given and no others.
func TestServeLetsInTheOriginsItIsGiven(t *testing.T) {
	port := freePort(t)
	status := func(origin string) int {
		request, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:"+port+"/api/status", nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Origin", origin)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return 0
		}
		defer response.Body.Close()
		return response.StatusCode
	}
	startBrood(t, func() bool { return status(site) != 0 }, "serve", "--port", port, "--data", t.TempDir(), "--origins", "http://localhost:3000, "+site)
	for origin, want := range map[string]int{site: http.StatusOK, "http://localhost:3000": http.StatusOK, "http://evil.example": http.StatusForbidden} {
		if got := status(origin); got != want {
			t.Fatalf("a page on %s was answered %d, want %d", origin, got, want)
		}
	}
}
