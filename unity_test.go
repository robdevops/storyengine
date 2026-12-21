package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"maps"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/crunch/crunchtest"
	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/fungus/fungustest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
	"github.com/robdevops/storyengine/story"
)

// gardenData is the garden game's data folder, named after the game:
// Alice at the Gate.
const gardenData = "Alice at the Gate_Data"

// gardenScenes are the garden game's scenes: a title with no flowchart,
// and the garden. Alice says hello, Bob can ring a bell, open the gate
// and get a postcard, whose taking sends the chain's first message:
// Alice's thanks, a save, a sweep of the saves that keeps the medals, a
// medal, then the title scene again, an ending. The postcard's picture
// is the bottom right quarter of a crunched texture, all of it lime.
func gardenScenes() []*fungustest.Scene { return gardenScenesStreamed("") }

// gardenScenesStreamed is gardenScenes, the postcard's texture's pixels
// streamed from the start of the resource file stream if it isn't "":
// gardenCard's bytes.
func gardenScenesStreamed(stream string) []*fungustest.Scene {
	const on, str = 2, 5
	title := &fungustest.Scene{Path: "Assets/Title.unity"}
	title.Object("Title", true)
	s := &fungustest.Scene{Path: "Assets/Garden.unity"}
	fc := s.Object("Garden", true)
	visits := s.Add(fc, "Fungus", "IntegerVariable", fungustest.IntVar(0, "visits", 1))
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart(visits))
	start := s.Add(fc, "Fungus", "Block", nil)
	gate := s.Add(fc, "Fungus", "Block", nil)
	card := s.Add(fc, "Fungus", "Block", nil)
	ring := s.Add(fc, "Fungus", "Block", nil)
	enabled := s.Add(fc, "Fungus", "FlowchartEnabled", fungustest.Handler(start))
	onCard := s.Add(fc, "Fungus", "MessageReceived", fungustest.Message(card, fungustest.ChainPrefix+"1"))
	onRing := s.Add(fc, "Fungus", "MessageReceived", fungustest.Message(ring, "ring"))
	hello := s.Add(fc, "Garden", "AliceSays", fungustest.Say(1, 0, "Hello, Bob.", false))
	think := s.Add(fc, "Garden", "BobThinks", fungustest.Say(2, 0, "It rings softly.", false))
	menu := s.Add(fc, "Fungus", "Menu", fungustest.Menu(3, 0, "Open the gate", gate, false))
	open := s.Add(fc, "Fungus", "Say", fungustest.Say(4, 0, "I open the gate.", false))
	pixels := unitytest.Texture{Name: "card", Width: 8, Height: 8, Format: crunch.DXT1Crunched, Data: gardenCard()}
	if stream != "" {
		pixels.Data, pixels.Stream, pixels.Size = nil, stream, uint32(len(gardenCard()))
	}
	tex := s.Raw(unity.ClassTexture2D, pixels.Bytes())
	sprite := s.Raw(unity.ClassSprite, unitytest.Sprite{Name: "card", Rect: [4]float32{4, 0, 4, 4},
		TextureRect: [4]float32{4, 0, 4, 4}, Texture: fungustest.Ref(tex)}.Bytes())
	post := s.Add(fc, "Garden", "Postcard", fungustest.Picture(5, 0, sprite, "A card for you.", false))
	thanks := s.Add(fc, "Garden", "AliceSays", fungustest.Say(6, 0, "That was my first card.", false))
	save := s.Add(fc, "Fungus", "SaveVariable", fungustest.SaveVariable(7, 0, fungustest.MedalKey, visits))
	sweep := s.Add(fc, "Garden", "Sweep", fungustest.Command(8, 0))
	medal := s.Add(fc, "Garden", "Medal", fungustest.Medal(9, 0, 2))
	home := s.Add(fc, "Garden", "Path", fungustest.Path(10, 0, "Title"))
	s.Replace(start, fungustest.Block(20, "Start", enabled, hello))
	s.Replace(ring, fungustest.Block(21, "Ring", onRing, think, menu))
	s.Replace(gate, fungustest.Block(22, "Gate", 0, open, post))
	s.Replace(card, fungustest.Block(23, "Card", onCard, thanks, save, sweep, medal, home))
	s.Dialog("AliceBox", "Alice")
	s.Dialog("ThoughtBox", "")
	bell := s.Add(s.Object("Bell", true), "Garden", "Bell", fungustest.Bell(0))
	s.AddTo(s.Object("Bell button", true), fungustest.UI, "UnityEngine.UI", "Button", true,
		fungustest.Event(fungustest.Call{Target: bell, Method: "Ring", Mode: str, Arg: "ring", State: on}))
	return []*fungustest.Scene{title, s}
}

// gardenCard is the postcard's texture's pixels, crunched.
func gardenCard() []byte { return crunchtest.Encode(8, 8, false, quarters()) }

// quarters are the DXT1 blocks of an 8 by 8 texture, as Unity keeps
// them, the bottom row first: red and lime below, blue and white above.
func quarters() []byte {
	var b []byte
	for _, c := range []uint16{0xF800, 0x07E0, 0x001F, 0xFFFF} {
		b = append(b, crunchtest.DXT1(c, 0, [16]uint8{})...)
	}
	return b
}

// pictureOfBytes is the picture b, a PNG or a JPEG, decoded, and which
// it is ("png" or "jpeg"); it fails the test if it is neither.
func pictureOfBytes(t *testing.T, b []byte) (image.Image, string) {
	t.Helper()
	m, kind, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return m, kind
}

// pngOf is the picture b, decoded; it fails the test if it isn't a PNG.
func pngOf(t *testing.T, b []byte) image.Image {
	t.Helper()
	m, kind := pictureOfBytes(t, b)
	if kind != "png" {
		t.Fatalf("a %s, not a PNG", kind)
	}
	return m
}

// jpegOf is the picture b, decoded; it fails the test if it isn't a
// JPEG.
func jpegOf(t *testing.T, b []byte) image.Image {
	t.Helper()
	m, kind := pictureOfBytes(t, b)
	if kind != "jpeg" {
		t.Fatalf("a %s, not a JPEG", kind)
	}
	return m
}

// jpegSlack is how far a JPEG's colour may be from the one drawn.
const jpegSlack = 3

// solid reports whether m is w by h pixels, all of color c, give or
// take jpegSlack.
func solid(m image.Image, w, h int, c color.NRGBA) bool {
	if m.Bounds().Dx() != w || m.Bounds().Dy() != h {
		return false
	}
	for y := range h {
		for x := range w {
			if !near(m.At(m.Bounds().Min.X+x, m.Bounds().Min.Y+y), c) {
				return false
			}
		}
	}
	return true
}

