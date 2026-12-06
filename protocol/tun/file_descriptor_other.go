//go:build !linux

package tun

import E "github.com/sagernet/sing/common/exceptions"

func dupFileDescriptor(fd int) (int, error) {
	return -1, E.New("`file_descriptor` is only supported on Linux")
}

func closeFileDescriptor(fd int) {
}
