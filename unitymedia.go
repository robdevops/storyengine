package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/story"
)

// The videos of a chat story of node graphs (unitynodes.go) are files its
// app plays by path: a few in the package itself, and the rest in the
// folder "media" of the app's data, which the app downloads. The owner
// puts a copy of that folder beside the package, in the game's folder; it
// is looked in each time a video is posted, so one added later is found.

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
	return &story.Videos{Open: func(name string, most int64) ([]byte, error) {
		r, n, c, err := openUnityVideo(data, name)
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
// are, whose data folder is dir: on Android its assets, elsewhere the
// data folder's StreamingAssets.
func streamingDir(dir string) string {
	const in = "/bin/Data"
	if n := len(dir) - len(in); strings.HasSuffix("/"+dir, "/"+unityAndroidData) {
		return dir[:n]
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
	packed, beside, missing := 0, 0, 0
	all := e.Videos()
	for _, name := range all {
		_, _, c, err := openUnityVideo(v.unity, name)
		if err != nil {
			missing++
			continue
		}
		c.Close()
		if strings.HasPrefix(name, videoPacked) {
			packed++
		} else {
			beside++
		}
	}
	if len(all) > 0 {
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
