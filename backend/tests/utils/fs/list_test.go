package fs_test

import (
	. "github.com/SwampPear/brood/backend/internal/utils/fs"

	"os"
	"path/filepath"
	"slices"
	"testing"
)

type run struct {
	Name  string   `json:"name"`
	Steps []string `json:"steps"`
}

const file = ".brood/runs.json"

func newLog() *CappedList[run] {
	return NewCappedList(file, 3, func(one run) run {
		one.Steps = slices.Clone(one.Steps)
		return one
	})
}

func namesOf(t *testing.T, log *CappedList[run], project string) []string {
	t.Helper()
	runs, err := log.Read(project)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, one := range runs {
		names = append(names, one.Name)
	}
	return names
}

func TestAProjectThatHasLoggedNothingHasNoRunsAndALogKeepsOnlyItsNewest(t *testing.T) {
	log, project := newLog(), t.TempDir()
	if names := namesOf(t, log, project); len(names) != 0 {
		t.Fatalf("got %v", names)
	}
	if err := log.Write(project, []run{{Name: "d"}, {Name: "c"}, {Name: "b"}, {Name: "a"}}); err != nil {
		t.Fatal(err)
	}
	if names := namesOf(t, log, project); !slices.Equal(names, []string{"d", "c", "b"}) {
		t.Errorf("held %v", names)
	}
	if names := namesOf(t, newLog(), project); !slices.Equal(names, []string{"d", "c", "b"}) {
		t.Errorf("on disk %v", names)
	}
}

func TestARunReadOrWrittenSharesNothingWithTheLog(t *testing.T) {
	log, project := newLog(), t.TempDir()
	written := []run{{Name: "a", Steps: []string{"pending"}}}
	if err := log.Write(project, written); err != nil {
		t.Fatal(err)
	}
	written[0].Name, written[0].Steps[0] = "changed", "changed"
	read, err := log.Read(project)
	if err != nil || read[0].Name != "a" || read[0].Steps[0] != "pending" {
		t.Fatalf("after changing what was written: %+v, %v", read, err)
	}
	read[0].Name, read[0].Steps[0] = "changed", "changed"
	if again, err := log.Read(project); err != nil || again[0].Name != "a" || again[0].Steps[0] != "pending" {
		t.Errorf("after changing what was read: %+v, %v", again, err)
	}
}

func TestAFileChangedOrRemovedElsewhereIsReadAgainAndOneThatIsNotALogIsRefused(t *testing.T) {
	log, project := newLog(), t.TempDir()
	if err := log.Write(project, []run{{Name: "a"}}); err != nil {
		t.Fatal(err)
	}
	onDisk := filepath.Join(project, file)
	if err := os.WriteFile(onDisk, []byte(`[{"name": "by hand"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if names := namesOf(t, log, project); !slices.Equal(names, []string{"by hand"}) {
		t.Errorf("changed: %v", names)
	}
	for _, unreadable := range []string{"", "{not json"} {
		if err := os.WriteFile(onDisk, []byte(unreadable), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := log.Read(project); err == nil {
			t.Errorf("a file holding %q was read", unreadable)
		}
	}
	if err := os.Remove(onDisk); err != nil {
		t.Fatal(err)
	}
	if names := namesOf(t, log, project); len(names) != 0 {
		t.Errorf("removed: %v", names)
	}
}
