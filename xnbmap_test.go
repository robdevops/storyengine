package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/xnb"
	"github.com/robdevops/storyengine/story"
)

// xnbOf is an uncompressed XNB file holding img, premultiplied RGBA, as
// a Color texture.
func xnbOf(img *image.RGBA) []byte {
	const reader = "Microsoft.Xna.Framework.Content.Texture2DReader"
	p := []byte{1, byte(len(reader))}
	p = append(p, reader...)
	p = binary.LittleEndian.AppendUint32(p, 0)
	p = append(p, 0, 1) // no shared resources; the first reader
	w, h := img.Rect.Dx(), img.Rect.Dy()
	for _, v := range []int{0, w, h, 1, 4 * w * h} {
		p = binary.LittleEndian.AppendUint32(p, uint32(v))
	}
	for y := range h {
		o := img.PixOffset(img.Rect.Min.X, img.Rect.Min.Y+y)
		p = append(p, img.Pix[o:o+4*w]...)
	}
	b := []byte{'X', 'N', 'B', 'a', 5, 0, 0, 0, 0, 0}
	b = append(b, p...)
	binary.LittleEndian.PutUint32(b[6:], uint32(len(b)))
	return b
}

// mapFixture is an invented package's map files: JSON, textures by
// entry, and the ink globals that can move on it.
type mapFixture struct {
	jsons      map[string][]byte
	files      map[string][]byte
	candidates map[string][]int
	strings    map[string]string
	reads      map[string]int
}

// textures is f's texture index, its reads counted.
func (f *mapFixture) textures() TextureIndex {
	ti := TextureIndex{Size: map[string]image.Point{}}
	for name, b := range f.files {
		w, h, err := xnb.Header(b)
		if err != nil {
			panic(err)
		}
		ti.Size[name] = image.Pt(w, h)
	}
	ti.Read = func(entry string, limit uint64) ([]byte, error) {
		f.reads[entry]++
		b, ok := f.files[entry]
		if !ok {
			return nil, fmt.Errorf("%s: no such file", entry)
		}
		return b, nil
	}
	return ti
}

// The fixture's tiles: side tileSide, in a world cols tiles across, a
// gradient whose seams continue.
const tileSide = 64

// gradientTile is tile t of a world cols by rows tiles: red rising to
// the right, green down, so neighbouring tiles' edges continue each
// other.
func gradientTile(t, cols, rows int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, tileSide, tileSide))
	ox, oy := t%cols*tileSide, t/cols*tileSide
	for y := range tileSide {
		for x := range tileSide {
			o := img.PixOffset(x, y)
			img.Pix[o] = byte((ox + x) * 255 / (cols*tileSide - 1))
			img.Pix[o+1] = byte((oy + y) * 255 / (rows*tileSide - 1))
			img.Pix[o+2] = 100
			img.Pix[o+3] = 255
		}
	}
	return img
}

// maskArt is white-mask path art w by h, opaque inside a one-pixel
// clear margin.
func maskArt(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			copy(img.Pix[img.PixOffset(x, y):], []byte{255, 255, 255, 255})
		}
	}
	return img
}

// The fixture's world, 2 by 2 tiles of 64 px, world pixels in comments.
var fixtureSpots = map[string][3]int{
	"1": {0, 8, 8}, "2": {0, 20, 8}, "3": {0, 40, 8},
	"4":  {0, 10, 30}, // (10, 30)
	"5":  {1, 10, 10},
	"6":  {1, 30, 10},
	"7":  {1, 10, 30}, // (74, 30)
	"8":  {3, 10, 10}, // (74, 74)
	"9":  {3, 40, 40}, // (104, 104)
	"10": {2, 30, 40}, // (30, 104)
	"11": {2, 10, 10},
	"12": {2, 50, 50},
}

