package unitytest

import "fmt"

// Scene is a scene being written: its objects, given path ids in the
// order they are added.
type Scene struct {
	Path string
	file File
	next int64
}

// Raw adds an object of a native class as it is, and is its path id.
func (s *Scene) Raw(class int32, data []byte) int64 {
	s.next++
	s.file.Add(s.next, class, data)
	return s.next
}

// Build is a build's data folder of scenes, in build order.
func Build(scenes ...*Scene) FS {
	var gm File
	paths := make([]string, len(scenes))
	for i, s := range scenes {
		paths[i] = s.Path
	}
	gm.Add(1, 141, BuildSettings(paths...))
	fs := FS{"globalgamemanagers": gm.Bytes()}
	for i, s := range scenes {
		fs[fmt.Sprintf("level%d", i)] = s.file.Bytes()
	}
	return fs
}
