package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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
// medal, then the title scene again, an ending.
func gardenScenes() []*fungustest.Scene {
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
	post := s.Add(fc, "Garden", "Postcard", fungustest.Picture(5, 0, 999, "A card for you.", false))
	thanks := s.Add(fc, "Garden", "AliceSays", fungustest.Say(6, 0, "That was my first card.", false))
	save := s.Add(fc, "Fungus", "SaveVariable", fungustest.SaveVariable(7, 0, fungustest.MedalKey, visits))
	sweep := s.Add(fc, "Garden", "Sweep", fungustest.Command(8, 0))
	medal := s.Add(fc, "Garden", "Medal", fungustest.Medal(9, 0, 2))
	home := s.Add(fc, "Garden", "Path", fungustest.Path(10, 0, "Title"))
	s.Replace(start, fungustest.Block(20, "Start", enabled, hello))
	s.Replace(ring, fungustest.Block(21, "Ring", onRing, think, menu))
	s.Replace(gate, fungustest.Block(22, "Gate", 0, open, post))
	s.Replace(card, fungustest.Block(23, "Card", onCard, thanks, save, sweep, medal, home))
	bell := s.Add(s.Object("Bell", true), "Garden", "Bell", fungustest.Bell(0))
	s.AddTo(s.Object("Bell button", true), fungustest.UI, "UnityEngine.UI", "Button", true,
		fungustest.Event(fungustest.Call{Target: bell, Method: "Ring", Mode: str, Arg: "ring", State: on}))
	return []*fungustest.Scene{title, s}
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

// withSpeakers has the garden's Say commands say whose lines they are, as
// unitySpeakers does for a game of the engine's knowing, until the test
// ends.
func withSpeakers(t *testing.T) {
	old := unitySpeakers
	unitySpeakers = map[string]story.FungusSpeaker{"Garden.AliceSays": {}, "Garden.BobThinks": {Tag: "thought", Name: "Thought"}}
	t.Cleanup(func() { unitySpeakers = old })
}

// TestUnityRules: what the garden's own commands do is found from their
// code alone: the pictures, which of them start a chain once taken, the
// chain sent again, the wipe and what it keeps, the scene load, the
// achievement, and the speakers.
func TestUnityRules(t *testing.T) {
	withSpeakers(t)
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
	extra := []string{"Garden.Photo", "Garden.Doorbell", "Fungus.LoadVariable"}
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
		"chains":       maps.Equal(o.Chains, map[string]story.FungusChain{"Garden.Doorbell": chain, "Garden.Postcard": taken}),
		"wipes":        len(o.Wipes) == 1 && slices.Equal(o.Wipes["Garden.Sweep"], []string{fungustest.MedalKey}),
		"scene loads":  maps.Equal(o.SceneLoads, map[string]string{"Garden.Path": "scene"}),
		"achievements": maps.Equal(o.Achievements, map[string]string{"Garden.Medal": "kind"}),
		"speakers": o.Player == unityPlayer && maps.Equal(o.Speakers, map[string]story.FungusSpeaker{
			"": {Tag: unityPlayer}, "Garden.AliceSays": {}, "Garden.BobThinks": {Tag: "thought", Name: "Thought"},
			"Garden.Photo": {Tag: unityPlayer}}),
		"no HasKey": !o.LoadHasKey,
	} {
		if !ok {
			t.Errorf("%s: %+v", what, o)
		}
	}
	if want := "derived from its commands' code: 2 picture commands, 1 scene load, 1 save wipe, 1 saved key a wipe keeps, " +
		"kept across playthroughs, 1 message chain, 1 picture whose taking sends a chain's next message, 1 achievement command, each id an ending"; !slices.Contains(notes, want) {
		t.Errorf("notes %q", notes)
	}

	// With none of the Say commands it knows, the speakers are left to
	// the story's defaults.
	unitySpeakers = nil
	if o, _ := unityRules(d, g); o.Speakers != nil || o.Player != "" {
		t.Errorf("speakers with none known: %+v %q", o.Speakers, o.Player)
	}
}

