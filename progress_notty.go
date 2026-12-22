//go:build !(linux || darwin || freebsd)

package main

import "os"

// isTerminal is false on these systems, so no bar is drawn: NUL is a
// character device on Windows, and conhost shows ANSI escapes as text.
// The output is then exactly the headless output.
func isTerminal(*os.File) bool { return false }

// terminalCols is 0, unknown.
func terminalCols(*os.File) int { return 0 }
