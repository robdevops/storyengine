package main

import (
	"bytes"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/chatcode/chattest"
	"github.com/robdevops/storyengine/internal/chatstory"
	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
	sct "github.com/robdevops/storyengine/internal/scenecanvas/scenecanvastest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
	"github.com/robdevops/storyengine/story"
)

// chatFiles is a Unity build of the invented chat game with its data
// folder at data: its own scripts made as o says, and the runtime's and
// the engine's assemblies of the graph kit's test builds.
func chatFiles(data string, o chattest.Options) map[string][]byte {
	files := map[string][]byte{}
	for name, b := range unitytest.Build() {
		files[data+"/"+name] = b
	}
	for name, b := range sct.Assemblies() {
		if name != sct.Game {
			files[data+"/Managed/"+name+".dll"] = b
		}
	}
	files[data+"/Managed/"+chattest.Name+".dll"] = chattest.Scripts(o)
	return files
}

// TestUnityChat: a chat game whose story is its code is recognised by
// its code's shape, in a folder or a zip, wherever its platform puts its
// data folder, and, its code playing nothing, reported as one
// storyengine can't play; opened as
// one, it gives its own assembly as it is, the shape found and its
// serialized files. A build whose code lacks the shape, and that has no
// graphs, is no kind of story storyengine reads.
func TestUnityChat(t *testing.T) {
	for _, data := range []string{"Alice at the Gate.app/Contents/Resources/Data", "Alice at the Gate_Data", "Build/Files"} {
		root := t.TempDir()
		dir := filepath.Join(root, "chat")
		files := chatFiles(data, chattest.Options{Chapters: 2})
		writeTree(t, dir, files)
		writeTree(t, root, map[string][]byte{"zipped/game.zip": zipTree(t, "Chat", files, true)})
		zipped := filepath.Join(root, "zipped", "game.zip")
		for _, c := range []struct{ arg, data string }{
			{dir, filepath.Join(dir, filepath.FromSlash(data))},
			{zipped, zipped + "!Chat/" + data},
		} {
			var out bytes.Buffer
			if code := checkFiles([]string{"-v", c.arg}, &out); code != 1 || !strings.Contains(out.String(), c.data+": "+errUnityChat.Error()) {
				t.Errorf("%s: %d\n%s", c.arg, code, out.String())
			}
			ch, err := openUnityChat(c.data)
			if err != nil {
				t.Fatalf("%s: %v", c.data, err)
			}
			if !bytes.Equal(ch.Code, files[data+"/Managed/"+chattest.Name+".dll"]) || ch.Asm.Name != chattest.Name ||
				len(ch.Game.Chapters) != 2 || ch.Game.Writer == nil || ch.Build == nil || ch.Build.Unity() == "" {
				t.Errorf("%s: %d bytes of code, %+v", c.data, len(ch.Code), ch.Game)
			}
			if _, err := ch.Build.File("globalgamemanagers"); err != nil {
				t.Errorf("%s: %v", c.data, err)
			}
			ch.Close()
		}
	}
	root := t.TempDir()
	dir := filepath.Join(root, "other")
	writeTree(t, dir, chatFiles("Bob_Data", chattest.Options{NoReset: true}))
	var out bytes.Buffer
	if code := checkFiles([]string{"-v", dir}, &out); code != 1 || !strings.Contains(out.String(), errNoUnityStory.Error()) || strings.Contains(out.String(), errUnityChat.Error()) {
		t.Errorf("not of the shape: %d\n%s", code, out.String())
	}
	if _, err := openUnityChat(filepath.Join(dir, "Bob_Data")); err == nil {
		t.Error("opened as a chat game")
	}
	files := chatFiles("Bob_Data", chattest.Options{})
	delete(files, "Bob_Data/Managed/"+chattest.Name+".dll")
	writeTree(t, filepath.Join(root, "none"), files)
	if _, err := openUnityChat(filepath.Join(root, "none", "Bob_Data")); err == nil || !strings.Contains(err.Error(), chattest.Name+".dll") {
		t.Errorf("no scripts' assembly: %v", err)
	}
}

// TestUnityChatPlays: a chat game whose code plays is read as a story
// of its engine, its chapters marks, its replies drafts; checked with
// no problems, played to its end, and read again from the story cache
// with its engine built again from the package.
func TestUnityChatPlays(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{Loader: true, Years: true, Partner: 1})
	files := chatFiles("Alice_Data", chattest.Options{})
	files["Alice_Data/Managed/"+chattest.Name+".dll"] = gm.Bytes
	root := t.TempDir()
	dir := filepath.Join(root, "chat")
	writeTree(t, dir, files)
	writeTree(t, root, map[string][]byte{"zipped/game.zip": zipTree(t, "Chat", files, true)})
	var out bytes.Buffer
	if code := checkFiles([]string{"-v", dir}, &out); code != 0 {
		t.Fatalf("check: %d\n%s", code, out.String())
	}
	out.Reset()
	if code := playthrough([]string{"-runs", "3", filepath.Join(root, "zipped")}, &out, &out); code != 0 || !strings.Contains(out.String(), "game") {
		t.Fatalf("playthrough: %d\n%s", code, out.String())
	}
	r := newRig(t, nil)
	vs, _ := scanFolder(filepath.Join(root, "zipped"))
	fresh, hit := r.s.packageReads(vs, func() {})
	if hit || len(fresh) != 1 || fresh[0].err != nil {
		t.Fatalf("fresh %v %+v", hit, fresh)
	}
	st := fresh[0].st
	if _, ok := st.Engine.(*chatstory.Engine); !ok || !st.Drafts || !slices.Equal(st.Kept, []string{chatstory.Kept}) ||
		len(st.Checkpoints) != 1 || st.Checkpoints[0].Text != "2001" || st.Plain != chatvmtest.PartnerName {
		t.Fatalf("story %+v", st)
	}
	vs, _ = scanFolder(filepath.Join(root, "zipped"))
	reads, hit := r.s.packageReads(vs, func() {})
	if !hit || len(reads) != 1 {
		t.Fatalf("want a hit: %v %d", hit, len(reads))
	}
	l, ok := reads[0].st.Engine.(*lazyEngine)
	if !ok || !reads[0].st.Drafts || reads[0].st.Plain != chatvmtest.PartnerName {
		t.Fatalf("engine %T", reads[0].st.Engine)
	}
	if l.Built() {
		t.Error("built before its first use")
	}
	// Built or not yet, the engine has its ending: a play found there,
	// or saved there, fits.
	if !l.Has(chatstory.Ending) || !st.Engine.Has(chatstory.Ending) {
		t.Errorf("the ending is no id (built %v)", l.built() != nil)
	}
	want, err := st.Engine.Step(nil, story.EngineStart, story.Vars{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := l.Step(nil, story.EngineStart, story.Vars{})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("first turn from the cache %+v, want %+v (%v)", got, want, err)
	}
}
