package main

import (
	"archive/zip"
	"encoding/base64"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/i2/i2test"
	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
	"github.com/robdevops/storyengine/story"
)

// Where the parts of a Unity build are in an iPhone package.
const (
	phoneApp  = "Payload/Picnic.app/"
	phoneMeta = phoneApp + "Data/Managed/Metadata/global-metadata.dat"
	phoneLib  = phoneApp + "Frameworks/UnityFramework.framework/UnityFramework"
)

// glueIPA is the files of an iPhone package of glueGraph, its terms in
// English and German: its data folder's in a bundle, or loose, each a
// file of its own.
func glueIPA(t *testing.T, loose bool) map[string][]byte {
	t.Helper()
	return glueIPAOf(t, loose, il2cpptest.FromDomainIPhone)
}

func glueIPAOf(t *testing.T, loose bool, build func(*clr.Domain) (bin, meta []byte)) map[string][]byte {
	t.Helper()
	bin, meta := glueCode(t, build)
	langs := glueLangs("de", "en")
	files := map[string][]byte{
		phoneApp + "Info.plist": []byte(ipaInfoOf("org.example.alice", "1.0", "1")),
		phoneApp + "Picnic":     []byte("\xcf\xfa\xed\xfe the app"),
		phoneMeta:               meta,
		phoneLib:                bin,
	}
	data := glueData(langs)
	if loose {
		data = glueGraph().FS()
		src := i2test.Build{NoResources: true, Sources: []i2test.Source{{Name: i2.GlobalName, Body: glueSource(langs)}}}
		for _, n := range []string{"globalgamemanagers", "resources.assets"} { // (the first names the second)
			data[n] = src.FS()[n]
		}
	}
	for n, b := range data {
		files[phoneApp+"Data/"+n] = b
	}
	return files
}

// TestUnityIPA: an iPhone package of a build made with IL2CPP, its data
// folder's files compressed in a bundle or loose, is a story in each
// language, titled as the app names itself, and reads as the Android
// package of the same story does; check finds nothing wrong. So is one
// from the App Store, its code encrypted.
func TestUnityIPA(t *testing.T) {
	resetCanvasGames(t)
	want := map[string]string{}
	vs, _ := scanPackage(glueAPK(t, t.TempDir(), "alice", glueLangs("de", "en")), "alice")
	for _, v := range vs {
		st, err := readVariant(v)
		if err != nil {
			t.Fatal(err)
		}
		want[v.unityLang] = bodies(st)
	}
	for name, files := range map[string]map[string][]byte{
		"a bundle":           glueIPA(t, false),
		"loose files":        glueIPA(t, true),
		"from the App Store": glueIPAOf(t, true, il2cpptest.FromDomainAppStore),
	} {
		t.Run(name, func(t *testing.T) {
			resetCanvasGames(t)
			dir := t.TempDir()
			p := filepath.Join(dir, "alice.ipa")
			writeTree(t, dir, map[string][]byte{"alice.ipa": zipBytes(t, files, true)})
			vs, notes := scanPackage(p, "alice")
			if got := ids(vs); !slices.Equal(got, []string{"alice_en", "alice_de"}) || len(notes) != 0 {
				t.Fatalf("ids %v, notes %q", got, notes)
			}
			for _, v := range vs {
				st, err := readVariant(v)
				if err != nil {
					t.Fatalf("%s: %v", v.id, err)
				}
				if bodies(st) != want[v.unityLang] {
					t.Errorf("%s: not the Android package's story", v.id)
				}
				if got := st.Title; got != "picnic" {
					t.Errorf("%s: titled %q", v.id, got)
				}
			}
			if a := readApp(p); a != "org.example.alice" {
				t.Errorf("app %q", a)
			}
			var out strings.Builder
			if code := checkFiles([]string{"-v", p}, &out); code != 0 || strings.Count(out.String(), ": ok,") != 2 {
				t.Errorf("check: %d\n%s", code, out.String())
			}
		})
	}
}

// TestSlimUnityIPA: slim keeps of an iPhone package its bundle, its
// metadata, its library and its Info.plist, and its copy plays the same.
func TestSlimUnityIPA(t *testing.T) {
	resetCanvasGames(t)
	files := glueIPA(t, false)
	delete(files, phoneApp+"Data/data.unity3d")
	files[phoneApp+"Data/data.unity3d"] = slimCanvasData()
	files[phoneApp+"Assets.car"] = []byte("art")
	root := t.TempDir()
	p, dest := filepath.Join(root, "alice.ipa"), filepath.Join(t.TempDir(), "alice.slim.zip")
	writeTree(t, root, map[string][]byte{"alice.ipa": zipBytes(t, files, true)})
	out, code := slimOut("-v", p, "-o", dest)
	if code != 0 || !strings.Contains(out, "4 of its 6 files kept") || !strings.Contains(out, "plays the same: 2 stories") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	got := map[string]bool{}
	for _, f := range zr.File {
		got[f.Name] = true
	}
	if want := []string{phoneApp + "Data/Managed/Metadata/global-metadata.dat", phoneApp + "Data/data.unity3d", phoneLib, phoneApp + "Info.plist"}; !slices.Equal(slices.Sorted(maps.Keys(got)), want) {
		t.Errorf("kept %q", slices.Sorted(maps.Keys(got)))
	}
	sameCheck(t, p, dest)
}

