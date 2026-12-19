//go:build unix

package main

import (
	"fmt"
	"os"
	"syscall"
)

func inheritSlimOwner(name string, parent os.FileInfo) error {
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
