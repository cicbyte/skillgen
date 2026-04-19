//go:build !windows

package ui

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

type winsize struct {
	Col uint16
	Row uint16
}

func getTerminalWidth() (int, error) {
	ws := &winsize{}
	fd := int(os.Stdin.Fd())
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(ws)))
	if err != 0 {
		return 0, fmt.Errorf("ioctl failed")
	}
	return int(ws.Col), nil
}
