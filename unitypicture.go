package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/resample"
	"github.com/robdevops/storyengine/internal/unity"
)

// A Unity build's pictures are read from its index (unity.Index): which
// file holds each sprite's texture, and where its pixels lie. The index
// is read once, with the build open, and kept, a few KB, while the build
// is in use; the build itself is closed again. Each picture is then read
// alone: its texture's pixels only, decoded, cut, and drawn no larger
// than unityPictureSide, so that a picture kept is small.

// unityIndexIdle is how long a build's index is kept once it is no
// longer used.
const unityIndexIdle = 30 * time.Minute

// unityPictureSide is the most pixels a Unity picture has on its longer
// side: about what a chat app shows a picture at.
const unityPictureSide = 1280

// unityIndexes is the index of each build read, by its data folder as
// variant.unity has it.
var unityIndexes = struct {
	sync.Mutex
	m     map[string]*unityIndexEntry
	sweep *time.Timer
}{m: map[string]*unityIndexEntry{}}

// unityIndexEntry is a build's index, read or being read: ready is
// closed once it is.
type unityIndexEntry struct {
	stamp unityStamp
	ready chan struct{}
	index *unity.Index
	err   error
	used  time.Time
}

// unityStamp tells a build's file from another put in its place: its
// size and when it was changed.
type unityStamp struct {
	size int64
	mod  time.Time
}

// unityStampOf is the stamp of the build whose data folder is data: of
// its zip, or of its bundle or first file in a folder.
func unityStampOf(data string) unityStamp {
	paths := []string{}
	if zipPath, _, ok := strings.Cut(data, "!"); ok {
		paths = append(paths, zipPath)
	} else {
		paths = append(paths, filepath.Join(data, unityBundle), filepath.Join(data, unityManager))
	}
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil {
			return unityStamp{st.Size(), st.ModTime()}
		}
	}
	return unityStamp{}
}

// unityTraced reports whether the zip of the data folder data is being
// traced (slim.go): then every file a picture needs must be opened, and
// no index kept from before is used.
func unityTraced(data string) bool {
	zipPath, _, ok := strings.Cut(data, "!")
	if !ok {
		return false
	}
	unityTrace.Lock()
	defer unityTrace.Unlock()
	return unityTrace.zips[zipPath] != nil
}

// unityIndexOf is the index of the build whose data folder is data: the
// one kept, unless the build has changed since, or else read now.
func unityIndexOf(data string) (*unity.Index, error) {
	if unityTraced(data) {
		return readUnityIndex(data)
	}
	stamp := unityStampOf(data)
	unityIndexes.Lock()
	e := unityIndexes.m[data]
	if e == nil || e.stamp != stamp {
		e = &unityIndexEntry{stamp: stamp, ready: make(chan struct{})}
		unityIndexes.m[data] = e
		go func() {
			e.index, e.err = readUnityIndex(data)
			close(e.ready)
		}()
		if unityIndexes.sweep == nil {
			unityIndexes.sweep = time.AfterFunc(unityIndexIdle, sweepUnityIndexesNow)
		}
	}
	e.used = time.Now()
	unityIndexes.Unlock()
	<-e.ready
	if e.err != nil {
		unityIndexes.Lock()
		if unityIndexes.m[data] == e {
			delete(unityIndexes.m, data)
		}
		unityIndexes.Unlock()
	}
	return e.index, e.err
}

// readUnityIndex reads the index of the build whose data folder is
// data, and closes the build.
func readUnityIndex(data string) (*unity.Index, error) {
	ub, err := openUnity(data, false)
	if err != nil {
		return nil, err
	}
	defer ub.Close()
	b, err := unity.OpenBuild(ub.fs)
	if err != nil {
		return nil, err
	}
	defer b.Close()
	return b.Index(), nil
}

// sweepUnityIndexes drops each index not used for unityIndexIdle by now,
// and reports whether any is left.
func sweepUnityIndexes(now time.Time) bool {
	unityIndexes.Lock()
	defer unityIndexes.Unlock()
	for data, e := range unityIndexes.m {
		select {
		case <-e.ready:
			if now.Sub(e.used) >= unityIndexIdle {
				delete(unityIndexes.m, data)
			}
		default: // still being read
		}
	}
	return len(unityIndexes.m) > 0
}

