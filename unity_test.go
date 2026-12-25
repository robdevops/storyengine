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
	"io"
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

	"github.com/robdevops/storyengine/internal/arsc/arsctest"
	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/crunch/crunchtest"
	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/fungus/fungustest"
	"github.com/robdevops/storyengine/internal/il2cpp"
	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
	"github.com/robdevops/storyengine/internal/scenecanvas"
	sct "github.com/robdevops/storyengine/internal/scenecanvas/scenecanvastest"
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
		"name texts": len(o.NameTexts) == 1 && len(o.NameTexts["Garden.AliceSays"]) == 1,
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
		{"", "**Alice:** Hello, Bob.\n\na. _ring_"},
		{"1", "_[It rings softly.]_\n\na. _Open the gate_"},
		{"1", "**You**: I open the gate.|[*.jpg image/jpeg] **Alice:** A card for you.|**Alice:** That was my first card.|— The End —"},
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
	// A fix file beside a build is read, and check says so.
	writeTree(t, root, map[string][]byte{"zipped/game.zip.fix.en.json": []byte(`{"lang": "en", "fixes": []}`)})
	var fixOut bytes.Buffer
	checkFiles([]string{"-vv", zipped}, &fixOut)
	if !strings.Contains(fixOut.String(), "fixes en: 0 applied, 0 skipped") {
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
	// Android's, made with Mono, slim copies as any other.
	root := t.TempDir()
	apk := filepath.Join(root, "game.apk")
	if err := os.WriteFile(apk, zipTree(t, "assets", gardenAt("bin/Data"), false), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := slimUnsupported(apk); got != "" {
		t.Errorf("slim of an Android build: %q", got)
	}
	if out, code := slimOut(apk, "-o", filepath.Join(root, "game.slim.zip")); code != 0 {
		t.Errorf("slim of an Android build: %d\n%s", code, out)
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
	turned := func(by string) string { return strings.TrimSuffix(top, ".png") + "@" + by + ".png" }
	topLeft := sprite(streamed, [4]float32{0, 4, 4, 4})
	broken := []string{sprite(pastEnd, [4]float32{0, 0, 8, 8}), sprite(bad, [4]float32{0, 0, 4, 4}),
		"level0/0/999.png", "level9/0/1.png", "level0/x/1.png", "picture.png", turned("4"), turned("x")}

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
		top:         {2, 1, color.NRGBA{0, 0, 255, 255}},
		turned("1"): {w: 1, h: 2, c: color.NRGBA{B: 255, A: 255}},
		topLeft:     {4, 4, color.NRGBA{0, 0, 255, 128}},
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

// TestUnityPictureSplit: a picture is read from a build in an APK of a
// zip of split APKs, its files stored or compressed.
func TestUnityPictureSplit(t *testing.T) {
	const w, h = 8, 4
	s := &fungustest.Scene{Path: "Assets/Pictures.unity"}
	tex := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "a", Width: w, Height: h, Format: crunch.RGBA32, Data: noise(w, h)}.Bytes())
	r := [4]float32{0, 0, w, h}
	id := s.Raw(unity.ClassSprite, unitytest.Sprite{Name: "s", Rect: r, TextureRect: r, Texture: fungustest.Ref(tex)}.Bytes())
	files := map[string][]byte{"AndroidManifest.xml": []byte("x")}
	for name, b := range fungustest.Build(s) {
		files[glueAndroid+"/"+name] = b
	}
	for _, deflate := range []bool{true, false} {
		dir := t.TempDir()
		writeTree(t, dir, map[string][]byte{"game.zip": zipBytes(t, map[string][]byte{
			"base.apk":             zipBytes(t, files, deflate),
			"config.arm64_v8a.apk": zipBytes(t, map[string][]byte{"lib/arm64-v8a/libmain.so": []byte("x")}, true),
		}, false)})
		data := filepath.Join(dir, "game.zip") + "!base.apk!" + glueAndroid
		b, err := unityPicture(data, fmt.Sprintf("level0/0/%d.png", id))
		if err != nil {
			t.Fatalf("deflate %v: %v", deflate, err)
		}
		if len(b) == 0 {
			t.Errorf("deflate %v: no picture", deflate)
		}
		if _, err := unityPicture(data, "level9/0/1.png"); err == nil {
			t.Errorf("deflate %v: a picture of no file", deflate)
		}
		forgetSharedPkg(filepath.Join(dir, "game.zip"))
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

// canvasBuild is a build's data folder of one SceneCanvas graph: Alice
// greets Bob, and the story ends.
func canvasBuild() sct.Build {
	return sct.Build{
		Contacts: []string{"Alice", "Bob"},
		Canvases: []sct.Canvas{{Nodes: []sct.Node{
			{Class: "StartNode", Next: sct.To(0, 1)},
			{Class: "TextNode", Next: sct.To(0, 2), Text: "Hello, Bob.", From: 1, Seconds: 1},
			{Class: "EndNode", Text: "Goodbye, Alice."},
		}}},
	}
}

// canvasIL2CPP is canvasBuild's code as IL2CPP makes it: its native
// library and its metadata.
func canvasIL2CPP(t *testing.T) (bin, meta []byte) {
	t.Helper()
	d, err := sct.Domain()
	if err != nil {
		t.Fatal(err)
	}
	return il2cpptest.FromDomain(d)
}

// canvasAt is canvasBuild's data folder at data, with more files, by
// their paths from where data is.
func canvasAt(data string, more map[string][]byte) map[string][]byte {
	files := map[string][]byte{}
	for name, b := range canvasBuild().FS() {
		files[data+"/"+name] = b
	}
	maps.Copy(files, more)
	return files
}

// zipBytes is a zip of files, by their paths in it: stored, or compressed
// if deflate.
func zipBytes(t *testing.T, files map[string][]byte, deflate bool) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		if deflate {
			h.Method = zip.Deflate
		}
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(files[name])
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestIL2CPPFiles: the IL2CPP code of a build is found where its platform
// puts it: an Android package's in the APK's lib/, arm64 first, then
// x86_64, or in its split beside base.apk, config.ABI.apk or
// split_config.ABI.apk; a computer's beside its data folder. A 32-bit
// Android build, and a Windows or macOS one, can't be read, and say so; a
// library looked for and not found is the first looked for.
func TestIL2CPPFiles(t *testing.T) {
	const (
		android = "Managed/Metadata/global-metadata.dat"
		desktop = "il2cpp_data/Metadata/global-metadata.dat"
		arm64   = "lib/arm64-v8a/libil2cpp.so"
		bits32  = "a 32-bit IL2CPP build, which storyengine can't read"
	)
	for _, c := range []struct {
		data           string
		names          []string
		meta, bin, why string
	}{
		{"assets/bin/Data", []string{"assets/bin/Data/" + android, arm64}, android, arm64, ""},
		{"assets/bin/Data", []string{"assets/bin/Data/" + android, "LIB/x86_64/libil2cpp.so", "lib/armeabi-v7a/libil2cpp.so"}, android, "lib/x86_64/libil2cpp.so", ""},
		{"assets/bin/Data", []string{"assets/bin/Data/" + android, "lib/armeabi-v7a/libil2cpp.so", arm64}, android, arm64, ""},
		{"assets/bin/Data", []string{"assets/bin/Data/" + android, "lib/armeabi-v7a/libil2cpp.so"}, android, "", bits32},
		{"assets/bin/Data", []string{"assets/bin/Data/" + android, "lib/x86/libil2cpp.so"}, android, "", bits32},
		{"assets/bin/Data", []string{"assets/bin/Data/" + android}, android, arm64, ""},
		{"assets/bin/Data", []string{arm64}, "", "", ""},
		{"Game/assets/bin/Data", []string{"Game/assets/bin/Data/" + android, "Game/" + arm64}, android, "Game/" + arm64, ""},
		// A split zip: the data in base.apk, the library in its ABI's split.
		{"base.apk!assets/bin/Data", []string{"base.apk!assets/bin/Data/" + android, "config.xxhdpi.apk", "config.arm64_v8a.apk"}, android, "config.arm64_v8a.apk!" + arm64, ""},
		{"base.apk!assets/bin/Data", []string{"base.apk!assets/bin/Data/" + android, "split_config.arm64_v8a.apk"}, android, "split_config.arm64_v8a.apk!" + arm64, ""},
		{"base.apk!assets/bin/Data", []string{"base.apk!assets/bin/Data/" + android, "config.x86_64.apk", "config.armeabi_v7a.apk"}, android, "config.x86_64.apk!lib/x86_64/libil2cpp.so", ""},
		{"base.apk!assets/bin/Data", []string{"base.apk!assets/bin/Data/" + android, "config.arm64_v8a.apk", "base.apk!" + arm64}, android, "base.apk!" + arm64, ""},
		{"base.apk!assets/bin/Data", []string{"base.apk!assets/bin/Data/" + android, "config.armeabi_v7a.apk"}, android, "", bits32},
		{"base.apk!assets/bin/Data", []string{"base.apk!assets/bin/Data/" + android}, android, "base.apk!" + arm64, ""},
		{"Splits/base.apk!assets/bin/Data", []string{"Splits/base.apk!assets/bin/Data/" + android, "Splits/config.arm64_v8a.apk"}, android, "Splits/config.arm64_v8a.apk!" + arm64, ""},
		// A computer's.
		{"Bob_Data", []string{"Bob_Data/" + desktop, "GameAssembly.so"}, desktop, "GameAssembly.so", ""},
		{"/games/Bob/Bob_Data", []string{"/games/Bob/Bob_Data/" + desktop, "/games/Bob/GameAssembly.so"}, desktop, "/games/Bob/GameAssembly.so", ""},
		{"Bob/Bob_Data", []string{"Bob/Bob_Data/" + desktop}, desktop, "Bob/GameAssembly.so", ""},
		{"Bob_Data", []string{"Bob_Data/" + desktop, "GameAssembly.dll"}, desktop, "", "its IL2CPP code is for Windows, which storyengine can't read"},
		{"Bob.app/Contents/Resources/Data", []string{"Bob.app/Contents/Resources/Data/" + desktop, "Bob.app/Contents/Frameworks/GameAssembly.dylib"}, desktop, "", "its IL2CPP code is for macOS, which storyengine can't read"},
		{"xassets/bin/Data", []string{"xassets/bin/Data/" + android, "xassets/bin/GameAssembly.so"}, android, "xassets/bin/GameAssembly.so", ""},
		// A path whose lowered form is longer, or shorter, than it is.
		{"/home/\u0130/assets/bin/Data", []string{"/home/\u0130/assets/bin/Data/" + android, "/home/\u0130/" + arm64}, android, "/home/\u0130/" + arm64, ""},
		{"/home/\u212a/Bob.app/Contents/Resources/Data", []string{"/home/\u212a/Bob.app/Contents/Resources/Data/" + desktop}, desktop, "", "its IL2CPP code is for macOS, which storyengine can't read"},
	} {
		has := func(name string) bool {
			return slices.ContainsFunc(c.names, func(n string) bool { return strings.EqualFold(n, name) })
		}
		meta, bin, why := il2cppFiles(c.data, has)
		if meta != c.meta || bin != c.bin || why != c.why {
			t.Errorf("%s %q: %q %q %q, want %q %q %q", c.data, c.names, meta, bin, why, c.meta, c.bin, c.why)
		}
	}
}

// TestUnityIL2CPP: an Android package of a build made with IL2CPP, with
// no .NET code, is read by its IL2CPP code, its library found in the
// APK's lib/ and traced with its metadata, and its classes laid out from
// them; one whose library is missing notes it as missed, and a 32-bit one
// gives its own error.
func TestUnityIL2CPP(t *testing.T) {
	bin, meta := canvasIL2CPP(t)
	const data = "assets/bin/Data"
	metaName := data + "/Managed/Metadata/global-metadata.dat"
	write := func(more map[string][]byte) string {
		t.Helper()
		p := filepath.Join(t.TempDir(), "game.apk")
		if err := os.WriteFile(p, zipBytes(t, canvasAt(data, more), true), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := write(map[string][]byte{metaName: meta, "lib/arm64-v8a/libil2cpp.so": bin, "lib/armeabi-v7a/libil2cpp.so": []byte("ELF")})
	stop := traceUnityStart(p)
	ub, err := openUnity(p+"!"+data, true)
	if err != nil {
		t.Fatal(err)
	}
	traced := stop()
	if ub.il2cpp == nil || ub.il2cpp.err != nil || ub.il2cpp.binName != "lib/arm64-v8a/libil2cpp.so" || ub.il2cpp.binSize != int64(len(bin)) || !bytes.Equal(ub.il2cpp.meta, meta) {
		t.Fatalf("its code: %+v", ub.il2cpp)
	}
	if !traced["lib/arm64-v8a/libil2cpp.so"] || !traced[metaName] || traced["lib/armeabi-v7a/libil2cpp.so"] {
		t.Errorf("traced %v", traced)
	}
	im, err := il2cpp.Open(ub.il2cpp.bin, ub.il2cpp.binSize, ub.il2cpp.meta)
	if err != nil {
		t.Fatal(err)
	}
	b, err := unity.OpenBuild(ub.fs)
	if err != nil {
		t.Fatal(err)
	}
	v, _ := unity.ParseVersion(b.Unity())
	g, err := scenecanvas.Read(b, layout.NewFor(layout.IL2CPP(im), v))
	b.Close()
	ub.Close()
	if err != nil || len(g.Canvases) != 1 || len(g.Contacts) != 2 {
		t.Fatalf("its graphs: %+v, %v", g, err)
	}
	if st, err := readUnity(variant{unity: p + "!" + data}); err != nil || len(st.Endings()) != 1 {
		t.Errorf("read: %v", err)
	}
	var out bytes.Buffer
	if code := checkFiles([]string{"-v", p}, &out); code != 0 {
		t.Errorf("check: %d\n%s", code, out.String())
	}

	// Its library missing.
	p = write(map[string][]byte{metaName: meta})
	watch := watchUnity(p)
	_, err = readUnity(variant{unity: p + "!" + data})
	if w := watch(); !errors.Is(err, unity.ErrMissing) || !w.missed["lib/arm64-v8a/libil2cpp.so"] {
		t.Errorf("no library: %v, missed %v", err, w.missed)
	}
	// 32-bit only.
	p = write(map[string][]byte{metaName: meta, "lib/armeabi-v7a/libil2cpp.so": []byte("ELF")})
	if _, err := readUnity(variant{unity: p + "!" + data}); err == nil || err.Error() != "a 32-bit IL2CPP build, which storyengine can't read" {
		t.Errorf("32-bit: %v", err)
	}
	// No code at all.
	p = write(nil)
	if _, err := readUnity(variant{unity: p + "!" + data}); err == nil || err.Error() != "no .NET code in its Managed/ folder, and no IL2CPP code" {
		t.Errorf("no code: %v", err)
	}
	// A library that isn't one.
	p = write(map[string][]byte{metaName: meta, "lib/arm64-v8a/libil2cpp.so": []byte("Alice")})
	if _, err := readUnity(variant{unity: p + "!" + data}); !errors.Is(err, il2cpp.ErrFormat) {
		t.Errorf("not a library: %v", err)
	}
}

// TestUnityIL2CPPDesktop: a computer's build made with IL2CPP has its
// metadata in il2cpp_data/ and, for Linux, its library beside the data
// folder, in a folder or a zip; a Windows build's can't be read.
func TestUnityIL2CPPDesktop(t *testing.T) {
	bin, meta := canvasIL2CPP(t)
	const data = "Bob_Data"
	files := canvasAt(data, map[string][]byte{data + "/il2cpp_data/Metadata/global-metadata.dat": meta, "GameAssembly.so": bin})
	root := t.TempDir()
	writeTree(t, filepath.Join(root, "bob"), files)
	writeTree(t, root, map[string][]byte{"bob.zip": zipTree(t, "Bob", files, true)})
	for _, at := range []string{filepath.Join(root, "bob", data), filepath.Join(root, "bob.zip") + "!Bob/" + data} {
		ub, err := openUnity(at, true)
		if err != nil {
			t.Fatal(err)
		}
		code := ub.il2cpp
		ub.Close()
		if code == nil || code.err != nil || code.binSize != int64(len(bin)) {
			t.Errorf("%s: its code %+v", at, code)
		}
		if _, err := readUnity(variant{unity: at}); err != nil {
			t.Errorf("%s: read: %v", at, err)
		}
	}
	win := filepath.Join(root, "win")
	delete(files, "GameAssembly.so")
	files["GameAssembly.dll"] = []byte("MZ")
	writeTree(t, win, files)
	if _, err := readUnity(variant{unity: filepath.Join(win, data)}); err == nil || err.Error() != "its IL2CPP code is for Windows, which storyengine can't read" {
		t.Errorf("windows: %v", err)
	}
}

// TestUnityOpenRoot: a file outside the data folder is opened by its
// name from the zip's root, or of an APK in the zip, stored or
// compressed, within maxNested; it is traced by that name, and one that
// isn't there is noted as missed.
func TestUnityOpenRoot(t *testing.T) {
	lib := []byte("Alice's library")
	split := zipBytes(t, map[string][]byte{"lib/arm64-v8a/libil2cpp.so": lib}, true)
	stored := zipBytes(t, map[string][]byte{"lib/x86_64/libil2cpp.so": lib}, false)
	files := canvasAt("base/assets/bin/Data", nil)
	files["config.arm64_v8a.apk"] = split
	files["split_config.x86_64.apk"] = stored
	files["lib/arm64-v8a/libil2cpp.so"] = lib
	p := filepath.Join(t.TempDir(), "game.zip")
	if err := os.WriteFile(p, zipBytes(t, files, false), 0o600); err != nil {
		t.Fatal(err)
	}
	ub, err := openUnity(p+"!base/assets/bin/Data", false)
	if err != nil {
		t.Fatal(err)
	}
	defer ub.Close()
	u := ub.fs.(*unityZipFS)
	stop, watch := traceUnityStart(p), watchUnity(p)
	for _, name := range []string{"config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so", "SPLIT_CONFIG.x86_64.apk!lib/x86_64/libil2cpp.so", "lib/arm64-v8a/libil2cpp.so"} {
		r, n, err := u.openRoot(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := make([]byte, n)
		if _, err := r.ReadAt(got, 0); err != nil || !bytes.Equal(got, lib) {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	for _, name := range []string{"config.arm64_v8a.apk!lib/x86_64/libil2cpp.so", "config.x86_64.apk!lib/x86_64/libil2cpp.so", "lib/x86_64/libil2cpp.so"} {
		if _, _, err := u.openRoot(name); !errors.Is(err, unity.ErrMissing) {
			t.Errorf("%s: %v", name, err)
		}
	}
	traced, w := stop(), watch()
	if want := []string{"config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so", "lib/arm64-v8a/libil2cpp.so", "split_config.x86_64.apk!lib/x86_64/libil2cpp.so"}; !slices.Equal(slices.Sorted(maps.Keys(traced)), want) {
		t.Errorf("traced %v", traced)
	}
	if want := []string{"config.arm64_v8a.apk!lib/x86_64/libil2cpp.so", "config.x86_64.apk!lib/x86_64/libil2cpp.so", "lib/x86_64/libil2cpp.so"}; !slices.Equal(slices.Sorted(maps.Keys(w.missed)), want) {
		t.Errorf("missed %v", w.missed)
	}
	if u.has("config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so") || !u.has("CONFIG.arm64_v8a.apk") {
		t.Error("has")
	}

	// A split compressed in the zip, as the Play Store's are: it is read
	// into memory, then its library.
	dp := filepath.Join(t.TempDir(), "deflated.zip")
	if err := os.WriteFile(dp, zipBytes(t, files, true), 0o600); err != nil {
		t.Fatal(err)
	}
	ubd, err := openUnity(dp+"!base/assets/bin/Data", false)
	if err != nil {
		t.Fatal(err)
	}
	defer ubd.Close()
	stop = traceUnityStart(dp)
	r, n, err := ubd.fs.(*unityZipFS).openRoot("config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so")
	traced = stop()
	got := make([]byte, max(n, 0))
	if err == nil {
		_, err = r.ReadAt(got, 0)
	}
	if err != nil || !bytes.Equal(got, lib) || !traced["config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so"] {
		t.Errorf("a compressed split: %q, %v, traced %v", got, err, traced)
	}

	defer func(n uint64) { maxNested = n }(maxNested)
	maxNested = uint64(len(lib)) - 1
	ub2, err := openUnity(p+"!base/assets/bin/Data", false)
	if err != nil {
		t.Fatal(err)
	}
	defer ub2.Close()
	if _, _, err := ub2.fs.(*unityZipFS).openRoot("config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so"); err == nil {
		t.Error("over maxNested")
	}
}

// TestUnityMonoKept: a build with .NET code is read as before, its
// IL2CPP files never opened: a Fungus build with no flowchart gives the
// error it gave, and one of SceneCanvas graphs, which no reader of .NET
// code reads, is read as SceneCanvas graphs.
func TestUnityMonoKept(t *testing.T) {
	root := t.TempDir()
	title := &fungustest.Scene{Path: "Assets/Title.unity"}
	title.Object("Title", true)
	files := map[string][]byte{gardenData + "/Managed/Metadata/global-metadata.dat": []byte("meta"), "GameAssembly.so": []byte("ELF")}
	for name, b := range fungustest.Build(title) {
		files[gardenData+"/"+name] = b
	}
	for name, b := range fungustest.Assemblies() {
		files[gardenData+"/Managed/"+name+".dll"] = b
	}
	writeTree(t, root, map[string][]byte{"title.zip": zipTree(t, "Title", files, false)})
	p := filepath.Join(root, "title.zip")
	stop := traceUnityStart(p)
	_, err := readUnity(variant{unity: p + "!Title/" + gardenData})
	traced := stop()
	if err == nil || err.Error() != "not a Fungus game, so storyengine can't read its story" {
		t.Errorf("no flowchart: %v", err)
	}
	if len(traced) == 0 || traced["Title/"+gardenData+"/Managed/Metadata/global-metadata.dat"] || traced["Title/GameAssembly.so"] {
		t.Errorf("traced %v", traced)
	}

	files = canvasAt(gardenData, nil)
	for name, b := range sct.Assemblies() {
		files[gardenData+"/Managed/"+name+".dll"] = b
	}
	writeTree(t, root, map[string][]byte{"canvas.zip": zipTree(t, "Canvas", files, false)})
	if _, err := readUnity(variant{unity: filepath.Join(root, "canvas.zip") + "!Canvas/" + gardenData}); err != nil {
		t.Errorf("a Mono build of SceneCanvas graphs: %v", err)
	}
}

// splitUnity writes a zip of split APKs of glueGraph made with IL2CPP,
// in two languages, as the Play Store gives one, as dir/alice.zip, and
// is its path: base.apk holds the data folder and the metadata, and
// config.arm64_v8a.apk the library, unless noLib; all compressed, but
// data.unity3d stored in base.apk if storeData.
func splitUnity(t *testing.T, dir string, noLib, storeData bool) string {
	t.Helper()
	return splitUnityWith(t, dir, noLib, storeData, nil)
}

// splitUnityWith is splitUnity, with the files of app, by their names in
// base.apk, in place of its own.
func splitUnityWith(t *testing.T, dir string, noLib, storeData bool, app map[string][]byte) string {
	t.Helper()
	bin, meta := glueIL2CPP(t)
	base := map[string][]byte{glueAndroid + "/Managed/Metadata/global-metadata.dat": meta, "AndroidManifest.xml": []byte("manifest")}
	maps.Copy(base, app)
	for n, b := range glueData(glueLangs("de", "en")) {
		base[glueAndroid+"/"+n] = b
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range slices.Sorted(maps.Keys(base)) {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		if storeData && path.Base(name) == "data.unity3d" {
			h.Method = zip.Store
		}
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(base[name])
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	lib := map[string][]byte{"AndroidManifest.xml": []byte("manifest")}
	if !noLib {
		lib["lib/arm64-v8a/libil2cpp.so"] = bin
	}
	files := map[string][]byte{
		"base.apk":             b.Bytes(),
		"config.arm64_v8a.apk": zipBytes(t, lib, true),
		"config.xxhdpi.apk":    zipBytes(t, map[string][]byte{"res/x.png": []byte("png")}, true),
	}
	p := filepath.Join(dir, "alice.zip")
	writeTree(t, dir, map[string][]byte{"alice.zip": zipBytes(t, files, true)})
	return p
}

// TestUnitySplitZip: a zip of split APKs of a build made with IL2CPP is
// read from its base.apk, its data folder base.apk!assets/bin/Data, a
// story in each language, check reading them; its library is read from
// its ABI's split, compressed in the zip and in the split. The files read
// are traced by their names in the APKs, APK!NAME, and its code's folder
// watched; a library missing from the split is missed by that name.
func TestUnitySplitZip(t *testing.T) {
	for _, stored := range []bool{true, false} {
		t.Run(fmt.Sprint("stored ", stored), func(t *testing.T) {
			resetCanvasGames(t)
			p := splitUnity(t, t.TempDir(), false, stored)
			const data = "base.apk!" + glueAndroid
			if got := unityZipData(p); got != data {
				t.Fatalf("data folder %q", got)
			}
			stop, watch := traceUnityStart(p), watchUnity(p)
			vs, notes := scanPackage(p, "alice")
			if got := ids(vs); !slices.Equal(got, []string{"alice_en", "alice_de"}) || len(notes) > 0 {
				t.Fatalf("ids %v, notes %q", got, notes)
			}
			for _, v := range vs {
				if v.unity != p+"!"+data {
					t.Errorf("%s: its data folder %q", v.id, v.unity)
				}
				st, err := readVariant(v)
				if err != nil || !storyHas(st, glueTexts[v.unityLang][1]) {
					t.Errorf("%s: %v", v.id, err)
				}
			}
			traced, w := stop(), watch()
			for _, name := range []string{
				data + "/data.unity3d",
				data + "/Managed/Metadata/global-metadata.dat",
				"config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so",
			} {
				if !traced[name] {
					t.Errorf("%s not traced: %v", name, slices.Sorted(maps.Keys(traced)))
				}
			}
			if traced[glueAndroid+"/data.unity3d"] || traced["config.xxhdpi.apk"] {
				t.Errorf("traced %v", traced)
			}
			if !w.code[data] || len(w.missed) > 0 {
				t.Errorf("watched %+v", w)
			}
			var out bytes.Buffer
			if code := checkFiles([]string{"-v", p}, &out); code != 0 || strings.Count(out.String(), ": ok,") != 2 {
				t.Errorf("check: %d\n%s", code, out.String())
			}
		})
	}

	// Its library missing from its split.
	resetCanvasGames(t)
	p := splitUnity(t, t.TempDir(), true, true)
	watch := watchUnity(p)
	_, err := readUnity(variant{unity: p + "!base.apk!" + glueAndroid})
	if w := watch(); !errors.Is(err, unity.ErrMissing) || !w.missed["config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so"] {
		t.Errorf("no library: %v, missed %v", err, w.missed)
	}
}

// TestUnitySplitData: the data folder of a zip of split APKs,
// ZIP!base.apk!assets/bin/Data, opens with openUnity, its files read from
// base.apk and traced, or missed, as base.apk!NAME; an APK the zip
// doesn't hold is missing.
func TestUnitySplitData(t *testing.T) {
	for _, outerStored := range []bool{false, true} {
		t.Run(fmt.Sprint("its APKs stored ", outerStored), func(t *testing.T) { testUnitySplitData(t, outerStored) })
	}
}

func testUnitySplitData(t *testing.T, outerStored bool) {
	p := splitUnity(t, t.TempDir(), false, true)
	if outerStored { // the same APKs, stored in the zip
		zr, err := zip.OpenReader(p)
		if err != nil {
			t.Fatal(err)
		}
		files := map[string][]byte{}
		for _, f := range zr.File {
			if files[f.Name], err = readEntry(f, maxNested); err != nil {
				t.Fatal(err)
			}
		}
		zr.Close()
		writeTree(t, filepath.Dir(p), map[string][]byte{filepath.Base(p): zipBytes(t, files, false)})
	}
	stop, watch := traceUnityStart(p), watchUnity(p)
	ub, err := openUnity(p+"!base.apk!"+glueAndroid, true)
	if err != nil {
		t.Fatal(err)
	}
	if ub.il2cpp == nil || ub.il2cpp.err != nil || ub.il2cpp.binName != "config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so" {
		t.Fatalf("its code %+v", ub.il2cpp)
	}
	r, n, err := ub.fs.Open("data.unity3d")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.(*io.SectionReader); !ok || n == 0 {
		t.Errorf("a stored file read as %T, %d bytes", r, n)
	}
	if _, _, err := ub.fs.Open("Alice.assets"); !errors.Is(err, unity.ErrMissing) {
		t.Errorf("a missing file: %v", err)
	}
	ub.Close()
	traced, w := stop(), watch()
	if want := []string{
		"base.apk!" + glueAndroid + "/Managed/Metadata/global-metadata.dat",
		"base.apk!" + glueAndroid + "/data.unity3d",
		"config.arm64_v8a.apk!lib/arm64-v8a/libil2cpp.so",
	}; !slices.Equal(slices.Sorted(maps.Keys(traced)), want) {
		t.Errorf("traced %v", slices.Sorted(maps.Keys(traced)))
	}
	if !w.missed["base.apk!"+glueAndroid+"/Alice.assets"] || len(w.missed) != 1 {
		t.Errorf("missed %v", w.missed)
	}
	if _, err := openUnity(p+"!other.apk!"+glueAndroid, true); !errors.Is(err, unity.ErrMissing) {
		t.Errorf("another APK: %v", err)
	}
}

// TestUnitySplitLimit: the library of a zip of split APKs is inflated
// within maxNested, with the rest of the build read in memory, its
// metadata and its split: one byte over it, it isn't read.
func TestUnitySplitLimit(t *testing.T) {
	resetCanvasGames(t)
	p := splitUnity(t, t.TempDir(), false, true)
	bin, meta := glueIL2CPP(t)
	zr, err := zip.OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	split := zipEntry(&zr.Reader, "config.arm64_v8a.apk").UncompressedSize64
	zr.Close()
	defer func(n uint64) { maxNested = n }(maxNested)
	for _, over := range []bool{false, true} {
		maxNested = uint64(len(meta)+len(bin)) + split
		if over {
			maxNested--
		}
		ub, err := openUnity(p+"!base.apk!"+glueAndroid, true)
		if err != nil {
			t.Fatal(err)
		}
		code := ub.il2cpp
		ub.Close()
		if code == nil || (code.err != nil) != over || over && !strings.Contains(code.err.Error(), "in all") {
			t.Errorf("over %v: %+v", over, code)
		}
	}
}

// TestSplitNames: the files of an APK in a zip are listed from its
// central directory, kept from its end as it is inflated; a zip whose
// directory doesn't fit in what is kept is not listed.
func TestSplitNames(t *testing.T) {
	names := map[string][]byte{"assets/bin/Data/data.unity3d": noise(64, 64), "lib/arm64-v8a/libil2cpp.so": []byte("ELF")}
	for _, deflate := range []bool{true, false} {
		apk := zipBytes(t, names, deflate)
		p := filepath.Join(t.TempDir(), "alice.zip")
		writeTree(t, filepath.Dir(p), map[string][]byte{"alice.zip": zipBytes(t, map[string][]byte{"base.apk": apk}, deflate)})
		zr, err := zip.OpenReader(p)
		if err != nil {
			t.Fatal(err)
		}
		got := listAPK(p, zr.File[0])
		if want := slices.Sorted(maps.Keys(names)); !slices.Equal(got, want) {
			t.Errorf("deflate %v: %q", deflate, got)
		}
		if deflate { // its directory past what is kept
			func() {
				defer func(n int) { splitTail = n }(splitTail)
				splitTail = 64
				if got := listAPK(p, zr.File[0]); got != nil {
					t.Errorf("listed from a tail too short: %q", got)
				}
			}()
		}
		zr.Close()
	}
	var w tailWriter
	w.keep = 4
	for _, s := range []string{"Al", "ice", " and", " Bob", "!"} {
		w.Write([]byte(s))
	}
	r := w.reader()
	b := make([]byte, 4)
	if n, err := r.ReadAt(b, 10); n != 4 || string(b) != "Bob!" || err != nil {
		t.Errorf("the tail: %q %d %v", b, n, err)
	}
	if _, err := r.ReadAt(b, 14-2*int64(w.keep)); err == nil {
		t.Error("read before the tail")
	}
	if n, err := r.ReadAt(b, 12); n != 2 || err != io.EOF {
		t.Errorf("read past the end: %d %v", n, err)
	}
}

// unityAppFiles are an Android package's manifest and resource table that
// name the app "Alice and Bob", and "Alice und Bob" in German.
func unityAppFiles() map[string][]byte {
	manifest := axmltest.Tree(axmltest.Element{Name: "manifest"},
		axmltest.Element{Name: "application", Attrs: []axmltest.Attr{{Res: 0x01010001, Type: 1, Data: 0x7f080001}}})
	table := arsctest.Table(
		arsctest.Entry{ID: 0x7f080001, Type: "string", Path: "Alice and Bob"},
		arsctest.Entry{ID: 0x7f080001, Type: "string", Path: "Alice und Bob", Lang: "de"})
	return map[string][]byte{"AndroidManifest.xml": manifest, "resources.arsc": table}
}

// TestUnityTitleFromManifest: a Unity build in an Android package is
// titled as an app's stories are, by the name its manifest gives the
// app, in the story's language where it has one: in a zip of split APKs,
// in an APK, and in an APK unpacked into a folder. A build whose
// manifest names nothing keeps the title its variant has.
func TestUnityTitleFromManifest(t *testing.T) {
	want := map[string]string{"alice_en": "Alice and Bob", "alice_de": "Alice und Bob"}
	titles := func(t *testing.T, vs []variant, want map[string]string) {
		t.Helper()
		if len(vs) != len(want) {
			t.Fatalf("ids %v", ids(vs))
		}
		for _, v := range vs {
			st, err := readVariant(v)
			if err != nil {
				t.Fatalf("%s: %v", v.id, err)
			}
			if st.Title != want[v.id] {
				t.Errorf("%s: title %q, want %q", v.id, st.Title, want[v.id])
			}
			derived := slices.ContainsFunc(st.Derived, func(d string) bool { return strings.HasPrefix(d, "derived title:") })
			if derived != (want[v.id] != v.title) {
				t.Errorf("%s: derived %q", v.id, st.Derived)
			}
		}
	}
	t.Run("split", func(t *testing.T) {
		resetCanvasGames(t)
		p := splitUnityWith(t, t.TempDir(), false, true, unityAppFiles())
		stop := traceUnityStart(p)
		vs, _ := scanPackage(p, "alice")
		titles(t, vs, want)
		if traced := stop(); !traced["base.apk!AndroidManifest.xml"] || !traced["base.apk!resources.arsc"] { // so slim keeps them
			t.Errorf("traced %v", slices.Sorted(maps.Keys(traced)))
		}
	})
	bin, meta := glueIL2CPP(t)
	apk := map[string][]byte{glueAndroid + "/Managed/Metadata/global-metadata.dat": meta, "lib/arm64-v8a/libil2cpp.so": bin}
	for n, b := range glueData(glueLangs("de", "en")) {
		apk[glueAndroid+"/"+n] = b
	}
	maps.Copy(apk, unityAppFiles())
	t.Run("apk", func(t *testing.T) {
		resetCanvasGames(t)
		dir := t.TempDir()
		writeTree(t, dir, map[string][]byte{"alice.apk": zipBytes(t, apk, true)})
		vs, _ := scanPackage(filepath.Join(dir, "alice.apk"), "alice")
		titles(t, vs, want)
	})
	t.Run("folder", func(t *testing.T) {
		resetCanvasGames(t)
		dir := filepath.Join(t.TempDir(), "alice")
		writeTree(t, dir, apk)
		vs, _ := scanFolder(dir)
		titles(t, vs, want)
	})
	t.Run("folder ending in a dot", func(t *testing.T) { // its own manifest, not its sibling's
		resetCanvasGames(t)
		parent := t.TempDir()
		dir := filepath.Join(parent, "alice.")
		writeTree(t, dir, apk)
		writeTree(t, filepath.Join(parent, "alice"), map[string][]byte{"AndroidManifest.xml": []byte("manifest")})
		vs, _ := scanFolder(dir)
		titles(t, vs, map[string]string{"alice._en": want["alice_en"], "alice._de": want["alice_de"]})
	})
	t.Run("no name", func(t *testing.T) {
		resetCanvasGames(t)
		p := splitUnity(t, t.TempDir(), false, true)
		vs, _ := scanPackage(p, "alice")
		titles(t, vs, map[string]string{"alice_en": vs[0].title, "alice_de": vs[0].title})
	})
}
