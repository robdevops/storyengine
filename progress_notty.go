//go:build !(linux || darwin || freebsd)

package main

import "os"

// isTerminal reports whether f is a character device, as a terminal is.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// terminalCols is 0, unknown: the bar is drawn for defaultCols.
func terminalCols(*os.File) int { return 0 }