func newMapFixture() *mapFixture {
	links := map[string]any{
		"4-7":  []int{0, 42, 30}, // a line from 4 to 7
		"8-9":  []int{3, 25, 25},
		"c-10": []int{2, 30, 20},
		"7-11": []string{"8-9", "c-10"},
		"7-10": []string{"7-11"}, // a composite of a composite
	}
	doc := map[string]any{
		"Spots": fixtureSpots,
		"Links": links,
		"Extra": map[string][3]int{"101": {1, 50, 50}, "102": {3, 5, 60}, "103": {0, 60, 60}},
		"Title": "Alice and Bob",
	}
	b, _ := json.Marshal(doc)
	f := &mapFixture{
		jsons: map[string][]byte{
			"assets/g/data/world.json": append([]byte("\xef\xbb\xbf"), b...),
			"assets/g/data/other.json": []byte(`{"Alice": {"1": "Bob"}, "list": [1, 2, 3]}`),
		},
		files:      map[string][]byte{},
		candidates: map[string][]int{"spot": {2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, "door": {1, 50}},
		strings:    map[string]string{"greeting": "Hi Bob"},
		reads:      map[string]int{},
	}
	for t := range 4 {
		f.files[fmt.Sprintf("assets/g/mosaic/slab%d.xnb", t)] = xnbOf(gradientTile(t, 2, 2))
	}
	f.files["assets/g/trails/4-7.xnb"] = xnbOf(maskArt(60, 6))
	f.files["assets/g/trails/8-9.xnb"] = xnbOf(maskArt(30, 30))
	f.files["assets/g/trails/c-10.xnb"] = xnbOf(maskArt(6, 30))
	f.files["assets/g/ui/4-7.xnb"] = xnbOf(maskArt(8, 8))
	f.files["assets/g/ui/icon0.xnb"] = xnbOf(maskArt(8, 8))
	f.files["assets/g/ui/icon1.xnb"] = xnbOf(maskArt(8, 8))
	for id := range fixtureSpots {
		f.strings["spot-name-"+id] = "Place " + id
		f.strings["spot-about-"+id] = "A long description of the place Alice is at, number " + id
	}
	return f
}

func (f *mapFixture) find(t *testing.T) (*inkMap, []string) {
	t.Helper()
	m, notes := findMap(f.jsons, f.textures(), f.candidates, f.strings)
	noFixtureNames(t, notes...)
	return m, notes
}

// fixtureNames are the fixture's names, which no note or error can
// hold.
var fixtureNames = []string{"Spots", "Links", "Extra", "spot", "door", "world", "mosaic", "slab", "trails", "icon", "strip", "assets", "Place", "Alice"}

func noFixtureNames(t *testing.T, texts ...string) {
	t.Helper()
	for _, s := range texts {
		for _, n := range fixtureNames {
			if strings.Contains(s, n) {
				t.Errorf("%q holds the fixture's name %q", s, n)
			}
		}
	}
}

func TestFindMap(t *testing.T) {
	f := newMapFixture()
	m, notes := f.find(t)
	if m == nil {
		t.Fatalf("no map: %q", notes)
	}
	l := m.layout()
	if l.File != "assets/g/data/world.json" || len(l.Points) != 12 || l.Refs != 3 || len(l.Paths) != 3 || len(l.Groups) != 2 {
		t.Errorf("tables: file %q, %d points, %d refs, %d simple, %d composite", l.File, len(l.Points), l.Refs, len(l.Paths), len(l.Groups))
	}
	if l.Points[7] != (mapPoint{1, 10, 30}) || l.Paths["4-7"] != (mapPoint{0, 42, 30}) {
		t.Errorf("points read as %v, paths as %v", l.Points[7], l.Paths["4-7"])
	}
	if l.Cols != 2 || l.Side != tileSide || !slices.Equal(l.Tiles, []string{"assets/g/mosaic/slab0.xnb", "assets/g/mosaic/slab1.xnb", "assets/g/mosaic/slab2.xnb", "assets/g/mosaic/slab3.xnb"}) {
		t.Errorf("tiles %q, %d across, side %d", l.Tiles, l.Cols, l.Side)
	}
	if len(l.Art) != 3 || l.Art["4-7"] != "assets/g/trails/4-7.xnb" || l.Art["c-10"] != "assets/g/trails/c-10.xnb" {
		t.Errorf("art %v", l.Art)
	}
	if m.variable() != "spot" || l.Names != "spot-name-" {
		t.Errorf("variable %q, names %q", m.variable(), l.Names)
	}
	if len(notes) != 5 {
		t.Errorf("notes: %q", notes)
	}
	want := []string{"assets/g/data/world.json", "assets/g/trails/4-7.xnb", "assets/g/trails/8-9.xnb", "assets/g/trails/c-10.xnb",
		"assets/g/mosaic/slab0.xnb", "assets/g/mosaic/slab1.xnb", "assets/g/mosaic/slab2.xnb", "assets/g/mosaic/slab3.xnb"}
	slices.Sort(want)
	if got := m.files(); !slices.Equal(got, want) {
		t.Errorf("files %q, want %q", got, want)
	}

	// The layout survives JSON, as a cache keeps it.
	b, err := json.Marshal(l)
	if err != nil {
		t.Fatal(err)
	}
	var back inkMapLayout
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.Points[7] != l.Points[7] || back.Cols != 2 || back.Groups["7-10"][0] != "7-11" {
		t.Errorf("layout read back as %+v", back)
	}
}

// TestTileGrid: the 2 by 2 tiles' seams continue at 2 across, and 4
// across scores far higher, as does 1; a row of 4 tiles is 4 across.
func TestTileGrid(t *testing.T) {
	f := newMapFixture()
	ti := f.textures()
	tiles := []string{"assets/g/mosaic/slab0.xnb", "assets/g/mosaic/slab1.xnb", "assets/g/mosaic/slab2.xnb", "assets/g/mosaic/slab3.xnb"}
	cols, seam, inside, why := tileGrid(ti, tiles, tileSide)
	if cols != 2 || seam > 2*inside {
		t.Fatalf("grid %d, seam %.2f, inside %.2f: %s", cols, seam, inside, why)
	}
	var edges []tileEdges
	for i := range 4 {
		img := gradientTile(i, 2, 2)
		edges = append(edges, edgesOf(img))
	}
	scores := gridScores(edges)
	if len(scores) != 3 || scores[4] < mapSeamOthers*scores[2] || scores[1] < mapSeamOthers*scores[2] {
		t.Errorf("scores %v", scores)
	}

	row := map[string][]byte{}
	for i := range 4 {
		row[fmt.Sprintf("r/strip%d.xnb", i)] = xnbOf(gradientTile(i, 4, 1))
	}
	rf := &mapFixture{files: row, reads: map[string]int{}}
	if cols, _, _, why := tileGrid(rf.textures(), slices.Sorted(maps.Keys(row)), tileSide); cols != 4 {
		t.Errorf("a row of 4: %d across (%s)", cols, why)
	}

	// Flat tiles: every grid fits as well, so none is taken.
	flat := map[string][]byte{}
	for i := range 4 {
		img := image.NewRGBA(image.Rect(0, 0, tileSide, tileSide))
		for o := range img.Pix {
			img.Pix[o] = 255
		}
		flat[fmt.Sprintf("f/flat%d.xnb", i)] = xnbOf(img)
	}
	ff := &mapFixture{files: flat, reads: map[string]int{}}
	if cols, _, _, why := tileGrid(ff.textures(), slices.Sorted(maps.Keys(flat)), tileSide); cols != 0 {
		t.Errorf("flat tiles: %d across", cols)
	} else {
		noFixtureNames(t, why)
	}
}

// edgesOf is img's edges, as tileGrid reads them.
func edgesOf(img *image.RGBA) tileEdges {
	s := img.Rect.Dx()
	px := func(x, y int) []byte { o := img.PixOffset(x, y); return img.Pix[o : o+3] }
	var e tileEdges
	for i := range s {
		e.left = append(e.left, px(0, i)...)
		e.right = append(e.right, px(s-1, i)...)
		e.top = append(e.top, px(i, 0)...)
		e.bottom = append(e.bottom, px(i, s-1)...)
	}
	return e
}

// TestMapLastComma: a map file with a comma after the last thing of an
// object or list, as a .NET app's own reader takes it, is read the same;
// one in a text stays.
func TestMapLastComma(t *testing.T) {
	f := newMapFixture()
	const name = "assets/g/data/world.json"
	want, ok := readMapFile(f.jsons[name])
	loose := regexp.MustCompile(`([}\]])`).ReplaceAll(f.jsons[name], []byte(",\n $1"))
	if got, ok2 := readMapFile(loose); !ok || !ok2 || !reflect.DeepEqual(got, want) {
		t.Errorf("read %t, with commas %t, or not the same", ok, ok2)
	}
	if got := string(noLastCommas([]byte(`{"a\",}": "b,]", "c": [1, 2, ], }`))); got != `{"a\",}": "b,]", "c": [1, 2 ] }` {
		t.Errorf("%s", got)
	}
}

// TestFindMapNone: what makes the map unclear gives no map, with a
// reason that names nothing of the package's.
func TestFindMapNone(t *testing.T) {
	cases := map[string]func(f *mapFixture){
		"shuffled tiles": func(f *mapFixture) {
			a, b := f.files["assets/g/mosaic/slab1.xnb"], f.files["assets/g/mosaic/slab2.xnb"]
			f.files["assets/g/mosaic/slab1.xnb"], f.files["assets/g/mosaic/slab2.xnb"] = b, a
		},
		"reversed tiles": func(f *mapFixture) {
			for i := range 4 {
				f.files[fmt.Sprintf("assets/g/mosaic/slab%d.xnb", i)] = xnbOf(gradientTile(3-i, 2, 2))
			}
		},
		"second qualifying json": func(f *mapFixture) {
			f.jsons["assets/g/data/copy.json"] = f.jsons["assets/g/data/world.json"]
		},
		"no json": func(f *mapFixture) {
			delete(f.jsons, "assets/g/data/world.json")
		},
		"a gap in the tiles' numbers": func(f *mapFixture) {
			f.files["assets/g/mosaic/slab4.xnb"] = f.files["assets/g/mosaic/slab3.xnb"]
			delete(f.files, "assets/g/mosaic/slab3.xnb")
		},
		"two tile sets": func(f *mapFixture) {
			for i := range 4 {
				f.files[fmt.Sprintf("assets/g/copy/slab%d.xnb", i)] = f.files[fmt.Sprintf("assets/g/mosaic/slab%d.xnb", i)]
			}
		},
		"a point off the tiles": func(f *mapFixture) {
			f.jsons["assets/g/data/world.json"] = []byte(`{"Spots": {"4": [0, 10, 30], "7": [9, 10, 30]}, "Links": {"4-7": [0, 42, 30]}}`)
		},
		"too little art": func(f *mapFixture) {
			delete(f.files, "assets/g/trails/8-9.xnb")
			delete(f.files, "assets/g/trails/c-10.xnb")
		},
		"no variable": func(f *mapFixture) {
			f.candidates = map[string][]int{"door": {1, 50}}
		},
		"two variables": func(f *mapFixture) {
			f.candidates["door"] = []int{1, 2}
		},
		"endpoints mostly elsewhere": func(f *mapFixture) {
			f.jsons["assets/g/data/world.json"] = []byte(`{"Spots": {"4": [0, 10, 30], "7": [1, 10, 30]}, "Links": {"4-7": [0, 42, 30], "5-6": [0, 1, 1], "8-9": [0, 1, 1]}}`)
		},
		"a composite naming no key": func(f *mapFixture) {
			f.jsons["assets/g/data/world.json"] = []byte(`{"Spots": {"4": [0, 10, 30], "7": [1, 10, 30]}, "Links": {"4-7": ["9-9"]}}`)
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := newMapFixture()
			change(f)
			m, notes := f.find(t)
			if m != nil {
				t.Fatalf("a map, notes %q", notes)
			}
			if len(notes) == 0 || !strings.HasPrefix(notes[len(notes)-1], "no journey map: ") {
				t.Errorf("notes %q", notes)
			}
		})
	}
}

