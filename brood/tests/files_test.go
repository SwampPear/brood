package tests

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Returns the query that names a file in a root.
func placeOf(root, path string) string {
	return "?" + url.Values{"root": {root}, "path": {path}}.Encode()
}

// Asks for a file's text, and returns the status code and the text. A refusal must say why.
func readFile(t *testing.T, api, root, path string) (int, string) {
	t.Helper()
	code, answer := send(t, http.MethodGet, api+"/api/files"+placeOf(root, path), "")
	var said struct {
		Text  *string
		Error string
	}
	if err := json.Unmarshal([]byte(answer), &said); err != nil || (code == http.StatusOK) != (said.Text != nil) || (code != http.StatusOK && said.Error == "") {
		t.Fatalf("reading %s answered %d %s, which is neither a text nor a reason", path, code, answer)
	}
	if said.Text == nil {
		return code, ""
	}
	return code, *said.Text
}

// Sends a route that changes files these fields, and returns the status code. A change answers with nothing, and a refusal must say why.
func changeFiles(t *testing.T, method, url string, fields map[string]string) int {
	t.Helper()
	code, answer := send(t, method, url, jsonOf(t, fields))
	var said struct{ Error string }
	if code == http.StatusNoContent && answer == "" {
		return code
	}
	if err := json.Unmarshal([]byte(answer), &said); err != nil || code < 400 || said.Error == "" {
		t.Fatalf("%s %s with %v answered %d %s, which is neither nothing nor a reason", method, url, fields, code, answer)
	}
	return code
}

// Returns the name of everything in the folder.
func namesIn(t *testing.T, folder string) []string {
	t.Helper()
	found, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, item := range found {
		names = append(names, item.Name())
	}
	return names
}