// near reports whether a is c, give or take jpegSlack.
func near(a color.Color, c color.NRGBA) bool {
	n := color.NRGBAModel.Convert(a).(color.NRGBA)
	for _, d := range []int{int(n.R) - int(c.R), int(n.G) - int(c.G), int(n.B) - int(c.B), int(n.A) - int(c.A)} {
		if d < -jpegSlack || d > jpegSlack {
			return false
		}
	}
	return true
}

// gardenFiles is the garden game's build, by path from the folder its
// data folder is in, as a computer's game has it: loose files, and its
// code in Managed/.
func gardenFiles() map[string][]byte {
	files := map[string][]byte{"Alice at the Gate.x86_64": []byte("ELF")}
	for name, b := range fungustest.Build(gardenScenes()...) {
		files[gardenData+"/"+name] = b
	}
	for name, b := range fungustest.Assemblies() {
		files[gardenData+"/Managed/"+name+".dll"] = b
	}
	return files
}

// writeTree writes files, by slash-separated path, under dir.
func writeTree(t *testing.T, dir string, files map[string][]byte) {
	t.Helper()
	for name, b := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// zipTree is a zip of files under the folder top, and macOS's copies of
// them, which are no build's; stored, or compressed if deflate.
func zipTree(t *testing.T, top string, files map[string][]byte, deflate bool) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		for _, full := range []string{top + "/" + name, "__MACOSX/" + top + "/._" + filepath.Base(name)} {
			h := &zip.FileHeader{Name: full, Method: zip.Store}
			if deflate {
				h.Method = zip.Deflate
			}
			w, err := z.CreateHeader(h)
			if err != nil {
				t.Fatal(err)
			}
			w.Write(files[name])
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestUnityRules: what the garden's own commands do is found from their
// code alone: the pictures, which of them start a chain once taken, the
// chain sent again, the wipe and what it keeps, the scene load, the
// achievement, the dialog boxes the Say commands show lines in, and the
// game objects commands set active: a lamp's own, behind a null test,
// and a curtain's, by a closure once its tween ends; not a torch's,
// found by name, a switch's, by a bool it has, a beacon's, set after it
// goes on, a flare's, set only if its bool is, a fader's, whose block
// goes on at once unless it waits, a lantern's, whose delegate a helper
// makes before the lantern goes on itself, a swap's, whose field its
// code sets first, nor a toggle's, set in both arms of an if.
func TestUnityRules(t *testing.T) {
	b, err := unity.OpenBuild(fungustest.Build(gardenScenes()...))
	if err != nil {
		t.Fatal(err)
	}
	d, err := fungustest.Domain()
	if err != nil {
		t.Fatal(err)
	}
	g, err := fungus.Read(b, layout.CLR(d), d)
	if err != nil {
		t.Fatal(err)
	}
	// Use every command class once, so each rule is looked for.
	extra := []string{"Garden.Photo", "Garden.Doorbell", "Fungus.LoadVariable",
		"Garden.Lamp", "Garden.Curtain", "Garden.Torch", "Garden.Switch", "Garden.Beacon", "Garden.Flare",
		"Garden.Fader", "Garden.Lantern", "Garden.Swap", "Garden.Toggle"}
	blk := g.Scenes[1].Flowcharts[0].Blocks[0]
	for _, c := range extra {
		blk.Commands = append(blk.Commands, &fungus.Cmd{Class: c, Asm: fungustest.Game, Base: []string{"Fungus.Command"}})
	}
	o, notes := unityRules(d, g)
	chain := story.FungusChain{Prefix: fungustest.ChainPrefix, Key: fungustest.ChainKey}
	taken := chain
	taken.Add, taken.AtEnd, taken.Final = 1, true, "last"
	for what, ok := range map[string]bool{
		"pictures": maps.Equal(o.Pictures, map[string]story.FungusPicture{
			"Garden.Postcard": {Sprite: "card", Text: "note", Final: "last"}, "Garden.Photo": {Sprite: "photo", Text: "caption"}}),
		"chains": maps.Equal(o.Chains, map[string]story.FungusChain{"Garden.Doorbell": chain, "Garden.Postcard": taken}),
		"takes": len(o.Takes) == 1 && slices.Equal(o.Takes["Garden.Postcard"],
			[]story.FungusSave{{Key: fungustest.TakenKey, From: fungustest.HourKey}}),
		"wipes":        len(o.Wipes) == 1 && slices.Equal(o.Wipes["Garden.Sweep"], []string{fungustest.MedalKey}),
		"scene loads":  maps.Equal(o.SceneLoads, map[string]string{"Garden.Path": "scene"}),
		"achievements": maps.Equal(o.Achievements, map[string]string{"Garden.Medal": "kind"}),
		"dialogs": o.Speakers == nil && o.Player == "" && maps.Equal(o.Dialogs, map[string]story.FungusDialog{
			"Garden.AliceSays": {Named: true, Name: "Alice"}, "Garden.BobThinks": {}}),
		"runs": maps.Equal(o.Runs, map[string]story.FungusRun{
			"Garden.Keeper::Close": {Params: 1, Block: "Gate", BlockArg: -1, Stops: true},
			"Garden.Keeper::Open":  {Params: 2, BlockArg: 1}}),
		"actives": len(o.Actives) == 2 && slices.Equal(o.Actives["Garden.Lamp"], []story.FungusActive{{Field: "light", On: true}}) &&
			slices.Equal(o.Actives["Garden.Curtain"], []story.FungusActive{{Field: "shut"}, {Field: "show", On: true}}),
		"no HasKey": !o.LoadHasKey,
	} {
		if !ok {
			t.Errorf("%s: %+v", what, o)
		}
	}
	if want := "derived from its commands' code: 2 picture commands, 1 scene load, 1 save wipe, 1 saved key a wipe keeps, " +
		"kept across playthroughs, 1 message chain, 1 picture whose taking sends a chain's next message, " +
		"1 number saved as a taken picture's chain goes on, 1 achievement command, each id an ending, " +
		"2 commands that set their own fields' game objects active or inactive, played as SetActive, " +
		"2 methods that start a block, played as a Call where InvokeMethod calls them"; !slices.Contains(notes, want) {
		t.Errorf("notes %q", notes)
	}

	if want := "derived speakers' dialogs: 2 of 3 Say commands, by their code, 1 showing a name"; !slices.Contains(notes, want) {
		t.Errorf("notes %q", notes)
	}

	// With no dialog box in its scenes, none is known.
	for _, s := range g.Scenes {
		s.Dialogs = nil
	}
	if o, _ := unityRules(d, g); o.Dialogs != nil {
		t.Errorf("dialogs with no box: %+v", o.Dialogs)
	}
}

// TestUnityFolder: a Unity build in a game's folder is its story, in
// English, titled by its product name: Alice says hello, the bell is
// offered while no choice is, Bob's thought is posted as one, the choice
// is answered with his own line, the taken postcard is posted with its
// picture and its chain goes on, and the medal's ending is reached. The medals,
// which the sweep keeps, are remembered across playthroughs.
func TestUnityFolder(t *testing.T) {
	r := newRig(t, nil)
	writeTree(t, filepath.Join(r.dir, "stories", "garden", "build"), gardenFiles())
	r.restart(nil)
	st := r.s.stories["garden_en"]
	if st == nil {
		t.Fatalf("stories %q\n%s", storyIDs(r), r.logs)
	}
	if st.Title != "Alice at the Gate" || len(st.Endings()) != 1 || !slices.Equal(st.Kept, []string{"pp_" + fungustest.MedalKey}) {
		t.Errorf("title %q, endings %q, kept %q", st.Title, st.Endings(), st.Kept)
	}
	r.story("garden_en", aliceDM, alice, false)
	steps := []struct{ pick, want string }{
		{"", "**Alice:** Hello, Bob.\n\nr. _ring_"},
		{"1", "_[It rings softly.]_\n\no. _Open the gate_"},
		{"1", "**You**: _I open the gate._|[*.jpg image/jpeg] **Alice:** A card for you.|**Alice:** That was my first card.|— The End —"},
	}
	var card []byte
	for _, s := range steps {
		if s.pick != "" {
			r.pick(s.pick, aliceDM, alice)
		}
		r.clock.advance(time.Minute)
		var posts []string
		for _, o := range r.ops() {
			if o.Op != "post" {
				continue
			}
			text := o.Text
			for _, img := range o.Images {
				text = "[*" + path.Ext(img.Name) + " " + img.MimeType + "] " + text
				card, _ = base64.StdEncoding.DecodeString(img.Data)
			}
			posts = append(posts, text)
		}
		if got := strings.Join(posts, "|"); !strings.HasPrefix(got, s.want) {
			t.Fatalf("after %q:\n got %q\nwant %q first\n%s", s.pick, got, s.want, r.logs)
		}
	}
	if m := jpegOf(t, card); !solid(m, 4, 4, color.NRGBA{0, 255, 0, 255}) {
		t.Errorf("the card's picture is %v, not the lime quarter", m.Bounds())
	}
	if k := r.chatState(aliceDM).Kept["garden_en"]; story.Format(k["pp_"+fungustest.MedalKey]) != "1" {
		t.Errorf("kept %v", k)
	}
}

// TestUnityZip: a Unity build zipped, in a game's folder or dropped into
// the stories folder itself, is read from the zip, its stored files
// where they are; dropped in, its id is its product name's.
func TestUnityZip(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeTree(t, stories, map[string][]byte{
		"garden/game.zip": zipTree(t, "Garden", gardenFiles(), false),
		"porch.zip":       zipTree(t, "Porch", gardenFiles(), true),
	})
	r.restart(nil)
	r.restart(nil)
	if strings.Count(r.logs.String(), "(cached)") != 2 {
		t.Fatal(r.logs.String())
	}
	if ids := storyIDs(r); !slices.Equal(ids, []string{"alice-at-the-gate_en", "garden_en"}) {
		t.Fatalf("ids %q\n%s", ids, r.logs)
	}
	for _, id := range []string{"alice-at-the-gate_en", "garden_en"} {
		st := r.s.stories[id]
		if st.Title != "Alice at the Gate" || len(st.Passages) < 5 {
			t.Errorf("%s: %q, %d passages", id, st.Title, len(st.Passages))
		}
		// The postcard's picture is read from the zip.
		var name string
		for _, p := range st.Passages {
			if _, rest, ok := strings.Cut(p.Body, "<<img "); ok {
				name, _, _ = strings.Cut(rest, ">>")
			}
		}
		b, err := st.Picture.Open(name)
		if err != nil {
			t.Fatalf("%s: picture %q: %v", id, name, err)
		}
		if m := jpegOf(t, b); !solid(m, 4, 4, color.NRGBA{0, 255, 0, 255}) {
			t.Errorf("%s: picture %v", id, m.Bounds())
		}
	}
}

// TestUnityCheck: storyengine check reads a build in a folder and in a
// zip, and tells what it derived and left out in counts; a zip that is
// neither an app nor a build is still no story.
func TestUnityCheck(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "garden")
	writeTree(t, dir, gardenFiles())
	writeTree(t, root, map[string][]byte{"zipped/game.zip": zipTree(t, "Garden", gardenFiles(), true)})
	data := filepath.Join(dir, gardenData)
	zipped := filepath.Join(root, "zipped", "game.zip")
	for _, c := range []struct{ arg, label string }{{dir, data}, {zipped, zipped + "!Garden/" + gardenData}} {
		var out bytes.Buffer
		code := checkFiles([]string{"-v", c.arg}, &out)
		if want := c.label + ": ok, "; code != 0 || !strings.Contains(out.String(), want) || strings.Contains(out.String(), "picture") {
			t.Errorf("%s: %d, no %q in, or pictures left out\n%s", c.arg, code, want, out.String())
		}
		out.Reset()
		checkFiles([]string{"-vv", c.arg}, &out)
		if !strings.Contains(out.String(), "derived from its commands' code: ") {
			t.Errorf("%s -v:\n%s", c.arg, out.String())
		}
	}
	// A fix file has nothing to correct in a build, and check says so.
	writeTree(t, root, map[string][]byte{"zipped/game.zip.fix.en.json": []byte(`{"lang": "en", "fixes": []}`)})
	var fixOut bytes.Buffer
	checkFiles([]string{"-v", zipped}, &fixOut)
	if !strings.Contains(fixOut.String(), "game.zip.fix.en.json: fix file not supported for this package type, ignored") {
		t.Errorf("fix file beside a build:\n%s", fixOut.String())
	}
	writeTree(t, root, map[string][]byte{"other/game.zip": zipTree(t, "Game", map[string][]byte{"readme.md": []byte("Alice")}, false)})
	var out bytes.Buffer
	other := filepath.Join(root, "other", "game.zip")
	if code := checkFiles([]string{"-v", other}, &out); code != 1 || !strings.Contains(out.String(), "no assets/ in it") {
		t.Errorf("not a build: %d\n%s", code, out.String())
	}
}

// gardenAt is the garden game's build with its data folder at data, as
// another platform lays it out.
func gardenAt(data string) map[string][]byte {
	files := map[string][]byte{}
	for name, b := range gardenFiles() {
		if rest, ok := strings.CutPrefix(name, gardenData+"/"); ok {
			files[data+"/"+rest] = b
		}
	}
	return files
}

// TestUnityDirLimit: a build is looked for in at most unityDirLimit
// folders, those read to see if they are one included.
func TestUnityDirLimit(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, gardenAt("zz/Data"))
	if got := unityDir(dir); got != filepath.Join(dir, "zz", "Data") {
		t.Fatalf("found %q", got)
	}
	for i := range unityDirLimit {
		if err := os.Mkdir(filepath.Join(dir, fmt.Sprintf("a%04d", i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got := unityDir(dir); got != "" {
		t.Errorf("found %q past the limit", got)
	}
}

// TestUnityPlatforms: a build's data folder is found by what it holds,
// wherever its platform puts it: a macOS app's, named after the app, an
// Android package's, and one named any other way, in a folder or a zip.
func TestUnityPlatforms(t *testing.T) {
	for _, c := range []struct{ data, title string }{
		{"Alice at the Gate.app/Contents/Resources/Data", "Alice at the Gate"},
		{"assets/bin/Data", "garden"},
		{"Build/Files", "garden"},
	} {
		root := t.TempDir()
		dir := filepath.Join(root, "garden")
		writeTree(t, dir, gardenAt(c.data))
		if got := unityDir(dir); got != filepath.Join(dir, filepath.FromSlash(c.data)) {
			t.Errorf("%s: found %q in the folder", c.data, got)
		}
		writeTree(t, root, map[string][]byte{"zipped/game.zip": zipTree(t, "Garden", gardenAt(c.data), true)})
		zipped := filepath.Join(root, "zipped", "game.zip")
		if got := unityZipData(zipped); got != "Garden/"+c.data {
			t.Errorf("%s: found %q in the zip", c.data, got)
		}
		for _, arg := range []string{dir, zipped} {
			var out bytes.Buffer
			if code := checkFiles([]string{"-v", arg}, &out); code != 0 || !strings.Contains(out.String(), ": ok, ") {
				t.Errorf("%s: %d\n%s", arg, code, out.String())
			}
		}
		vs, _, _ := packageStories(zipped, "garden")
		if len(vs) != 1 || vs[0].title != c.title {
			t.Errorf("%s: %+v", c.data, vs)
		}
	}
	// Android's is no build slim can copy.
	root := t.TempDir()
	apk := filepath.Join(root, "game.apk")
	if err := os.WriteFile(apk, zipTree(t, "assets", gardenAt("bin/Data"), false), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := slimUnsupported(apk); got != "a Unity build for Android" {
		t.Errorf("slim of an Android build: %q", got)
	}
	for data, want := range map[string]string{
		"/games/Bob.app/Contents/Resources/Data": "Bob",
		"Bob.app/Contents/Resources/Data":        "Bob",
		"Bob/Contents/Resources/Data":            "",
		"Bob.app/Contents/Data":                  "",
		"assets/bin/Data":                        "",
		"Bob_Data":                               "Bob",
	} {
		if got := unityProduct(data); got != want {
			t.Errorf("product of %q: %q, want %q", data, got, want)
		}
	}
}

// TestUnityPicture: a sprite's picture is cut from its texture, in the
// texture object or streamed from a resource file, whatever the format
// of its pixels; a name of no sprite, or a texture that can't be read, is
// an error.
func TestUnityPicture(t *testing.T) {
	// 4 wide and 2 high: a red row below a blue one.
	var rgba []byte
	for i := range 4 * 2 {
		if i < 4 {
			rgba = append(rgba, 255, 0, 0, 255)
		} else {
			rgba = append(rgba, 0, 0, 255, 255)
		}
	}
	// The quarters, half see-through.
	var dxt5 []byte
	for c := range slices.Chunk(quarters(), 8) {
		dxt5 = append(dxt5, crunchtest.DXT5(0x80, 0x80, [16]uint8{}, c)...)
	}
	crn := crunchtest.Encode(8, 8, true, dxt5)

	s := &fungustest.Scene{Path: "Assets/Pictures.unity"}
	inData := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "a", Width: 4, Height: 2, Format: crunch.RGBA32, Data: rgba}.Bytes())
	streamed := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "b", Width: 8, Height: 8, Format: crunch.DXT5Crunched,
		Stream: "pictures.resS", Offset: 3, Size: uint32(len(crn))}.Bytes())
	pastEnd := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "c", Width: 8, Height: 8, Format: crunch.DXT5Crunched,
		Stream: "pictures.resS", Offset: 4, Size: uint32(len(crn))}.Bytes())
	bad := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "d", Width: 4, Height: 4, Format: crunch.DXT5Crunched, Data: []byte("Bob")}.Bytes())
	sprite := func(tex int64, r [4]float32) string {
		id := s.Raw(unity.ClassSprite, unitytest.Sprite{Name: "s", Rect: r, TextureRect: r, Texture: fungustest.Ref(tex)}.Bytes())
		return fmt.Sprintf("level0/0/%d.png", id)
	}
	top := sprite(inData, [4]float32{1, 1, 2, 1})
	bottom := sprite(inData, [4]float32{1, 0, 2, 1})
	topLeft := sprite(streamed, [4]float32{0, 4, 4, 4})
	broken := []string{sprite(pastEnd, [4]float32{0, 0, 8, 8}), sprite(bad, [4]float32{0, 0, 4, 4}),
		"level0/0/999.png", "level9/0/1.png", "level0/x/1.png", "picture.png"}

	files := map[string][]byte{"pictures.resS": append([]byte("Bob"), crn...)}
	for name, b := range fungustest.Build(s) {
		files[name] = b
	}
	dir := t.TempDir()
	writeTree(t, dir, files)
	for name, want := range map[string]struct {
		w, h int
		c    color.NRGBA
	}{
		top:     {2, 1, color.NRGBA{0, 0, 255, 255}},
		topLeft: {4, 4, color.NRGBA{0, 0, 255, 128}},
	} {
		b, err := unityPicture(dir, name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		m, kind := pictureOfBytes(t, b)
		if form := map[bool]string{true: "jpeg", false: "png"}[want.c.A == 255]; kind != form {
			t.Errorf("%s: a %s, want a %s", name, kind, form)
		}
		if !solid(m, want.w, want.h, want.c) {
			t.Errorf("%s: %v, %v", name, m.Bounds(), m.At(0, 0))
		}
	}
	foreground, err := strconv.ParseInt(strings.TrimSuffix(path.Base(bottom), ".png"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	background, err := strconv.ParseInt(strings.TrimSuffix(path.Base(top), ".png"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	sprites := map[int64]unity.PPtr{1: {PathID: background}, 2: {PathID: foreground}}
	scene := &fungus.Scene{File: "level0", UISprites: sprites,
		ArtParents: map[int64][]int64{2: {1}},
		ArtRects: map[int64]unity.UIRect{
			1: {Size: [2]float32{2, 1}},
			2: {AnchorMin: [2]float32{0.5, 0}, AnchorMax: [2]float32{0.5, 0}, Size: [2]float32{1, 1}, Scale: [3]float32{1, 1, 1}},
		}}
	layered, err := unityPicture(dir, unityViewPictureName(scene, 2))
	if err != nil {
		t.Fatal(err)
	}
	// A JPEG shares a pixel's colour with its neighbours', so the
	// composite is the JPEG of the backdrop's blue on the left and the
	// sprite's red on the right.
	drawn := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	drawn.Set(0, 0, color.NRGBA{0, 0, 255, 255})
	drawn.Set(1, 0, color.NRGBA{255, 0, 0, 255})
	b, err := fitPicture(drawn, maxPicture)
	if err != nil {
		t.Fatal(err)
	}
	m, want := jpegOf(t, layered), jpegOf(t, b)
	if m.Bounds() != image.Rect(0, 0, 2, 1) || !near(m.At(0, 0), color.NRGBAModel.Convert(want.At(0, 0)).(color.NRGBA)) ||
		!near(m.At(1, 0), color.NRGBAModel.Convert(want.At(1, 0)).(color.NRGBA)) {
		t.Fatalf("unexpected composite: %v, %v, %v", m.Bounds(), m.At(0, 0), m.At(1, 0))
	}
	scene.UISprites[3] = sprites[2]
	scene.ArtParents[3] = []int64{1}
	scene.ArtRects[3] = unity.UIRect{Size: [2]float32{1, 1}, Scale: [3]float32{1, 1, 1}}
	if unityViewPictureName(scene, 2) == unityViewPictureName(scene, 3) {
		t.Fatal("reused sprites lost their individual placements")
	}
	for _, name := range broken {
		if _, err := unityPicture(dir, name); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// noise is w by h pixels of random opaque colours, which a PNG can't
// make much smaller.
func noise(w, h int) []byte {
	r := rand.New(rand.NewPCG(1, 2))
	b := make([]byte, 4*w*h)
	for i := range b {
		b[i] = byte(r.Uint32())
		if i%4 == 3 {
			b[i] = 255
		}
	}
	return b
}

// TestUnityPictureFits: a sprite with transparency, whose PNG would be
// over the bot's limit, is shrunk, its shape kept, till it is under it.
func TestUnityPictureFits(t *testing.T) {
	const w, h = 1024, 768 // about 2.4 MB as a PNG
	px := noise(w, h)
	for i := 3; i < len(px); i += 4 {
		px[i] = 128
	}
	s := &fungustest.Scene{Path: "Assets/Pictures.unity"}
	tex := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "a", Width: w, Height: h, Format: crunch.RGBA32, Data: px}.Bytes())
	r := [4]float32{0, 0, w, h}
	id := s.Raw(unity.ClassSprite, unitytest.Sprite{Name: "s", Rect: r, TextureRect: r, Texture: fungustest.Ref(tex)}.Bytes())
	dir := t.TempDir()
	writeTree(t, dir, fungustest.Build(s))
	b, err := unityPicture(dir, fmt.Sprintf("level0/0/%d.png", id))
	if err != nil {
		t.Fatal(err)
	}
	m := pngOf(t, b)
	if len(b) > maxPicture || m.Bounds().Dx() >= w || m.Bounds().Dx()*h/w-m.Bounds().Dy() > 1 {
		t.Fatalf("%d bytes, %v", len(b), m.Bounds())
	}
}

// TestFitPicture: an opaque picture is a JPEG, one that isn't, on its
// edge or inside, a PNG; a picture that fits is kept as it is, one that
// doesn't is shrunk, its shape kept, in the same form; one that can't
// fit even when small is an error.
func TestFitPicture(t *testing.T) {
	const w, h = 300, 100
	with := func(x, y int, a uint8) *image.NRGBA {
		m := image.NewNRGBA(image.Rect(0, 0, w, h))
		copy(m.Pix, noise(w, h))
		if a != 0xff {
			m.Pix[m.PixOffset(x, y)+3] = a
		}
		return m
	}
	for _, c := range []struct {
		name   string
		m      image.Image
		decode func(*testing.T, []byte) image.Image
	}{
		{"opaque", with(0, 0, 0xff), jpegOf},
		{"see-through on its edge", with(w-1, h/2, 0xfe), pngOf},
		{"a little see-through inside", with(w/2, 1, 0xfe), pngOf},
	} {
		b, err := fitPicture(c.m, 1<<20)
		if err != nil || c.decode(t, b).Bounds() != image.Rect(0, 0, w, h) {
			t.Fatalf("%s, a picture that fits: %v", c.name, err)
		}
		limit := len(b) / 4
		b, err = fitPicture(c.m, limit)
		if err != nil || len(b) > limit {
			t.Fatalf("%s, shrunk: %d bytes, %v", c.name, len(b), err)
		}
		if r := c.decode(t, b).Bounds(); r.Dx() >= w || max(r.Dx()-3*r.Dy(), 3*r.Dy()-r.Dx()) > 3 {
			t.Fatalf("%s, shrunk to %v", c.name, r)
		}
		if _, err := fitPicture(c.m, 10); err == nil {
			t.Fatalf("%s: no error for a limit no picture fits", c.name)
		}
	}
}

// TestFitPictureCutOpaque: a picture cut from an opaque one, away from
// the origin as cropRing gives it, is told to be opaque without a copy
// of its pixels, and sent as a JPEG.
func TestFitPictureCutOpaque(t *testing.T) {
	const side = 1000
	whole := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := range whole.Pix {
		whole.Pix[i] = 0xff
	}
	cut := whole.SubImage(whole.Rect.Inset(1))
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	b, err := fitPicture(cut, 1<<20)
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatal(err)
	}
	if got := jpegOf(t, b).Bounds(); got != image.Rect(0, 0, side-2, side-2) {
		t.Errorf("sent at %v", got)
	}
	if n := after.TotalAlloc - before.TotalAlloc; n >= uint64(len(cut.(*image.RGBA).Pix))/2 {
		t.Errorf("%d bytes allocated, as for a copy of its pixels", n)
	}
}

// TestCropRing: a picture whose only pixels that aren't opaque are on
// its outer ring loses that ring, its other pixels kept; one that is
// opaque, isn't opaque inside or is under three pixels on a side is kept.
func TestCropRing(t *testing.T) {
	picture := func(w, h int, see ...image.Point) *image.NRGBA {
		m := image.NewNRGBA(image.Rect(0, 0, w, h))
		copy(m.Pix, noise(w, h))
		for _, p := range see {
			m.Pix[m.PixOffset(p.X, p.Y)+3] = 0
		}
		return m
	}
	ring := func(w, h int) []image.Point {
		var ps []image.Point
		for y := range h {
			for x := range w {
				if !image.Pt(x, y).In(image.Rect(1, 1, w-1, h-1)) {
					ps = append(ps, image.Pt(x, y))
				}
			}
		}
		return ps
	}
	for _, c := range []struct {
		name    string
		m       *image.NRGBA
		cropped bool
	}{
		{"opaque", picture(5, 4), false},
		{"see-through all round its edge", picture(5, 4, ring(5, 4)...), true},
		{"see-through at one corner", picture(5, 4, image.Pt(4, 3)), true},
		{"three pixels across", picture(3, 3, ring(3, 3)...), true},
		{"see-through inside", picture(5, 4, image.Pt(0, 0), image.Pt(2, 2)), false},
		{"two pixels high", picture(5, 2, image.Pt(0, 0)), false},
		{"one pixel wide", picture(1, 4, image.Pt(0, 0)), false},
	} {
		got := cropRing(c.m)
		if !c.cropped {
			if got != image.Image(c.m) {
				t.Errorf("%s: cropped to %v", c.name, got.Bounds())
			}
			continue
		}
		b := c.m.Bounds()
		if got.Bounds().Size() != b.Inset(1).Size() {
			t.Errorf("%s: %v, not %v", c.name, got.Bounds().Size(), b.Inset(1).Size())
			continue
		}
		g := got.Bounds()
		for y := range g.Dy() {
			for x := range g.Dx() {
				if !near(got.At(g.Min.X+x, g.Min.Y+y), c.m.NRGBAAt(x+1, y+1)) {
					t.Errorf("%s: pixel %d,%d is %v", c.name, x, y, got.At(g.Min.X+x, g.Min.Y+y))
				}
			}
		}
	}
}

// TestUnityPictureCrop: a sprite see-through only on its outer ring is
// sent as a JPEG one pixel smaller on each side; one see-through inside
// is sent as a PNG of its size.
func TestUnityPictureCrop(t *testing.T) {
	const w, h = 40, 30
	edge := noise(w, h)
	inside := noise(w, h)
	for x := range w {
		edge[4*x+3] = 0
		edge[4*((h-1)*w+x)+3] = 0
	}
	inside[4*(h/2*w+w/2)+3] = 0
	s := &fungustest.Scene{Path: "Assets/Pictures.unity"}
	r := [4]float32{0, 0, w, h}
	ids := map[string]int64{}
	for name, px := range map[string][]byte{"edge": edge, "inside": inside} {
		tex := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: name, Width: w, Height: h, Format: crunch.RGBA32, Data: px}.Bytes())
		ids[name] = s.Raw(unity.ClassSprite, unitytest.Sprite{Name: name, Rect: r, TextureRect: r, Texture: fungustest.Ref(tex)}.Bytes())
	}
	dir := t.TempDir()
	writeTree(t, dir, fungustest.Build(s))
	b, err := unityPicture(dir, fmt.Sprintf("level0/0/%d.png", ids["edge"]))
	if err != nil {
		t.Fatal(err)
	}
	if got := jpegOf(t, b).Bounds(); got != image.Rect(0, 0, w-2, h-2) {
		t.Errorf("see-through on its edge: %v", got)
	}
	b, err = unityPicture(dir, fmt.Sprintf("level0/0/%d.png", ids["inside"]))
	if err != nil {
		t.Fatal(err)
	}
	if got := pngOf(t, b).Bounds(); got != image.Rect(0, 0, w, h) {
		t.Errorf("see-through inside: %v", got)
	}
}

// TestUnityPictureForms: a picture reads the same from a build in a
// folder, a zipped one, stored or compressed, and a zipped one whose
// files are in a bundle of small blocks, its pixels in the texture or
// streamed from a resource file in the bundle or beside it. Each is
// read from the build's index, which is read once and kept, read again
// once the build is replaced, in a folder any of its files, and dropped
// once unused for unityIndexIdle.
func TestUnityPictureForms(t *testing.T) {
	const w, h = 64, 64
	pix := noise(w, h)
	s := &fungustest.Scene{Path: "Assets/Pictures.unity"}
	inData := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "a", Width: w, Height: h, Format: crunch.RGBA32, Data: pix}.Bytes())
	streamed := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "b", Width: w, Height: h, Format: crunch.RGBA32,
		Stream: "pictures.resS", Offset: 3, Size: uint32(len(pix))}.Bytes())
	r := [4]float32{8, 8, 32, 16}
	var names []string
	for _, tex := range []int64{inData, streamed} {
		id := s.Raw(unity.ClassSprite, unitytest.Sprite{Name: "s", Rect: r, TextureRect: r, Texture: fungustest.Ref(tex)}.Bytes())
		names = append(names, fmt.Sprintf("level0/0/%d.png", id))
	}
	loose := fungustest.Build(s)
	resS := append([]byte("Bob"), pix...)
	folder := map[string][]byte{"pictures.resS": resS}
	maps.Copy(folder, loose)
	bundle := unitytest.Bundle{BlockSize: 1 << 10}
	for _, name := range slices.Sorted(maps.Keys(loose)) {
		bundle.Add(name, loose[name], true)
	}
	inBundle := bundle
	inBundle.Add("pictures.resS", resS, false)
	besides := map[string][]byte{"data.unity3d": bundle.Bytes(), "pictures.resS": resS}
	root := t.TempDir()
	dir := filepath.Join(root, gardenData)
	writeTree(t, dir, folder)
	forms := map[string]string{"folder": dir}
	for form, files := range map[string]map[string][]byte{
		"in its bundle":     {"data.unity3d": inBundle.Bytes()},
		"beside its bundle": besides,
		"loose":             folder,
	} {
		in := map[string][]byte{}
		for name, b := range files {
			in[gardenData+"/"+name] = b
		}
		for _, deflate := range []bool{false, true} {
			p := filepath.Join(root, fmt.Sprintf("%s %v.zip", form, deflate))
			if err := os.WriteFile(p, zipTree(t, "Garden", in, deflate), 0o644); err != nil {
				t.Fatal(err)
			}
			forms[fmt.Sprintf("%s, compressed %v", form, deflate)] = p + "!Garden/" + gardenData
		}
	}
	want := map[string][]byte{}
	for _, name := range names {
		b, err := unityPicture(dir, name)
		if err != nil {
			t.Fatal(err)
		}
		if m, _ := pictureOfBytes(t, b); m.Bounds().Dx() != 32 || m.Bounds().Dy() != 16 {
			t.Fatalf("%s: %v", name, m.Bounds())
		}
		want[name] = b
	}
	for form, data := range forms {
		for _, name := range names {
			if b, err := unityPicture(data, name); err != nil || !bytes.Equal(b, want[name]) {
				t.Errorf("%s, %s: %v", form, name, err)
			}
		}
	}

	data := forms["in its bundle, compressed true"]
	unityIndexes.Lock()
	kept := unityIndexes.m[data]
	unityIndexes.Unlock()
	if kept == nil {
		t.Fatal("no index kept")
	}
	if _, err := unityPicture(data, names[0]); err != nil {
		t.Fatal(err)
	}
	unityIndexes.Lock()
	again := unityIndexes.m[data]
	unityIndexes.Unlock()
	if again != kept {
		t.Error("the index read again for a build that hasn't changed")
	}
	zipPath, _, _ := strings.Cut(data, "!")
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(zipPath, later, later); err != nil {
		t.Fatal(err)
	}
	if _, err := unityPicture(data, names[0]); err != nil {
		t.Fatal(err)
	}
	unityIndexes.Lock()
	again = unityIndexes.m[data]
	unityIndexes.Unlock()
	if again == kept {
		t.Error("the index kept for a build replaced")
	}
	unityIndexes.Lock()
	next := sweepUnityIndexesLocked(time.Now())
	_, ok := unityIndexes.m[data]
	unityIndexes.Unlock()
	if !ok {
		t.Error("an index in use dropped")
	}
	if next <= 0 || next > unityIndexIdle {
		t.Errorf("the next sweep in %v", next)
	}
	unityIndexes.Lock()
	sweepUnityIndexesLocked(time.Now().Add(unityIndexIdle))
	_, ok = unityIndexes.m[data]
	unityIndexes.Unlock()
	if ok {
		t.Error("an unused index kept")
	}

	// In a folder, a build is told from another by any of its files.
	if _, err := unityPicture(dir, names[1]); err != nil {
		t.Fatal(err)
	}
	unityIndexes.Lock()
	kept = unityIndexes.m[dir]
	unityIndexes.Unlock()
	if err := os.WriteFile(filepath.Join(dir, "pictures.resS"), append([]byte("Alice"), pix...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := unityPicture(dir, names[1]); err != nil {
		t.Fatal(err)
	}
	unityIndexes.Lock()
	again = unityIndexes.m[dir]
	unityIndexes.Unlock()
	if again == kept {
		t.Error("the index kept for a folder build one of whose files was replaced")
	}
}

// TestUnityPictureSide: a picture larger than unityPictureSide is drawn
// that size on its longer side, its shape kept.
func TestUnityPictureSide(t *testing.T) {
	const w, h = 2 * unityPictureSide, 64
	var px []byte
	for range w * h {
		px = append(px, 0, 128, 0, 255)
	}
	s := &fungustest.Scene{Path: "Assets/Pictures.unity"}
	tex := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "a", Width: w, Height: h, Format: crunch.RGBA32, Data: px}.Bytes())
	r := [4]float32{0, 0, w, h}
	id := s.Raw(unity.ClassSprite, unitytest.Sprite{Name: "s", Rect: r, TextureRect: r, Texture: fungustest.Ref(tex)}.Bytes())
	dir := t.TempDir()
	writeTree(t, dir, fungustest.Build(s))
	b, err := unityPicture(dir, fmt.Sprintf("level0/0/%d.png", id))
	if err != nil {
		t.Fatal(err)
	}
	if m := jpegOf(t, b); !solid(m, unityPictureSide, h/2, color.NRGBA{0, 128, 0, 255}) {
		t.Fatalf("%v, %v", m.Bounds(), m.At(0, 0))
	}
}

