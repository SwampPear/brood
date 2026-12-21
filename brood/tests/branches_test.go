package tests

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SwampPear/brood/brood/src/lib/project"
	"github.com/SwampPear/brood/brood/src/lib/state"
)

// Makes the folder a repository on main, with a readme in its one commit.
func makeRepository(t *testing.T, folder string) {
	t.Helper()
	git(t, folder, "init", "--quiet", "--initial-branch=main")
	writeFiles(t, folder, "readme.md")
	git(t, folder, "add", "readme.md")
	git(t, folder, "commit", "--quiet", "--message", "start")
}

// Starts a fresh API with a handbook project open whose site repo is a repository, and returns its address, the folder of its data, the project's folder and the site's.
func startAPIWithRepository(t *testing.T) (string, string, string, string) {
	t.Helper()
	data := t.TempDir()
	api := startAPI(t, data)
	handbook := makeProject(t, ownFolder(t), "handbook")
	site := filepath.Join(handbook, ".repos", "site")
	makeRepository(t, site)
	openProject(t, api, handbook)
	return api, data, handbook, site
}

// Sends a route that checks a branch out these fields, and returns the status code and the root brood answered with. A refusal must say why.
func checkOut(t *testing.T, url string, fields map[string]string) (int, string) {
	t.Helper()
	code, answer := send(t, http.MethodPost, url, jsonOf(t, fields))
	var said struct{ Root, Error string }
	if err := json.Unmarshal([]byte(answer), &said); err != nil || (code == http.StatusOK) != (said.Root != "") || (code != http.StatusOK && said.Error == "") {
		t.Fatalf("%s with %v answered %d %s, which is neither a root nor a reason", url, fields, code, answer)
	}
	return code, said.Root
}

// Cuts a new branch of the site, and returns the status code and its root.
func cutBranch(t *testing.T, api, handbook, name string) (int, string) {
	t.Helper()
	return checkOut(t, api+"/api/branches", map[string]string{"project": handbook, "repo": "site", "name": name})
}

// Opens a branch of the site, and returns the status code and its root.
func openBranch(t *testing.T, api, handbook, branch string) (int, string) {
	t.Helper()
	return checkOut(t, api+"/api/worktrees", map[string]string{"project": handbook, "repo": "site", "branch": branch})
}

// Removes the worktree that is the root, and returns the status code and the reason brood gave when it refused.
func removeWorktree(t *testing.T, api, handbook, root string) (int, string) {
	t.Helper()
	query := "?" + url.Values{"project": {handbook}, "root": {root}}.Encode()
	code, answer := send(t, http.MethodDelete, api+"/api/worktrees"+query, "")
	var said struct{ Error string }
	if code == http.StatusNoContent && answer == "" {
		return code, ""
	}
	if err := json.Unmarshal([]byte(answer), &said); err != nil || code < 400 || said.Error == "" {
		t.Fatalf("removing %s answered %d %s, which is neither nothing nor a reason", root, code, answer)
	}
	return code, said.Error
}

// Asks for a repo's branches, and returns the status code and the branches.
func readBranches(t *testing.T, api, handbook, repo string) (int, []project.Branch) {
	t.Helper()
	query := "?" + url.Values{"project": {handbook}, "repo": {repo}}.Encode()
	code, answer := send(t, http.MethodGet, api+"/api/branches"+query, "")
	var branches []project.Branch
	if code == http.StatusOK {
		if err := json.Unmarshal([]byte(answer), &branches); err != nil {
			t.Fatalf("the branches answered %s, which is not branches", answer)
		}
	}
	return code, branches
}

// Returns each of the site's branches as its name and where it is checked out.
func branchesOf(t *testing.T, api, handbook string) []string {
	t.Helper()
	code, branches := readBranches(t, api, handbook, "site")
	if code != http.StatusOK {
		t.Fatalf("the branches answered %d, want 200", code)
	}
	said := []string{}
	for _, branch := range branches {
		at := "nowhere"
		if branch.Root != nil {
			at = *branch.Root
		}
		said = append(said, branch.Name+" at "+at)
	}
	return said
}

// Saves the branch the site's new branches are cut from, as the app does, in the config of the brood whose data is in the folder.
func chooseDefaultBranch(t *testing.T, data, handbook, branch string) {
	t.Helper()
	file := filepath.Join(data, state.ConfigFileName)
	var config map[string]any
	if err := json.Unmarshal([]byte(textOf(t, file)), &config); err != nil {
		t.Fatal(err)
	}
	config["repos"] = map[string]any{state.RepoKey(handbook, "site"): map[string]string{"defaultBranch": branch}}
	saved, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, saved, 0o644); err != nil {
		t.Fatal(err)
	}
}

