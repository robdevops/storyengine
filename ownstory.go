package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/robdevops/storyengine/story"
)

// An author's own story files: Twee files, and ink stories in the chat
// format, exported to JSON (chatink.go), loose in the stories folder or in
// a folder of their own, with their translations beside them (fixown.go).
// A chat story's pictures, voice messages and videos are in the folder
// media of its folder; one named FILE_XX.png is shown in place of FILE.png
// in language XX.

// isInk reports whether the file at path is an ink story exported to
// JSON, by how it starts, so that no other JSON file is taken for one.
func isInk(path string) bool {
	if !strings.EqualFold(filepath.Ext(path), ".json") || strings.Contains(strings.ToLower(filepath.Base(path)), fixInfix) {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	r := bufio.NewReader(io.LimitReader(f, 1024))
	if b, _ := r.Peek(3); bytes.Equal(b, []byte("\xef\xbb\xbf")) {
		r.Discard(3)
	}
	d := json.NewDecoder(r)
	if t, err := d.Token(); err != nil || t != json.Delim(chObject) {
		return false
	}
	t, err := d.Token()
	return err == nil && t == "inkVersion"
}

// isOwnStory reports whether the file at path is an author's story file.
func isOwnStory(path string) bool { return isTwee(path) || isInk(path) }

// own reports whether v is an author's own story file, not a game's.
func (v variant) own() bool {
	return v.pkg == nil && v.app == nil && v.archive == "" && (v.twee != "" || v.inkOwn != "")
}

// looseVariants is the stories of the story files in the stories folder,
// dir, itself, of those with the names given, by id: each file's, named
// after it, and those its translations make; and notes on the files left
// out.
func looseVariants(dir string, names []string) ([]variant, []string) {
	byStory := map[string][]variant{}         // by the id with no language
	for _, ink := range []bool{false, true} { // of a Twee and an ink file of one id, the Twee one first
		for _, n := range names {
			path := filepath.Join(dir, n)
			v := variant{id: strings.ToLower(strings.TrimSuffix(n, filepath.Ext(n)))}
			v.title = v.id
			if ink != !isTwee(n) || ink && !isInk(path) {
				continue
			}
			if v.twee = path; ink {
				v.twee, v.inkOwn = "", path
			}
			stem, _ := cutLang(v.id)
			byStory[stem] = append(byStory[stem], v)
		}
	}
	var out []variant
	var notes []string
	for _, vs := range byStory {
		vs, more := ownTranslations(vs)
		out, notes = append(out, vs...), append(notes, more...)
	}
	notes = append(notes, wrongExports(dir, names, out)...)
	slices.SortStableFunc(out, func(a, b variant) int { return strings.Compare(a.id, b.id) })
	slices.Sort(notes)
	return out, notes
}

// cutLang is id without its language's code, and that code, "" if it is
// in none.
func cutLang(id string) (string, string) {
	if _, ok := langOf(id); !ok {
		return id, ""
	}
	i := strings.LastIndexAny(id, "_.")
	return id[:i], id[i+1:]
}

// fileVariants is the stories of the story file at path alone: its own,
// and those its translations make; and notes on the files left out.
func fileVariants(path string) ([]variant, []string) {
	path = filepath.Clean(path) // as looseVariants has it: ./FILE is FILE
	entries, _ := os.ReadDir(filepath.Dir(path))
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if base := filepath.Base(path); !slices.Contains(names, base) { // perhaps not there: reading it says so
		names = append(names, base)
	}
	vs, notes := looseVariants(filepath.Dir(path), names)
	vs = slices.DeleteFunc(vs, func(v variant) bool { return v.file() != path })
	notes = slices.DeleteFunc(notes, func(n string) bool { return !strings.HasPrefix(n, path+fixInfix) })
	if len(vs) == 0 { // of another extension: read as Twee
		id := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		vs = []variant{{id: id, title: id, twee: path}}
	}
	return vs, notes
}

// readOwn reads v, an author's own story.
func readOwn(v variant) (*story.Story, error) {
	f, err := v.open(v.file())
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var st *story.Story
	if v.inkOwn != "" {
		var b []byte
		if b, err = io.ReadAll(io.LimitReader(f, int64(maxEntry)+1)); err == nil && uint64(len(b)) > maxEntry {
			err = fmt.Errorf("it is over the %d MB limit", maxEntry>>20)
		}
		if err == nil {
			st, err = parseInkChat(b, v.title)
		}
	} else {
		st, err = story.ParseOwn(f, v.title)
	}
	if err != nil {
		return nil, err
	}
	v.fixLines(st)
	if e, ok := st.Engine.(*story.ChatEngine); ok {
		m := ownMedia{dir: filepath.Dir(v.file())}
		_, m.lang = cutLang(v.id)
		st.Picture = &story.Picture{Open: m.picture}
		st.Sound = &story.Sound{Open: m.clip}
		st.Videos = &story.Videos{Open: m.read}
		e.Media = m.wrong
		e.Lang, _ = langOf(v.id)
	}
	return st, nil
}

// ownMedia is the media of an author's story: the folder media in dir,
// and the story's language, "" for none.
type ownMedia struct{ dir, lang string }

// open opens the file name, the language's own if there is one: FILE_XX.png
// for FILE.png. A name that leaves the folder is never opened.
func (m ownMedia) open(name string) (io.ReaderAt, int64, io.Closer, error) {
	if !fs.ValidPath(name) || name == "." || !filepath.IsLocal(filepath.FromSlash(name)) {
		return nil, 0, nil, story.ErrNoVideo
	}
	if ext := filepath.Ext(name); m.lang != "" {
		if r, n, c, err := openInFolder(m.dir, mediaDir+"/"+strings.TrimSuffix(name, ext)+"_"+m.lang+ext); err == nil {
			return r, n, c, nil
		}
	}
	r, n, c, err := openInFolder(m.dir, mediaDir+"/"+name)
	if name == story.ChatSheet && errors.Is(err, story.ErrNoVideo) { // media goes first
		return openInFolder(m.dir, name)
	}
	return r, n, c, err
}

// read reads the file name, of at most most bytes.
func (m ownMedia) read(name string, most int64) ([]byte, error) {
	r, n, c, err := m.open(name)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if n > most {
		return nil, story.ErrLargeVideo
	}
	b := make([]byte, n)
	_, err = io.ReadFull(io.NewSectionReader(r, 0, n), b)
	return b, err
}

// picture reads the picture name, a PNG or JPEG file.
func (m ownMedia) picture(name string) ([]byte, error) {
	b, err := m.read(name, maxPicture)
	switch {
	case errors.Is(err, story.ErrNoVideo):
		return nil, errors.New("it isn't in the story's media folder")
	case errors.Is(err, story.ErrLargeVideo):
		return nil, fmt.Errorf("it is over %d MB", maxPicture>>20)
	case err == nil && !bytes.HasPrefix(b, []byte("\x89PNG")) && !bytes.HasPrefix(b, []byte(jpegStart)):
		return nil, errors.New("it isn't a PNG or JPEG file")
	}
	return b, err
}

// clip reads the voice message name.
func (m ownMedia) clip(name string) ([]byte, error) {
	b, err := m.read(name, maxClip)
	switch {
	case errors.Is(err, story.ErrNoVideo):
		return nil, &story.Error{Kind: "it isn't in the story's media folder"}
	case errors.Is(err, story.ErrLargeVideo):
		return nil, &story.Error{Kind: fmt.Sprintf("it is over %d MB", maxClip>>20)}
	}
	return b, err
}

// maxOwnVideo is the largest video check reads: more than any bot takes.
const maxOwnVideo = 100 << 20

// maxOwnMusic is the largest music file an author's story can have.
const maxOwnMusic = 20 << 20

// wrong is story.ChatEngine's Media: what is wrong with file, "" if
// nothing is.
func (m ownMedia) wrong(kind, file string) string {
	most, format := int64(maxPicture), "a PNG or JPEG file"
	switch kind {
	case "voice", "sound":
		most, format = maxClip, "an MP3 file"
	case "font":
		format = "a font file"
	case "style":
		most, format = 256<<10, "a text file"
	case "music":
		most, format = maxOwnMusic, "an MP3 file"
	case "video":
		most, format = maxOwnVideo, "an MP4 file"
	}
	b, err := m.read(file, most)
	good, instead := false, ": its caption is posted alone"
	switch kind {
	case "music", "sound":
		instead = ": it doesn't play"
	case "style":
		instead = ": the skin is shown without it"
	case "font":
		instead = ": the skin's own font is used"
	case "profile":
		instead = ": the first letter of the name is shown"
	}
	switch {
	case kind == "style" && errors.Is(err, story.ErrNoVideo): // a story need have none
		return ""
	case errors.Is(err, story.ErrNoVideo):
		return "no such file in the story's media folder" + instead
	case errors.Is(err, story.ErrLargeVideo):
		if kind == "style" {
			return "the file is over 256 KB" + instead
		}
		return fmt.Sprintf("the file is over %d MB", most>>20) + instead
	case err != nil:
		return "the file can't be read" + instead
	case kind == "picture" || kind == "profile":
		_, err = m.picture(file)
		good = err == nil
	case kind == "voice" || kind == "music" || kind == "sound":
		good = isMP3(b) && mp3Duration(b) > 0
	case kind == "style":
		good = utf8.Valid(b) && !bytes.ContainsRune(b, 0)
	case kind == "font":
		good = slices.ContainsFunc([]string{"wOFF", "wOF2", "OTTO", "true", "\x00\x01\x00\x00"}, func(m string) bool { return bytes.HasPrefix(b, []byte(m)) })
	default:
		_, good = mp4Duration(b)
	}
	if !good {
		return "the file isn't " + format + instead
	}
	return ""
}

// chatStory reports whether st is a story in the chat format (story/chat.go).
func chatStory(st *story.Story) bool { return st != nil && st.Chat != nil }

// wrongExports is a note for each file of names, in dir, that is a story
// in a form storyengine doesn't read, and what to export instead: a web
// page Twine published or keeps, and Inky's own .ink file. One beside the
// story it was made of, a file of its name in vs, has none.
func wrongExports(dir string, names []string, vs []variant) []string {
	var out []string
	for _, n := range names {
		ext := strings.ToLower(filepath.Ext(n))
		stem, _ := cutLang(strings.ToLower(strings.TrimSuffix(n, filepath.Ext(n))))
		if slices.ContainsFunc(vs, func(v variant) bool {
			f := filepath.Base(v.file())
			have, _ := cutLang(strings.ToLower(strings.TrimSuffix(f, filepath.Ext(f))))
			return have == stem
		}) {
			continue
		}
		path := filepath.Join(dir, n)
		switch ext {
		case ".ink":
			out = append(out, path+": Inky's own file, which only Inky reads: use File → Export to JSON there, and give storyengine the .json file")
		case ".html", ".htm":
			f, err := os.Open(path)
			if err != nil {
				continue
			}
			b, _ := io.ReadAll(io.LimitReader(f, 16<<20))
			f.Close()
			if bytes.Contains(b, []byte("<tw-storydata")) {
				out = append(out, path+": a web page from Twine: use Build → Export As Twee there, and give storyengine the .twee file")
			}
		}
	}
	return out
}

// isWrongExport reports whether note is one of wrongExports.
func isWrongExport(note string) bool { return strings.Contains(note, "and give storyengine the .") }
