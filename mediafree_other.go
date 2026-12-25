//go:build !linux && !darwin

package main

// freeSpace can't be told here.
func freeSpace(string) (int64, bool) { return 0, false }
