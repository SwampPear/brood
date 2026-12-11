package files_test

import (
	. "github.com/SwampPear/brood/backend/internal/files"

	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func skipNothing(string) bool { return false }

func TestReadPutsFoldersFirstAndShowsDotNamesButGitsFolderAndFindersFile(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "notes", "empty"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".agents"), 0o755)
	os.WriteFile(filepath.Join(dir, ".agents", "review.md"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, ".env"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, ".DS_Store"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "a.md"), nil, 0o644)
	entries, err := ReadTree(dir, skipNothing)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(entries)
	want := `[{"kind":"dir","path":".agents","name":".agents","children":[{"kind":"file","path":".agents/review.md","name":"review.md"}]},{"kind":"dir","path":"notes","name":"notes","children":[{"kind":"dir","path":"notes/empty","name":"empty","children":[]}]},{"kind":"file","path":".env","name":".env"},{"kind":"file","path":"a.md","name":"a.md"}]`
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

func TestTextIsWrittenWithItsFoldersAndReadBack(t *testing.T) {
	dir := t.TempDir()
	if err := WriteText(dir, "notes/deep/a.md", "# a\n"); err != nil {
		t.Fatal(err)
	}
	text, err := ReadText(dir, "notes/deep/a.md")
	if err != nil || text != "# a\n" {
		t.Errorf("got %q, %v", text, err)
	}
	if WriteText(dir, "notes", "x") == nil {
		t.Error("a folder was written over")
	}
	if _, err := ReadText(dir, "notes"); err == nil {
		t.Error("a folder was read as text")
	}
	if _, err := ReadText(dir, "missing.md"); err == nil {
		t.Error("a missing file was read")
	}
	for _, path := range []string{"../out.md", "/abs.md", ""} {
		if WriteText(dir, path, "x") == nil {
			t.Errorf("%q was written", path)
		}
		if _, err := ReadText(dir, path); err == nil {
			t.Errorf("%q was read", path)
		}
	}
}

func TestSearchFindsLinesWithoutCaseAndStopsAtTheLimit(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "notes"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	os.WriteFile(filepath.Join(dir, "notes", "a.md"), []byte("first\nthe Sync plan\nsync again\n"), 0o644)
	os.WriteFile(filepath.Join(dir, ".git", "hidden.md"), []byte("sync\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "blob.bin"), []byte("sync\x00"), 0o644)

	found, err := SearchTree(dir, "SYNC", 10, skipNothing)
	if err != nil {
		t.Fatal(err)
	}
	want := []Match{{Path: "notes/a.md", Line: 2, Text: "the Sync plan"}, {Path: "notes/a.md", Line: 3, Text: "sync again"}}
	if len(found) != 2 || found[0] != want[0] || found[1] != want[1] {
		t.Errorf("got %+v", found)
	}
	if limited, _ := SearchTree(dir, "sync", 1, skipNothing); len(limited) != 1 {
		t.Errorf("got %+v", limited)
	}
}

func TestFilesReadAndWriteAsText(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "notes"), 0o755)
	os.WriteFile(filepath.Join(dir, "notes", "a.md"), []byte("# A\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "logo.png"), []byte{0xff, 0xfe, 0x00}, 0o644)

	if err := WriteFile(dir, "notes/a.md", "# B\n"); err != nil {
		t.Fatal(err)
	}
	if text, err := ReadFile(dir, "notes/a.md"); err != nil || text != "# B\n" {
		t.Errorf("got %q, %v", text, err)
	}
	if info, _ := os.Stat(filepath.Join(dir, "notes", "a.md")); info.Mode().Perm() != 0o600 {
		t.Errorf("mode became %v", info.Mode().Perm())
	}
	for _, path := range []string{"notes", "logo.png", "gone.md", "../out.md"} {
		if _, err := ReadFile(dir, path); err == nil {
			t.Errorf("%q was read", path)
		}
	}
	for _, path := range []string{"notes", "gone.md", "../out.md"} {
		if WriteFile(dir, path, "x") == nil {
			t.Errorf("%q was written", path)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "gone.md")); err == nil {
		t.Error("a write made a file that was not there")
	}
}

func TestReadFileRefusesAFileTooLargeToOpen(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "big.log"), make([]byte, MaxTextBytes+1), 0o644)
	if _, err := ReadFile(dir, "big.log"); err == nil {
		t.Error("a file over the limit was read")
	}
}

func TestWriteFileLeavesNoSavingFileBehind(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.md"), []byte("old"), 0o640)
	if err := WriteFile(dir, "a.md", "new"); err != nil {
		t.Fatal(err)
	}
	names, _ := os.ReadDir(dir)
	if len(names) != 1 {
		t.Errorf("left %v", names)
	}
	if info, _ := os.Stat(filepath.Join(dir, "a.md")); info.Mode().Perm() != 0o640 {
		t.Errorf("mode became %v", info.Mode().Perm())
	}
}

func TestReadTreeLeavesOutTheFoldersItIsTold(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "src", "build"), 0o755)
	os.WriteFile(filepath.Join(dir, "src", "build", "out.js"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "src", "main.md"), nil, 0o644)
	asked := []string{}
	entries, err := ReadTree(dir, func(folder string) bool {
		asked = append(asked, folder)
		return folder == "src/build"
	})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(entries)
	want := `[{"kind":"dir","path":"src","name":"src","children":[{"kind":"file","path":"src/main.md","name":"main.md"}]}]`
	if string(body) != want || len(asked) != 2 {
		t.Errorf("got %s, asked about %v", body, asked)
	}
}

func TestImagesAreReadWithTheirTypeAndNothingElseIs(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "images", "folder.png"), 0o755)
	os.WriteFile(filepath.Join(dir, "images", "plot.PNG"), []byte{0x89, 0x50}, 0o644)
	os.WriteFile(filepath.Join(dir, "diagram.svg"), []byte("<svg/>"), 0o644)
	os.WriteFile(filepath.Join(dir, "notes.md"), []byte("# A\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "huge.png"), make([]byte, MaxImageBytes+1), 0o644)

	if content, mimeType, err := ReadImage(dir, "images/plot.PNG"); err != nil || mimeType != "image/png" || string(content) != "\x89\x50" {
		t.Errorf("got %q %q %v", content, mimeType, err)
	}
	if _, mimeType, err := ReadImage(dir, "diagram.svg"); err != nil || mimeType != "image/svg+xml" {
		t.Errorf("got %q %v", mimeType, err)
	}
	for _, path := range []string{"notes.md", "images/folder.png", "gone.png", "../out.png", "huge.png"} {
		if _, _, err := ReadImage(dir, path); err == nil {
			t.Errorf("%q was read as an image", path)
		}
	}
}
