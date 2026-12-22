//go:build linux || darwin || freebsd

package main

import (
	"os"
	"syscall"
	"unsafe"
)

// winsize is the terminal's size, as TIOCGWINSZ gives it.
type winsize struct{ rows, cols, x, y uint16 }

// windowSize is f's terminal size; false if f is no terminal.
func windowSize(f *os.File) (winsize, bool) {
	var ws winsize
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	return ws, errno == 0
}

// isTerminal reports whether f is a terminal: a character device with a
// window size, which /dev/null hasn't.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	_, ok := windowSize(f)
	return ok
}

// terminalCols is how many columns f's terminal has, 0 if unknown.
func terminalCols(f *os.File) int {
	ws, ok := windowSize(f)
	if !ok {
		return 0
	}
	return int(ws.cols)
}
