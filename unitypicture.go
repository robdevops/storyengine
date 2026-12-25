package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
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
	"github.com/robdevops/storyengine/internal/nodechat"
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
// side: about what a phone's screen shows a picture at.
const unityPictureSide = 1920

// unityJPEGQuality is the quality a Unity picture with no transparency
// is kept at as a JPEG.
const unityJPEGQuality = 85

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

// unityStamp tells a build from another put in its place: the size of
// its files and when the last of them was changed.
type unityStamp struct {
	files int
	size  int64
	mod   time.Time
}

// unityResources is the folder of a data folder that may hold files of
// its build too.
const unityResources = "Resources"

// unityStampOf is the stamp of the build whose data folder is data: of
// its zip, or in a folder of the files of the data folder and of its
// unityResources folder, any of which may hold its pictures.
func unityStampOf(data string) unityStamp {
	var stamp unityStamp
	add := func(st os.FileInfo) {
		stamp.files++
		stamp.size += st.Size()
		if st.ModTime().After(stamp.mod) {
			stamp.mod = st.ModTime()
		}
	}
	if zipPath, _, ok := strings.Cut(data, "!"); ok {
		if st, err := os.Stat(zipPath); err == nil {
			add(st)
		}
		return stamp
	}
	for _, dir := range []string{data, filepath.Join(data, unityResources)} {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.Type().IsRegular() {
				continue
			}
			if st, err := e.Info(); err == nil {
				add(st)
			}
		}
	}
	return stamp
}

// unityTraced reports whether the build of the data folder data, its
// zip or the folder, is being traced (slim.go): then a picture is read
// from the build as it is (unity.Build.Lazy), so that the files it needs
// are opened, and no others, and no index kept from before is used.
func unityTraced(data string) bool {
	if zipPath, _, ok := strings.Cut(data, "!"); ok {
		data = zipPath
	}
	unityTrace.Lock()
	defer unityTrace.Unlock()
	return unityTrace.zips[data] != nil
}

