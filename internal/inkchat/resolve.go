package inkchat

import (
	"cmp"
	"path"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PictureEntry is one texture entry of the package.
type PictureEntry struct {
	Path   string `json:"path"`   // the entry's full name in the package
	Folder string `json:"folder"` // its folder
	W      int    `json:"w"`      // dimensions from xnb.Header
	H      int    `json:"h"`
}

// PictureIndex maps lower-case base names (no folder, no extension) to the
// texture entries of that name.
type PictureIndex map[string][]PictureEntry

// Add indexes a texture entry with its dimensions.
func (x PictureIndex) Add(entry string, w, h int) {
	b := baseName(entry)
	x[b] = append(x[b], PictureEntry{Path: entry, Folder: path.Dir(entry), W: w, H: h})
}

// VoiceEntry is one clip entry of the package.
type VoiceEntry struct {
	Path   string `json:"path"`
	Folder string `json:"folder"`
}

// VoiceIndex maps the lower-case base names of ".mp3" entries to them.
type VoiceIndex map[string][]VoiceEntry

// Add indexes a clip entry; entries that are not ".mp3" are left out.
func (x VoiceIndex) Add(entry string) {
	if !strings.EqualFold(path.Ext(entry), ".mp3") {
		return
	}
	b := baseName(entry)
	x[b] = append(x[b], VoiceEntry{Path: entry, Folder: path.Dir(entry)})
}

func baseName(entry string) string {
	b := path.Base(entry)
	return strings.ToLower(strings.TrimSuffix(b, path.Ext(b)))
}

// How a picture name resolved.
type resHow int

const (
	resNone      resHow = iota // nothing matches
	resExact                   // the base name
	resComposite               // "a-b" across two folders
	resVariant                 // the one "name_X" variant
	resAmbiguous               // several variants and no base: dropped
)

type picRes struct {
	asset   string
	folder  string   // the folder of a single entry
	folders []string // the folders the asset comes from: one, or a composite's two
	how     resHow
}

// pictureKey is a picture argument as looked up: a trailing "@…" cut off,
// lower case.
func pictureKey(arg string) string {
	if i := strings.IndexByte(arg, '@'); i >= 0 {
		arg = arg[:i]
	}
	return strings.ToLower(arg)
}

// variantsOf lists, for every base name with "_X" variants (one letter
// after the underscore), the variant keys, sorted.
func variantsOf(x PictureIndex) map[string][]string {
	v := map[string][]string{}
	for k, es := range x {
		if len(es) == 0 {
			continue // no entries under this key: nothing to pick
		}
		i := strings.LastIndexByte(k, '_')
		if i <= 0 {
			continue
		}
		r, n := utf8.DecodeRuneInString(k[i+1:])
		if n == 0 || i+1+n != len(k) || !unicode.IsLetter(r) {
			continue
		}
		v[k[:i]] = append(v[k[:i]], k)
	}
	for _, l := range v {
		sort.Strings(l)
	}
	return v
}

// pick chooses among the entries of one base name: the one in the folder
// that resolves the most picture names, then by path. Callers give it at
// least one entry.
func pick(es []PictureEntry, score map[string]int) PictureEntry {
	best := es[0]
	for _, e := range es[1:] {
		if s, b := score[e.Folder], score[best.Folder]; s > b || s == b && e.Path < best.Path {
			best = e
		}
	}
	return best
}

// single resolves a name by its base or, with no base, its one variant.
func (h *Host) single(name string) picRes {
	if es := h.d.Pictures[name]; len(es) > 0 {
		e := pick(es, h.d.FolderScore)
		return picRes{asset: e.Path, folder: e.Folder, folders: []string{e.Folder}, how: resExact}
	}
	switch vs := h.variants[name]; len(vs) {
	case 0:
		return picRes{}
	case 1:
		es := h.d.Pictures[vs[0]]
		if len(es) == 0 {
			return picRes{}
		}
		e := pick(es, h.d.FolderScore)
		return picRes{asset: e.Path, folder: e.Folder, folders: []string{e.Folder}, how: resVariant}
	default:
		return picRes{how: resAmbiguous}
	}
}

// resolvePicture finds the entry a picture argument names (plan2 §3.7):
// the base name (preferring the majority folder), then "a-b" across two
// folders as "A + B", then the one "name_X" variant. Several variants and
// no base drop the line, as does no match at all.
func (h *Host) resolvePicture(arg string) picRes {
	name := pictureKey(arg)
	if name == "" {
		return picRes{}
	}
	if es := h.d.Pictures[name]; len(es) > 0 {
		e := pick(es, h.d.FolderScore)
		return picRes{asset: e.Path, folder: e.Folder, folders: []string{e.Folder}, how: resExact}
	}
	for i := 0; i < len(name); i++ {
		if name[i] != '-' || i == 0 || i == len(name)-1 {
			continue
		}
		a, b := h.single(name[:i]), h.single(name[i+1:])
		if a.asset != "" && b.asset != "" && a.folder != b.folder {
			return picRes{asset: a.asset + " + " + b.asset, folders: []string{a.folder, b.folder}, how: resComposite}
		}
	}
	return h.single(name)
}

// consulted adds to out the path of each texture entry resolvePicture
// looks at for a picture argument: those of its name, of each name a
// composite split of it gives, and of each "_X" variant of any of those.
// Which of them are in the package decides how the argument resolves,
// and the folder scores, so an index of the package's textures that
// holds them all resolves it the same.
func (h *Host) consulted(arg string, out map[string]bool) {
	name := pictureKey(arg)
	if name == "" {
		return
	}
	keys := []string{name}
	for i := 1; i < len(name)-1; i++ {
		if name[i] == '-' {
			keys = append(keys, name[:i], name[i+1:])
		}
	}
	for _, k := range keys {
		for _, vk := range append([]string{k}, h.variants[k]...) {
			for _, e := range h.d.Pictures[vk] {
				out[e.Path] = true
			}
		}
	}
}

// resolveVoice finds a clip: "<id>.mp3" in the folder named after the
// variant's language, else in "en", else the one entry of that name.
// other is set when the clip comes from another language's folder.
func (h *Host) resolveVoice(arg string) (e VoiceEntry, other, ok bool) {
	key := strings.ToLower(strings.TrimSuffix(arg, path.Ext(arg)))
	if !strings.EqualFold(path.Ext(arg), ".mp3") {
		key = strings.ToLower(arg)
	}
	es := append([]VoiceEntry(nil), h.d.Voices[key]...)
	if len(es) == 0 {
		return VoiceEntry{}, false, false
	}
	sort.Slice(es, func(i, j int) bool { return es[i].Path < es[j].Path })
	lang := strings.ToLower(cmp.Or(h.d.Assets, h.d.Lang))
	for _, want := range []string{lang, "en"} {
		if want == "" {
			continue
		}
		for _, e := range es {
			if strings.EqualFold(path.Base(e.Folder), want) {
				return e, want != lang, true
			}
		}
	}
	if len(es) == 1 {
		f := strings.ToLower(path.Base(es[0].Folder))
		return es[0], langLike(f) && f != lang, true
	}
	return VoiceEntry{}, false, false
}

// langLike reports whether a folder name reads as a language code: two or
// three letters, with an optional region ("pt-br").
func langLike(s string) bool {
	code, region, _ := strings.Cut(s, "-")
	letters := func(t string, lo, hi int) bool {
		if len(t) < lo || len(t) > hi {
			return false
		}
		for _, r := range t {
			if r < 'a' || r > 'z' {
				return false
			}
		}
		return true
	}
	return letters(code, 2, 3) && (region == "" && !strings.Contains(s, "-") || letters(region, 2, 4))
}