// TestUnityBounded: a build's stored bundle in a zip is read where it is,
// not into memory, so one over the limit of what is read whole still
// plays; a compressed one over it doesn't.
func TestUnityBounded(t *testing.T) {
	fs := fungustest.Build(gardenScenes()...)
	var bundle unitytest.Bundle
	bundle.Modes = []uint16{0}
	for _, name := range slices.Sorted(maps.Keys(fs)) {
		bundle.Add(name, fs[name], true)
	}
	bundle.Add("filler.resS", make([]byte, 3<<20), false)
	files := map[string][]byte{gardenData + "/data.unity3d": bundle.Bytes()}
	for name, b := range fungustest.Assemblies() {
		files[gardenData+"/Managed/"+name+".dll"] = b
	}
	defer func(n uint64) { maxEntry = n }(maxEntry)
	maxEntry = 1 << 20
	dir := t.TempDir()
	for _, deflate := range []bool{false, true} {
		p := filepath.Join(dir, "game.zip")
		writeTree(t, dir, map[string][]byte{"game.zip": zipTree(t, "Garden", files, deflate)})
		vs, _ := scanPackage(p, "garden")
		if len(vs) != 1 {
			t.Fatalf("variants %+v", vs)
		}
		st, err := readVariant(vs[0])
		if deflate != (err != nil) || !deflate && len(st.Passages) < 5 {
			t.Errorf("compressed %v: %v", deflate, err)
		}
	}
}