// unityIndexOf is the index of the build whose data folder is data: the
// one kept, unless the build has changed since, or else read now; or,
// while the build is traced, a lazy one. done is to be called once the
// index is no longer used.
func unityIndexOf(data string) (x *unity.Index, done func(), err error) {
	if unityTraced(data) {
		return lazyUnityIndex(data)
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
	return e.index, func() {}, e.err
}

// lazyUnityIndex is a lazy index of the build whose data folder is data,
// open till done is called.
func lazyUnityIndex(data string) (x *unity.Index, done func(), err error) {
	ub, err := openUnity(data, false)
	if err != nil {
		return nil, nil, err
	}
	b, err := unity.OpenBuild(ub.fs)
	if err != nil {
		ub.Close()
		return nil, nil, err
	}
	return b.Lazy(), func() { b.Close(); ub.Close() }, nil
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

// sweepUnityIndexesLocked drops each index not used for unityIndexIdle
// by now, and is how long till the next of those left is due to be
// dropped; 0 if none is left. unityIndexes is held.
func sweepUnityIndexesLocked(now time.Time) time.Duration {
	var next time.Duration
	for data, e := range unityIndexes.m {
		left := unityIndexIdle // one still being read is due once it is used
		select {
		case <-e.ready:
			left = unityIndexIdle - now.Sub(e.used)
		default:
		}
		if left <= 0 {
			delete(unityIndexes.m, data)
		} else if next == 0 || left < next {
			next = left
		}
	}
	return next
}

// sweepUnityIndexesNow sweeps, and again as the next index left is due
// to be dropped.
func sweepUnityIndexesNow() {
	unityIndexes.Lock()
	defer unityIndexes.Unlock()
	if next := sweepUnityIndexesLocked(time.Now()); next > 0 {
		unityIndexes.sweep.Reset(next)
	} else {
		unityIndexes.sweep = nil
	}
}

// unityPicture is the picture that name (as unityPictureName gives it)
// names in the build whose data folder is data: the sprite's part of its
// texture, or a composite's sprite over its backdrop, drawn no larger
// than unityPictureSide and fitted to maxPicture, without its outer ring
// if only that isn't opaque (cropRing), and turned as nodesPictureName
// says, with the labels of labelledName if there is a font for them all.
// It is a JPEG if it is opaque, else a PNG, whatever its name says.
func unityPicture(data, name string) ([]byte, error) {
	parts := strings.Split(strings.TrimSuffix(name, ".png"), "/")
	if len(parts) < 3 {
		return nil, fmt.Errorf("no picture %q in a Unity build", name)
	}
	file := strings.Join(parts[:len(parts)-2], "/")
	fileID, err1 := strconv.ParseInt(parts[len(parts)-2], 10, 32)
	last, more, some := strings.Cut(parts[len(parts)-1], "@")
	var turn int
	var labels []nodechat.Label
	if some {
		var err error
		if turn, labels, err = readLabels(more); err != nil {
			return nil, err
		}
	}
	layer := strings.Split(last, "~")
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
	x, done, err := unityIndexOf(data)
	if err != nil {
		return nil, err
	}
	defer done()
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
	m := shrinkTo(cropRing(sprite), unityPictureSide)
	if some {
		out := turnLeft(resample.RGBA(m), turn)
		if fonts := labelFonts(data, x, labels); fonts != nil {
			drawLabels(out, labels, fonts)
		}
		m = out
	}
	return fitPicture(m, maxPicture)
}

// cropRing is m without its outer ring of pixels if they are its only
// ones that aren't opaque: a sprite cut from its texture is often
// see-through there, and so can be a JPEG one pixel smaller on each
// side. Else m itself, as it is for a picture under three pixels on a
// side.
func cropRing(m image.Image) image.Image {
	r := resample.RGBA(m)
	if min(r.Rect.Dx(), r.Rect.Dy()) < 3 || r.Opaque() {
		return m
	}
	in := r.SubImage(r.Rect.Inset(1)).(*image.RGBA)
	if !in.Opaque() {
		return m
	}
	return in
}

// opaque is whether m is opaque: by its own Opaque method if it has one,
// so a picture cut from another isn't copied to tell; else from its
// pixels.
func opaque(m image.Image) bool {
	if o, ok := m.(interface{ Opaque() bool }); ok {
		return o.Opaque()
	}
	return resample.RGBA(m).Opaque()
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

// openUnityFile opens the file name of the data folder data, in a folder,
// a zip or an APK in a zip, and nothing else of the build. A file compressed in the zip
// is read as it is decompressed, never whole: its reader reads forward
// best (forwardReader).
func openUnityFile(data, name string) (io.ReaderAt, int64, io.Closer, error) {
	zipPath, dir, ok := strings.Cut(data, "!")
	if !ok {
		r, n, err := tracedDirFS{data, unity.DirFS(data)}.Open(name)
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
	var pkg io.Closer = zr
	if apk, in, nested := strings.Cut(dir, "!"); nested {
		shared, err := openSplitData(zipPath, apk)
		if err != nil {
			zr.Close()
			return nil, 0, nil, err
		}
		a := shared.apk
		u.apk, u.apkF, u.apkSize, u.apkZ, u.dir = a.name, a.r, a.size, a.z, in
		pkg = closeBoth{zr, releaser{shared}}
	}
	f := u.entry(name)
	if f == nil {
		missUnity(zipPath, u.named(u.dir+"/"+name))
		pkg.Close()
		return nil, 0, nil, fmt.Errorf("%w: %q", unity.ErrMissing, name)
	}
	traceUnity(zipPath, u.named(f.Name))
	if f.Method == zip.Store && f.CompressedSize64 == f.UncompressedSize64 {
		if raw, err := f.OpenRaw(); err == nil {
			if ra, ok := raw.(io.ReaderAt); ok {
				return ra, int64(f.UncompressedSize64), pkg, nil
			}
		}
	}
	fr := &forwardReader{f: f}
	return fr, int64(f.UncompressedSize64), closeBoth{fr, pkg}, nil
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

// How fitPicture shrinks a picture: its bytes go about as its pixels,
// so its sides by the square root of the share of its bytes that fit,
// times fitMargin; by at least fitShrink each time, down to fitMinSide
// pixels on its longer side.
const (
	fitMargin  = 0.95
	fitShrink  = 0.9
	fitMinSide = 64
)

// fitPicture is m as a JPEG, or as a PNG if it isn't opaque, of at
// most limit bytes: as it is if it fits, else m shrunk, its shape kept,
// till it does. An error if it is over limit even at fitMinSide pixels
// on its longer side.
func fitPicture(m image.Image, limit int) ([]byte, error) {
	encode := func(out io.Writer, m image.Image) error {
		return jpeg.Encode(out, m, &jpeg.Options{Quality: unityJPEGQuality})
	}
	if !opaque(m) {
		encode = png.Encode
	}
	b := m.Bounds()
	w, h := b.Dx(), b.Dy()
	at := m
	for {
		var out bytes.Buffer
		if err := encode(&out, at); err != nil {
			return nil, err
		}
		if out.Len() <= limit {
			return out.Bytes(), nil
		}
		if max(w, h) <= fitMinSide {
			return nil, fmt.Errorf("a picture is over %d KB even at %d pixels across", limit>>10, fitMinSide)
		}
		scale := min(fitShrink, fitMargin*math.Sqrt(float64(limit)/float64(out.Len())))
		scale = max(scale, float64(fitMinSide)/float64(max(w, h)))
		w, h = max(int(float64(w)*scale), 1), max(int(float64(h)*scale), 1)
		at = resample.Scale(m, w, h) // from m each time, not the last step's
	}
}

// turnLeft is a copy of m turned n quarter turns to the left, from (0, 0).
func turnLeft(m *image.RGBA, n int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, m.Rect.Dx(), m.Rect.Dy()))
	draw.Draw(out, out.Rect, m, m.Rect.Min, draw.Src)
	for range n {
		m, out = out, image.NewRGBA(image.Rect(0, 0, out.Rect.Dy(), out.Rect.Dx()))
		for y := range out.Rect.Dy() {
			for x := range out.Rect.Dx() {
				out.SetRGBA(x, y, m.RGBAAt(m.Rect.Dx()-1-y, x))
			}
		}
	}
	return out
}
