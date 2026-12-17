package process_test

import (
	. "github.com/SwampPear/brood/backend/internal/utils/process"

	"slices"
	"testing"
)

func TestPsLinesAreReadAsProcessesAndAMalformedLineIsPassedOver(t *testing.T) {
	listed := "    1     0     1 /sbin/launchd\n  412     1   412 /usr/local/bin/node /usr/local/bin/claude --yolo\nnot a process\n  413   412\n"
	found := Parse(listed)
	if len(found) != 2 {
		t.Fatalf("got %d processes, want 2: %+v", len(found), found)
	}
	if found[1].Pid != 412 || found[1].Parent != 1 || found[1].Group != 412 || !slices.Equal(found[1].Args, []string{"/usr/local/bin/node", "/usr/local/bin/claude", "--yolo"}) {
		t.Errorf("got %+v", found[1])
	}
}

func TestDescendantsAreEveryProcessUnderTheRootsAndNoOther(t *testing.T) {
	all := []Process{{Pid: 10, Parent: 1}, {Pid: 11, Parent: 10}, {Pid: 12, Parent: 11}, {Pid: 20, Parent: 1}, {Pid: 21, Parent: 20}}
	got := Descendants([]int{10}, all)
	slices.Sort(got)
	if !slices.Equal(got, []int{10, 11, 12}) {
		t.Errorf("got %v", got)
	}
}

func TestAProcessRunsAProgramItsLauncherRunsOrItsOwnBinaryNamedForIt(t *testing.T) {
	cases := []struct {
		line    string
		program string
		want    bool
	}{
		{"/opt/bin/claude --yolo", "claude", true},
		{"/usr/local/bin/node /opt/bin/claude", "claude", true},
		{"/opt/muse/muse-bin-1.2.3 --yolo", "muse", true},
		{"/bin/zsh -l", "claude", false},
		{"/usr/local/bin/node /tmp/x.js claude", "claude", false},
		{"/opt/bin/claudette", "claude", false},
	}
	for _, each := range cases {
		one := Parse("1 1 1 " + each.line)[0]
		if got := one.Runs(each.program); got != each.want {
			t.Errorf("%q runs %s: got %v, want %v", each.line, each.program, got, each.want)
		}
	}
}