// sweepUnityIndexesNow sweeps, and again after unityIndexIdle while any
// index is left.
func sweepUnityIndexesNow() {
	left := sweepUnityIndexes(time.Now())
	unityIndexes.Lock()
	defer unityIndexes.Unlock()
	if left {
		unityIndexes.sweep.Reset(unityIndexIdle)
	} else {
		unityIndexes.sweep = nil
	}
}

// unityPicture is the picture, a PNG, that name (as unityPictureName
// gives it) names in the build whose data folder is data: the sprite's
// part of its texture, or a composite's sprite over its backdrop, drawn
// no larger than unityPictureSide and fitted to maxPicture.
func unityPicture(data, name string) ([]byte, error) {
	parts := strings.Split(strings.TrimSuffix(name, ".png"), "/")
	if len(parts) < 3 {
		return nil, fmt.Errorf("no picture %q in a Unity build", name)
	}
	file := strings.Join(parts[:len(parts)-2], "/")
	fileID, err1 := strconv.ParseInt(parts[len(parts)-2], 10, 32)
	layer := strings.Split(parts[len(parts)-1], "~")
	pathID, err2 := strconv.ParseInt(layer[0], 10, 64)
	if err1 != nil || err2 != nil {
		return nil, fmt.Errorf("no picture %q in a Unity build", name)
	}
	var values [6]int64
	if len(layer) > 1 {
		if len(layer) != 7 {
			return nil, fmt.Errorf("invalid Unity overlay")
		}
		for i, raw := range layer[1:] {
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || i == 0 && (n < 0 || n > math.MaxInt32) ||
				i >= 2 && (n < -4*overlayUnits || n > 4*overlayUnits) {
				return nil, fmt.Errorf("invalid Unity overlay")
			}
			values[i] = n
		}
	}
	x, err := unityIndexOf(data)
	if err != nil {
		return nil, err
	}
	sprite, err := unitySprite(data, x, file, unity.PPtr{FileID: int32(fileID), PathID: pathID})
	if err != nil {
		return nil, err
	}
	if len(layer) > 1 {
		base, err := unitySprite(data, x, file, unity.PPtr{FileID: int32(values[0]), PathID: values[1]})
		if err != nil {
			return nil, err
		}
		bounds := base.Bounds()
		dst := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
		draw.Draw(dst, dst.Bounds(), base, bounds.Min, draw.Src)
		target := image.Rect(
			int(values[2]*int64(bounds.Dx())/overlayUnits), int(values[3]*int64(bounds.Dy())/overlayUnits),
			int(values[4]*int64(bounds.Dx())/overlayUnits), int(values[5]*int64(bounds.Dy())/overlayUnits))
		over := resample.RGBA(sprite)
		resample.Draw(dst, over, over.Rect, float64(target.Min.X), float64(target.Min.Y),
			float64(target.Dx()), float64(target.Dy()), dst.Rect)
		sprite = dst
	}
	return fitPNG(shrinkTo(sprite, unityPictureSide), maxPicture)
}

// shrinkTo is m drawn at most side pixels on its longer side, its shape
// kept; m itself if it is no larger.
func shrinkTo(m image.Image, side int) image.Image {
	w, h := m.Bounds().Dx(), m.Bounds().Dy()
	if max(w, h) <= side {
		return m
	}
	if w >= h {
		return resample.Scale(m, side, max(h*side/w, 1))
	}
	return resample.Scale(m, max(w*side/h, 1), side)
}