// TestUnityZipSizes: a stored file whose size, as the zip has it, runs
// past the zip's end is refused, not read; a data folder named _Data
// alone gives no product name, so the story takes its folder's name.
func TestUnityZipSizes(t *testing.T) {
	files := gardenFiles()
	zb := zipTree(t, "Garden", files, false)
	name := "Garden/" + gardenData + "/" + unityManager
	// Its central directory entry: the sizes are 20 and 24 bytes in.
	at := -1
	for i := bytes.Index(zb, []byte("PK\x01\x02")); i >= 0 && at < 0; {
		if bytes.HasPrefix(zb[i+46:], []byte(name)) {
			at = i
		}
		next := bytes.Index(zb[i+4:], []byte("PK\x01\x02"))
		if next < 0 {
			break
		}
		i += 4 + next
	}
	if at < 0 {
		t.Fatal("no central directory entry")
	}
	for _, off := range []int{20, 24} {
		copy(zb[at+off:], []byte{0xf0, 0xff, 0xff, 0x7f})
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "game.zip")
	if err := os.WriteFile(p, zb, 0o600); err != nil {
		t.Fatal(err)
	}
	ub, err := openUnity(p+"!Garden/"+gardenData, true)
	if err != nil {
		t.Fatal(err)
	}
	defer ub.Close()
	if _, _, err := ub.fs.Open(unityManager); !errors.Is(err, unity.ErrFormat) {
		t.Errorf("a size past the end: %v", err)
	}
	if _, _, err := ub.fs.Open("level1"); err != nil {
		t.Errorf("a file of the right size: %v", err)
	}

	if unityProduct("Garden") != "" || unityID("") != "" || unityID("Alice_Data") != "alice" {
		t.Errorf("product %q, ids %q %q", unityProduct("Garden"), unityID(""), unityID("Alice_Data"))
	}
	if v := unityVariant("/stories/garden/_Data", "garden"); v.title != "garden" {
		t.Errorf("title %q", v.title)
	}
}

