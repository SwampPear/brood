//go:build unix

package terminal

import (
	"syscall"
	"unsafe"
)

// agentInFront is whether something the shell started, the agent, holds the terminal rather than the shell itself, which leads its own process group. SyscallConn, not Fd, so the pty is not put into blocking mode under the reads pump is waiting on.
func (one *shell) agentInFront() bool {
	conn, err := one.pty.SyscallConn()
	if err != nil || one.cmd.Process == nil {
		return false
	}
	var front int32
	var errno syscall.Errno
	if conn.Control(func(fd uintptr) {
		_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCGPGRP, uintptr(unsafe.Pointer(&front)))
	}) != nil || errno != 0 {
		return false
	}
	return int(front) != one.cmd.Process.Pid
}
