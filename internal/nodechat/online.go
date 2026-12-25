package nodechat

import (
	"iter"
	"regexp"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/unity/layout"
)

// Online is where the app gets the media its package lacks, as its own
// files say: it asks its servers' info page where the media is, then
// fetches a zip from there.
type Online struct {
	// Info is the folder of the info page on each server, in the order
	// the app asks them, by language, "" for the rest.
	Info map[string][]string
	Base string // where the media is if no server says
	// Page is the page's name and the start of its query, and Word what
	// the query ends in the MD5 of. They are in the app's code (FromCode).
	Page, Word string
}

// Pack is a zip of a chapter's media: its path from where the media is,
// and its size as the game gives it.
type Pack struct {
	Path string
	MB   float64
}

var (
	pageLiteral = regexp.MustCompile(`^[\w-]+\.php\?\w+=$`)
	wordLiteral = regexp.MustCompile(`(?i)^\w*download\w*server\w*$`)
)

// FromCode picks o's Page and Word from the strings of the app's code, by
// their shapes. Neither is set unless there is just one of each.
func (o *Online) FromCode(lits iter.Seq[string]) {
	var pages, words []string
	for s := range lits {
		if pageLiteral.MatchString(s) && !slices.Contains(pages, s) {
			pages = append(pages, s)
		} else if wordLiteral.MatchString(s) && !slices.Contains(words, s) {
			words = append(words, s)
		}
	}
	if len(pages) == 1 && len(words) == 1 {
		o.Page, o.Word = pages[0], words[0]
	}
}

// links reads o, which lists the app's servers for each language.
func (r *reader) links(o *object) {
	v, err := r.decode(o)
	if err != nil {
		r.note("lists of servers that can't be read")
		return
	}
	at := &r.g.Online
	at.Info = map[string][]string{}
	read := func(lang string, v layout.Value) {
		for _, x := range field(v, "langLinksToContact").Items {
			t := r.at(o.key.f, x.PPtr)
			if t == nil {
				continue
			}
			tv, err := r.decode(t)
			host := strings.TrimRight(str(tv, "linkTarget"), "/")
			if err != nil || host == "" {
				continue
			}
			for _, a := range field(tv, "triggerAdditions").Items {
				folder := host + "/" + strings.Trim(str(a, "b"), "/") + "/"
				switch str(a, "a") {
				case "download_info":
					if !slices.Contains(at.Info[lang], folder) {
						at.Info[lang] = append(at.Info[lang], folder)
					}
				case "media_download":
					at.Base = folder
				}
			}
		}
	}
	for _, l := range field(v, "targetLangLinks").Items {
		read(str(l, "langRef"), l)
	}
	read("", field(v, "defaultLangLinks"))
}

// libraries reads each chapter's media and zips from o, which lists them
// in the chapters' order.
func (r *reader) libraries(o *object) {
	v, err := r.decode(o)
	if err != nil {
		r.note("lists of media that can't be read")
		return
	}
	for _, x := range field(v, "mediaLibs").Items {
		var l library
		if m := r.at(o.key.f, x.PPtr); m != nil {
			mv, err := r.decode(m)
			if err != nil {
				r.note("lists of media that can't be read")
			}
			for _, x := range field(mv, "dataList").Items {
				if i := r.pack(r.at(m.key.f, x.PPtr)); i >= 0 {
					l.media = append(l.media, i)
				}
			}
			pack := func(v layout.Value) Pack {
				if at := str(v, "episodeMediaUrl"); at != "" { // the chapter's alone
					return Pack{at, num(v, "episodeMediaMbSize")}
				}
				return Pack{str(v, "fullMediaUrl"), num(v, "fullMediaMbSize")} // with those before it
			}
			targets := field(mv, "languageTargets")
			l.packs = map[string]Pack{"": pack(field(targets, "defaultTarget"))}
			for _, t := range field(targets, "langTargets").Items {
				l.packs[str(t, "langCode")] = pack(field(t, "target"))
			}
		}
		r.libs = append(r.libs, l)
	}
}

// library is a chapter's media, as indices of Game.Media, and its zips by
// language, "" for the rest.
type library struct {
	media []int
	packs map[string]Pack
}

// ChapterOf is the chapter, from 0, a play whose state is b is in or goes
// on to; -1 if b is no state of a story of this kind.
func ChapterOf(b []byte) int {
	s, err := decode(b)
	if err != nil {
		return -1
	}
	return s.E
}

// Chapter is chapter i's videos, as Videos names them, and their zip, its
// Path "" if it has none.
func (e *Engine) Chapter(i int) (videos []string, p Pack) {
	if i < 0 || i >= len(e.eps) {
		return nil, Pack{}
	}
	seen := map[int]bool{}
	var add func([]int)
	add = func(media []int) {
		for _, i := range media {
			if seen[i] {
				continue
			}
			seen[i] = true
			m := &e.g.Media[i]
			if name := e.video(e.fileOf(m)); name != "" && !slices.Contains(videos, name) {
				videos = append(videos, name)
			}
			add(m.Parts)
		}
	}
	add(e.eps[i].media)
	for _, n := range e.eps[i].Nodes {
		add(n.Shows)
		add(n.Views)
	}
	return videos, inLang(e.eps[i].packs, e.o.Lang)
}

// Online is where the app gets its media in e's language, lang: the
// addresses of the info pages, in the order it asks them, which end in
// the MD5 of word, and where the media is if none of them says.
func (e *Engine) Online() (lang string, pages []string, word, base string) {
	o := &e.g.Online
	if o.Page != "" {
		for _, folder := range inLang(o.Info, e.o.Lang) {
			pages = append(pages, folder+o.Page)
		}
	}
	return e.o.Lang, pages, o.Word, o.Base
}

// inLang is m's in language lang, else its "".
func inLang[T any](m map[string]T, lang string) T {
	if v, ok := m[lang]; ok {
		return v
	}
	return m[""]
}
