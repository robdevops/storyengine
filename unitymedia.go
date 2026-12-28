package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/story"
)

// The videos of a chat story of node graphs (unitynodes.go) are files its
// app plays by path: a few in the package itself, and the rest in the
// folder "media" of the app's data, which the app downloads. The owner
// puts a copy of that folder beside the package, in the game's folder; it
// is looked in each time a video is posted, so one added later is found.
// A zip of that folder's files in it is read too, each video straight out
// of the zip, and so are the zips the engine downloads (mediafetch.go),
// after the folder.

// mediaDir is the folder of the app's downloaded media beside a package.
const mediaDir = "media"

// Where a video named by nodesVideoName is, before its path.
const (
	videoPacked = "app/"         // in the package
	videoMedia  = mediaDir + "/" // in the folder beside it
)

// nodesVideoName is where f's video is, and its path there, with its
// extension: the app adds one to a name that has none in its last
// letters.
func nodesVideoName(f nodechat.File) string {
	name := f.Video
	if dot := strings.LastIndex(name, "."); dot < 0 || dot < len(name)-7 {
		name += ".mp4"
	}
	if f.Packed {
		return videoPacked + name
	}
	return videoMedia + name
}

// nodesVideos reads the videos of v's build.
func nodesVideos(v variant) *story.Videos {
	data := v.unity
	return &story.Videos{Source: data, Open: func(name string, most int64) ([]byte, error) {
		r, n, c, err := openUnityVideo(data, name)
		if errors.Is(err, story.ErrNoVideo) {
			return zippedVideo(data, name, most)
		}
		if err != nil {
			return nil, err
		}
		defer c.Close()
		if n > most {
			return nil, story.ErrLargeVideo
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(io.NewSectionReader(r, 0, n), b); err != nil {
			return nil, err
		}
		return b, nil
	}}
}

// mediaZip is an open zip of media, the file name. mediaUse is held for
// reading while a video is read out of one, and for writing while old
// ones are removed (mediaExpire).
type mediaZip struct {
	*zip.ReadCloser
	name string
}

var mediaUse sync.RWMutex

// mediaZips opens the zips of downloaded media of the build whose data
// folder is data: those in the folder beside it, then those the engine
// downloaded, each by name.
func mediaZips(data string) (zips []mediaZip, done func()) {
	zipPath, _, zipped := strings.Cut(data, "!")
	home := filepath.Dir(zipPath)
	if !zipped {
		home = unityHome(data)
	}
	for _, dir := range []string{filepath.Join(home, mediaDir), mediaStore(data)} {
		if dir == "" {
			continue
		}
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			if !f.Type().IsRegular() || !strings.EqualFold(filepath.Ext(f.Name()), ".zip") {
				continue
			}
			if z, err := zip.OpenReader(filepath.Join(dir, f.Name())); err == nil {
				zips = append(zips, mediaZip{z, filepath.Join(dir, f.Name())})
			}
		}
	}
	return zips, func() {
		for _, z := range zips {
			z.Close()
		}
	}
}

