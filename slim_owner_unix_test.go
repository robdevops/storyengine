//go:build unix

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestSlimOwner: as root, a file slim makes takes its folder's owner;
// as another user, who can't give a file away, it is left as made, so
// a folder another owns but this user may write to still takes it.
func TestSlimOwner(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root to make a folder another user owns")
	}
	const otherUser = 4242
	dir := t.TempDir()
	if err := os.Chown(dir, otherUser, otherUser); err != nil {
		t.Fatal(err)
	}
	owner := func(name string) uint32 {
		t.Helper()
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		return info.Sys().(*syscall.Stat_t).Uid
	}
	f, err := createSlimFile(filepath.Join(dir, "root.zip"))
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if got := owner(f.Name()); got != otherUser {
		t.Errorf("as root: owner %d, want the folder's", got)
	}
	defer func(was func() int) { slimEUID = was }(slimEUID)
	slimEUID = func() int { return otherUser + 1 }
	f, err = createSlimFile(filepath.Join(dir, "user.zip"))
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if got := owner(f.Name()); got != 0 {
		t.Errorf("as another user: owner %d, want it left as made", got)
	}
}