func TestPictureOfferDerivedFromClickHandlers(t *testing.T) {
	d, err := fungustest.Domain()
	if err != nil {
		t.Fatal(err)
	}
	cmd := func(name string) *clr.Type {
		t.Helper()
		c, ok := d.Lookup(fungustest.Game, "Garden", name)
		if !ok {
			t.Fatalf("missing synthetic %s command", name)
		}
		return c
	}
	open := fungus.Click{Class: "Garden.ParcelDesk", Asm: fungustest.Game, Method: "OpenParcel"}
	close := fungus.Click{Class: "Garden.ParcelDesk", Asm: fungustest.Game, Method: "CloseParcel"}
	scene := &fungus.Scene{Clicks: []fungus.Click{open, close}}
	game := &fungus.Game{Scenes: []*fungus.Scene{scene}}
	offer, _ := pictureOfferIn(game, cmd("Parcel"))
	postcard, _ := pictureOfferIn(game, cmd("Postcard"))
	if !offer || postcard {
		t.Fatal("expected only the command with a choice to offer its picture")
	}
	scene.Clicks = []fungus.Click{open}
	if offer, _ := pictureOfferIn(game, cmd("Parcel")); offer {
		t.Fatal("one click handler should not imply a choice")
	}
}

func TestUnityCompositeReplacesAdjacentBackdrop(t *testing.T) {
	const background = "scene/8/95.png"
	const composite = "scene/8/96~8~95~0~0~1000000~1000000.png"
	result := story.Result{
		Lines:    []string{"", "", "Alice opened the door."},
		Pictures: map[int]string{0: background, 1: composite},
		Beats:    []time.Duration{0, 2 * time.Second},
	}
	lines := playLines(result)
	if len(lines) != 2 {
		t.Fatalf("expected one image and narration, got %d lines", len(lines))
	}
	_, _, picture := lineParts(lines[0])
	if _, beat := lineBeat(lines[0]); picture != composite || beat != 2*time.Second {
		t.Fatalf("the finished reveal lost its composite or timing")
	}
	result.Lines[0] = "Alice was waiting."
	if len(playLines(result)) != 3 {
		t.Fatal("a backdrop with narration was removed")
	}
	result.Lines[0] = ""
	result.Pictures[0] = "other/8/95.png"
	if len(playLines(result)) != 3 {
		t.Fatal("a different scene's picture was removed")
	}
}