// Checks a new branch is cut into a folder of its own, each slash in its name a dash.
func TestABranchIsCutIntoAFolderOfItsOwnWithEachSlashADash(t *testing.T) {
	api, _, handbook, _ := startAPIWithRepository(t)
	if code, root := cutBranch(t, api, handbook, "feat/login"); code != http.StatusOK || root != "repo:site:feat-login" {
		t.Fatalf("cutting feat/login answered %d %q, want 200 repo:site:feat-login", code, root)
	}
	folder := filepath.Join(handbook, ".brood", "worktrees", "site", "feat-login")
	if branch := gitSays(t, folder, "branch", "--show-current"); branch != "feat/login" {
		t.Fatalf("the worktree is on %q, want feat/login", branch)
	}
	if text := textOf(t, filepath.Join(folder, "readme.md")); text != "x" {
		t.Fatalf("the worktree's readme is %q, want the repo's", text)
	}
}

// Checks a new branch is cut from the repo's chosen default branch, or else from the one origin leads with, and tracks neither.
func TestABranchIsCutFromTheChosenDefaultElseFromTheOneOriginLeadsWith(t *testing.T) {
	api, data, handbook, site := startAPIWithRepository(t)
	origin := ownFolder(t)
	makeRepository(t, origin)
	git(t, origin, "checkout", "--quiet", "-b", "trunk")
	writeFiles(t, origin, "trunk.md")
	git(t, origin, "add", ".")
	git(t, origin, "commit", "--quiet", "--message", "trunk")
	git(t, site, "remote", "add", "origin", origin)
	git(t, site, "fetch", "--quiet", "origin")
	git(t, site, "remote", "set-head", "origin", "trunk")

	if code, _ := cutBranch(t, api, handbook, "from-trunk"); code != http.StatusOK {
		t.Fatalf("cutting from-trunk answered %d, want 200", code)
	}
	chooseDefaultBranch(t, data, handbook, "main")
	if code, _ := cutBranch(t, api, handbook, "from-main"); code != http.StatusOK {
		t.Fatalf("cutting from-main answered %d, want 200", code)
	}
	worktrees := filepath.Join(handbook, ".brood", "worktrees", "site")
	if _, err := os.Stat(filepath.Join(worktrees, "from-trunk", "trunk.md")); err != nil {
		t.Fatalf("from-trunk was not cut from origin's trunk: %v", err)
	}
	if _, err := os.Stat(filepath.Join(worktrees, "from-main", "trunk.md")); !os.IsNotExist(err) {
		t.Fatalf("from-main was not cut from main: %v", err)
	}
	if upstream := gitSays(t, site, "for-each-ref", "--format=%(upstream)", "refs/heads/from-trunk"); upstream != "" {
		t.Fatalf("from-trunk tracks %q, want nothing", upstream)
	}
	chooseDefaultBranch(t, data, handbook, "gone")
	if code, _ := cutBranch(t, api, handbook, "another"); code != http.StatusBadRequest {
		t.Fatalf("cutting from a branch that is gone answered %d, want 400", code)
	}
}

// Checks a taken branch, a taken folder and a name git does not take are refused, and leave the branches as they were.
func TestATakenBranchATakenFolderAndABadNameAreRefused(t *testing.T) {
	api, _, handbook, _ := startAPIWithRepository(t)
	if code, _ := cutBranch(t, api, handbook, "feat/login"); code != http.StatusOK {
		t.Fatalf("cutting feat/login answered %d, want 200", code)
	}
	for _, taken := range []string{"feat/login", "feat-login"} {
		if code, _ := cutBranch(t, api, handbook, taken); code != http.StatusConflict {
			t.Fatalf("cutting %s again answered %d, want 409", taken, code)
		}
	}
	for _, bad := range []string{"", "-d", "--force", "bad..name", "a b", "@{-1}", "a:b"} {
		if code, _ := cutBranch(t, api, handbook, bad); code != http.StatusBadRequest {
			t.Fatalf("cutting %q answered %d, want 400", bad, code)
		}
		if code, _ := openBranch(t, api, handbook, bad); code != http.StatusBadRequest {
			t.Fatalf("opening %q answered %d, want 400", bad, code)
		}
	}
	if said, want := branchesOf(t, api, handbook), []string{"main at repo:site", "feat/login at repo:site:feat-login"}; !reflect.DeepEqual(said, want) {
		t.Fatalf("the branches are %v, want %v", said, want)
	}
}