// phoneChat writes an iPhone package of the sample chat story of node
// graphs, a video in its data folder's Raw, and is its path.
func phoneChat(t *testing.T, dir string) string {
	t.Helper()
	return phoneChatOf(t, dir, il2cpptest.FromDomainIPhone)
}

func phoneChatOf(t *testing.T, dir string, build func(*clr.Domain) (bin, meta []byte)) string {
	t.Helper()
	bin, meta := nodesCode(t, build)
	writeTree(t, dir, map[string][]byte{"chat.ipa": zipBytes(t, map[string][]byte{
		phoneApp + "Info.plist":            []byte(ipaInfoOf("org.example.chat", "1.0", "1")),
		phoneApp + "Picnic":                []byte("\xcf\xfa\xed\xfe the app"),
		phoneMeta:                          meta,
		phoneLib:                           bin,
		phoneApp + "Data/data.unity3d":     nodesData(nct.Sample()),
		phoneApp + "Data/Raw/garten.mp4":   []byte("de"),
		phoneApp + "Data/" + nct.SoundFile: nct.SoundBytes(),
	}, true)})
	return filepath.Join(dir, "chat.ipa")
}

// TestUnityNodesIPA: an iPhone package of a chat story of node graphs
// is checked as the Android one is, its video and its sound found, one
// from the App Store too.
func TestUnityNodesIPA(t *testing.T) {
	resetCanvasGames(t)
	lines := func(p string) string {
		var out strings.Builder
		if code := checkFiles([]string{"-v", p}, &out); code != 0 || strings.Count(out.String(), ": ok, ") != 2 {
			t.Fatalf("check: %d\n%s", code, out.String())
		}
		var keep []string
		for _, l := range strings.Split(out.String(), "\n") {
			if _, what, ok := strings.Cut(l, ": "); ok && !strings.HasPrefix(what, "derived title") { // (a manifest names the Android one's app)
				keep = append(keep, what)
			}
		}
		return strings.Join(keep, "\n")
	}
	want := lines(nodesAPK(t, t.TempDir()))
	for _, build := range []func(*clr.Domain) (bin, meta []byte){il2cpptest.FromDomainIPhone, il2cpptest.FromDomainAppStore} {
		if got := lines(phoneChatOf(t, t.TempDir(), build)); want == "" || got != want {
			t.Errorf("the iPhone package's check:\n%s\nthe Android one's:\n%s", got, want)
		}
	}
}

// TestWebUniIPA: the web player takes the same files, and languages, from
// an iPhone package as from the Android one, one from the App Store too.
func TestWebUniIPA(t *testing.T) {
	var got [3]struct {
		Files, Langs []string
		Story        bool
	}
	b64 := func(p string) string { return base64.StdEncoding.EncodeToString(readBytesOf(t, p)) }
	webPage(t, "", `
const out = []; let first;
for (const [name, b] of [["chat.apk", "`+b64(nodesAPK(t, t.TempDir()))+`"], ["chat.ipa", "`+b64(phoneChat(t, t.TempDir()))+`"], ["store.ipa", "`+b64(phoneChatOf(t, t.TempDir(), il2cpptest.FromDomainAppStore))+`"]]) {
  const f = new File([Uint8Array.from(atob(b), (c) => c.charCodeAt(0))], name), files = await uniSelect(await gather([{ file: f, path: name }], () => {}), () => {});
  const names = [...files.keys()].filter((n) => n !== "uni/sounds.json").sort(), texts = []; // (that is what it finds in Unity's own library, which the Android one here lacks)
  for (const n of names) if (n.endsWith(".json")) { const j = JSON.parse(await files.get(n).blob.text()); texts.push(n + JSON.stringify(j.game || j)); }
  first = first || texts.join(); out.push({ Files: names, Langs: uniLangs(names).sort(), Story: texts.join() === first });
}
return out;`, &got)
	if len(got[0].Files) < 4 || !slices.Contains(got[0].Files, "uni/garten.mp4") || !slices.Equal(got[0].Langs, []string{"de", "en"}) {
		t.Errorf("the Android package: %+v", got[0])
	}
	for _, g := range got[1:] {
		if !slices.Equal(g.Files, got[0].Files) || !slices.Equal(g.Langs, got[0].Langs) || !g.Story {
			t.Errorf("the iPhone package: %+v, not %+v", g, got[0])
		}
	}
}

// bodies are a story's passages, in order, by name.
func bodies(st *story.Story) string {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(st.Passages)) {
		b.WriteString(name + "\n" + st.Passages[name].Body + "\n")
	}
	return b.String()
}

func readBytesOf(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
