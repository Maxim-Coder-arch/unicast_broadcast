//go:build !windows

package udpnet

import "syscall"

func setSockoptInt(fd uintptr, level, option, value int) error {
	return syscall.SetsockoptInt(int(fd), level, option, value)
}