// Checks a repo that is a plain folder has no branches, and none is cut in it.
func TestAPlainFolderHasNothingToBranch(t *testing.T) {
	api, handbook := startAPIWithProject(t)
	if code, _ := readBranches(t, api, handbook, "site"); code != http.StatusBadRequest {
		t.Fatalf("a plain folder's branches answered %d, want 400", code)
	}
	if code, _ := cutBranch(t, api, handbook, "draft"); code != http.StatusBadRequest {
		t.Fatalf("cutting a branch in a plain folder answered %d, want 400", code)
	}
	if code, _ := readBranches(t, api, handbook, "nowhere"); code != http.StatusNotFound {
		t.Fatalf("the branches of a repo that is not there answered %d, want 404", code)
	}
}

// Checks branches are read and cut only in a project brood has opened.
func TestBranchesAreOnlyOfAProjectBroodHasOpened(t *testing.T) {
	api, _, _, _ := startAPIWithRepository(t)
	unopened := makeProject(t, ownFolder(t), "notes")
	makeRepository(t, filepath.Join(unopened, ".repos", "site"))
	if code, _ := readBranches(t, api, unopened, "site"); code != http.StatusNotFound {
		t.Fatalf("the branches of an unopened project answered %d, want 404", code)
	}
	if code, _ := cutBranch(t, api, unopened, "draft"); code != http.StatusNotFound {
		t.Fatalf("cutting a branch in an unopened project answered %d, want 404", code)
	}
	if code, _ := openBranch(t, api, unopened, "main"); code != http.StatusNotFound {
		t.Fatalf("opening a branch in an unopened project answered %d, want 404", code)
	}
	if code, _ := removeWorktree(t, api, unopened, "repo:site:draft"); code != http.StatusNotFound {
		t.Fatalf("removing a worktree in an unopened project answered %d, want 404", code)
	}
}

// Checks opening a branch answers the checkout it has, or makes one, and a branch that is nowhere is not found.
func TestOpeningABranchAnswersItsCheckoutOrMakesOne(t *testing.T) {
	api, _, handbook, site := startAPIWithRepository(t)
	git(t, site, "branch", "idle")
	for _, one := range [][]string{{"main", "repo:site"}, {"idle", "repo:site:idle"}, {"idle", "repo:site:idle"}} {
		if code, root := openBranch(t, api, handbook, one[0]); code != http.StatusOK || root != one[1] {
			t.Fatalf("opening %s answered %d %q, want 200 %s", one[0], code, root, one[1])
		}
	}
	if code, _ := openBranch(t, api, handbook, "nowhere"); code != http.StatusNotFound {
		t.Fatalf("opening a branch that is nowhere answered %d, want 404", code)
	}
}

// Checks a branch whose worktree was deleted by hand is left out, and opened again in the same folder.
func TestABranchWhoseFolderWasDeletedByHandIsOpenedAgain(t *testing.T) {
	api, _, handbook, _ := startAPIWithRepository(t)
	cutBranch(t, api, handbook, "feature")
	folder := filepath.Join(handbook, ".brood", "worktrees", "site", "feature")
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	if said, want := branchesOf(t, api, handbook), []string{"main at repo:site", "feature at nowhere"}; !reflect.DeepEqual(said, want) {
		t.Fatalf("the branches are %v, want %v", said, want)
	}
	if code, root := openBranch(t, api, handbook, "feature"); code != http.StatusOK || root != "repo:site:feature" {
		t.Fatalf("opening feature again answered %d %q, want 200 repo:site:feature", code, root)
	}
	if _, err := os.Stat(filepath.Join(folder, "readme.md")); err != nil {
		t.Fatalf("the worktree was not made again: %v", err)
	}
}

// Checks a branch only origin has is fetched, and its worktree tracks origin's.
func TestABranchOnlyOnOriginIsFetchedAndTracked(t *testing.T) {
	api, _, handbook, site := startAPIWithRepository(t)
	origin := ownFolder(t)
	makeRepository(t, origin)
	git(t, origin, "branch", "theirs")
	git(t, site, "remote", "add", "origin", origin)
	if code, root := openBranch(t, api, handbook, "theirs"); code != http.StatusOK || root != "repo:site:theirs" {
		t.Fatalf("opening theirs answered %d %q, want 200 repo:site:theirs", code, root)
	}
	folder := filepath.Join(handbook, ".brood", "worktrees", "site", "theirs")
	if upstream := gitSays(t, folder, "rev-parse", "--abbrev-ref", "@{upstream}"); upstream != "origin/theirs" {
		t.Fatalf("theirs tracks %q, want origin/theirs", upstream)
	}
}

