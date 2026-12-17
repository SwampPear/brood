package api_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnImageInARepoIsServedAsItselfAndNothingInItRuns(t *testing.T) {
	c, local, _ := handbookWithRepo(t)
	os.WriteFile(filepath.Join(local, "diagram.svg"), []byte("<svg><script>alert(1)</script></svg>"), 0o644)

	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, httptest.NewRequest("GET", "http://127.0.0.1:4242/api/doc/image?project=handbook&root=repo:api&path=diagram.svg", nil))
	headers := recorder.Header()
	if recorder.Code != http.StatusOK || headers.Get("Content-Type") != "image/svg+xml" || recorder.Body.String() != "<svg><script>alert(1)</script></svg>" {
		t.Fatalf("got %d %v %q", recorder.Code, headers, recorder.Body.String())
	}
	if !strings.Contains(headers.Get("Content-Security-Policy"), "sandbox") || headers.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("an image should be served sandboxed: %v", headers)
	}

	fromSite := func(site, referrer string) int {
		request := httptest.NewRequest("GET", "http://127.0.0.1:4242/api/doc/image?project=handbook&root=repo:api&path=diagram.svg", nil)
		request.Header.Set("Sec-Fetch-Site", site)
		request.Header.Set("Referer", referrer)
		recorder := httptest.NewRecorder()
		c.handler.ServeHTTP(recorder, request)
		return recorder.Code
	}
	if code := fromSite("cross-site", "https://elsewhere.test/page"); code != http.StatusForbidden {
		t.Errorf("another site loaded an image: %d", code)
	}
	if code := fromSite("cross-site", "http://site.test/"); code != http.StatusOK {
		t.Errorf("brood's own page could not load an image: %d", code)
	}
	if code := fromSite("same-site", ""); code != http.StatusOK {
		t.Errorf("a same-site page could not load an image: %d", code)
	}

	c.refused("GET", "/api/doc/image?project=handbook&root=repo:api&path=README.md", "", http.StatusBadRequest)
	c.refused("GET", "/api/doc/image?project=handbook&root=repo:api&path=gone.png", "", http.StatusNotFound)
	c.refused("GET", "/api/doc/image?project=handbook&root=repo:api&path=../out.png", "", http.StatusBadRequest)
}
