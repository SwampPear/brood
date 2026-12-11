// Package process reads the processes running on the machine: their tree, what they run, where they work, and which holds a terminal.
package process

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

type Process struct {
	Pid    int
	Parent int
	Group  int
	Args   []string
}

// Runs is whether a process runs program, which a launcher may run as its first argument, as node does, or hand to a binary of its own named for it, as muse does with muse-bin-<version>.
func (one Process) Runs(program string) bool {
	for _, word := range one.Args[:min(len(one.Args), 2)] {
		if name := filepath.Base(word); name == program || strings.HasPrefix(name, program+"-") {
			return true
		}
	}
	return false
}

// List is every process running, as ps lists it.
func List() ([]Process, error) {
	listed, err := exec.Command("ps", "-axo", "pid=,ppid=,pgid=,args=").Output()
	if err != nil {
		return nil, fmt.Errorf("ps could not list processes: %w", err)
	}
	return Parse(string(listed)), nil
}

// Parse reads ps's pid, ppid, pgid and args columns, passing over a line that is not a process.
func Parse(listed string) []Process {
	found := []Process{}
	for line := range strings.SplitSeq(listed, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		pid, pidErr := strconv.Atoi(fields[0])
		parent, parentErr := strconv.Atoi(fields[1])
		group, groupErr := strconv.Atoi(fields[2])
		if pidErr == nil && parentErr == nil && groupErr == nil {
			found = append(found, Process{Pid: pid, Parent: parent, Group: group, Args: fields[3:]})
		}
	}
	return found
}

// Descendants is the roots and every process under them.
func Descendants(roots []int, all []Process) []int {
	children := map[int][]int{}
	for _, one := range all {
		children[one.Parent] = append(children[one.Parent], one.Pid)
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

// WorkingFolders is the folder each of pids is working in. Finding none is an error, so a caller never takes an empty answer for processes working nowhere.
func WorkingFolders(pids []int) ([]string, error) {
	ids := make([]string, len(pids))
	for index, pid := range pids {
		ids[index] = strconv.Itoa(pid)
	}
	// lsof exits 1 when a process it was asked about has gone, and still lists the rest.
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
		return nil, errors.New("lsof found no working folder for any of the processes")
	}
	return folders, nil
}

// Foreground is the process group that holds the terminal, 0 when it cannot be asked. SyscallConn, not Fd, so the terminal is not put into blocking mode under a read waiting on it.
func Foreground(terminal *os.File) int {
	conn, err := terminal.SyscallConn()
	if err != nil {
		return 0
	}
	var front int32
	var errno syscall.Errno
	if conn.Control(func(fd uintptr) {
		_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCGPGRP, uintptr(unsafe.Pointer(&front)))
	}) != nil || errno != 0 {
		return 0
	}
	return int(front)
}

// RunningInGroup is whether a process in group runs program, false when processes cannot be listed.
func RunningInGroup(group int, program string) bool {
	all, err := List()
	if err != nil {
		return false
	}
	for _, candidate := range all {
		if candidate.Group == group && candidate.Runs(program) {
			return true
		}
	}
	return false
}