// Checks the branches are the repo's own checkout, then its worktrees by name, then the local branches with none, each saying whether it is locked or outside the project.
func TestBranchesAreTheCheckoutsAndThenTheLocalBranchesWithNone(t *testing.T) {
	api, _, handbook, site := startAPIWithRepository(t)
	git(t, site, "branch", "idle")
	cutBranch(t, api, handbook, "feature")
	far := filepath.Join(ownFolder(t), "far")
	git(t, site, "worktree", "add", "--quiet", "-b", "far", far)
	git(t, site, "worktree", "lock", filepath.Join(handbook, ".brood", "worktrees", "site", "feature"))
	code, answer := send(t, http.MethodGet, api+"/api/branches?"+url.Values{"project": {handbook}, "repo": {"site"}}.Encode(), "")
	farRoot, _ := json.Marshal("repo:site:" + far)
	want := `[{"name":"main","root":"repo:site","detached":false,"locked":false,"outside":false},` +
		`{"name":"far","root":` + string(farRoot) + `,"detached":false,"locked":false,"outside":true},` +
		`{"name":"feature","root":"repo:site:feature","detached":false,"locked":true,"outside":false},` +
		`{"name":"idle","root":null,"detached":false,"locked":false,"outside":false}]` + "\n"
	if code != http.StatusOK || answer != want {
		t.Fatalf("the branches are %d %s, want %s", code, answer, want)
	}
}

// Checks a worktree on no branch is named for its folder.
func TestADetachedCheckoutIsNamedForItsFolder(t *testing.T) {
	api, _, handbook, site := startAPIWithRepository(t)
	git(t, site, "worktree", "add", "--quiet", "--detach", filepath.Join(handbook, ".brood", "worktrees", "site", "review"))
	_, branches := readBranches(t, api, handbook, "site")
	if len(branches) != 2 || branches[1].Name != "review" || *branches[1].Root != "repo:site:review" || !branches[1].Detached {
		t.Fatalf("the branches are %+v, want main and a detached review", branches)
	}
}

// Checks a worktree is a root of the project after its repo, labelled with its branch, and its files are read from it.
func TestAWorktreeIsARootAfterItsRepo(t *testing.T) {
	api, _, handbook, _ := startAPIWithRepository(t)
	cutBranch(t, api, handbook, "feat/login")
	said := [][]string{}
	for _, root := range readTree(t, api).Roots {
		branch := "none"
		if root.Branch != nil {
			branch = "on " + *root.Branch
		}
		said = append(said, []string{root.Root, root.Label, branch})
	}
	want := [][]string{{"project", "handbook", "none"}, {"repo:site", "site", "on main"}, {"repo:site:feat-login", "feat/login", "on feat/login"}}
	if !reflect.DeepEqual(said, want) {
		t.Fatalf("the roots are %v, want %v", said, want)
	}
	if code, text := readFile(t, api, "repo:site:feat-login", "readme.md"); code != http.StatusOK || text != "x" {
		t.Fatalf("the worktree's readme answered %d %q, want 200 x", code, text)
	}
	if code, _ := readFile(t, api, "repo:site:nowhere", "readme.md"); code != http.StatusNotFound {
		t.Fatalf("a file in a worktree that is not there answered %d, want 404", code)
	}
}

// Checks removing a worktree takes its folder and keeps its branch.
func TestRemovingAWorktreeTakesItsFolderAndKeepsItsBranch(t *testing.T) {
	api, _, handbook, _ := startAPIWithRepository(t)
	_, root := cutBranch(t, api, handbook, "feature")
	if code, why := removeWorktree(t, api, handbook, root); code != http.StatusNoContent {
		t.Fatalf("removing %s answered %d %s, want 204", root, code, why)
	}
	if _, err := os.Stat(filepath.Join(handbook, ".brood", "worktrees", "site", "feature")); !os.IsNotExist(err) {
		t.Fatalf("the worktree's folder is still there: %v", err)
	}
	if said, want := branchesOf(t, api, handbook), []string{"main at repo:site", "feature at nowhere"}; !reflect.DeepEqual(said, want) {
		t.Fatalf("the branches are %v, want %v", said, want)
	}
}

