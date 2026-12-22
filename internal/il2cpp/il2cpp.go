// Package il2cpp reads what the story engine needs of a Unity game built
// with IL2CPP, whose scripts are compiled to native code: the layout of its
// classes, which says how the game's objects are saved. A build keeps that
// in two files, the native library libil2cpp.so and global-metadata.dat.
// The metadata holds the classes, fields and attributes; the library holds
// the type records the metadata's fields point to. The package runs
// nothing, and it reads only the 64-bit little-endian Linux ELF form that
// Android's arm64 and x86-64 builds use.
package il2cpp

import "errors"

// ErrFormat is a file that isn't an IL2CPP build's library or metadata, or
// is damaged, or one in a form this package doesn't read.
var ErrFormat = errors.New("not a Unity IL2CPP build's code, or a damaged one")

const (
	// MaxBinary is the largest libil2cpp.so read, in bytes.
	MaxBinary = 512 << 20
	// MaxMetadata is the largest global-metadata.dat read, in bytes.
	MaxMetadata = 64 << 20

	maxPhdrs    = 64      // program headers in a library
	maxSegment  = 1 << 30 // bytes a segment takes in memory
	maxRelocs   = 1 << 24 // relocations of one kind
	maxSyms     = 1 << 24 // dynamic symbols
	maxTypeDefs = 1 << 20 // the metadata's type definitions
	maxFields   = 1 << 23 // the metadata's fields
	maxDepth    = 32      // nesting of types
)
