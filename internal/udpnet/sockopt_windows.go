//go:build windows

package udpnet

import "syscall"

func setSockoptInt(fd uintptr, level, option, value int) error {
	return syscall.SetsockoptInt(syscall.Handle(fd), level, option, value)
}
