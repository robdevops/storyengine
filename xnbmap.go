package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"maps"
	"math"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/robdevops/storyengine/internal/droid"
	"github.com/robdevops/storyengine/internal/resample"
	"github.com/robdevops/storyengine/internal/xnb"
	"github.com/robdevops/storyengine/story"
)

// A compiled-ink package's journey map: the package's own data and
// art, found by their shape alone, never by a file, key or variable
// name of the game's (docs/bots/formats/compiled-ink.md):
//
//   - a JSON file with point tables, each id an integer string and each
//     value [tile, x, y], and one path table, each key "p-q" and each
//     value [tile, x, y], a simple path drawn by the art of that name,
//     or a list of keys of the same table, a composite one;
//   - a tile set: N square textures of one size, a stem numbered 0 to
//     N-1, laid out in the grid whose tile edges continue each other;
//   - the folder of path art, placed by its centre;
//   - the ink global that moves the player on it;
//   - optionally, the strings-table key family that names the places.
//
// The engine follows that global and gives the journey in the reserved
// variables journeyVar and endedVar; inkMap draws it.

// The ink engine's reserved variables a map reads: the journey's
// destinations, comma-joined, and 1 once the story has ended. No ink
// name can start with \x01.
const (
	journeyVar = "\x01journey"
	endedVar   = "\x01ended"
)

// Detection thresholds: shape tests with wide margins over what the
// study measured (plan2 §6).
const (
	// mapEndpointShare is the least share of the path keys' numeric
	// parts that must be ids of the journey table.
	mapEndpointShare = 0.9
	// mapArtShare is the least share of simple path keys the path art
	// folder must have a picture for.
	mapArtShare = 0.9
	// mapSeamBaseline is how far over the inside-tile difference the
	// best grid's seam difference can be; mapSeamOthers is how many
	// times higher every other grid's must be.
	mapSeamBaseline = 2
	mapSeamOthers   = 4
)

// Drawing settings: storyengine's own style, not the game's; positions
// and the grid come from the package (plan2 §6).
const (
	// mapPadShare and the quarter tile are the padding around what is
	// shown: the larger of the two, on each side.
	mapPadShare = 0.1
	// mapAspect is the widest a map is, as width over height; the
	// tallest is its inverse.
	mapAspect = 4.0 / 3.0
	// mapDot, mapDotEdge, mapRing and mapRingWidth are the markers'
	// sizes, as fractions of the picture's width: a visited point's
	// dot and its light edge, and the current point's ring.
	mapDot       = 0.009
	mapDotEdge   = 0.004
	mapRing      = 0.024
	mapRingWidth = 0.007
)

// The map's colours: one dark fill for the paths and markers, and a
// light edge around the markers.
var (
	mapDark  = color.RGBA{0x1c, 0x1c, 0x1c, 0xff}
	mapLight = color.RGBA{0xf4, 0xf4, 0xf4, 0xff}
	// mapPathAlpha is the paths' opacity, of 255.
	mapPathAlpha = 204
)

// TextureIndex is a package's textures, as findMap reads them: each
// entry's size in pixels, by entry name, and how to read an entry, at
// most limit bytes of it.
type TextureIndex struct {
	Size map[string]image.Point
	Read func(entry string, limit uint64) ([]byte, error)
	// tiles, if set, keeps what tileGrid reads of each tile, so that the
	// variants of one package decode each tile once.
	tiles *tileMemo
}

// tileMemo is what tileGrid read of each tile of a package, by entry and
// side, for the package's variants to share.
type tileMemo struct {
	mu sync.Mutex
	m  map[tileKey]*tileOnce
}

type tileKey struct {
	entry string
	side  int
}

// tileOnce is one tile's read, done once: its edges and inside
// difference, or the reason the tile is refused.
type tileOnce struct {
	once  sync.Once
	edges tileEdges
	in    float64
	why   string
}

// mapPoint is a place on a map: a tile and a position in it, in pixels.
type mapPoint struct {
	T, X, Y int
}

// inkMapLayout is what findMap detects: all a map needs to be drawn,
// with no seam scoring again, so it can be kept in a cache.
type inkMapLayout struct {
	File   string              `json:"file"`             // the JSON entry
	Points map[int]mapPoint    `json:"points"`           // the journey table
	Refs   int                 `json:"refs,omitempty"`   // the reference points, counted
	Paths  map[string]mapPoint `json:"paths"`            // the simple paths, by key
	Groups map[string][]string `json:"groups,omitempty"` // the composite paths, by key
	Art    map[string]string   `json:"art"`              // the simple paths' art entries, by key
	Tiles  []string            `json:"tiles"`            // the tile entries, by number
	Side   int                 `json:"side"`             // the tiles' side, in pixels
	Cols   int                 `json:"cols"`             // the grid's width, in tiles
	Seam   float64             `json:"seam"`             // its seam difference
	Inside float64             `json:"inside"`           // the inside-tile difference
	Var    string              `json:"var"`              // the global that moves on it
	Names  string              `json:"names,omitempty"`  // the stem of the key family naming the points
}

