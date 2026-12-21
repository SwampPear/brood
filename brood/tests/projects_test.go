package tests

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/state"
)

// Returns a folder of the test's own, by the path the disk itself gives it.
func ownFolder(t *testing.T) string {
	t.Helper()
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return folder
}

// Makes a project named so in the folder, with a note and a site repo, and returns its folder.
func makeProject(t *testing.T, folder, name string) string {
	t.Helper()
	project := filepath.Join(folder, name)
	if err := os.MkdirAll(filepath.Join(project, ".repos", "site"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "notes.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	return project
}

// Returns the JSON of a body with these fields.
func jsonOf(t *testing.T, fields map[string]string) string {
	t.Helper()
	body, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// Sends the route the JSON body, and returns the status code and the projects brood answered with. A refusal must say why.
func sendProjects(t *testing.T, method, url, body string) (int, app.Projects) {
	t.Helper()
	code, answer := send(t, method, url, body)
	var projects app.Projects
	if code == http.StatusOK {
		if err := json.Unmarshal([]byte(answer), &projects); err != nil {
			t.Fatalf("%s %s answered %s, which is not projects", method, url, answer)
		}
		return code, projects
	}
	var refusal struct{ Error string }
	if err := json.Unmarshal([]byte(answer), &refusal); err != nil || refusal.Error == "" {
		t.Fatalf("%s %s answered %d %s, which does not say why", method, url, code, answer)
	}
	return code, projects
}

// Opens the project in the folder, which must work.
func openProject(t *testing.T, api, folder string) app.Projects {
	t.Helper()
	code, projects := sendProjects(t, http.MethodPut, api+"/api/projects/open", jsonOf(t, map[string]string{"folder": folder}))
	if code != http.StatusOK {
		t.Fatalf("opening %s answered %d, want 200", folder, code)
	}
	return projects
}

// Runs git in the folder, which must work.
func git(t *testing.T, folder string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = folder
	command.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if said, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s failed: %v\n%s", arguments, folder, err, said)
	}
}

// Checks brood starts with no project, as an empty list and not null.
func TestThereAreNoProjectsAtFirst(t *testing.T) {
	code, answer := send(t, http.MethodGet, startAPI(t, t.TempDir())+"/api/projects", "")
	if want := `{"open":null,"projects":[]}` + "\n"; code != http.StatusOK || answer != want {
		t.Fatalf("the projects are %d %s, want %s", code, answer, want)
	}
}

// Checks an opened project is listed first, once, is the open one, and is saved.
func TestAProjectOpenedIsListedFirstOnceAndSaved(t *testing.T) {
	data, folder := t.TempDir(), ownFolder(t)
	api := startAPI(t, data)
	handbook, notes := makeProject(t, folder, "handbook"), makeProject(t, folder, "notes")
	openProject(t, api, handbook)
	openProject(t, api, notes)
	projects := openProject(t, api, handbook+"/")
	want := []app.Project{{Name: "handbook", Folder: handbook}, {Name: "notes", Folder: notes}}
	if *projects.Open != handbook || len(projects.Projects) != 2 || projects.Projects[0] != want[0] || projects.Projects[1] != want[1] {
		t.Fatalf("the projects are %+v, want handbook open and first, then notes", projects)
	}
	if saved := openState(t, data).Config(); *saved.OpenProject != handbook || len(saved.ProjectFolders) != 2 {
		t.Fatalf("the saved config is %+v, want handbook open of two", saved)
	}
	if _, listed := sendProjects(t, http.MethodGet, api+"/api/projects", ""); *listed.Open != handbook {
		t.Fatalf("the projects listed are %+v, want handbook open", listed)
	}
}

// Checks a folder that is not a project, or not written as an absolute path, is refused and opens nothing.
func TestAFolderThatIsNotAProjectIsNotOpened(t *testing.T) {
	api := startAPI(t, t.TempDir())
	for _, folder := range []string{t.TempDir(), "handbook", filepath.Join(t.TempDir(), "gone")} {
		if code, _ := sendProjects(t, http.MethodPut, api+"/api/projects/open", jsonOf(t, map[string]string{"folder": folder})); code != http.StatusBadRequest {
			t.Fatalf("opening %s answered %d, want 400", folder, code)
		}
	}
	if _, projects := sendProjects(t, http.MethodGet, api+"/api/projects", ""); projects.Open != nil || len(projects.Projects) != 0 {
		t.Fatalf("the projects are %+v, want none", projects)
	}
}

// Checks a project is made as a folder with its .repos, under its name trimmed, and opened.
func TestAProjectIsMadeInAFolderAndOpened(t *testing.T) {
	api, parent := startAPI(t, t.TempDir()), ownFolder(t)
	code, projects := sendProjects(t, http.MethodPost, api+"/api/projects", jsonOf(t, map[string]string{"name": " handbook ", "parent": parent}))
	handbook := filepath.Join(parent, "handbook")
	if code != http.StatusOK || projects.Open == nil || *projects.Open != handbook || projects.Projects[0].Name != "handbook" {
		t.Fatalf("making handbook answered %d %+v, want it open at %s", code, projects, handbook)
	}
	if info, err := os.Stat(filepath.Join(handbook, ".repos")); err != nil || !info.IsDir() {
		t.Fatalf("handbook has no .repos folder: %v", err)
	}
}

// Checks a project that cannot be made is refused, leaves no folder behind, and leaves nothing open.
func TestAProjectThatCannotBeMadeIsRefused(t *testing.T) {
	api, parent := startAPI(t, t.TempDir()), ownFolder(t)
	makeProject(t, parent, "taken")
	for _, refused := range []struct {
		name, parent string
		code         int
	}{
		{"taken", parent, http.StatusConflict},
		{"a/b", parent, http.StatusBadRequest},
		{" ", parent, http.StatusBadRequest},
		{".hidden", parent, http.StatusBadRequest},
		{"handbook", "projects", http.StatusBadRequest},
		{"handbook", filepath.Join(parent, "gone"), http.StatusNotFound},
	} {
		body := jsonOf(t, map[string]string{"name": refused.name, "parent": refused.parent})
		if code, _ := sendProjects(t, http.MethodPost, api+"/api/projects", body); code != refused.code {
			t.Fatalf("making %s answered %d, want %d", body, code, refused.code)
		}
	}
	if found, _ := os.ReadDir(parent); len(found) != 1 {
		t.Fatalf("the parent holds %d folders, want taken alone", len(found))
	}
	if _, projects := sendProjects(t, http.MethodGet, api+"/api/projects", ""); projects.Open != nil {
		t.Fatalf("%s is open, want nothing", *projects.Open)
	}
}

// Checks a renamed project keeps its place, stays open, moves its folder, and takes what the config keeps of its repos.
func TestAProjectRenamedKeepsItsPlaceStaysOpenAndItsFolderMoves(t *testing.T) {
	data, folder := t.TempDir(), ownFolder(t)
	handbook, diary := makeProject(t, folder, "handbook"), makeProject(t, folder, "diary")
	writeConfig(t, data, `{"openWorktrees": {"`+handbook+`#site": ["main"], "`+diary+`#site": ["main"]}, "repos": {"`+handbook+`#site": {"defaultBranch": "main"}}}`)
	api := startAPI(t, data)
	openProject(t, api, diary)
	openProject(t, api, handbook)

	code, projects := sendProjects(t, http.MethodPut, api+"/api/projects/rename", jsonOf(t, map[string]string{"folder": handbook, "name": " manual "}))
	manual := filepath.Join(folder, "manual")
	if code != http.StatusOK || *projects.Open != manual || projects.Projects[0].Name != "manual" || projects.Projects[1].Name != "diary" {
		t.Fatalf("renaming answered %d %+v, want manual open and first, then diary", code, projects)
	}
	if _, err := os.Stat(filepath.Join(manual, "notes.md")); err != nil {
		t.Fatalf("manual does not hold the notes: %v", err)
	}
	if _, err := os.Stat(handbook); !os.IsNotExist(err) {
		t.Fatalf("handbook is still there: %v", err)
	}
	saved := openState(t, data).Config()
	if len(saved.OpenWorktrees) != 2 || saved.OpenWorktrees[state.RepoKey(manual, "site")] == nil || saved.OpenWorktrees[state.RepoKey(diary, "site")] == nil {
		t.Fatalf("the open worktrees are %+v, want manual's and diary's", saved.OpenWorktrees)
	}
	if len(saved.Repos) != 1 || saved.Repos[state.RepoKey(manual, "site")].DefaultBranch != "main" {
		t.Fatalf("the repos are %+v, want manual's alone", saved.Repos)
	}
}

// Checks git still finds a renamed project's worktree from its repo, and the repo from the worktree.
func TestAProjectRenamedKeepsItsWorktrees(t *testing.T) {
	api, folder := startAPI(t, t.TempDir()), ownFolder(t)
	handbook := makeProject(t, folder, "handbook")
	site := filepath.Join(handbook, ".repos", "site")
	git(t, site, "init", "--quiet")
	git(t, site, "commit", "--quiet", "--allow-empty", "-m", "start")
	git(t, site, "worktree", "add", "--quiet", "-b", "feat", filepath.Join(handbook, ".brood", "worktrees", "site", "feat"))
	openProject(t, api, handbook)

	if code, _ := sendProjects(t, http.MethodPut, api+"/api/projects/rename", jsonOf(t, map[string]string{"folder": handbook, "name": "manual"})); code != http.StatusOK {
		t.Fatalf("renaming answered %d, want 200", code)
	}
	manual := filepath.Join(folder, "manual")
	git(t, filepath.Join(manual, ".brood", "worktrees", "site", "feat"), "status")
	git(t, filepath.Join(manual, ".repos", "site"), "worktree", "remove", "feat")
}

// Checks a rename to a taken or bad name, or of a project brood has not opened, changes nothing.
func TestARefusedRenameOfAProjectChangesNothing(t *testing.T) {
	api, folder := startAPI(t, t.TempDir()), ownFolder(t)
	handbook := makeProject(t, folder, "handbook")
	makeProject(t, folder, "diary")
	openProject(t, api, handbook)
	for _, refused := range []struct {
		folder, name string
		code         int
	}{
		{handbook, "diary", http.StatusConflict},
		{handbook, "a/b", http.StatusBadRequest},
		{handbook, "  ", http.StatusBadRequest},
		{"/nowhere/else", "x", http.StatusNotFound},
	} {
		body := jsonOf(t, map[string]string{"folder": refused.folder, "name": refused.name})
		if code, _ := sendProjects(t, http.MethodPut, api+"/api/projects/rename", body); code != refused.code {
			t.Fatalf("renaming with %s answered %d, want %d", body, code, refused.code)
		}
	}
	_, projects := sendProjects(t, http.MethodGet, api+"/api/projects", "")
	if _, err := os.Stat(filepath.Join(handbook, "notes.md")); err != nil || *projects.Open != handbook {
		t.Fatalf("the projects are %+v and handbook's notes %v, want handbook open where it was", projects, err)
	}
}

// Checks deleting the open project takes its folder, forgets its repos, and opens the next that still opens.
func TestDeletingTheOpenProjectTakesItsFolderAndOpensTheNext(t *testing.T) {
	data, folder := t.TempDir(), ownFolder(t)
	handbook, diary, gone := makeProject(t, folder, "handbook"), makeProject(t, folder, "diary"), makeProject(t, folder, "gone")
	writeConfig(t, data, `{"repos": {"`+handbook+`#site": {"defaultBranch": "main"}}}`)
	api := startAPI(t, data)
	openProject(t, api, diary)
	openProject(t, api, gone)
	openProject(t, api, handbook)
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}

	code, projects := sendProjects(t, http.MethodDelete, api+"/api/projects", jsonOf(t, map[string]string{"folder": handbook}))
	if code != http.StatusOK || projects.Open == nil || *projects.Open != diary || len(projects.Projects) != 2 {
		t.Fatalf("deleting handbook answered %d %+v, want diary open of two", code, projects)
	}
	if _, err := os.Stat(handbook); !os.IsNotExist(err) {
		t.Fatalf("handbook is still there: %v", err)
	}
	if saved := openState(t, data).Config(); len(saved.Repos) != 0 {
		t.Fatalf("the repos are %+v, want none", saved.Repos)
	}
}

// Checks a project whose folder is gone, or is no longer a project, is forgotten with its folder left alone, and one brood has not opened is refused.
func TestAProjectAlreadyGoneIsOnlyForgotten(t *testing.T) {
	api, folder := startAPI(t, t.TempDir()), ownFolder(t)
	handbook, diary := makeProject(t, folder, "handbook"), makeProject(t, folder, "diary")
	openProject(t, api, handbook)
	openProject(t, api, diary)
	if err := os.RemoveAll(filepath.Join(handbook, ".repos")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(diary); err != nil {
		t.Fatal(err)
	}

	if code, _ := sendProjects(t, http.MethodDelete, api+"/api/projects", `{"folder": "/nowhere"}`); code != http.StatusNotFound {
		t.Fatalf("deleting a project never opened answered %d, want 404", code)
	}
	for _, project := range []string{handbook, diary} {
		if code, _ := sendProjects(t, http.MethodDelete, api+"/api/projects", jsonOf(t, map[string]string{"folder": project})); code != http.StatusOK {
			t.Fatalf("deleting %s answered %d, want 200", project, code)
		}
	}
	_, projects := sendProjects(t, http.MethodGet, api+"/api/projects", "")
	if _, err := os.Stat(filepath.Join(handbook, "notes.md")); err != nil || projects.Open != nil || len(projects.Projects) != 0 {
		t.Fatalf("the projects are %+v and handbook's notes %v, want none listed and the notes kept", projects, err)
	}
}
