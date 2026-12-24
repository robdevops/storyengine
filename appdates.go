package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/robdevops/storyengine/internal/lz4"
)

// The dates of a compiled-ink story are in its app's own code: a .NET
// for Android app, whose assemblies are in one store, a native library of
// its lib/ABI/ that holds, each LZ4 compressed or not, every assembly it
// has. Only dates and times written out whole there are read of them, as
// the numbers they are; nothing is decompiled, and no more is kept.

// The assembly store: its magic, in the native library that holds it, and
// that of a compressed assembly in it.
const (
	storeMagic      = "XABA"
	storeHeader     = 20 // magic, version, entries, index entries, index size
	storeDescriptor = 28 // seven uint32s an assembly: the 2nd and 3rd its place and size
	packedMagic     = "XALZ"
	packedHeader    = 12 // magic, index, size unpacked
)

// maxAssembly is the most bytes of an assembly read.
const maxAssembly = 32 << 20

// inkRuntime is the namespace of ink's own C# runtime, which the app's
// code names where it plays a story with it.
const inkRuntime = "Ink.Runtime"

// isAssemblyStore is whether name, a file of an APK, is a .NET for
// Android app's assembly store, as lib/arm64-v8a/libassemblies.arm64-v8a.blob.so.
func isAssemblyStore(name string) bool {
	return strings.HasPrefix(name, "lib/") && strings.HasPrefix(path.Base(name), "libassemblies.") && strings.HasSuffix(name, ".blob.so")
}

// isABISplit is whether name, a file of a zip of split APKs, is the split
// of a processor's native libraries, by its name.
func isABISplit(name string) bool {
	if strings.Contains(name, zipSep) || !strings.EqualFold(filepath.Ext(name), ".apk") {
		return false
	}
	n := strings.ToLower(name)
	return slices.ContainsFunc([]string{"arm64_v8a", "armeabi_v7a", "x86_64", "x86"}, func(abi string) bool { return strings.Contains(n, abi) })
}

// appDates is the dates and times in the code of the app of the package
// at pkg, whose files are files: none if its assembly store isn't found
// or read. They are read once for files.
func appDates(pkg string, files *pkgFiles) []time.Time {
	files.datesOnce.Do(func() {
		for _, name := range files.names() {
			if isAssemblyStore(name) {
				if b, err := files.read(name, maxNested); err == nil {
					files.dates = storeDates(b)
				}
				return
			}
		}
		zr, err := zip.OpenReader(pkg)
		if err != nil {
			return
		}
		defer zr.Close()
		for _, f := range zr.File {
			if !isABISplit(f.Name) {
				continue
			}
			b, err := readEntry(f, maxNested)
			if err != nil {
				continue
			}
			z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
			if err != nil {
				continue
			}
			for _, g := range z.File {
				if isAssemblyStore(g.Name) {
					if b, err := readEntry(g, maxNested); err == nil {
						files.dates = storeDates(b)
					}
					return
				}
			}
		}
	})
	return files.dates
}

// storeDates is the dates and times in the assemblies of the store in b,
// a native library, that name ink's runtime.
func storeDates(b []byte) []time.Time {
	at := bytes.Index(b, []byte(storeMagic))
	if at < 0 || len(b)-at < storeHeader {
		return nil
	}
	b = b[at:]
	u32 := func(o int) int { return int(binary.LittleEndian.Uint32(b[o:])) }
	n, first := u32(8), storeHeader+u32(16)
	var out []time.Time
	for i := range n {
		d := first + i*storeDescriptor
		if d+storeDescriptor > len(b) {
			break
		}
		from, size := u32(d+4), u32(d+8)
		if from > len(b) || size > len(b)-from {
			continue
		}
		dll := b[from : from+size]
		if bytes.HasPrefix(dll, []byte(packedMagic)) && len(dll) > packedHeader {
			size := binary.LittleEndian.Uint32(dll[8:])
			if size > maxAssembly {
				continue
			}
			var err error
			if dll, err = lz4.DecodeBlock(dll[packedHeader:], int(size)); err != nil {
				continue
			}
		}
		if bytes.Contains(dll, []byte(inkRuntime)) {
			out = append(out, codeDates(dll)...)
		}
	}
	return out
}

// The .NET instructions that make a date of six numbers: a number each,
// then a constructor's call.
const (
	dateNum0   = 0x16 // ldc.i4.0, up to ldc.i4.8
	dateNum8   = 0x1e
	dateByte   = 0x1f // ldc.i4.s, a byte
	dateInt    = 0x20 // ldc.i4, four bytes
	dateNew    = 0x73 // newobj, and the constructor's token:
	dateMember = 0x0a // of another assembly's, by the token's last byte
)

// codeDates is each date and time in the .NET code b, in its order: six
// numbers in a row, a year from 1970 to 2100, month, day, hour, minute
// and second of a real one, then a new object made of them.
func codeDates(b []byte) []time.Time {
	var out []time.Time
	for i := bytes.IndexByte(b, dateInt); i >= 0 && i < len(b); {
		if t, ok := codeDate(b[i:]); ok {
			out = append(out, t)
		}
		n := bytes.IndexByte(b[i+1:], dateInt)
		if n < 0 {
			break
		}
		i += 1 + n
	}
	return out
}

// codeDate is the date the instructions at the start of b make, if they
// make one.
func codeDate(b []byte) (time.Time, bool) {
	var v [6]int
	for i := range v {
		if len(b) < 6 {
			return time.Time{}, false
		}
		switch c := b[0]; {
		case c >= dateNum0 && c <= dateNum8:
			v[i], b = int(c-dateNum0), b[1:]
		case c == dateByte:
			v[i], b = int(int8(b[1])), b[2:]
		case c == dateInt:
			v[i], b = int(int32(binary.LittleEndian.Uint32(b[1:]))), b[5:]
		default:
			return time.Time{}, false
		}
	}
	if len(b) < 5 || b[0] != dateNew || b[4] != dateMember || v[0] < 1970 || v[0] > 2100 {
		return time.Time{}, false
	}
	t := time.Date(v[0], time.Month(v[1]), v[2], v[3], v[4], v[5], 0, time.UTC)
	ok := t.Year() == v[0] && int(t.Month()) == v[1] && t.Day() == v[2] && t.Hour() == v[3] && t.Minute() == v[4] && t.Second() == v[5]
	return t, ok
}
