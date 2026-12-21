package tests

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/project"
)

// Writes each file in the folder, with the folders it is in. A path that ends in a slash is an empty folder.
func writeFiles(t *testing.T, folder string, paths ...string) {
	t.Helper()
	for _, path := range paths {
		place := filepath.Join(folder, filepath.FromSlash(path))
		if strings.HasSuffix(path, "/") {
			if err := os.MkdirAll(place, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(place), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(place, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Asks for the open project's tree, which must work.
func readTree(t *testing.T, api string) app.Tree {
	t.Helper()
	code, answer := send(t, http.MethodGet, api+"/api/tree", "")
	var tree app.Tree
	if err := json.Unmarshal([]byte(answer), &tree); err != nil || code != http.StatusOK {
		t.Fatalf("the tree answered %d %s", code, answer)
	}
	return tree
}

// Returns the root named so in the tree.
func rootOf(t *testing.T, tree app.Tree, name string) app.RootTree {
	t.Helper()
	for _, root := range tree.Roots {
		if root.Root == name {
			return root
		}
	}
	t.Fatalf("the tree has no root %s: %+v", name, tree.Roots)
	return app.RootTree{}
}

// Returns the path of every entry, each folder before what it holds.
func pathsOf(entries []project.Entry) []string {
	paths := []string{}
	for _, entry := range entries {
		paths = append(paths, entry.Path)
		paths = append(paths, pathsOf(entry.Children)...)
	}
	return paths
}

// Checks the tree has no roots while no project is open, as an empty list and not null.
func TestTheTreeIsEmptyWithNoProjectOpen(t *testing.T) {
	code, answer := send(t, http.MethodGet, startAPI(t, t.TempDir())+"/api/tree", "")
	if want := `{"project":null,"roots":[]}` + "\n"; code != http.StatusOK || answer != want {
		t.Fatalf("the tree is %d %s, want %s", code, answer, want)
	}
}

// Checks the roots are the notes, then each repo by name, each saying what its checkout is on.
func TestTheRootsAreTheNotesThenEachRepoWithItsBranch(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeFiles(t, handbook, ".repos/.hidden/", ".repos/stray.md")
	for _, repo := range []string{"api", "detached"} {
		if code, _ := createRepo(t, api, handbook, map[string]string{"name": repo, "git": "local"}); code != http.StatusOK {
			t.Fatalf("making %s answered %d, want 200", repo, code)
		}
	}
	git(t, filepath.Join(handbook, ".repos", "detached"), "checkout", "--quiet", "--detach")
	tree := readTree(t, api)
	said := [][]string{}
	for _, root := range tree.Roots {
		branch := "none"
		if root.Branch != nil {
			branch = "on " + *root.Branch
		}
		said = append(said, []string{root.Root, root.Label, branch})
	}
	want := [][]string{{"project", "handbook", "none"}, {"repo:api", "api", "on main"}, {"repo:detached", "detached", "on "}, {"repo:site", "site", "none"}}
	if *tree.Project != handbook || !reflect.DeepEqual(said, want) {
		t.Fatalf("the tree of %s has roots %v, want %v of %s", *tree.Project, said, want, handbook)
	}
}

// Checks the notes leave out the project's repos and context folder, at the top alone, and never git's folder or Finder's file.
func TestTheNotesLeaveOutTheReposAndTheContextFolder(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeFiles(t, handbook, ".brood/x", "sub/.repos/keep.md", ".git/HEAD", ".DS_Store", "sub/.DS_Store", ".env")
	want := []string{"sub", "sub/.repos", "sub/.repos/keep.md", ".env", "notes.md"}
	if paths := pathsOf(rootOf(t, readTree(t, api), "project").Entries); !reflect.DeepEqual(paths, want) {
		t.Fatalf("the notes are %v, want %v", paths, want)
	}
}

// Checks folders come first, then names without regard to case, and a link is a file that is not followed.
func TestFoldersComeFirstThenNamesWithoutRegardToCase(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	site := filepath.Join(handbook, ".repos", "site")
	writeFiles(t, site, "b.md", "A.md", "zeta/z.md", "alpha/a.md", "c.md")
	if err := os.Symlink(filepath.Join(site, "zeta"), filepath.Join(site, "link")); err != nil {
		t.Fatal(err)
	}
	entries := rootOf(t, readTree(t, api), "repo:site").Entries
	want := []string{"alpha", "alpha/a.md", "zeta", "zeta/z.md", "A.md", "b.md", "c.md", "link"}
	if paths := pathsOf(entries); !reflect.DeepEqual(paths, want) {
		t.Fatalf("the entries are %v, want %v", paths, want)
	}
	if link := entries[len(entries)-1]; link.Kind != project.KindFile {
		t.Fatalf("the link is a %s, want a file", link.Kind)
	}
}

// Checks a folder is sent with its entries, even when it has none, and a file with no list at all.
func TestAFolderHoldsItsEntriesAndAFileHoldsNone(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	writeFiles(t, handbook, "empty/")
	_, answer := send(t, http.MethodGet, api+"/api/tree", "")
	want := `"entries":[{"kind":"dir","path":"empty","name":"empty","children":[]},{"kind":"file","path":"notes.md","name":"notes.md"}]`
	if !strings.Contains(answer, want) {
		t.Fatalf("the tree is %s, want the notes as %s", answer, want)
	}
}

// Checks a repository's checkout leaves out what git ignores there, and shows what is committed all the same.
func TestARepositoryLeavesOutWhatGitIgnores(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	if code, _ := createRepo(t, api, handbook, map[string]string{"name": "api", "git": "local"}); code != http.StatusOK {
		t.Fatalf("making api answered %d, want 200", code)
	}
	repo := filepath.Join(handbook, ".repos", "api")
	writeFiles(t, repo, "node_modules/a/index.js", "build/out.log", "src/main.go", "src/a.log", "sub/secret.txt", "sub/shown.txt", "kept.log", "new/")
	for path, ignored := range map[string]string{".gitignore": "node_modules/\n*.log\n", "sub/.gitignore": "secret.txt\n"} {
		if err := os.WriteFile(filepath.Join(repo, path), []byte(ignored), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(t, repo, "add", "--force", "kept.log")
	want := []string{"new", "src", "src/main.go", "sub", "sub/.gitignore", "sub/shown.txt", ".gitignore", "kept.log", "README.md"}
	if paths := pathsOf(rootOf(t, readTree(t, api), "repo:api").Entries); !reflect.DeepEqual(paths, want) {
		t.Fatalf("the repository shows %v, want %v", paths, want)
	}
}

// Checks only a repository reads a .gitignore: the notes and a plain repo show every file.
func TestTheNotesAndAPlainRepoShowWhatAGitignoreNames(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	for _, folder := range []string{handbook, filepath.Join(handbook, ".repos", "site")} {
		writeFiles(t, folder, "a.log")
		if err := os.WriteFile(filepath.Join(folder, ".gitignore"), []byte("*.log\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tree := readTree(t, api)
	for root, want := range map[string][]string{"project": {".gitignore", "a.log", "notes.md"}, "repo:site": {".gitignore", "a.log"}} {
		if paths := pathsOf(rootOf(t, tree, root).Entries); !reflect.DeepEqual(paths, want) {
			t.Fatalf("%s shows %v, want %v", root, paths, want)
		}
	}
}

// Checks a tree with a folder that cannot be read is refused whole, with the reason.
func TestAFolderThatCannotBeReadFailsTheWholeTree(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	locked := filepath.Join(handbook, "locked")
	writeFiles(t, handbook, "locked/a.md")
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if _, err := os.ReadDir(locked); err == nil {
		t.Skip("this user reads a folder whatever its mode")
	}
	if code, answer := send(t, http.MethodGet, api+"/api/tree", ""); code == http.StatusOK || !strings.Contains(answer, `"error"`) {
		t.Fatalf("the tree answered %d %s, want a refusal that says why", code, answer)
	}
}