// Checks nothing but a worktree in the project is removed, and one with changes or a lock is refused in git's words.
func TestARepoItsNotesAChangedALockedAndAnOutsideWorktreeAreNotRemoved(t *testing.T) {
	api, _, handbook, site := startAPIWithRepository(t)
	for root, want := range map[string]int{"repo:site": http.StatusBadRequest, "project": http.StatusBadRequest, "repo:site:nowhere": http.StatusNotFound} {
		if code, _ := removeWorktree(t, api, handbook, root); code != want {
			t.Fatalf("removing %s answered %d, want %d", root, code, want)
		}
	}

	_, root := cutBranch(t, api, handbook, "feature")
	folder := filepath.Join(handbook, ".brood", "worktrees", "site", "feature")
	writeFiles(t, folder, "draft.md")
	if code, why := removeWorktree(t, api, handbook, root); code != http.StatusBadRequest || !strings.Contains(why, "untracked") {
		t.Fatalf("removing a worktree with a draft answered %d %s, want git's refusal", code, why)
	}
	if err := os.Remove(filepath.Join(folder, "draft.md")); err != nil {
		t.Fatal(err)
	}
	git(t, folder, "worktree", "lock", ".")
	if code, why := removeWorktree(t, api, handbook, root); code != http.StatusBadRequest || !strings.Contains(why, "locked") {
		t.Fatalf("removing a locked worktree answered %d %s, want git's refusal", code, why)
	}

	far := filepath.Join(ownFolder(t), "far")
	git(t, site, "worktree", "add", "--quiet", "-b", "far", far)
	if code, why := removeWorktree(t, api, handbook, "repo:site:"+far); code != http.StatusBadRequest || !strings.Contains(why, "made outside the project") {
		t.Fatalf("removing a worktree outside the project answered %d %s, want a refusal", code, why)
	}
	for _, kept := range []string{folder, far, site} {
		if _, err := os.Stat(kept); err != nil {
			t.Fatalf("%s was removed: %v", kept, err)
		}
	}
}

// Deletes a repo of the project, and returns the status code and what brood answered.
func deleteRepo(t *testing.T, api, handbook, repo string) (int, string) {
	t.Helper()
	return send(t, http.MethodDelete, api+"/api/repos?"+url.Values{"project": {handbook}, "repo": {repo}}.Encode(), "")
}

// Checks a repo is deleted with its worktrees and its settings, and nothing else of the project.
func TestDeletingARepoTakesItsWorktreesAndSettingsAndNothingElse(t *testing.T) {
	api, data, handbook, site := startAPIWithRepository(t)
	writeFiles(t, handbook, "notes.md", ".repos/other/main.go")
	chooseDefaultBranch(t, data, handbook, "main")
	cutBranch(t, api, handbook, "feature")
	writeFiles(t, filepath.Join(handbook, ".brood", "worktrees", "site", "feature"), "draft.md")
	if code, why := deleteRepo(t, api, handbook, "site"); code != http.StatusNoContent {
		t.Fatalf("deleting the repo answered %d %s, want 204", code, why)
	}
	for _, gone := range []string{site, filepath.Join(handbook, ".brood", "worktrees", "site")} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s is still there: %v", gone, err)
		}
	}
	for _, kept := range []string{"notes.md", ".repos/other/main.go"} {
		if _, err := os.Stat(filepath.Join(handbook, kept)); err != nil {
			t.Fatalf("%s went with the repo: %v", kept, err)
		}
	}
	if config := textOf(t, filepath.Join(data, state.ConfigFileName)); strings.Contains(config, state.RepoKey(handbook, "site")) {
		t.Fatalf("the config still keeps the repo: %s", config)
	}
}

// Checks only a repo of a project brood has opened is deleted, and that one with a worktree outside the project is refused.
func TestAnUnknownRepoAndOneWithAWorktreeOutsideAreNotDeleted(t *testing.T) {
	api, _, handbook, site := startAPIWithRepository(t)
	for _, repo := range []string{"", ".", "..", "nowhere", "../notes", "site/.git"} {
		if code, _ := deleteRepo(t, api, handbook, repo); code != http.StatusNotFound {
			t.Fatalf("deleting the repo %q answered %d, want 404", repo, code)
		}
	}
	if code, _ := deleteRepo(t, api, filepath.Dir(handbook), "site"); code != http.StatusNotFound {
		t.Fatalf("deleting a repo of an unknown project answered %d, want 404", code)
	}

	far := filepath.Join(ownFolder(t), "far")
	git(t, site, "worktree", "add", "--quiet", "-b", "far", far)
	if code, why := deleteRepo(t, api, handbook, "site"); code != http.StatusBadRequest || !strings.Contains(why, "outside the project") {
		t.Fatalf("deleting a repo with a worktree outside answered %d %s, want a refusal", code, why)
	}

	for _, kept := range []string{site, far} {
		if _, err := os.Stat(kept); err != nil {
			t.Fatalf("%s was deleted: %v", kept, err)
		}
	}
}
