package tree_test

import (
	. "github.com/SwampPear/brood/backend/internal/tree"

	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReadPutsFoldersFirstAndHidesDotNames(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "notes", "empty"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	os.WriteFile(filepath.Join(dir, "a.md"), nil, 0o644)
	entries, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(entries)
	want := `[{"kind":"dir","path":"notes","name":"notes","children":[{"kind":"dir","path":"notes/empty","name":"empty","children":[]}]},{"kind":"file","path":"a.md","name":"a.md"}]`
	if string(body) != want {
		t.Errorf("got %s", body)
	}
}

func TestChangesStayInsideTheFolder(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{"../out.md", "/abs.md", "a/../../out.md", ""} {
		if Create(dir, path, File) == nil {
			t.Errorf("%q was allowed", path)
		}
	}
	if Move(dir, "a", "a/b") == nil {
		t.Error("a folder moved into itself")
	}
}
