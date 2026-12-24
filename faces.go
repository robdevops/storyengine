package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/robdevops/storyengine/internal/dex"
	"github.com/robdevops/storyengine/story"
)

// A waypoints story's app may show a picture beside each line, by its
// speaker: its code fills a map from its styles' ids to pictures, a line
// in no style shown with the picture of a key of the map, "<id>_typing",
// that it gets by name. facesOf finds it by those shapes, never by a name
// of the game's (docs/FORMAT.md, "Speakers' pictures").

// The library calls the shapes are made of.
const (
	mapPut       = "->put"
	mapGet       = "->get"
	contentTitle = "->setContentTitle"
	typingSuffix = "_typing"
)

// isMap is whether call is a method of a map of the library's.
func isMap(call string) bool {
	return strings.HasPrefix(call, "Ljava/util/HashMap;") || strings.HasPrefix(call, "Ljava/util/Map;")
}

// readFaces reads one method's ops for the shapes of a picture map.
func (a *appCode) readFaces(ops []dex.Op) {
	puts := map[string]int64{}
	titles := false
	var words []string
	for _, o := range ops {
		switch {
		case isMap(o.Call) && strings.HasSuffix(o.Call, mapPut) && len(o.Args) == 3 && o.Args[1] != "" && o.HasNum[2]:
			puts[o.Args[1]] = o.Nums[2]
		case isMap(o.Call) && strings.HasSuffix(o.Call, mapGet) && len(o.Args) == 2 && o.Args[1] != "":
			if a.gets == nil {
				a.gets = map[string]bool{}
			}
			a.gets[o.Args[1]] = true
		case strings.HasSuffix(o.Call, contentTitle):
			titles = true
		case o.Sig == wordSig && o.Known == 1:
			words = append(words, longest(o.Args))
		}
	}
	if len(puts) >= 2 {
		a.faces = append(a.faces, puts)
	}
	if titles {
		if a.titled == nil {
			a.titled = map[string]bool{}
		}
		for _, w := range words {
			a.titled[w] = true
		}
	}
}

// facesOf is the pictures the app's list shows beside its lines, for a
// story whose styles file is styles: the map its code fills, of which
// at least half the keys are style ids, each a picture in the package
// or a number for none, with a "<id>_typing" key of a style the code gets
// by name; nil, and why, if there is none such. An iPhone app's are
// those its styles name (styleFaces), for the story's id.
func (p *pkgApp) facesOf(styles []byte, id string) (*story.Faces, string) {
	if p.iphone {
		return p.styleFaces(styles, id)
	}
	var ids map[string]json.RawMessage
	if json.Unmarshal(styles, &ids) != nil || len(ids) == 0 {
		return nil, "the app has no styles"
	}
	code, table := p.get(), p.resources()
	if code == nil || table == nil || p.open == nil {
		return nil, "the app has no code or resources to read"
	}
	var best map[string]int64
	n := 0
	for _, m := range code.faces {
		k := 0
		for key := range m {
			if _, ok := ids[key]; ok {
				k++
			}
		}
		if k > n {
			best, n = m, k
		}
	}
	if best == nil || 2*n < len(best) || n < 2 {
		return nil, "the code maps no styles to pictures"
	}
	open := p.open // retain only the file opener, not the app
	f := &story.Faces{Pictures: map[string]string{}, Open: func(name string) ([]byte, error) { return open(name, maxPicture) }}
	for key, num := range best {
		if _, ok := ids[key]; !ok {
			continue
		}
		if file, ok := table.File(uint32(num)); ok && num > 0 && table.Type(uint32(num)) == drawableType {
			f.Pictures[key] = file
		} else if num > 0 {
			return nil, fmt.Sprintf("the picture of a style, %d, is not in the package", num)
		} else {
			f.Pictures[key] = ""
		}
	}
	for key := range best {
		if id, ok := strings.CutSuffix(key, typingSuffix); ok && f.Pictures[id] != "" && code.gets[key] {
			if f.Default != "" {
				return nil, "the code shows a line in no style with two styles' pictures"
			}
			f.Default = id
		}
	}
	if f.Default == "" {
		return nil, "the code shows a line in no style with no style's picture"
	}
	for id := range f.Pictures {
		if code.titled[id] && id != f.Default {
			if f.Service != "" {
				f.Service = ""
				break
			}
			f.Service = id
		}
	}
	return f, ""
}
