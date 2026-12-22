package il2cpp

import "errors"

// Stand-ins for what u43/elf's il2cpp.go declares, so that this branch
// builds alone. Delete this file when that branch is merged.

// ErrFormat is a file that isn't part of an IL2CPP build, or is damaged,
// or one in a form this package doesn't read.
var ErrFormat = errors.New("not an IL2CPP build, or a damaged one")

// MaxMetadata is the largest metadata file read, in bytes.
const MaxMetadata = 64 << 20
