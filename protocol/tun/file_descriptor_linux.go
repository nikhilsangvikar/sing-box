//go:build linux

package tun

import "golang.org/x/sys/unix"

// dupFileDescriptor returns a close-on-exec duplicate of an inherited tun descriptor. The tun
// interface takes ownership of the duplicate and closes it, while the inherited descriptor
// stays open, so a reload can open the interface again.
func dupFileDescriptor(fd int) (int, error) {
	return unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 0)
}

func closeFileDescriptor(fd int) {
	_ = unix.Close(fd)
}
