//go:build unix

package terminal

import (
	"syscall"
	"unsafe"
)

// foreground is the process group that holds the terminal, 0 when it cannot be asked. SyscallConn, not Fd, so the pty is not put into blocking mode under the reads pump is waiting on.
func (one *shell) foreground() int {
	conn, err := one.pty.SyscallConn()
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
