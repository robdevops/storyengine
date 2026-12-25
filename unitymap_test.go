package main

import (
	"image"
	"image/color"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/nodechat"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/story"
)

// letterDisc is the colour a letter on a map is on.
var letterDisc = [4]uint8{markDisc.R, markDisc.G, markDisc.B, markDisc.A}

// placesRig is a rig with the sample chat story of a map.
func placesRig(t *testing.T) *rig {
	t.Helper()
	resetCanvasGames(t)
	r := newRig(t, nil)
	nodesAPKOf(t, filepath.Join(r.dir, "stories"), nct.WithMap())
	r.restart(nil)
	return r
}

// placesPost is the map as inkMapPlay has it, with these places, each
// after its letter.
func placesPost(names ...string) string {
	return "🗺 " + placesList(names...)
}

func placesList(names ...string) string {
	return "**Places**\n" + strings.Join(names, "\n") + "\n/story map A shows place A."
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
// that one's pictures. The chat shows no buttons, so each place has its
// letter in the list.
func TestPlaceMapPosts(t *testing.T) {
	r := placesRig(t)
	p, _ := r.begin(t)
	r.s.mu.Lock()
	p.Buttons = false
	r.s.mu.Unlock()
	for _, s := range []string{"map", "map mill"} {
		if got := words(r.story(s, aliceDM, alice, false)); got != noMapYet {
			t.Errorf("/story %s at the start: %q", s, got)
		}
	}
	posted, first := r.inkMapPlay(2)
	if !slices.Equal(mapsIn(posted), []string{unlocked, placesPost("A. The mill")}) {
		t.Fatalf("the first place: %q", posted)
	}
	hi := slices.IndexFunc(posted, func(s string) bool { return strings.Contains(s, "Hi ") })
	if at := slices.Index(posted, unlocked); hi < 0 || at < hi || !strings.Contains(posted[len(posted)-1], "a. ") {
		t.Errorf("the map not after its line and before the question: %q", posted)
	}
	res := r.story("map", aliceDM, alice, false)
	if words(res) != placesList("A. The mill") || pictures(res) != 1 || res.Content[len(res.Content)-1].Data != first[0].data {
		t.Errorf("/story map: %q, %d pictures", words(res), pictures(res))
	}
	for _, s := range []string{"map mill", "Map The Mill", "map a", "map A"} {
		if res := r.story(s, aliceDM, alice, false); !strings.Contains(words(res), "**The mill**\nIt grinds oats.") || pictures(res) != 2 {
			t.Errorf("/story %s: %q, %d pictures", s, words(res), pictures(res))
		}
	}
	for _, s := range []string{"map pond", "map b"} {
		if got := words(r.story(s, aliceDM, alice, false)); !strings.HasPrefix(got, "There is no such place") {
			t.Errorf("/story %s, not opened: %q", s, got)
		}
	}
	if posted, _ := r.inkMapPlay(1); len(posted) > 0 {
		t.Errorf("the commands posted %q", posted)
	}
	r.toChapter(t)
	posted, second := r.inkMapPlay(5)
	if !slices.Equal(mapsIn(posted), []string{placesPost("A. The mill", "B. The pond")}) || second[0].data == first[0].data {
		t.Fatalf("the second place: %q", posted)
	}
	if got := words(r.story("map the", aliceDM, alice, false)); got != "Which one: A. The mill, B. The pond? Its letter will do." {
		t.Errorf("/story map of either: %q", got)
	}
}

// TestPlaceMapButtons: where the chat shows buttons, the map has one for
// each place, posted or asked for, in place of the list. Each posts its
// place's pictures, again and again, whatever is asked meanwhile, until
// the place is shut or another story is on.
func TestPlaceMapButtons(t *testing.T) {
	r := placesRig(t)
	p, _ := r.begin(t)
	// The chat has a reply keyboard, too.
	r.s.mu.Lock()
	r.s.cfg.Keyboard, r.s.cfg.KeyboardOutgoingOnly, p.Keyboard, p.KeyMax = true, false, true, maxLabel
	r.s.mu.Unlock()
	play := func(minutes int) (maps, others []outboxOp) {
		t.Helper()
		for range minutes * 60 {
			r.s.mapRenders.Wait()
			r.clock.advance(time.Second)
			for _, o := range r.ops() {
				switch {
				case o.Op != "post":
				case len(o.Images) == 1 && strings.HasPrefix(o.Images[0].Name, "map."):
					maps = append(maps, o)
				default:
					others = append(others, o)
				}
			}
		}
		return maps, others
	}
	labels := func(o outboxOp) (out []string) {
		for _, row := range o.Buttons {
			for _, b := range row {
				out = append(out, b.Label)
			}
		}
		return out
	}
	press := func(data string, pics int) {
		t.Helper()
		if got := r.press(data, aliceDM, alice); got != "" {
			t.Errorf("a place's button says %q", got)
		}
		r.s.mapRenders.Wait()
		r.clock.advance(5 * time.Second)
		n := 0
		var text string
		for _, o := range r.ops() {
			if o.Op != "post" || len(o.Buttons) > 0 || len(o.Keyboard) > 0 || o.NoKeyboard {
				t.Errorf("a place's button did %+v", o.Op)
			}
			n += len(o.Images)
			text += o.Text
		}
		if n != pics || !strings.Contains(text, "**The ") {
			t.Errorf("a place's button posted %d pictures, %q", n, text)
		}
	}
	first, others := play(2)
	if len(first) != 1 || first[0].Text != placesHead || first[0].OnPress != pressTool || !slices.Equal(labels(first[0]), []string{"A. The mill"}) {
		t.Fatalf("the first place's map: %d, %q", len(first), labels(first[0]))
	}
	if last := others[len(others)-1]; len(last.Keyboard) == 0 || first[0].NoKeyboard || slices.ContainsFunc(others, func(o outboxOp) bool { return strings.Contains(o.Text, "keyboard") }) {
		t.Errorf("the question has no reply keys: %+v", last.Text)
	}
	mill := first[0].Buttons[0][0].Data
	r.s.mu.Lock()
	open, step, asked := p.Open, p.Step, p.AskPost
	r.s.mu.Unlock()
	press(mill, 2)
	press(mill, 2)
	r.s.mu.Lock()
	if !open || p.Open != open || p.Step != step || p.AskPost != asked {
		t.Error("a place's button changed the question")
	}
	r.s.mu.Unlock()

	r.toChapter(t)
	second, _ := play(5)
	want := []string{"A. The mill", "B. The pond"}
	if len(second) != 1 || !slices.Equal(labels(second[0]), want) || second[0].Buttons[0][0].Data != mill {
		t.Fatalf("the second place's maps: %d", len(second))
	}
	pond := second[0].Buttons[0][1].Data
	press(mill, 2) // the first map's
	press(pond, 1)
	for range 2 {
		if res := r.story("map", aliceDM, alice, true); len(res.Content) != 0 || res.Meta == nil || res.Meta.Watch == nil || len(res.Meta.Buttons) > 0 {
			t.Errorf("/story map: %q", words(res))
		}
		r.clock.advance(5 * time.Second)
		if l := r.ops(); len(l) != 1 || len(l[0].Images) != 1 || l[0].Text != placesHead || !slices.Equal(labels(l[0]), want) {
			t.Errorf("/story map posted %d", len(l))
		}
	}

	// Shut again, as by a rewind; another story on; none on.
	r.s.mu.Lock()
	state := p.State
	p.State = nil
	r.s.mu.Unlock()
	if got := r.press(mill, aliceDM, alice); got != outOfDate {
		t.Errorf("a place's button, the place shut: %q", got)
	}
	r.s.mu.Lock()
	p.State = state
	r.s.mu.Unlock()
	press(pond, 1)
	for _, data := range []string{"place", "place.", placeData(p.Story, "shop"), placeData("bob", "mill"), pond + "0"} {
		if got := r.press(data, aliceDM, alice); got != outOfDate {
			t.Errorf("%s: %q", data, got)
		}
	}
	for id := range r.s.stories {
		if id != p.Story {
			r.story(id, aliceDM, alice, true)
			break
		}
	}
	if now := r.playOf(aliceDM); now == nil || now.Story == p.Story {
		t.Fatal("no other story")
	}
	if got := r.press(mill, aliceDM, alice); got != outOfDate {
		t.Errorf("a place's button, another story on: %q", got)
	}
	r.story("stop", aliceDM, alice, true)
	if got := r.press(mill, aliceDM, alice); got != outOfDate {
		t.Errorf("a place's button, none on: %q", got)
	}
}

// TestPlacesUnder: the buttons fit what each network takes, short names
// side by side; a name too long for one is cut, and only that one.
func TestPlacesUnder(t *testing.T) {
	many := func(n int, name string) (l []nodechat.Opened) {
		for i := range n {
			l = append(l, nodechat.Opened{Ref: strings.Repeat("a", i+1), Name: name})
		}
		return l
	}
	long := strings.Repeat("mill ", 8) + "mill"
	mixed := many(3, "Mill")
	mixed[1].Name = "The mill by the pond"
	one := many(3, "Mill")
	one[1].Name = long
	for _, c := range []struct {
		total, rows int
		network     string
		places      []nodechat.Opened
		want        string // how many in each row
	}{
		{100, 100, "telegram", many(1, "Mill"), "1"},
		{100, 100, "telegram", many(13, "The old mill"), "2222221"},
		{100, 25, "slack", many(4, "The mill by the pond"), "1111"},
		{100, 25, "slack", mixed, "111"},
		{25, 5, "discord", many(13, "The mill by the pond"), "33331"},
		{0, 0, "discord", many(6, "The mill by the pond"), "222"},
		{100, 100, "telegram", many(3, long), "111"},
		{100, 100, "telegram", one, "111"},
		{25, 5, "discord", many(26, "Mill"), ""},
		{25, 5, "discord", nil, ""},
	} {
		text, rows := placesUnder(&addon.Context{MaxButtons: c.total, ButtonRows: c.rows}, c.network, "alice", c.places)
		var got string
		seen := map[string]bool{}
		for _, row := range rows {
			got += strconv.Itoa(len(row))
			for _, b := range row {
				if n := len([]rune(b.Label)); n > maxLabel || len(b.Data) > 64 || seen[b.Data] || !strings.HasPrefix(b.Label, placeLetter(len(seen))) {
					t.Errorf("a button %+v", b)
				}
				seen[b.Data] = true
			}
		}
		if got != c.want {
			t.Errorf("%d places on %s: rows of %v, want %v", len(c.places), c.network, got, c.want)
		}
		if rows != nil && text != placesHead {
			t.Errorf("%d places on %s: %q", len(c.places), c.network, text)
		}
	}
	_, rows := placesUnder(&addon.Context{MaxButtons: 100, ButtonRows: 100}, "telegram", "alice", one)
	if a, b, c := rows[0][0].Label, rows[1][0].Label, rows[2][0].Label; a != "A. Mill" || b != "B. mill mill mill mill mill mill mill m…" || c != "C. Mill" {
		t.Errorf("a long name among short: %q, %q, %q", a, b, c)
	}
}

// TestPlaceNamed: a letter is the place's that has it, before any name.
func TestPlaceNamed(t *testing.T) {
	l := []nodechat.Opened{{Name: "Bakery"}, {Name: "Alice's mill"}, {Name: "Cave"}, {Name: "Old mill"}}
	for _, c := range []struct {
		name string
		want int
		some string
	}{
		{"a", 0, ""}, {"B", 1, ""}, {"alice", 1, ""}, {"ba", 0, ""}, {"o", 3, ""},
		{"mill", -1, "B. Alice's mill, D. Old mill"}, {"e", -1, ""},
	} {
		if i, some := placeNamed(l, c.name); i != c.want || strings.Join(some, ", ") != c.some {
			t.Errorf("%q: %d, %q", c.name, i, some)
		}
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
				{img, -1.2, 1.15, nct.Mark, "the first mark"},
				{img, -0.946, 1.453, letterDisc, "its disc"},
				{img, -1, 0.9, nct.Ground, "below the mark"},
				// The hut, square in a rectangle of two by one.
				{img, 0.6, -0.9, nct.Hut, "the hut"},
				{img, 0.4, -0.9, nct.Ground, "beside the hut"},
				{both, 0.6, -0.9, nct.Ground, "the hut gone"},
				{both, 1, -0.9, nct.Mark, "the pond's mark"},
				{both, 1.054, -0.547, letterDisc, "its disc"},
			} {
				if got := at(c.img, c.x, c.y); got != c.want {
					t.Errorf("cached %v, %s: %v, want %v", cached, c.what, got, c.want)
				}
			}
			// The letters go by the order the places were opened in.
			disc := func(img *image.RGBA, x, y float64) string {
				at := image.Pt(int((x-x0)*k), int((y1-y)*k))
				var b strings.Builder
				dark := 0
				for y := at.Y - 24; y < at.Y+24; y++ {
					for x := at.X - 24; x < at.X+24; x++ {
						c := img.RGBAAt(x, y)
						b.WriteByte(c.R)
						if c.R < 0x60 {
							dark++
						}
					}
				}
				if dark < 100 || dark > 1000 {
					t.Errorf("%d dark pixels in a letter", dark)
				}
				return b.String()
			}
			turned := draw(st, "pond", "mill")
			onMill := func(img *image.RGBA) string { return disc(img, -1.0, 1.453) }
			if mill := onMill(both); mill != onMill(img) || mill == onMill(turned) {
				t.Error("the first place's letter isn't its own")
			}
			if a, b := st.Map.(*unityMap).key(placeVars([]string{"mill", "pond"})), st.Map.(*unityMap).key(placeVars([]string{"pond", "mill"})); a == b {
				t.Error("one key for places lettered differently")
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

func TestTurnLeft(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	m := image.NewRGBA(image.Rect(0, 0, 3, 2))
	m.SetRGBA(2, 0, red) // at its top right
	for n, want := range []image.Point{{X: 2}, {}, {Y: 1}, {X: 1, Y: 2}} {
		got := turnLeft(m, n)
		if n%2 == 1 && got.Rect != image.Rect(0, 0, 2, 3) || got.RGBAAt(want.X, want.Y) != red {
			t.Errorf("%d turns: %v", n, got)
		}
	}
	if m.RGBAAt(2, 0) != red || m.RGBAAt(0, 0) == red {
		t.Error("the picture itself was turned")
	}
}