// inkMap is a compiled-ink story's journey map: a mapper.
type inkMap struct {
	l     inkMapLayout
	read  func(entry string, limit uint64) ([]byte, error)
	names map[string]string // the variant's strings table
}

var (
	_ mapper    = (*inkMap)(nil)
	_ captioner = (*inkMap)(nil)
)

// newInkMap is the map laid out as l, its files read by read, its
// places named from the strings table names.
func newInkMap(l inkMapLayout, read func(string, uint64) ([]byte, error), names map[string]string) *inkMap {
	return &inkMap{l: l, read: read, names: names}
}

// variable is the ink global that moves the player on m.
func (m *inkMap) variable() string { return m.l.Var }

// layout is what was detected of m.
func (m *inkMap) layout() inkMapLayout { return m.l }

var (
	mapIDKey    = regexp.MustCompile(`^\d+$`)
	mapPathKey  = regexp.MustCompile(`^([^-]+)-([^-]+)$`)
	mapNumbered = regexp.MustCompile(`^(.*?)(\d+)$`)
)

// pointTable is a point table of a JSON file.
type pointTable map[int]mapPoint

// pathTable is a path table: simple paths and composite ones.
type pathTable struct {
	simple map[string]mapPoint
	groups map[string][]string
}

// mapFile is a JSON file that holds a map, as findMap reads it.
type mapFile struct {
	journey pointTable
	refs    []pointTable
	paths   pathTable
}