// unitySprite is the sprite ref refers to from the file named file, in
// the build whose data folder is data and whose index is x: its part of
// its texture.
func unitySprite(data string, x *unity.Index, file string, ref unity.PPtr) (image.Image, error) {
	sp, err := x.Sprite(file, ref)
	if err != nil {
		return nil, err
	}
	t := sp.Pixels
	var r io.ReaderAt
	var n int64
	var closer io.Closer
	err = fmt.Errorf("%w: %q", unity.ErrMissing, t.In)
	for _, name := range unity.Names(t.In) {
		if r, n, closer, err = openUnityFile(data, name); err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	pix, err := x.Read(r, n, t, int64(maxEntry))
	closer.Close()
	if err != nil {
		return nil, err
	}
	m, err := crunch.Texture(int(t.Format), int(t.Width), int(t.Height), pix)
	if err != nil {
		return nil, fmt.Errorf("texture of format %d: %w", t.Format, err)
	}
	rect := sp.Rect
	return crunch.Cut(m, rect.X, rect.Y, rect.W, rect.H), nil
}

// openUnityFile opens the file name of the data folder data, in a folder
// or a zip, and nothing else of the build. A file compressed in the zip
// is read as it is decompressed, never whole: its reader reads forward
// best (forwardReader).
func openUnityFile(data, name string) (io.ReaderAt, int64, io.Closer, error) {
	zipPath, dir, ok := strings.Cut(data, "!")
	if !ok {
		r, n, err := unity.DirFS(data).Open(name)
		if err != nil {
			return nil, 0, nil, err
		}
		c, ok := r.(io.Closer)
		if !ok {
			return nil, 0, nil, fmt.Errorf("%w: %q", unity.ErrMissing, name)
		}
		return r, n, c, nil
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, 0, nil, err
	}
	u := &unityZipFS{path: zipPath, z: &zr.Reader, dir: dir}
	f := u.entry(name)
	if f == nil {
		zr.Close()
		return nil, 0, nil, fmt.Errorf("%w: %q", unity.ErrMissing, name)
	}
	traceUnity(zipPath, f.Name)
	if f.Method == zip.Store && f.CompressedSize64 == f.UncompressedSize64 {
		if raw, err := f.OpenRaw(); err == nil {
			if ra, ok := raw.(io.ReaderAt); ok {
				return ra, int64(f.UncompressedSize64), zr, nil
			}
		}
	}
	fr := &forwardReader{f: f}
	return fr, int64(f.UncompressedSize64), closeBoth{fr, zr}, nil
}

// closeBoth closes both its closers.
type closeBoth [2]io.Closer

func (c closeBoth) Close() error { return errors.Join(c[0].Close(), c[1].Close()) }

// forwardReader reads a compressed file of a zip as it decompresses it:
// a read at or after where the last ended goes on from there, one before
// it starts again from the start.
type forwardReader struct {
	f   *zip.File
	mu  sync.Mutex
	rc  io.ReadCloser
	pos int64
}

func (r *forwardReader) ReadAt(p []byte, off int64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if off < 0 {
		return 0, unity.ErrFormat
	}
	if r.rc == nil || off < r.pos {
		if r.rc != nil {
			r.rc.Close()
		}
		rc, err := r.f.Open()
		if err != nil {
			r.rc = nil
			return 0, err
		}
		r.rc, r.pos = rc, 0
	}
	skipped, err := io.CopyN(io.Discard, r.rc, off-r.pos)
	r.pos += skipped
	if err != nil {
		return 0, io.EOF
	}
	n, err := io.ReadFull(r.rc, p)
	r.pos += int64(n)
	if errors.Is(err, io.ErrUnexpectedEOF) {
		err = io.EOF
	}
	return n, err
}

// Close closes what it has open of its file.
func (r *forwardReader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rc == nil {
		return nil
	}
	err := r.rc.Close()
	r.rc = nil
	return err
}

// The steps by which fitPNG shrinks a picture: each time to this share
// of its size, down to this many pixels on its longer side.
const (
	fitShrink  = 0.85
	fitMinSide = 64
)

// fitPNG is m as a PNG of at most limit bytes: as it is if it fits, else
// shrunk, its shape kept, till it does. An error if it is over limit
// even at fitMinSide pixels on its longer side.
func fitPNG(m image.Image, limit int) ([]byte, error) {
	b := m.Bounds()
	w, h := b.Dx(), b.Dy()
	for {
		var out bytes.Buffer
		if err := png.Encode(&out, m); err != nil {
			return nil, err
		}
		if out.Len() <= limit {
			return out.Bytes(), nil
		}
		if max(w, h) <= fitMinSide {
			return nil, fmt.Errorf("a picture is over %d MB even at %d pixels across", limit>>20, fitMinSide)
		}
		scale := max(fitShrink, float64(fitMinSide)/float64(max(w, h)))
		w, h = max(int(float64(w)*scale), 1), max(int(float64(h)*scale), 1)
		m = resample.Scale(m, w, h)
	}
}
