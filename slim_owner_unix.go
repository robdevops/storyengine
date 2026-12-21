//go:build unix

package main

import (
	"fmt"
	"os"
	"syscall"
)

// slimEUID is the user the process runs as; a test may change it.
var slimEUID = os.Geteuid

// inheritSlimOwner gives a new file of slim's the owner and group of
// the folder it is in, as root only: no other user may give a file
// away, so another's file is left as it is made.
func inheritSlimOwner(name string, parent os.FileInfo) error {
	if slimEUID() != 0 {
		return nil
	}
	info, err := os.Stat(name)
	if err != nil {
		return err
	}
	want := parent.Sys().(*syscall.Stat_t)
	got := info.Sys().(*syscall.Stat_t)
	if want.Uid == got.Uid && want.Gid == got.Gid {
		return nil
	}
	if err := os.Chown(name, int(want.Uid), int(want.Gid)); err != nil {
		return fmt.Errorf("can't inherit destination directory ownership: %w", err)
	}
	return nil
}