// TestUnityCodeCap: with more assemblies than a domain holds, the
// game's own are read first, then Unity's core, then its other modules,
// then .NET's, in a folder or a zip, each kept in its order.
func TestUnityCodeCap(t *testing.T) {
	files := map[string][]byte{gardenData + "/" + unityManager: []byte("gm")}
	add := func(name string) { files[gardenData+"/Managed/"+name+".dll"] = []byte(name) }
	for i := range clr.MaxAssemblies {
		add(fmt.Sprintf("System.Part%02d", i))
		add(fmt.Sprintf("UnityEngine.Part%02dModule", i))
	}
	add("UnityEngine.CoreModule")
	add("Zed")
	add("Assembly-CSharp")
	root := t.TempDir()
	writeTree(t, filepath.Join(root, "garden"), files)
	writeTree(t, root, map[string][]byte{"game.zip": zipTree(t, "Garden", files, false)})
	for _, data := range []string{filepath.Join(root, "garden", gardenData), filepath.Join(root, "game.zip") + "!Garden/" + gardenData} {
		ub, err := openUnity(data, true)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, b := range ub.dlls {
			names = append(names, string(b))
		}
		ub.Close()
		want := []string{"Assembly-CSharp", "UnityEngine.CoreModule"}
		for i := range clr.MaxAssemblies - 3 {
			want = append(want, fmt.Sprintf("UnityEngine.Part%02dModule", i))
		}
		want = append(want, "Zed")
		if !slices.Equal(names, want) {
			t.Errorf("%s: read %q", data, names)
		}
	}
}