// jsonCommaRE is a string of JSON, or a comma after the last thing of an
// object or array.
var jsonCommaRE = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|,(\s*[}\]])`)

// noLastCommas is b without the commas after the last thing of an object
// or array, which a .NET app's own JSON reader takes.
func noLastCommas(b []byte) []byte {
	return jsonCommaRE.ReplaceAllFunc(b, func(m []byte) []byte {
		if m[0] == 0x2c { // a comma
			return m[1:]
		}
		return m
	})
}

// readMapFile reads b as a map's tables, by shape; false if it isn't
// one: a top-level object with point tables and exactly one path table,
// with at least mapEndpointShare of the path keys' numeric parts ids of
// one point table, the journey table.
func readMapFile(b []byte) (mapFile, bool) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	var top map[string]json.RawMessage
	if json.Unmarshal(b, &top) != nil && json.Unmarshal(noLastCommas(b), &top) != nil {
		return mapFile{}, false
	}
	var points []pointTable
	var paths []pathTable
	for _, k := range slices.Sorted(maps.Keys(top)) {
		var obj map[string]json.RawMessage
		if json.Unmarshal(top[k], &obj) != nil || len(obj) == 0 {
			continue
		}
		if p, ok := readPointTable(obj); ok {
			points = append(points, p)
		} else if p, ok := readPathTable(obj); ok {
			paths = append(paths, p)
		}
	}
	if len(points) == 0 || len(paths) != 1 {
		return mapFile{}, false
	}
	pt := paths[0]
	var ends []int
	for _, k := range slices.Concat(slices.Collect(maps.Keys(pt.simple)), slices.Collect(maps.Keys(pt.groups))) {
		m := mapPathKey.FindStringSubmatch(k)
		for _, part := range m[1:] {
			if n, ok := mapID(part); ok {
				ends = append(ends, n)
			}
		}
	}
	if len(ends) == 0 {
		return mapFile{}, false
	}
	best, bestN, tie := -1, 0, false
	for i, p := range points {
		n := 0
		for _, e := range ends {
			if _, ok := p[e]; ok {
				n++
			}
		}
		switch {
		case n > bestN:
			best, bestN, tie = i, n, false
		case n == bestN && n > 0:
			tie = true
		}
	}
	if best < 0 || tie || float64(bestN) < mapEndpointShare*float64(len(ends)) {
		return mapFile{}, false
	}
	f := mapFile{journey: points[best], paths: pt}
	for i, p := range points {
		if i != best {
			f.refs = append(f.refs, p)
		}
	}
	return f, true
}

// readTriple reads b as [t, x, y], three whole numbers, none below 0.
func readTriple(b json.RawMessage) (mapPoint, bool) {
	var v []float64
	if json.Unmarshal(b, &v) != nil || len(v) != 3 {
		return mapPoint{}, false
	}
	for _, x := range v {
		if x != math.Trunc(x) || x < 0 || x > math.MaxInt32 {
			return mapPoint{}, false
		}
	}
	return mapPoint{int(v[0]), int(v[1]), int(v[2])}, true
}

// readPointTable reads obj as a point table: integer-string keys, each
// value [t, x, y].
func readPointTable(obj map[string]json.RawMessage) (pointTable, bool) {
	out := pointTable{}
	for k, v := range obj {
		id, ok := mapID(k)
		if !ok {
			return nil, false
		}
		p, ok := readTriple(v)
		if !ok {
			return nil, false
		}
		out[id] = p
	}
	return out, true
}

// readPathTable reads obj as a path table: "p-q" keys, each value
// [t, x, y] or a list of keys of the same table.
func readPathTable(obj map[string]json.RawMessage) (pathTable, bool) {
	out := pathTable{simple: map[string]mapPoint{}, groups: map[string][]string{}}
	for k, v := range obj {
		if !mapPathKey.MatchString(k) {
			return pathTable{}, false
		}
		if p, ok := readTriple(v); ok {
			out.simple[k] = p
			continue
		}
		var keys []string
		if json.Unmarshal(v, &keys) != nil || len(keys) == 0 {
			return pathTable{}, false
		}
		out.groups[k] = keys
	}
	for _, keys := range out.groups {
		for _, k := range keys {
			if _, ok := obj[k]; !ok {
				return pathTable{}, false
			}
		}
	}
	return out, true
}

// mapID reads s as an id: a number written the one way strconv.Itoa
// writes it, so that the key rebuilt from the id is s; false for any
// other string, "07" included.
func mapID(s string) (int, bool) {
	if !mapIDKey.MatchString(s) {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil || strconv.Itoa(n) != s {
		return 0, false
	}
	return n, true
}

// mapStem splits a base name as `^(.*?)(\d+)$`: its stem, every
// character before the trailing digits, dashes included, and the
// number they make; false if it doesn't end in a digit.
func mapStem(name string) (string, int, bool) {
	m := mapNumbered.FindStringSubmatch(name)
	if m == nil {
		return "", 0, false
	}
	n, err := strconv.Atoi(m[2])
	if err != nil {
		return "", 0, false
	}
	return m[1], n, true
}

// baseName is entry's file name without its extension.
func baseName(entry string) string {
	b := path.Base(entry)
	return strings.TrimSuffix(b, path.Ext(b))
}

// findMap finds a compiled-ink package's journey map by shape, in its
// JSON files jsons, by entry name, and its textures; candidates are the
// ink globals that can move on it, each with the values it is assigned,
// and table the variant's strings table. Nil if there is none, or it
// is ambiguous. The notes say what was found, or why there is none, as
// counts only: never a name of the package's.
func findMap(jsons map[string][]byte, textures TextureIndex, candidates map[string][]int, table map[string]string) (*inkMap, []string) {
	var notes []string
	none := func(why string) (*inkMap, []string) {
		return nil, append(notes, "no journey map: "+why)
	}

	// The tables.
	var file string
	var f mapFile
	n := 0
	for _, name := range slices.Sorted(maps.Keys(jsons)) {
		if g, ok := readMapFile(jsons[name]); ok {
			file, f = name, g
			n++
		}
	}
	switch {
	case n == 0:
		return none("no file holds a table of points and one of paths")
	case n > 1:
		return none(fmt.Sprintf("%d files hold tables of points and paths", n))
	}
	refs := 0
	for _, r := range f.refs {
		refs += len(r)
	}
	notes = append(notes, fmt.Sprintf("journey map: %d points, %d reference points, %d simple paths, %d composite paths",
		len(f.journey), refs, len(f.paths.simple), len(f.paths.groups)))

	// The tile set.
	all := slices.Collect(maps.Values(f.journey))
	for _, r := range f.refs {
		all = slices.AppendSeq(all, maps.Values(r))
	}
	tiles, side, why := findTiles(textures, all, slices.Collect(maps.Values(f.paths.simple)))
	if tiles == nil {
		return none(why)
	}
	cols, seam, inside, why := tileGrid(textures, tiles, side)
	if cols == 0 {
		return none(why)
	}
	notes = append(notes, fmt.Sprintf("journey map: tiles %d×%d of %d px, seam difference %.2f against %.2f inside a tile",
		cols, len(tiles)/cols, side, seam, inside))

	// The path art.
	art, matched, why := findArt(textures, f.paths.simple)
	if art == nil {
		return none(why)
	}
	notes = append(notes, fmt.Sprintf("journey map: path art for %d of %d simple paths", matched, len(f.paths.simple)))

	// The global that moves on it.
	var found []string
	for _, name := range slices.Sorted(maps.Keys(candidates)) {
		vals := candidates[name]
		if len(vals) > 0 && !slices.ContainsFunc(vals, func(v int) bool { _, ok := f.journey[v]; return !ok }) {
			found = append(found, name)
		}
	}
	switch len(found) {
	case 0:
		return none("no variable is assigned only its points")
	case 1:
		notes = append(notes, "journey map: the variable that moves on it found")
	default:
		return none(fmt.Sprintf("%d variables are assigned only its points", len(found)))
	}

	l := inkMapLayout{
		File: file, Points: f.journey, Refs: refs, Paths: f.paths.simple, Groups: f.paths.groups,
		Art: art, Tiles: tiles, Side: side, Cols: cols, Seam: seam, Inside: inside, Var: found[0],
	}
	if len(l.Groups) == 0 {
		l.Groups = nil
	}

	// The names, optional: a caption at play time only.
	stem, count := findNames(table, f.journey)
	switch {
	case stem != "":
		l.Names = stem
		notes = append(notes, "journey map: the places' names found")
	case count > 1:
		notes = append(notes, fmt.Sprintf("journey map: %d key families could name the places; none is used", count))
	default:
		notes = append(notes, "journey map: no key family names the places")
	}
	return newInkMap(l, textures.Read, table), notes
}

// findTiles is the tile set of textures covering every point in pts
// and the tile of every path art centre in centres, which can lie
// outside its tile, as large art does: its entries by number and its
// side; or nil and why there is none.
func findTiles(textures TextureIndex, pts, centres []mapPoint) ([]string, int, string) {
	type group struct {
		entries map[int]string
		size    image.Point
		bad     bool
	}
	groups := map[string]*group{}
	for entry, size := range textures.Size {
		stem, n, ok := mapStem(baseName(entry))
		if !ok {
			continue
		}
		key := path.Dir(entry) + "\x00" + stem
		g := groups[key]
		if g == nil {
			g = &group{entries: map[int]string{}, size: size}
			groups[key] = g
		}
		if _, dup := g.entries[n]; dup || size != g.size || size.X != size.Y || size.X <= 1 {
			g.bad = true
		}
		g.entries[n] = entry
	}
	maxT, maxXY := 0, 0
	for _, p := range pts {
		maxT, maxXY = max(maxT, p.T), max(maxXY, p.X, p.Y)
	}
	for _, p := range centres {
		maxT = max(maxT, p.T)
	}
	var found [][]string
	side := 0
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		g := groups[key]
		n := len(g.entries)
		if g.bad || n < 2 || maxT >= n || maxXY >= g.size.X {
			continue
		}
		tiles := make([]string, n)
		ok := true
		for i := range n {
			if tiles[i], ok = g.entries[i]; !ok {
				break
			}
		}
		if ok {
			found = append(found, tiles)
			side = g.size.X
		}
	}
	switch len(found) {
	case 0:
		return nil, 0, "no set of numbered square tiles covers its points"
	case 1:
		return found[0], side, ""
	}
	return nil, 0, fmt.Sprintf("%d sets of numbered square tiles cover its points", len(found))
}

// tileEdges is a tile's outer rows and columns, as RGB.
type tileEdges struct {
	left, right, top, bottom []byte
}

// tile is what tileGrid reads of the tile at entry, of side side: kept
// in textures.tiles when it is set, read again each time when not. Its
// edges are shared: they must not be written.
func (textures TextureIndex) tile(entry string, side int) *tileOnce {
	if textures.tiles == nil {
		t := &tileOnce{}
		t.edges, t.in, t.why = readTile(textures, entry, side)
		return t
	}
	textures.tiles.mu.Lock()
	if textures.tiles.m == nil {
		textures.tiles.m = map[tileKey]*tileOnce{}
	}
	k := tileKey{entry, side}
	t := textures.tiles.m[k]
	if t == nil {
		t = &tileOnce{}
		textures.tiles.m[k] = t
	}
	textures.tiles.mu.Unlock()
	t.once.Do(func() { t.edges, t.in, t.why = readTile(textures, entry, side) })
	return t
}

// readTile reads the tile at entry, of side side: its edges and the
// difference between its middle rows and columns, or the reason the
// tile is refused.
func readTile(textures TextureIndex, entry string, side int) (tileEdges, float64, string) {
	b, err := textures.Read(entry, maxEntry)
	if err != nil {
		return tileEdges{}, 0, "a map tile can't be read"
	}
	img, err := xnb.Decode(b)
	if err != nil {
		return tileEdges{}, 0, fmt.Sprintf("a map tile can't be read: %v", err)
	}
	if img.Rect.Dx() != side || img.Rect.Dy() != side {
		return tileEdges{}, 0, "a map tile isn't the size it says"
	}
	col := func(x int) []byte {
		out := make([]byte, 0, 3*side)
		for y := range side {
			o := img.PixOffset(img.Rect.Min.X+x, img.Rect.Min.Y+y)
			out = append(out, img.Pix[o:o+3]...)
		}
		return out
	}
	row := func(y int) []byte {
		out := make([]byte, 0, 3*side)
		for x := range side {
			o := img.PixOffset(img.Rect.Min.X+x, img.Rect.Min.Y+y)
			out = append(out, img.Pix[o:o+3]...)
		}
		return out
	}
	e := tileEdges{col(0), col(side - 1), row(0), row(side - 1)}
	return e, (diff(col(side/2-1), col(side/2)) + diff(row(side/2-1), row(side/2))) / 2, ""
}

// tileGrid is the width of the grid tiles of side side make: the
// divisor of their number whose tile edges differ least from their
// neighbours', with that difference and the one between neighbouring
// rows and columns inside a tile, both per channel. It is taken only
// if its difference is at most mapSeamBaseline times the inside one and
// every other divisor's at least mapSeamOthers times its own; else 0,
// and why.
func tileGrid(textures TextureIndex, tiles []string, side int) (cols int, seam, inside float64, why string) {
	edges := make([]tileEdges, len(tiles))
	var in float64
	for i, entry := range tiles {
		t := textures.tile(entry, side)
		if t.why != "" {
			return 0, 0, 0, t.why
		}
		edges[i] = t.edges
		in += t.in
	}
	inside = in / float64(len(tiles))
	scores := gridScores(edges)
	best := 0
	for _, c := range slices.Sorted(maps.Keys(scores)) {
		if best == 0 || scores[c] < scores[best] {
			best = c
		}
	}
	if best == 0 {
		return 0, 0, 0, "its tiles make no grid"
	}
	if scores[best] > mapSeamBaseline*inside {
		return 0, 0, 0, fmt.Sprintf("no grid of its tiles has edges that continue (best %.2f against %.2f inside a tile)", scores[best], inside)
	}
	for c, s := range scores {
		if c != best && (s <= scores[best] || s < mapSeamOthers*scores[best]) {
			return 0, 0, 0, fmt.Sprintf("two grids of its tiles fit about as well (%.2f and %.2f)", scores[best], s)
		}
	}
	return best, scores[best], inside, ""
}

// gridScores is, for each divisor c of the number of tiles, the mean
// difference between neighbouring tiles' edges, the tiles laid out in
// rows of c.
func gridScores(edges []tileEdges) map[int]float64 {
	n := len(edges)
	scores := map[int]float64{}
	for c := 1; c <= n; c++ {
		if n%c != 0 {
			continue
		}
		var sum float64
		count := 0
		for t := range n {
			if t%c != c-1 {
				sum += diff(edges[t].right, edges[t+1].left)
				count++
			}
			if t+c < n {
				sum += diff(edges[t].bottom, edges[t+c].top)
				count++
			}
		}
		if count > 0 {
			scores[c] = sum / float64(count)
		}
	}
	return scores
}

// diff is the mean difference of a and b, byte by byte.
func diff(a, b []byte) float64 {
	var sum int
	for i := range a {
		d := int(a[i]) - int(b[i])
		sum += max(d, -d)
	}
	return float64(sum) / float64(len(a))
}

// findArt is the path art among textures for the simple paths: the
// folder whose base names match the most of their keys, at least
// mapArtShare of them, with each key's entry; or nil and why.
func findArt(textures TextureIndex, simple map[string]mapPoint) (map[string]string, int, string) {
	if len(simple) == 0 {
		return nil, 0, "it has no simple paths to draw"
	}
	byDir := map[string]map[string]string{}
	for entry := range textures.Size {
		key := baseName(entry)
		if _, ok := simple[key]; !ok {
			continue
		}
		dir := path.Dir(entry)
		if byDir[dir] == nil {
			byDir[dir] = map[string]string{}
		}
		if old, ok := byDir[dir][key]; !ok || entry < old {
			byDir[dir][key] = entry
		}
	}
	var best map[string]string
	tie := false
	for _, dir := range slices.Sorted(maps.Keys(byDir)) {
		switch m := byDir[dir]; {
		case len(m) > len(best):
			best, tie = m, false
		case len(m) == len(best):
			tie = true
		}
	}
	switch {
	case float64(len(best)) < mapArtShare*float64(len(simple)):
		return nil, 0, fmt.Sprintf("no folder has art for most of its paths (best %d of %d)", len(best), len(simple))
	case tie:
		return nil, 0, "two folders have art for its paths"
	}
	return best, len(best), ""
}

// findNames is the stem of the strings-table key family `<stem><id>`
// whose ids cover every point's, with the shortest mean value, in
// characters; "" if none or a tie, with the number of families that
// cover them. Only keys whose id is written as mapID reads it count,
// as caption rebuilds the key from the id; a family with no stem, of
// bare numbers, isn't one, as the layout's "" means none.
func findNames(table map[string]string, points pointTable) (string, int) {
	type family struct {
		ids   map[int]bool
		chars int
		keys  int
	}
	fams := map[string]*family{}
	for k, v := range table {
		stem, id, ok := mapStem(k)
		if !ok || stem == "" || strconv.Itoa(id) != k[len(stem):] {
			continue
		}
		f := fams[stem]
		if f == nil {
			f = &family{ids: map[int]bool{}}
			fams[stem] = f
		}
		f.ids[id] = true
		f.chars += utf8.RuneCountInString(v)
		f.keys++
	}
	best, count, tie, found := "", 0, false, false
	var bestMean float64
	for _, stem := range slices.Sorted(maps.Keys(fams)) {
		f := fams[stem]
		covers := true
		for id := range points {
			if !f.ids[id] {
				covers = false
				break
			}
		}
		if !covers {
			continue
		}
		count++
		mean := float64(f.chars) / float64(f.keys)
		switch {
		case !found || mean < bestMean:
			best, bestMean, tie, found = stem, mean, false, true
		case mean == bestMean:
			tie = true
		}
	}
	if tie {
		return "", count
	}
	return best, count
}

// journeyOf is the journey vars carry: its destinations, in order, and
// whether the story has ended.
func journeyOf(vars story.Vars) ([]int, bool) {
	var out []int
	switch j := vars[journeyVar].(type) {
	case string:
		for _, s := range strings.Split(j, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
				out = append(out, n)
			}
		}
	case float64:
		out = append(out, int(j))
	}
	ended := false
	switch e := vars[endedVar].(type) {
	case float64:
		ended = e != 0
	case string:
		ended = e != "" && e != "0" && e != "false"
	case bool:
		ended = e
	}
	return out, ended
}

// look: the map is available once the player has moved, or the story
// has ended; each move is a new place, revisits included, so the map
// is posted on every move, and again, in full, at the end.
func (m *inkMap) look(vars story.Vars, _ story.Visits) (bool, []string) {
	j, ended := journeyOf(vars)
	switch {
	case ended:
		return true, []string{"journey#end"}
	case len(j) > 0:
		return true, []string{fmt.Sprintf("journey#%d=%d", len(j), j[len(j)-1])}
	}
	return false, nil
}

// key is what m's picture on vars depends on: the journey and whether
// the story has ended.
func (m *inkMap) key(vars story.Vars) string {
	j, ended := journeyOf(vars)
	s := make([]string, len(j))
	for i, n := range j {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ",") + "|" + strconv.FormatBool(ended)
}

// caption is the name of the current place on vars, from the variant's
// strings table, read at play time only; "" if it has none, or the
// story has ended.
func (m *inkMap) caption(vars story.Vars) string {
	j, ended := journeyOf(vars)
	if ended || len(j) == 0 || m.l.Names == "" {
		return ""
	}
	return m.names[m.l.Names+strconv.Itoa(j[len(j)-1])]
}

// files is the package's files m draws from: the JSON file, the tiles
// and the path art, sorted.
func (m *inkMap) files() []string {
	out := slices.Concat([]string{m.l.File}, m.l.Tiles, slices.Collect(maps.Values(m.l.Art)))
	slices.Sort(out)
	return slices.Compact(out)
}

// expand is the simple paths drawn for key, composites expanded, in
// order, each once, appended to out; seen are the keys already
// expanded.
func (m *inkMap) expand(key string, seen map[string]bool, out []string) []string {
	if seen[key] {
		return out
	}
	seen[key] = true
	if _, ok := m.l.Paths[key]; ok {
		return append(out, key)
	}
	for _, k := range m.l.Groups[key] {
		out = m.expand(k, seen, out)
	}
	return out
}

// world is p's position in the whole map, in pixels.
func (m *inkMap) world(p mapPoint) image.Point {
	return image.Pt(p.T%m.l.Cols*m.l.Side+p.X, p.T/m.l.Cols*m.l.Side+p.Y)
}

// mapPath is a path's art drawn: its mask tinted, and where it goes.
type mapPath struct {
	img *image.RGBA
	at  image.Rectangle // in world pixels
}

// mapDrawing is what a map's picture on a journey shows, in world
// pixels: the area, its tiles, the paths, and the markers.
type mapDrawing struct {
	crop    image.Rectangle
	base    *image.RGBA // the tiles in crop, 1:1
	tiles   []int       // the tiles decoded
	paths   []mapPath
	dots    []image.Point // visited and fake-visited points
	current *image.Point  // the current point, nil if none
}

// drawing is what m's picture on vars shows: the paths between each
// pair of consecutive destinations, by the exact key "a-b", with no
// reverse lookup and nothing for a missing key; a dot for each visited
// point and for each fake-visited one, a numeric part of a drawn path's
// key not on the journey; a ring for the current point; every journey
// point visited, with no ring, once the story has ended.
func (m *inkMap) drawing(vars story.Vars) (*mapDrawing, error) {
	j, ended := journeyOf(vars)
	seen := map[string]bool{}
	var keys []string
	for i := 1; i < len(j); i++ {
		keys = m.expand(fmt.Sprintf("%d-%d", j[i-1], j[i]), seen, keys)
	}
	d := &mapDrawing{}
	var box image.Rectangle
	add := func(r image.Rectangle) {
		if box.Empty() {
			box = r
		} else {
			box = box.Union(r)
		}
	}
	marked := map[int]bool{}
	mark := func(id int) {
		if p, ok := m.l.Points[id]; ok && !marked[id] {
			marked[id] = true
			w := m.world(p)
			d.dots = append(d.dots, w)
			add(image.Rectangle{w, w.Add(image.Pt(1, 1))})
		}
	}
	for _, k := range keys {
		entry, ok := m.l.Art[k]
		if !ok {
			continue
		}
		b, err := m.read(entry, maxEntry)
		if err != nil {
			return nil, errors.New("a map's path art can't be read")
		}
		img, err := xnb.Decode(b)
		if err != nil {
			return nil, fmt.Errorf("a map's path art can't be read: %w", err)
		}
		c := m.world(m.l.Paths[k])
		r := img.Rect
		topLeft := c.Sub(image.Pt(r.Dx()/2, r.Dy()/2))
		at := r.Sub(r.Min).Add(topLeft)
		if inner := xnb.Crop(img).Bounds(); !inner.Empty() {
			add(inner.Sub(r.Min).Add(topLeft))
		}
		d.paths = append(d.paths, mapPath{tint(img), at})
	}
	if ended {
		for _, id := range slices.Sorted(maps.Keys(m.l.Points)) {
			mark(id)
		}
	} else {
		for _, id := range j {
			mark(id)
		}
	}
	on := map[int]bool{}
	for _, id := range j {
		on[id] = true
	}
	for _, k := range keys {
		for _, part := range mapPathKey.FindStringSubmatch(k)[1:] {
			if id, ok := mapID(part); ok && !on[id] {
				mark(id)
			}
		}
	}
	if !ended && len(j) > 0 {
		if p, ok := m.l.Points[j[len(j)-1]]; ok {
			w := m.world(p)
			d.current = &w
		}
	}
	rows := len(m.l.Tiles) / m.l.Cols
	worldR := image.Rect(0, 0, m.l.Cols*m.l.Side, rows*m.l.Side)
	d.crop = mapCrop(box, m.l.Side, worldR)
	// The tiles are put together at 1:1 and scaled as one, so their
	// edges show no seam.
	d.base = image.NewRGBA(image.Rectangle{Max: d.crop.Size()})
	for t := range m.l.Tiles {
		tr := image.Rect(0, 0, m.l.Side, m.l.Side).Add(image.Pt(t%m.l.Cols*m.l.Side, t/m.l.Cols*m.l.Side))
		if !tr.Overlaps(d.crop) {
			continue
		}
		b, err := m.read(m.l.Tiles[t], maxEntry)
		if err != nil {
			return nil, errors.New("a map tile can't be read")
		}
		img, err := xnb.Decode(b)
		if err != nil {
			return nil, fmt.Errorf("a map tile can't be read: %w", err)
		}
		if img.Rect.Size() != tr.Size() {
			return nil, errors.New("a map tile isn't the size it was")
		}
		in := tr.Intersect(d.crop)
		draw.Draw(d.base, in.Sub(d.crop.Min), img, in.Sub(tr.Min).Min.Add(img.Rect.Min), draw.Src)
		d.tiles = append(d.tiles, t)
	}
	return d, nil
}

// mapCrop is the area of world shown around box: box padded on each
// side by the larger of mapPadShare of its size and a quarter of a
// tile of side side, at least a tile across and down, widened to a
// shape between 3:4 and 4:3, within world. Where world is too short
// (or too narrow) for that shape, the long side is cut back to it, but
// never so far that box, inside world, is cut: the journey is shown
// whole first. The whole world if box is empty.
func mapCrop(box image.Rectangle, side int, world image.Rectangle) image.Rectangle {
	if box.Empty() {
		return world
	}
	padX := max(int(math.Ceil(mapPadShare*float64(box.Dx()))), side/4)
	padY := max(int(math.Ceil(mapPadShare*float64(box.Dy()))), side/4)
	r := image.Rect(box.Min.X-padX, box.Min.Y-padY, box.Max.X+padX, box.Max.Y+padY)
	grow := func(r image.Rectangle, w, h int) image.Rectangle {
		dw, dh := max(w-r.Dx(), 0), max(h-r.Dy(), 0)
		return image.Rect(r.Min.X-dw/2, r.Min.Y-dh/2, r.Max.X+dw-dw/2, r.Max.Y+dh-dh/2)
	}
	r = grow(r, side, side)
	if float64(r.Dx()) > mapAspect*float64(r.Dy()) {
		r = grow(r, 0, int(math.Ceil(float64(r.Dx())/mapAspect)))
	} else if float64(r.Dy()) > mapAspect*float64(r.Dx()) {
		r = grow(r, int(math.Ceil(float64(r.Dy())/mapAspect)), 0)
	}
	x0, x1 := within(r.Min.X, r.Max.X, world.Min.X, world.Max.X)
	y0, y1 := within(r.Min.Y, r.Max.Y, world.Min.Y, world.Max.Y)
	// If the world clipped one axis, trim the other to the aspect
	// limit, centred on the visible part of the box.
	keep := box.Intersect(world)
	back := func(a0, a1, n, k0, k1, lo, hi int) (int, int) {
		n = max(n, k1-k0)
		if n >= a1-a0 {
			return a0, a1
		}
		s := (k0+k1)/2 - n/2
		return within(s, s+n, lo, hi)
	}
	if w := int(math.Ceil(mapAspect * float64(y1-y0))); x1-x0 > w {
		x0, x1 = back(x0, x1, w, keep.Min.X, keep.Max.X, world.Min.X, world.Max.X)
	} else if h := int(math.Ceil(mapAspect * float64(x1-x0))); y1-y0 > h {
		y0, y1 = back(y0, y1, h, keep.Min.Y, keep.Max.Y, world.Min.Y, world.Max.Y)
	}
	return image.Rect(x0, y0, x1, y1)
}

// within is the span a to b moved inside lo to hi, or cut to it if it
// is longer.
func within(a, b, lo, hi int) (int, int) {
	switch {
	case b-a >= hi-lo:
		return lo, hi
	case a < lo:
		return lo, lo + b - a
	case b > hi:
		return hi - (b - a), hi
	}
	return a, b
}

// tint is the art img, a mask, as the paths' dark fill: its alpha at
// mapPathAlpha, premultiplied.
func tint(img *image.RGBA) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, img.Rect.Dx(), img.Rect.Dy()))
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			a := int(img.Pix[img.PixOffset(img.Rect.Min.X+x, img.Rect.Min.Y+y)+3]) * mapPathAlpha / 255
			o := out.PixOffset(x, y)
			out.Pix[o] = byte(int(mapDark.R) * a / 255)
			out.Pix[o+1] = byte(int(mapDark.G) * a / 255)
			out.Pix[o+2] = byte(int(mapDark.B) * a / 255)
			out.Pix[o+3] = byte(a)
		}
	}
	return out
}

// draw is d drawn w pixels across.
func (d *mapDrawing) draw(w int) *image.RGBA {
	scale := float64(w) / float64(d.crop.Dx())
	h := max(int(math.Round(float64(d.crop.Dy())*scale)), 1)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	toPx := func(x, y int) (float64, float64) {
		return float64(x-d.crop.Min.X) * scale, float64(y-d.crop.Min.Y) * scale
	}
	resample.Draw(img, d.base, d.base.Rect, 0, 0, float64(w), float64(h), img.Rect)
	for _, p := range d.paths {
		x, y := toPx(p.at.Min.X, p.at.Min.Y)
		resample.Draw(img, p.img, p.img.Rect, x, y, float64(p.at.Dx())*scale, float64(p.at.Dy())*scale, img.Rect)
	}
	fw := float64(w)
	for _, p := range d.dots {
		x, y := toPx(p.X, p.Y)
		disc(img, x, y, (mapDot+mapDotEdge)*fw, 0, mapLight)
		disc(img, x, y, mapDot*fw, 0, mapDark)
	}
	if d.current != nil {
		x, y := toPx(d.current.X, d.current.Y)
		disc(img, x, y, (mapRing+mapDotEdge)*fw, (mapRing-mapRingWidth-mapDotEdge)*fw, mapLight)
		disc(img, x, y, mapRing*fw, (mapRing-mapRingWidth)*fw, mapDark)
		disc(img, x, y, (mapDot+mapDotEdge)*fw, 0, mapLight)
		disc(img, x, y, mapDot*fw, 0, mapDark)
	}
	return img
}

// disc draws on img, over what is there, a ring of colour c centred at
// (cx, cy) between radii inner and outer, smoothed at its edges: a
// filled disc if inner is 0.
func disc(img *image.RGBA, cx, cy, outer, inner float64, c color.RGBA) {
	r := image.Rect(int(cx-outer-1), int(cy-outer-1), int(cx+outer+2), int(cy+outer+2)).Intersect(img.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dist := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			cover := min(max(outer+0.5-dist, 0), 1)
			if inner > 0 {
				cover -= min(max(inner+0.5-dist, 0), 1)
			}
			if cover <= 0 {
				continue
			}
			a := cover * float64(c.A) / 255
			o := img.PixOffset(x, y)
			for i, v := range [3]uint8{c.R, c.G, c.B} {
				img.Pix[o+i] = uint8(math.Round(float64(v)*a + float64(img.Pix[o+i])*(1-a)))
			}
			img.Pix[o+3] = uint8(math.Round(255*a + float64(img.Pix[o+3])*(1-a)))
		}
	}
}

// render is m's picture on vars, mapWidth pixels across, smaller if it
// would be over the bot's cap, and its MIME type.
func (m *inkMap) render(vars story.Vars) ([]byte, string, error) {
	d, err := m.drawing(vars)
	if err != nil {
		return nil, "", err
	}
	b, mime, ok := droid.Fit(d.draw, mapWidth, mapMinWidth, maxPicture)
	if !ok {
		return nil, "", fmt.Errorf("its picture is over %d MB even at %d pixels across", maxPicture>>20, mapMinWidth)
	}
	return b, mime, nil
}
