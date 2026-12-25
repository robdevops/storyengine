package main

import (
	"image"
	"image/color"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/nodechat"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/story"
)

// placesRig is a rig with the sample chat story of a map.
func placesRig(t *testing.T) *rig {
	t.Helper()
	resetCanvasGames(t)
	r := newRig(t, nil)
	nodesAPKOf(t, filepath.Join(r.dir, "stories"), nct.WithMap())
	r.restart(nil)
	return r
}

func placesPost(names string) string {
	return "🗺 **Places:** " + names + "\n/story map PLACE shows one."
}

// pictures is how many pictures an answer has.
func pictures(res toolResult) (n int) {
	for _, c := range res.Content {
		if c.Type == "image" {
			n++
		}
	}
	return n
}

// TestPlaceMapPosts: the first place opened posts the line that says
// /story map is open and the map, before the question, and the next one
// the map again, its places named; /story map shows it, and with a place
// that one's pictures.
func TestPlaceMapPosts(t *testing.T) {
	r := placesRig(t)
	r.begin(t)
	for _, s := range []string{"map", "map mill"} {
		if got := words(r.story(s, aliceDM, alice, false)); got != noMapYet {
			t.Errorf("/story %s at the start: %q", s, got)
		}
	}
	posted, first := r.inkMapPlay(2)
	if !slices.Equal(mapsIn(posted), []string{unlocked, placesPost("The mill")}) {
		t.Fatalf("the first place: %q", posted)
	}
	hi := slices.IndexFunc(posted, func(s string) bool { return strings.Contains(s, "Hi ") })
	if at := slices.Index(posted, unlocked); hi < 0 || at < hi || posted[len(posted)-1] != "_[Choices]_" {
		t.Errorf("the map not after its line and before the question: %q", posted)
	}
	res := r.story("map", aliceDM, alice, false)
	if !strings.HasPrefix(words(res), "**Places:** The mill\n") || pictures(res) != 1 || res.Content[len(res.Content)-1].Data != first[0].data {
		t.Errorf("/story map: %q, %d pictures", words(res), pictures(res))
	}
	for _, s := range []string{"map mill", "Map The Mill"} {
		if res := r.story(s, aliceDM, alice, false); !strings.Contains(words(res), "**The mill**\nIt grinds oats.") || pictures(res) != 2 {
			t.Errorf("/story %s: %q, %d pictures", s, words(res), pictures(res))
		}
	}
	if got := words(r.story("map pond", aliceDM, alice, false)); !strings.HasPrefix(got, "There is no such place") {
		t.Errorf("/story map of a place not opened: %q", got)
	}
	if posted, _ := r.inkMapPlay(1); len(posted) > 0 {
		t.Errorf("the commands posted %q", posted)
	}
	r.toChapter(t)
	posted, second := r.inkMapPlay(5)
	if !slices.Equal(mapsIn(posted), []string{placesPost("The mill, The pond")}) || second[0].data == first[0].data {
		t.Fatalf("the second place: %q", posted)
	}
	if got := words(r.story("map the", aliceDM, alice, false)); got != "Which one: The mill, The pond?" {
		t.Errorf("/story map of either: %q", got)
	}
}

// TestPlaceMapFails: a map that can't be drawn doesn't stop the story.
func TestPlaceMapFails(t *testing.T) {
	r := placesRig(t)
	r.begin(t)
	r.s.mu.Lock()
	m := r.s.stories[r.english()].Map.(*unityMap)
	m.data = filepath.Join(r.dir, "gone.apk") + "!data.unity3d"
	r.s.mu.Unlock()
	posted, _ := r.inkMapPlay(10)
	if len(posted) == 0 || posted[len(posted)-1] != "_[Choices]_" || slices.ContainsFunc(posted, func(s string) bool { return strings.HasPrefix(s, "🗺") }) {
		t.Errorf("posted %q", posted)
	}
	if got := words(r.story("map", aliceDM, alice, false)); got != "The map can't be drawn right now." {
		t.Errorf("/story map: %q", got)
	}
}