// TestUnityBuildsOfOneGame: a stories folder holding the same Unity
// game built for two systems plays it from one of them, the first by
// name, and notes the other as the same game, rather than leaving both
// out for wanting the same story id.
func TestUnityBuildsOfOneGame(t *testing.T) {
	mac := map[string][]byte{"Contents/MacOS/Alice at the Gate": []byte("Mach-O")}
	for name, b := range gardenFiles() {
		if rest, ok := strings.CutPrefix(name, gardenData+"/"); ok {
			mac["Contents/Resources/Data/"+rest] = b
		}
	}
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeTree(t, stories, map[string][]byte{
		"gate linux.zip": zipTree(t, "Gate", gardenFiles(), false),
		"gate mac.zip":   zipTree(t, "Alice at the Gate.app", mac, false),
	})
	r.restart(nil)
	if ids := storyIDs(r); !slices.Contains(ids, "alice-at-the-gate_en") {
		t.Fatalf("ids %q\n%s", ids, r.logs)
	}
	var out strings.Builder
	checkPaths([]string{stories}, false, &out)
	if want := "gate mac.zip: left out: it is the same Unity game as gate linux.zip, alice-at-the-gate\n"; !strings.Contains(out.String(), want) {
		t.Errorf("check:\n%s", out.String())
	}
}