// TestUnityFolder: a Unity build in a game's folder is its story, in
// English, titled by its product name: Alice says hello, the bell is
// offered while no choice is, Bob's thought is posted as one, the choice
// is answered with his own line, the taken postcard's chain goes on,
// without its picture, and the medal's ending is reached. The medals,
// which the sweep keeps, are remembered across playthroughs.
func TestUnityFolder(t *testing.T) {
	withSpeakers(t)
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
		{"", "Hello, Bob.\n\n1. _ring_"},
		{"1", "**Thought:** It rings softly.\n\n1. _Open the gate_"},
		{"1", "A card for you.|That was my first card.|— The End —"},
	}
	for _, s := range steps {
		if s.pick != "" {
			r.pick(s.pick, aliceDM, alice)
		}
		r.clock.advance(time.Minute)
		if got := strings.Join(r.posts(), "|"); !strings.HasPrefix(got, s.want) {
			t.Fatalf("after %q:\n got %q\nwant %q first", s.pick, got, s.want)
		}
	}
	if k := r.chatState(aliceDM).Kept["garden_en"]; story.Format(k["pp_"+fungustest.MedalKey]) != "1" {
		t.Errorf("kept %v", k)
	}
	if !strings.Contains(r.logs.String(), errUnityPictures.Error()) {
		t.Errorf("the picture: %s", r.logs)
	}
}

// TestUnityZip: a Unity build zipped, in a game's folder or dropped into
// the stories folder itself, is read from the zip, its stored files
// where they are; dropped in, its id is its product name's.
func TestUnityZip(t *testing.T) {
	withSpeakers(t)
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeTree(t, stories, map[string][]byte{
		"garden/game.zip": zipTree(t, "Garden", gardenFiles(), false),
		"porch.zip":       zipTree(t, "Porch", gardenFiles(), true),
	})
	r.restart(nil)
	if ids := storyIDs(r); !slices.Equal(ids, []string{"alice-at-the-gate_en", "garden_en"}) {
		t.Fatalf("ids %q\n%s", ids, r.logs)
	}
	for _, id := range []string{"alice-at-the-gate_en", "garden_en"} {
		if st := r.s.stories[id]; st.Title != "Alice at the Gate" || len(st.Passages) < 5 {
			t.Errorf("%s: %q, %d passages", id, st.Title, len(st.Passages))
		}
	}
}

// TestUnityCheck: storyengine check reads a build in a folder and in a
// zip, and tells what it derived and left out in counts; a zip that is
// neither an app nor a build is still no story.
func TestUnityCheck(t *testing.T) {
	withSpeakers(t)
	root := t.TempDir()
	dir := filepath.Join(root, "garden")
	writeTree(t, dir, gardenFiles())
	writeTree(t, root, map[string][]byte{"zipped/game.zip": zipTree(t, "Garden", gardenFiles(), true)})
	data := filepath.Join(dir, gardenData)
	zipped := filepath.Join(root, "zipped", "game.zip")
	for _, c := range []struct{ arg, label string }{{dir, data}, {zipped, zipped + "!Garden/" + gardenData}} {
		var out bytes.Buffer
		code := checkFiles([]string{c.arg}, &out)
		for _, want := range []string{
			c.label + ": left out: 1 pictures, as " + errUnityPictures.Error() + ": their lines are posted without them\n",
			c.label + ": ok, ",
		} {
			if code != 0 || !strings.Contains(out.String(), want) {
				t.Errorf("%s: %d, no %q in\n%s", c.arg, code, want, out.String())
			}
		}
		out.Reset()
		checkFiles([]string{"-v", c.arg}, &out)
		if !strings.Contains(out.String(), "derived from its commands' code: ") {
			t.Errorf("%s -v:\n%s", c.arg, out.String())
		}
	}
	// A fix file has nothing to correct in a build, and check says so.
	writeTree(t, root, map[string][]byte{"zipped/game.zip.fix.en.json": []byte(`{"lang": "en", "fixes": []}`)})
	var fixOut bytes.Buffer
	checkFiles([]string{zipped}, &fixOut)
	if !strings.Contains(fixOut.String(), "game.zip.fix.en.json: fix file not supported for this package type, ignored") {
		t.Errorf("fix file beside a build:\n%s", fixOut.String())
	}
	writeTree(t, root, map[string][]byte{"other/game.zip": zipTree(t, "Game", map[string][]byte{"readme.md": []byte("Alice")}, false)})
	var out bytes.Buffer
	other := filepath.Join(root, "other", "game.zip")
	if code := checkFiles([]string{other}, &out); code != 1 || !strings.Contains(out.String(), "no assets/ in it") {
		t.Errorf("not a build: %d\n%s", code, out.String())
	}
}

// TestUnityBounded: a build's stored bundle in a zip is read where it is,
// not into memory, so one over the limit of what is read whole still
// plays; a compressed one over it doesn't.
func TestUnityBounded(t *testing.T) {
	withSpeakers(t)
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
		vs, _ := scanPackage(p, "garden", func(string, string) string { return "" })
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
	ub, err := openUnity(p + "!Garden/" + gardenData)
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
	if v := unityVariant("/stories/garden/_Data", "garden", func(string, string) string { return "" }); v.title != "garden" {
		t.Errorf("title %q", v.title)
	}
}