// fixtureMap is the fixture's map.
func fixtureMap(t *testing.T) (*inkMap, *mapFixture) {
	t.Helper()
	f := newMapFixture()
	m, notes := f.find(t)
	if m == nil {
		t.Fatalf("no map: %q", notes)
	}
	return m, f
}

func journeyVars(j string, ended bool) story.Vars {
	v := story.Vars{journeyVar: j, "spot": 3.0}
	if ended {
		v[endedVar] = 1.0
	}
	return v
}

func TestInkMapDrawing(t *testing.T) {
	m, f := fixtureMap(t)
	pathsOf := func(d *mapDrawing) []image.Rectangle {
		var out []image.Rectangle
		for _, p := range d.paths {
			out = append(out, p.at)
		}
		return out
	}
	draw := func(j string, ended bool) *mapDrawing {
		t.Helper()
		d, err := m.drawing(journeyVars(j, ended))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	// 4 to 7 draws its link, centred at (42, 30).
	d := draw("4,7", false)
	if got := pathsOf(d); !slices.Equal(got, []image.Rectangle{image.Rect(12, 27, 72, 33)}) {
		t.Errorf("4,7 draws %v", got)
	}
	if !slices.Equal(d.dots, []image.Point{{10, 30}, {74, 30}}) || d.current == nil || *d.current != (image.Point{74, 30}) {
		t.Errorf("4,7 marks %v, current %v", d.dots, d.current)
	}

	// No reverse lookup: 7 to 4 draws nothing, nor does a missing key.
	if d := draw("7,4", false); len(d.paths) != 0 {
		t.Errorf("7,4 draws %v", pathsOf(d))
	}
	if d := draw("10,12", false); len(d.paths) != 0 || len(d.dots) != 2 {
		t.Errorf("10,12 draws %v, marks %v", pathsOf(d), d.dots)
	}

	// A composite of a composite: 7 to 10 draws 8-9 and c-10, and 8 and
	// 9, off the journey, are fake-visited; 11, a composite's part, is
	// not.
	d = draw("4,7,10", false)
	if got := len(d.paths); got != 3 {
		t.Errorf("4,7,10 draws %d paths", got)
	}
	if want := []image.Point{{10, 30}, {74, 30}, {30, 104}, {74, 74}, {104, 104}}; !slices.Equal(d.dots, want) {
		t.Errorf("4,7,10 marks %v, want %v", d.dots, want)
	}
	if *d.current != (image.Point{30, 104}) {
		t.Errorf("current %v", d.current)
	}
	if f.reads["assets/g/trails/8-9.xnb"] == 0 || f.reads["assets/g/ui/4-7.xnb"] != 0 {
		t.Errorf("reads %v", f.reads)
	}

	// Ended: every point marked, no current one, paths as travelled.
	d = draw("4,7", true)
	if len(d.dots) != 12 || d.current != nil || len(d.paths) != 1 {
		t.Errorf("ended marks %d, current %v, %d paths", len(d.dots), d.current, len(d.paths))
	}
	if d.crop != image.Rect(0, 0, 128, 128) || len(d.tiles) != 4 || d.base.Rect.Size() != d.crop.Size() {
		t.Errorf("ended crop %v, %d tiles", d.crop, len(d.tiles))
	}

	for _, p := range []image.Point{{0, 0}, {63, 64}, {64, 63}, {127, 127}, {100, 20}} {
		want := gradientTile(p.Y/tileSide*2+p.X/tileSide, 2, 2).RGBAAt(p.X%tileSide, p.Y%tileSide)
		if got := d.base.RGBAAt(p.X, p.Y); got != want {
			t.Errorf("the base at %v is %v, want %v", p, got, want)
		}
	}

	// Only the tiles in view are decoded.
	for k := range f.reads {
		delete(f.reads, k)
	}
	d = draw("5,6", false)
	if !slices.Equal(d.tiles, []int{0, 1}) || f.reads["assets/g/mosaic/slab2.xnb"] != 0 || f.reads["assets/g/mosaic/slab3.xnb"] != 0 {
		t.Errorf("5,6 crop %v decodes tiles %v", d.crop, d.tiles)
	}
}

// TestMapID: only canonical numbers are ids.
func TestMapID(t *testing.T) {
	for s, want := range map[string]int{"0": 0, "7": 7, "12": 12} {
		if n, ok := mapID(s); !ok || n != want {
			t.Errorf("mapID(%q) = %d, %v", s, n, ok)
		}
	}
	for _, s := range []string{"07", "00", "", "-1", "+1", "1a", " 1"} {
		if _, ok := mapID(s); ok {
			t.Errorf("mapID(%q) is an id", s)
		}
	}
	if _, ok := readPointTable(map[string]json.RawMessage{"07": json.RawMessage("[0,1,1]")}); ok {
		t.Error("a padded key read as a point table")
	}
}

// TestMapCropShortWorld: in a world too short for the shape, the long
// side is cut back to 4:3 where the box allows it, and the box is never
// cut.
func TestMapCropShortWorld(t *testing.T) {
	world := image.Rect(0, 0, 400, 100) // 4 by 1 tiles of 100
	for _, c := range []struct {
		box, want image.Rectangle
	}{
		// Fits at 4:3: 100 high, 134 across, around the box.
		{image.Rect(150, 40, 250, 60), image.Rect(133, 0, 267, 100)},
		// Wider than 4:3 of the world's height: the box, whole.
		{image.Rect(50, 40, 350, 60), image.Rect(50, 0, 350, 100)},
	} {
		got := mapCrop(c.box, 100, world)
		if got != c.want {
			t.Errorf("mapCrop(%v) = %v, want %v", c.box, got, c.want)
		}
		if !c.box.In(got) || !got.In(world) {
			t.Errorf("mapCrop(%v) = %v cuts the box or leaves the world", c.box, got)
		}
	}
	// And a tall, narrow world.
	tall := image.Rect(0, 0, 100, 400)
	got := mapCrop(image.Rect(40, 150, 60, 250), 100, tall)
	if got != image.Rect(0, 133, 100, 267) {
		t.Errorf("tall: %v", got)
	}
}

func TestMapCrop(t *testing.T) {
	world := image.Rect(0, 0, 1000, 800)
	cases := []struct {
		box, want image.Rectangle
	}{
		// A point: a tile (100) across, padded by a quarter tile first.
		{image.Rect(500, 400, 501, 401), image.Rect(451, 351, 551, 451)},
		// Wide: padded by 10% across, then made 4:3.
		{image.Rect(100, 300, 700, 340), image.Rect(40, 50, 760, 590)},
		// Near the edge: moved inside.
		{image.Rect(0, 0, 1, 1), image.Rect(0, 0, 100, 100)},
		// Larger than the world: cut to it.
		{image.Rect(-50, -50, 1100, 900), world},
		{image.Rectangle{}, world},
	}
	for _, c := range cases {
		got := mapCrop(c.box, 100, world)
		if got != c.want {
			t.Errorf("mapCrop(%v) = %v, want %v", c.box, got, c.want)
		}
		if a := float64(got.Dx()) / float64(got.Dy()); got != world && (a > mapAspect+0.01 || a < 1/mapAspect-0.01) {
			t.Errorf("mapCrop(%v) = %v, aspect %.2f", c.box, got, a)
		}
	}
}

func TestInkMapRender(t *testing.T) {
	m, _ := fixtureMap(t)
	decode := func(j string, ended bool) (*image.RGBA, *mapDrawing) {
		t.Helper()
		b, mime, err := m.render(journeyVars(j, ended))
		if err != nil {
			t.Fatal(err)
		}
		if mime != "image/png" {
			t.Fatalf("mime %q", mime)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		if w := img.Bounds().Dx(); w != mapWidth {
			t.Errorf("%s: width %d, want %d", j, w, mapWidth)
		}
		d, _ := m.drawing(journeyVars(j, ended))
		out := image.NewRGBA(img.Bounds())
		for y := range out.Rect.Dy() {
			for x := range out.Rect.Dx() {
				out.Set(x, y, img.At(x, y))
			}
		}
		return out, d
	}
	at := func(img *image.RGBA, d *mapDrawing, wx, wy float64) [3]int {
		s := float64(img.Rect.Dx()) / float64(d.crop.Dx())
		x, y := int((wx-float64(d.crop.Min.X))*s), int((wy-float64(d.crop.Min.Y))*s)
		o := img.PixOffset(x, y)
		return [3]int{int(img.Pix[o]), int(img.Pix[o+1]), int(img.Pix[o+2])}
	}
	dark := func(c [3]int) bool { return c[0] < 80 && c[1] < 80 && c[2] < 80 }

	img, d := decode("4,7", false)
	if c := at(img, d, 42, 30); !dark(c) {
		t.Errorf("4,7: the link's middle is %v", c)
	}
	if c := at(img, d, 10, 30); !dark(c) {
		t.Errorf("4,7: the visited dot is %v", c)
	}
	if c := at(img, d, 42, 45); dark(c) {
		t.Errorf("4,7: off the link is %v", c)
	}

	img, d = decode("7,4", false)
	if c := at(img, d, 42, 30); dark(c) {
		t.Errorf("7,4: the link 4-7 is drawn: %v", c)
	}

	img, d = decode("4,7,10", false)
	if c := at(img, d, 74, 74); !dark(c) {
		t.Errorf("4,7,10: the fake-visited dot is %v", c)
	}
	if c := at(img, d, 89, 89); !dark(c) {
		t.Errorf("4,7,10: the composite's first link is %v", c)
	}
	if c := at(img, d, 30, 84); !dark(c) {
		t.Errorf("4,7,10: the composite's second link is %v", c)
	}

	img, d = decode("4,7", true)
	if c := at(img, d, 50, 64+50); !dark(c) { // 12, never visited
		t.Errorf("ended: an unvisited point is %v", c)
	}
	if img.Rect.Dy() != mapWidth {
		t.Errorf("ended: %d high", img.Rect.Dy())
	}
}

func TestInkMapRenderErrors(t *testing.T) {
	m, f := fixtureMap(t)
	delete(f.files, "assets/g/mosaic/slab0.xnb")
	_, _, err := m.render(journeyVars("4,7", false))
	if err == nil {
		t.Fatal("no error for a missing tile")
	}
	noFixtureNames(t, err.Error())
	f.files["assets/g/mosaic/slab0.xnb"] = []byte("XNBa not one")
	f.files["assets/g/trails/4-7.xnb"] = []byte("damaged")
	_, _, err = m.render(journeyVars("4,7", false))
	if err == nil {
		t.Fatal("no error for damaged art")
	}
	noFixtureNames(t, err.Error())
	delete(f.files, "assets/g/trails/4-7.xnb")
	if _, _, err = m.render(journeyVars("4,7", false)); err == nil || !strings.Contains(err.Error(), "path art") {
		t.Errorf("missing art: %v", err)
	}
	noFixtureNames(t, fmt.Sprint(err))
}

// TestInkMapLook: the map opens at the first move and shows a new place
// on every move, a revisit included, and once more at the end.
func TestInkMapLook(t *testing.T) {
	m, _ := fixtureMap(t)
	if ok, places := m.look(journeyVars("", false), nil); ok || places != nil {
		t.Errorf("before a move: %v %q", ok, places)
	}
	if ok, places := m.look(story.Vars{}, nil); ok || places != nil {
		t.Errorf("no journey: %v %q", ok, places)
	}
	seen := map[string]bool{}
	keys := map[string]bool{}
	for _, j := range []string{"4", "4,7", "4,7,4", "4,7,4,7"} {
		ok, places := m.look(journeyVars(j, false), nil)
		if !ok || len(places) != 1 || seen[places[0]] {
			t.Errorf("%s: %v %q", j, ok, places)
		}
		seen[places[0]] = true
		k := m.key(journeyVars(j, false))
		if keys[k] {
			t.Errorf("%s: key %q again", j, k)
		}
		keys[k] = true
	}
	if _, places := m.look(journeyVars("4,7,4", false), nil); places[0] != "journey#3=4" {
		t.Errorf("places %q", places)
	}
	for _, j := range []string{"", "4,7"} {
		ok, places := m.look(journeyVars(j, true), nil)
		if !ok || !slices.Equal(places, []string{"journey#end"}) {
			t.Errorf("ended on %q: %v %q", j, ok, places)
		}
	}
	if m.key(journeyVars("4,7", true)) == m.key(journeyVars("4,7", false)) {
		t.Error("the key doesn't hold the ending")
	}
	if m.key(journeyVars("4,7", false)) != m.key(journeyVars("4, 7", false)) {
		t.Error("the key isn't the journey's")
	}
	if m.key(story.Vars{journeyVar: "4,7", "spot": 3.0}) != m.key(story.Vars{journeyVar: "4,7", "spot": 9.0}) {
		t.Error("the key depends on other variables")
	}
}

func TestInkMapCaption(t *testing.T) {
	m, _ := fixtureMap(t)
	for j, want := range map[string]string{"4,7": "Place 7", "7,10": "Place 10", "": ""} {
		if got := m.caption(journeyVars(j, false)); got != want {
			t.Errorf("caption on %q = %q, want %q", j, got, want)
		}
	}
	if got := m.caption(journeyVars("4,7", true)); got != "" {
		t.Errorf("ended: %q", got)
	}
}

// TestFindNames: key families split at the trailing digits, the stem
// keeping its dashes, so no id reads as negative.
func TestFindNames(t *testing.T) {
	points := pointTable{}
	for _, id := range []int{1, 2, 7} {
		points[id] = mapPoint{}
	}
	both := map[string]string{
		"spot-name-1": "One", "spot-name-2": "Two", "spot-name-7": "Seven",
		"spot-name--1": "Far one", "spot-name--2": "Far two", "spot-name--5": "Far five",
		"spot-about-1": "A long text about one", "spot-about-2": "A long text about two", "spot-about-7": "A long text about seven",
		"title": "Alice and Bob",
	}
	if stem, n := findNames(both, points); stem != "spot-name-" || n != 2 {
		t.Errorf("single dash covering: %q of %d", stem, n)
	}

	// Only the double-dash family covers the ids: it wins, read as
	// positive ids, though its values are longer.
	dbl := map[string]string{
		"spot-name-1": "One", "spot-name-2": "Two",
		"spot-name--1": "Far one", "spot-name--2": "Far two", "spot-name--7": "Far seven",
	}
	if stem, n := findNames(dbl, points); stem != "spot-name--" || n != 1 {
		t.Errorf("double dash covering: %q of %d", stem, n)
	}
	for k := range dbl {
		stem, id, ok := mapStem(k)
		if !ok || id < 0 || !strings.HasSuffix(stem, "-") {
			t.Errorf("mapStem(%q) = %q, %d, %v", k, stem, id, ok)
		}
	}
	if stem, id, _ := mapStem("spot-name--7"); stem != "spot-name--" || id != 7 {
		t.Errorf("mapStem: %q %d", stem, id)
	}
	if _, _, ok := mapStem("spot-name-"); ok {
		t.Error("a key with no digits has an id")
	}

	// Zero-padded ids aren't read: the caption rebuilds the key from
	// the id, so a padded family would name nothing.
	padded := map[string]string{"p01": "a", "p02": "b", "p07": "c", "q1": "Long one", "q2": "Long two", "q7": "Long seven"}
	if stem, n := findNames(padded, points); stem != "q" || n != 1 {
		t.Errorf("padded: %q of %d", stem, n)
	}

	// Bare numbers have no stem and are no family, wherever they sort;
	// the shortest-mean rule holds among the others.
	bare := map[string]string{
		"1": "a", "2": "b", "7": "c",
		"x1": "Long one", "x2": "Long two", "x7": "Long seven",
		"y1": "One", "y2": "Two", "y7": "Seven",
	}
	if stem, n := findNames(bare, points); stem != "y" || n != 2 {
		t.Errorf("bare: %q of %d", stem, n)
	}
	if stem, n := findNames(map[string]string{"1": "a", "2": "b", "7": "c"}, points); stem != "" || n != 0 {
		t.Errorf("bare only: %q of %d", stem, n)
	}

	// A tie: none.
	tie := map[string]string{"a1": "x", "a2": "x", "a7": "x", "b1": "y", "b2": "y", "b7": "y"}
	if stem, n := findNames(tie, points); stem != "" || n != 2 {
		t.Errorf("tie: %q of %d", stem, n)
	}

	// A map whose table has the double-dash family only uses it.
	f := newMapFixture()
	f.strings = map[string]string{}
	for id := range fixtureSpots {
		f.strings["spot-name--"+id] = "Far place " + id
		f.strings["spot-name-"+id+"x"] = "not a family member"
	}
	m, notes := f.find(t)
	if m == nil {
		t.Fatalf("no map: %q", notes)
	}
	if got := m.caption(journeyVars("4,7", false)); got != "Far place 7" {
		t.Errorf("caption %q", got)
	}

	// No family: the map stays, with no caption.
	f.strings = map[string]string{"greeting": "Hi Bob"}
	m, notes = f.find(t)
	if m == nil || m.caption(journeyVars("4,7", false)) != "" {
		t.Errorf("no names: map %v, notes %q", m != nil, notes)
	}
}
