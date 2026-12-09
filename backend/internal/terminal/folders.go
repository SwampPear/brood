package terminal

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// WorkingFolders is the folder every process under a shell is working in: the shell's own and that of anything started from it, an agent included, wherever it has gone since. Job control gives a foreground program a process group of its own, so processes are found by descent rather than by group. Not being able to look is an error, never an empty answer, since an empty one lets a worktree be taken from under a terminal.
func (shells *Shells) WorkingFolders() ([]string, error) {
	shells.mutex.Lock()
	roots := []int{}
	for _, one := range shells.held {
		if one.cmd.Process != nil {
			roots = append(roots, one.cmd.Process.Pid)
		}
	}
	shells.mutex.Unlock()
	if len(roots) == 0 {
		return nil, nil
	}
	listed, err := exec.Command("ps", "-A", "-o", "pid=,ppid=").Output()
	if err != nil {
		return nil, fmt.Errorf("ps could not list processes: %w", err)
	}
	pids := descendants(roots, string(listed))
	ids := make([]string, len(pids))
	for index, pid := range pids {
		ids[index] = strconv.Itoa(pid)
	}
	// lsof exits 1 when a process it was asked about has gone, and still lists the rest; it listing none at all is a failure, since the shells themselves are running.
	found, err := exec.Command("lsof", "-a", "-d", "cwd", "-p", strings.Join(ids, ","), "-Fn").Output()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return nil, fmt.Errorf("lsof could not run: %w", err)
	}
	folders := []string{}
	for line := range strings.SplitSeq(string(found), "\n") {
		if folder, isName := strings.CutPrefix(line, "n"); isName {
			folders = append(folders, folder)
		}
	}
	if len(folders) == 0 {
		return nil, errors.New("lsof found no working folder for any terminal")
	}
	return folders, nil
}

// descendants is the roots and every process under them, from ps's pid and ppid columns.
func descendants(roots []int, listed string) []int {
	children := map[int][]int{}
	for line := range strings.SplitSeq(listed, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		pid, pidErr := strconv.Atoi(fields[0])
		parent, parentErr := strconv.Atoi(fields[1])
		if pidErr == nil && parentErr == nil {
			children[parent] = append(children[parent], pid)
		}
	}
	found := []int{}
	queue := append([]int{}, roots...)
	seen := map[int]bool{}
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		if seen[pid] {
			continue
		}
		seen[pid] = true
		found = append(found, pid)
		queue = append(queue, children[pid]...)
	}
	return found
}