// inZip is the file of z that is the video name (nodesVideoName),
// whatever the case of its letters, nil if none.
func inZip(z mediaZip, name string) *zip.File {
	in, ok := strings.CutPrefix(name, videoMedia)
	if !ok {
		return nil
	}
	for _, f := range z.File {
		if f.UncompressedSize64 > 0 && strings.EqualFold(strings.ReplaceAll(f.Name, `\`, "/"), in) {
			return f
		}
	}
	return nil
}

// zipHasAny is whether the zip of media, the file name, has one of videos.
func zipHasAny(name string, videos []string) bool {
	z, err := zip.OpenReader(name)
	if err != nil {
		return false
	}
	defer z.Close()
	return slices.ContainsFunc(videos, func(v string) bool { return inZip(mediaZip{z, name}, v) != nil })
}

// zippedVideo reads the video name, of at most most bytes, out of the
// build's zips of media (mediaZips).
func zippedVideo(data, name string, most int64) ([]byte, error) {
	mediaUse.RLock()
	defer mediaUse.RUnlock()
	zips, done := mediaZips(data)
	defer done()
	for _, z := range zips {
		f := inZip(z, name)
		if f == nil {
			continue
		}
		if f.UncompressedSize64 > uint64(max(most, 0)) {
			return nil, story.ErrLargeVideo
		}
		r, err := f.Open()
		if err != nil {
			return nil, errors.New("a video that can't be read out of its zip")
		}
		defer r.Close()
		b := make([]byte, f.UncompressedSize64)
		if _, err := io.ReadFull(r, b); err != nil {
			return nil, errors.New("a video damaged in its zip")
		}
		if n, err := r.Read(make([]byte, 1)); n != 0 || err != io.EOF { // its checksum is checked at its end
			return nil, errors.New("a video damaged in its zip")
		}
		if noteOf(z.name).URL != "" { // downloaded: used now (mediaExpire)
			now := time.Now()
			os.Chtimes(z.name, now, now)
		}
		return b, nil
	}
	return nil, story.ErrNoVideo
}

// missingVideos is those of the videos names that the build whose data
// folder is data has nowhere.
func missingVideos(data string, names []string) []string {
	var out []string
	for _, name := range names {
		if _, _, c, err := openUnityVideo(data, name); err != nil {
			out = append(out, name)
		} else {
			c.Close()
		}
	}
	if len(out) == 0 {
		return nil
	}
	zips, done := mediaZips(data)
	defer done()
	return slices.DeleteFunc(out, func(name string) bool {
		return slices.ContainsFunc(zips, func(z mediaZip) bool { return inZip(z, name) != nil })
	})
}

// openUnityVideo opens the video name (nodesVideoName) of the build whose
// data folder is data, and is its size; story.ErrNoVideo if it isn't
// there. A name that leaves its folder is never opened.
func openUnityVideo(data, name string) (io.ReaderAt, int64, io.Closer, error) {
	zipPath, dir, zipped := strings.Cut(data, "!")
	in, packed := strings.CutPrefix(name, videoPacked)
	if !packed {
		in = strings.TrimPrefix(name, videoMedia)
	}
	if !fs.ValidPath(in) || in == "." || !filepath.IsLocal(filepath.FromSlash(in)) {
		return nil, 0, nil, story.ErrNoVideo
	}
	switch {
	case !packed && zipped:
		return openInFolder(filepath.Dir(zipPath), mediaDir+"/"+in)
	case !packed:
		return openInFolder(unityHome(data), mediaDir+"/"+in)
	case !zipped:
		file := filepath.Join(filepath.FromSlash(streamingDir(filepath.ToSlash(data))), filepath.FromSlash(in))
		r, n, c, err := openInFolder(filepath.FromSlash(streamingDir(filepath.ToSlash(data))), in)
		if err == nil {
			traceUnityFile(data, file)
		}
		return r, n, c, err
	}
	b, err := openUnity(data, false)
	if err != nil {
		return nil, 0, nil, err
	}
	u, ok := b.fs.(*unityZipFS)
	if !ok {
		b.Close()
		return nil, 0, nil, story.ErrNoVideo
	}
	if _, inner, nested := strings.Cut(dir, "!"); nested {
		dir = inner
	}
	r, n, err := u.openRoot(u.named(streamingDir(dir) + "/" + in))
	if err != nil {
		b.Close()
		return nil, 0, nil, fmt.Errorf("%w: %v", story.ErrNoVideo, err)
	}
	return r, n, b.closer, nil
}

// streamingDir is the folder of the files a Unity build keeps as they
// are, whose data folder is dir: on Android its assets, on an
// iPhone the data folder's Raw, elsewhere its StreamingAssets.
func streamingDir(dir string) string {
	const in = "/bin/Data"
	if n := len(dir) - len(in); strings.HasSuffix("/"+dir, "/"+unityAndroidData) {
		return dir[:n]
	}
	if ipaUnity(dir) != "" {
		return dir + "/Raw"
	}
	return dir + "/StreamingAssets"
}

// unityHome is the folder a build whose data folder is data was unpacked
// to: for Android, that of its assets folder; else the data folder's.
func unityHome(data string) string {
	if dir := filepath.ToSlash(data); strings.HasSuffix("/"+dir, "/"+unityAndroidData) {
		return filepath.Dir(filepath.FromSlash(streamingDir(dir)))
	}
	return filepath.Dir(data)
}

// openInFolder opens the file name, with /, in the folder dir, in no
// other by a link in it, whatever the case of its letters: Android's
// shared storage ignores it. It is story.ErrNoVideo if it isn't there.
func openInFolder(dir, name string) (io.ReaderAt, int64, io.Closer, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%w: its folder can't be read", story.ErrNoVideo)
	}
	defer root.Close()
	st, err := root.Stat(filepath.FromSlash(name))
	if errors.Is(err, fs.ErrNotExist) {
		if name = foldPath(root, name); name != "" {
			st, err = root.Stat(filepath.FromSlash(name))
		}
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, 0, nil, story.ErrNoVideo
	case err != nil:
		return nil, 0, nil, errors.New("a video that can't be read")
	case !st.Mode().IsRegular() || st.Size() == 0:
		return nil, 0, nil, story.ErrNoVideo
	}
	f, err := root.Open(filepath.FromSlash(name))
	if err != nil {
		return nil, 0, nil, errors.New("a video that can't be opened")
	}
	return f, st.Size(), f, nil
}

// foldPath is the path in root that is name but for the case of its
// letters, "" if none.
func foldPath(root *os.Root, name string) string {
	at := "."
	for part := range strings.SplitSeq(name, "/") {
		d, err := root.Open(filepath.FromSlash(at))
		if err != nil {
			return ""
		}
		names, _ := d.Readdirnames(-1)
		d.Close()
		slices.Sort(names)
		i := slices.Index(names, part)
		if i < 0 {
			i = slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, part) })
		}
		if i < 0 {
			return ""
		}
		at = path.Join(at, names[i])
	}
	return at
}

// packedVideos is the videos of st that are in its package, which a slim
// copy of it keeps.
func packedVideos(st *story.Story) []string {
	e, ok := st.Engine.(*nodechat.Engine)
	if !ok || st.Videos == nil {
		return nil
	}
	return slices.DeleteFunc(e.Videos(), func(name string) bool { return !strings.HasPrefix(name, videoPacked) })
}

// reportVideos writes to out, for the story at path, how many of its
// videos are in the package and beside it, how many aren't, and how many
// sound clips it has, and how many of those can't be read.
func reportVideos(path string, v variant, st *story.Story, out io.Writer) {
	if st == nil || st.Videos == nil {
		return
	}
	e, ok := st.Engine.(*nodechat.Engine)
	if !ok {
		return
	}
	packed := 0
	all := e.Videos()
	gone := missingVideos(v.unity, all)
	for _, name := range all {
		if strings.HasPrefix(name, videoPacked) && !slices.Contains(gone, name) {
			packed++
		}
	}
	if missing := len(gone); len(all) > 0 {
		beside := len(all) - missing - packed
		fmt.Fprintf(out, "%s: videos: %d, %d in the package, %d in the %s folder beside it, %d not found\n", path, len(all), packed, beside, mediaDir, missing)
	}
	if sounds := st.Sounds(); len(sounds) > 0 {
		bad := 0
		for _, name := range sounds {
			if _, err := st.Sound.Open(name); err != nil {
				bad++
			}
		}
		fmt.Fprintf(out, "%s: voice messages and calls that are only sound: %d, posted as Ogg Vorbis, %d can't be read\n", path, len(sounds), bad)
	}
}