// Checks a file's text is read from the notes and from a repo, each by its root.
func TestAFileIsReadFromItsRoot(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	if err := os.WriteFile(filepath.Join(handbook, ".repos", "site", "index.md"), []byte("# site\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, text := readFile(t, api, "project", "notes.md"); code != http.StatusOK || text != "x" {
		t.Fatalf("the note read as %d %q, want 200 x", code, text)
	}
	if code, text := readFile(t, api, "repo:site", "index.md"); code != http.StatusOK || text != "# site\n" {
		t.Fatalf("the repo's file read as %d %q, want 200 and its text", code, text)
	}
}

// Checks a file that cannot be opened as text is refused: one not there, a folder, one too large, and one that is not UTF-8.
func TestAFileThatIsNotTextIsRefused(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeFiles(t, handbook, "guides/")
	if err := os.WriteFile(filepath.Join(handbook, "large.md"), make([]byte, 2*1024*1024+1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(handbook, "photo.bin"), []byte{0xff, 0xfe}, 0o644); err != nil {
		t.Fatal(err)
	}
	refused := map[string]int{"gone.md": http.StatusNotFound, "guides": http.StatusBadRequest, "large.md": http.StatusBadRequest, "photo.bin": http.StatusBadRequest}
	for path, want := range refused {
		if code, _ := readFile(t, api, "project", path); code != want {
			t.Fatalf("reading %s answered %d, want %d", path, code, want)
		}
	}
}

// Checks a file is found only in a root of the open project.
func TestAFileIsFoundOnlyInARootOfTheOpenProject(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeFiles(t, handbook, ".repos/.hidden/a.md")
	for _, root := range []string{"", "notes", "repo:", "repo:api", "repo:.hidden", "repo:site:main"} {
		if code, _ := readFile(t, api, root, "a.md"); code != http.StatusNotFound {
			t.Fatalf("reading from the root %q answered %d, want 404", root, code)
		}
	}
	if code, _ := readFile(t, startAPI(t, t.TempDir()), "project", "notes.md"); code != http.StatusBadRequest {
		t.Fatalf("reading with no project open answered %d, want 400", code)
	}
}

// Checks a save replaces a file's text, keeps who may read it, and leaves nothing else in its folder.
func TestASaveReplacesAFilesText(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	note := filepath.Join(handbook, "notes.md")
	if err := os.Chmod(note, 0o600); err != nil {
		t.Fatal(err)
	}
	if code := changeFiles(t, http.MethodPut, api+"/api/files", map[string]string{"root": "project", "path": "notes.md", "text": "# notes\n"}); code != http.StatusNoContent {
		t.Fatalf("saving answered %d, want 204", code)
	}
	if text := textOf(t, note); text != "# notes\n" {
		t.Fatalf("the note is %q, want the text saved", text)
	}
	if info, err := os.Stat(note); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the note's mode is %v (%v), want the 0600 it had", info.Mode().Perm(), err)
	}
	if names := strings.Join(namesIn(t, handbook), " "); names != ".repos notes.md" {
		t.Fatalf("the project holds %s, want .repos and notes.md alone", names)
	}
}

// Checks a save makes no file, and takes no text too large to open again.
func TestASaveThatCannotBeMadeIsRefused(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	if code := changeFiles(t, http.MethodPut, api+"/api/files", map[string]string{"root": "project", "path": "gone.md", "text": "y"}); code != http.StatusNotFound {
		t.Fatalf("saving a file that is not there answered %d, want 404", code)
	}
	large := strings.Repeat("y", 2*1024*1024+1)
	if code := changeFiles(t, http.MethodPut, api+"/api/files", map[string]string{"root": "project", "path": "notes.md", "text": large}); code != http.StatusBadRequest {
		t.Fatalf("saving too large a text answered %d, want 400", code)
	}
	if names := strings.Join(namesIn(t, handbook), " "); names != ".repos notes.md" || textOf(t, filepath.Join(handbook, "notes.md")) != "x" {
		t.Fatalf("the project holds %s, want .repos and notes.md as it was", names)
	}
}

// Checks a new file is made with the folders it goes in, and one already there is kept as it is.
func TestANewFileIsMadeAndNeverWrittenOverAnother(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	if code := changeFiles(t, http.MethodPost, api+"/api/files", map[string]string{"root": "project", "path": "guides/setup/mac.md", "text": "# mac\n"}); code != http.StatusNoContent {
		t.Fatalf("making a file answered %d, want 204", code)
	}
	if text := textOf(t, filepath.Join(handbook, "guides", "setup", "mac.md")); text != "# mac\n" {
		t.Fatalf("the new file is %q, want its text", text)
	}
	if code := changeFiles(t, http.MethodPost, api+"/api/files", map[string]string{"root": "project", "path": "notes.md", "text": "y"}); code != http.StatusConflict {
		t.Fatalf("making a file where one is answered %d, want 409", code)
	}
	if text := textOf(t, filepath.Join(handbook, "notes.md")); text != "x" {
		t.Fatalf("the note is %q, want it as it was", text)
	}
}

// Checks a new folder is made with the folders it goes in, and a name taken is refused.
func TestANewFolderIsMade(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	if code := changeFiles(t, http.MethodPost, api+"/api/folders", map[string]string{"root": "repo:site", "path": "docs/guides"}); code != http.StatusNoContent {
		t.Fatalf("making a folder answered %d, want 204", code)
	}
	if info, err := os.Stat(filepath.Join(handbook, ".repos", "site", "docs", "guides")); err != nil || !info.IsDir() {
		t.Fatalf("the folder was not made: %v", err)
	}
	for _, taken := range []string{"docs/guides", "notes.md"} {
		root := map[string]string{"docs/guides": "repo:site", "notes.md": "project"}[taken]
		if code := changeFiles(t, http.MethodPost, api+"/api/folders", map[string]string{"root": root, "path": taken}); code != http.StatusConflict {
			t.Fatalf("making a folder at %s answered %d, want 409", taken, code)
		}
	}
}

// Checks a file is moved within its root, into folders made for it, and to its own name in another case.
func TestAFileIsMovedWithinItsRoot(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	moves := [][2]string{{"notes.md", "archive/2026/notes.md"}, {"archive/2026/notes.md", "archive/2026/Notes.md"}}
	for _, move := range moves {
		if code := changeFiles(t, http.MethodPut, api+"/api/files/move", map[string]string{"root": "project", "from": move[0], "to": move[1]}); code != http.StatusNoContent {
			t.Fatalf("moving %s to %s answered %d, want 204", move[0], move[1], code)
		}
	}
	if names := strings.Join(namesIn(t, filepath.Join(handbook, "archive", "2026")), " "); names != "Notes.md" {
		t.Fatalf("the folder holds %s, want Notes.md alone", names)
	}
	if text := textOf(t, filepath.Join(handbook, "archive", "2026", "Notes.md")); text != "x" {
		t.Fatalf("the moved note is %q, want x", text)
	}
}

// Checks a folder is renamed with what it holds.
func TestAFolderIsMovedWithWhatItHolds(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeFiles(t, handbook, "guides/setup.md")
	if code := changeFiles(t, http.MethodPut, api+"/api/files/move", map[string]string{"root": "project", "from": "guides", "to": "manuals"}); code != http.StatusNoContent {
		t.Fatalf("moving a folder answered %d, want 204", code)
	}
	if text := textOf(t, filepath.Join(handbook, "manuals", "setup.md")); text != "x" {
		t.Fatalf("the moved folder's note is %q, want x", text)
	}
	if names := strings.Join(namesIn(t, handbook), " "); names != ".repos manuals notes.md" {
		t.Fatalf("the project holds %s, want the folder under its new name alone", names)
	}
}

// Checks a move is refused onto another file, of a file that is not there, and of a folder into itself or of the root.
func TestAMoveThatCannotBeMadeIsRefused(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeFiles(t, handbook, "other.md", "guides/")
	refused := []struct {
		from, to string
		code     int
	}{
		{"notes.md", "other.md", http.StatusConflict},
		{"notes.md", "guides", http.StatusConflict},
		{"gone.md", "new.md", http.StatusNotFound},
		{"guides", "notes.md", http.StatusConflict},
		{"guides", "guides/deep/guides", http.StatusBadRequest},
		{".", "manuals", http.StatusBadRequest},
	}
	for _, one := range refused {
		if code := changeFiles(t, http.MethodPut, api+"/api/files/move", map[string]string{"root": "project", "from": one.from, "to": one.to}); code != one.code {
			t.Fatalf("moving %s to %s answered %d, want %d", one.from, one.to, code, one.code)
		}
	}
	if names := strings.Join(namesIn(t, handbook), " "); names != ".repos guides notes.md other.md" {
		t.Fatalf("the project holds %s, want what it held", names)
	}
}

// Checks a file is deleted, and a link is deleted without what it leads to.
func TestAFileIsDeletedAndALinkWithoutItsFile(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeFiles(t, handbook, "kept.md")
	if err := os.Symlink("kept.md", filepath.Join(handbook, "link.md")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"notes.md", "link.md"} {
		if code, _ := send(t, http.MethodDelete, api+"/api/files"+placeOf("project", path), ""); code != http.StatusNoContent {
			t.Fatalf("deleting %s answered %d, want 204", path, code)
		}
	}
	if code, _ := send(t, http.MethodDelete, api+"/api/files"+placeOf("project", "notes.md"), ""); code != http.StatusNotFound {
		t.Fatalf("deleting a file that is gone answered %d, want 404", code)
	}
	if names := strings.Join(namesIn(t, handbook), " "); names != ".repos kept.md" {
		t.Fatalf("the project holds %s, want .repos and kept.md", names)
	}
}

// Checks no route reaches outside its root: by an absolute path, by .., or through a link.
func TestNoPathLeavesItsRoot(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	outside := ownFolder(t)
	writeFiles(t, outside, "secret.md")
	site := filepath.Join(handbook, ".repos", "site")
	writeFiles(t, site, "index.md")
	if err := os.Symlink(outside, filepath.Join(site, "out")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"", ".", "../../notes.md", filepath.Join(outside, "secret.md"), "out/secret.md"} {
		if code, _ := readFile(t, api, "repo:site", path); code != http.StatusBadRequest {
			t.Fatalf("reading %q answered %d, want 400", path, code)
		}
		if code, _ := send(t, http.MethodDelete, api+"/api/files"+placeOf("repo:site", path), ""); code != http.StatusBadRequest {
			t.Fatalf("deleting %q answered %d, want 400", path, code)
		}
		if code := changeFiles(t, http.MethodPut, api+"/api/files", map[string]string{"root": "repo:site", "path": path, "text": "y"}); code != http.StatusBadRequest {
			t.Fatalf("saving %q answered %d, want 400", path, code)
		}
	}
	for _, path := range []string{"", "../new.md", filepath.Join(outside, "new.md"), "out/new.md", "out/deep/new.md"} {
		if code := changeFiles(t, http.MethodPost, api+"/api/files", map[string]string{"root": "repo:site", "path": path, "text": "y"}); code != http.StatusBadRequest {
			t.Fatalf("making %q answered %d, want 400", path, code)
		}
		if code := changeFiles(t, http.MethodPost, api+"/api/folders", map[string]string{"root": "repo:site", "path": path}); code != http.StatusBadRequest {
			t.Fatalf("making the folder %q answered %d, want 400", path, code)
		}
		if code := changeFiles(t, http.MethodPut, api+"/api/files/move", map[string]string{"root": "repo:site", "from": "index.md", "to": path}); code != http.StatusBadRequest {
			t.Fatalf("moving to %q answered %d, want 400", path, code)
		}
	}
	if names := strings.Join(namesIn(t, outside), " "); names != "secret.md" || textOf(t, filepath.Join(outside, "secret.md")) != "x" {
		t.Fatalf("the folder outside holds %s, want secret.md as it was", names)
	}
	if names := strings.Join(namesIn(t, handbook), " "); names != ".repos notes.md" {
		t.Fatalf("the project holds %s, want what it held", names)
	}
}

// Checks an image is answered as its bytes, where a script in one cannot run, and a file that is no image is refused.
func TestAnImageIsAnsweredAsItsBytes(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	drawing := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`
	if err := os.WriteFile(filepath.Join(handbook, "Drawing.SVG"), []byte(drawing), 0o644); err != nil {
		t.Fatal(err)
	}
	response, err := http.Get(api + "/api/files/image" + placeOf("project", "Drawing.SVG"))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	bytes, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK || string(bytes) != drawing {
		t.Fatalf("the image answered %d %q (%v), want 200 and its bytes", response.StatusCode, bytes, err)
	}
	want := map[string]string{"Content-Type": "image/svg+xml", "Content-Security-Policy": "sandbox", "Cache-Control": "no-store"}
	for header, value := range want {
		if got := response.Header.Get(header); got != value {
			t.Fatalf("the image's %s is %q, want %q", header, got, value)
		}
	}
	refused := map[string]int{"notes.md": http.StatusBadRequest, "gone.png": http.StatusNotFound}
	for path, code := range refused {
		if got, _ := send(t, http.MethodGet, api+"/api/files/image"+placeOf("project", path), ""); got != code {
			t.Fatalf("the image %s answered %d, want %d", path, got, code)
		}
	}
}