// TestPlaceMapPicture: the map is drawn from the build's own pictures,
// each where the scene has it, in both languages alike, and from the
// story cache too; a slim copy keeps it.
func TestPlaceMapPicture(t *testing.T) {
	resetCanvasGames(t)
	dir := t.TempDir()
	apk := nodesAPKOf(t, dir, nct.WithMap())
	r := newRig(t, nil)
	draw := func(st *story.Story, refs ...string) *image.RGBA {
		t.Helper()
		m, ok := st.Map.(*unityMap)
		if !ok {
			t.Fatalf("map %T", st.Map)
		}
		img, err := m.picture(refs)
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	var pix [][]byte
	for _, cached := range []bool{false, true} {
		vs, _ := scanFolder(dir)
		reads, hit := r.s.packageReads(vs, func() {})
		if hit != cached || len(reads) != 2 {
			t.Fatalf("hit %v, %d stories", hit, len(reads))
		}
		for _, rd := range reads {
			st := rd.st
			img := draw(st, "mill")
			pix = append(pix, img.Pix)
			// Its frame, at the scale of its longer side.
			x0, y0, _, y1 := st.Map.(*unityMap).nodes(true).Map().Frame()
			k := unityMapSide / (y1 - y0)
			if img.Rect.Dx() != unityMapSide || img.Rect.Dy() != unityMapSide {
				t.Fatalf("%v", img.Rect)
			}
			at := func(img *image.RGBA, x, y float64) [4]uint8 {
				c := img.RGBAAt(int((x-x0)*k), int((y1-y)*k))
				return [4]uint8{c.R, c.G, c.B, c.A}
			}
			both := draw(st, "mill", "pond")
			for _, c := range []struct {
				img  *image.RGBA
				x, y float64
				want [4]uint8
				what string
			}{
				{img, 0, 0, nct.Ground, "the ground"},
				{img, -0.9, 1.3, nct.Mark, "the first mark"},
				{img, -1, 0.9, nct.Ground, "below the mark"},
				// The hut, square in a rectangle of two by one.
				{img, 0.6, -0.9, nct.Hut, "the hut"},
				{img, 0.4, -0.9, nct.Ground, "beside the hut"},
				{both, 0.6, -0.9, nct.Ground, "the hut gone"},
				{both, 1, -0.9, nct.Mark, "the pond's mark"},
			} {
				if got := at(c.img, c.x, c.y); got != c.want {
					t.Errorf("cached %v, %s: %v, want %v", cached, c.what, got, c.want)
				}
			}
		}
	}
	for _, p := range pix[1:] {
		if !slices.Equal(p, pix[0]) {
			t.Error("one map is not as the others")
		}
	}
	dest := filepath.Join(t.TempDir(), "slim.apk")
	if out, code := slimOut("-v", apk, "-o", dest); code != 0 || !strings.Contains(out, "plays the same: 2 stories") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
}

// fixedPlaces is a placer that has a place opened by each line of opens.
type fixedPlaces struct {
	fakeMap
	lines int
	opens []int
}

func (f *fixedPlaces) with(_ []byte, left int) story.Vars {
	var refs []string
	for _, at := range f.opens {
		if at < f.lines-left {
			refs = append(refs, string(rune('a'+at)))
		}
	}
	return placeVars(refs)
}
func (*fixedPlaces) wait()                               {}
func (*fixedPlaces) places(story.Vars) []nodechat.Opened { return nil }

// TestPlacedAt: the map goes after the line that opens the last place,
// but not within a gallery, nor right after one of the reader's.
func TestPlacedAt(t *testing.T) {
	var gallery []string
	for _, pic := range []string{"p/1.png", "p/2.png", "p/3.png"} {
		gallery = append(gallery, waitMark+spansText([]story.Span{{}})+waitMark+pictureMark+pic+pictureMark+"**Alice:**")
	}
	if len(galleryOf(gallery)) != 3 {
		t.Fatal("no gallery")
	}
	lines := slices.Concat([]string{"**Alice:** Hi"}, gallery, []string{playerMark + "Nice", "**Alice:** Yes"})
	for _, c := range []struct {
		opens []int
		want  int
	}{{[]int{0}, 1}, {[]int{1}, 4}, {[]int{0, 2}, 4}, {[]int{4}, 6}, {[]int{5}, 6}, {nil, -1}} {
		f := &fixedPlaces{lines: len(lines), opens: c.opens}
		if got := placedAt(f, nil, lines, f.with(nil, 0)); got != c.want {
			t.Errorf("opened by %v: at %d, want %d", c.opens, got, c.want)
		}
	}
}

// TestDrawSheet: sheets are tinted, tiled, cut at their borders and
// turned, and two side by side show no seam.
func TestDrawSheet(t *testing.T) {
	red, blue := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}
	src := image.NewRGBA(image.Rect(0, 0, 8, 8)) // red, its left two blue
	for y := range 8 {
		for x := range 8 {
			src.SetRGBA(x, y, red)
			if x < 2 {
				src.SetRGBA(x, y, blue)
			}
		}
	}
	var white [4]float64
	for i := range white {
		white[i] = 1
	}
	size := [2]float64{8, 8}
	pic := func(s nodechat.Sheet, w, h float64, tint [4]float64) nodechat.Drawn {
		s.Size, s.Unit = size, 1
		return nodechat.Drawn{Sheet: &s, Color: tint, W: w, H: h}
	}
	up := func(x, y float64) [6]float64 { return [6]float64{1, 0, x, 0, -1, y} }
	at := func(img *image.RGBA, x, y int, want color.RGBA, what string) {
		t.Helper()
		if got := img.RGBAAt(x, y); got != want {
			t.Errorf("%s, at (%d, %d): %v, want %v", what, x, y, got, want)
		}
	}
	page := func() *image.RGBA { return image.NewRGBA(image.Rect(0, 0, 40, 40)) }

	img := page()
	drawSheet(img, pic(nodechat.Sheet{}, 32, 8, white), up(0, 8), src)
	at(img, 5, 4, blue, "stretched")
	at(img, 12, 4, red, "stretched")
	img = page()
	drawSheet(img, pic(nodechat.Sheet{Border: [4]float64{2, 0, 2, 0}}, 32, 8, white), up(0, 8), src)
	at(img, 1, 4, blue, "its border kept")
	at(img, 4, 4, red, "past its border")
	img = page()
	drawSheet(img, pic(nodechat.Sheet{Repeat: true}, 32, 32, white), up(0, 32), src)
	at(img, 16, 4, blue, "tiled")
	at(img, 20, 20, red, "tiled")
	img = page()
	drawSheet(img, pic(nodechat.Sheet{}, 8, 8, [4]float64{0.2, 0.5, 0.5, 1}), up(0, 8), src)
	at(img, 6, 4, color.RGBA{51, 0, 0, 255}, "tinted")
	img = page()
	drawSheet(img, pic(nodechat.Sheet{}, 8, 8, white), [6]float64{0, 1, 0, 1, 0, 0}, src) // across goes down
	at(img, 4, 0, blue, "turned")
	at(img, 4, 6, red, "turned")
	img = page()
	for _, x := range []float64{0, 10.3} {
		drawSheet(img, pic(nodechat.Sheet{}, 10.3, 20, white), up(x, 20), nil)
	}
	for x := range 20 {
		at(img, x, 10, color.RGBA{255, 255, 255, 255}, "a seam")
	}
	// Half a square, up and to the left.
	mesh := []unity.MeshPoint{{X: 0, Y: 0, Color: white}, {X: 0, Y: 8, Color: white}, {X: 8, Y: 8, Color: white}}
	img = page()
	drawSheet(img, pic(nodechat.Sheet{Mesh: mesh}, 32, 32, [4]float64{1, 0, 0, 1}), up(0, 32), nil)
	at(img, 5, 5, red, "a mesh")
	at(img, 28, 28, color.RGBA{}, "beside a mesh")
	// Ones with no size or no sense draw nothing, and don't fail.
	for _, m := range [][6]float64{{}, {math.NaN(), 0, 0, 0, 1, 0}, {1, 0, 1e18, 0, 1, 0}} {
		drawSheet(page(), pic(nodechat.Sheet{}, 8, 8, white), m, src)
	}
}
