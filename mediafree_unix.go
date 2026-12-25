//go:build linux || darwin

package main

import "syscall"

// freeSpace is how many bytes can still be written on the disk that has
// the folder dir, false if that can't be told.
func freeSpace(dir string) (int64, bool) {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return 0, false
	}
	return int64(st.Bavail) * int64(st.Bsize), true
}
