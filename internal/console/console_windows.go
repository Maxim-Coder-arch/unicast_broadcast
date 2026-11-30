//go:build windows

package console

import "syscall"

const utf8CodePage = 65001

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	setConsoleOutputCP = kernel32.NewProc("SetConsoleOutputCP")
)

func Setup() {
	setConsoleOutputCP.Call(utf8CodePage)
}
