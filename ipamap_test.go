package main

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/assetcar/cartest"
	"github.com/robdevops/storyengine/internal/nib/nibtest"
	"github.com/robdevops/storyengine/internal/objc/objctest"
	"github.com/robdevops/storyengine/story"
)

// planIPA is the garden app of planPackage for iPhone: the story's screen
// has a button that opens the plan, hidden until the passage until, the
// button hidden in the interface file if gone, and the plan's code can't
// be run if odd.
func planIPA(t *testing.T, until string, gone, odd bool) string {
	return ipaOf(t, "com.example.alicegarden", planFiles(t, until, gone, odd))
}

// planFiles is planIPA's files.
func planFiles(t *testing.T, until string, gone, odd bool) map[string]string {
	t.Helper()
	fill := func(r image.Rectangle, c color.Color) string { return pngFill(40, 80, r, c) }
	asset := func(name, src string) cartest.Picture {
		m, err := png.Decode(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		return cartest.Raw(name, m)
	}
	roboto, err := os.ReadFile("internal/font/Roboto-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	full := func(field, picture string) nibtest.View {
		return nibtest.View{Class: "UIImageView", W: 40, H: 80, Field: field, Picture: picture}
	}
	var hidden []nibtest.Value
	if gone {
		hidden = []nibtest.Value{{Key: "UIHidden", V: true}}
	}
	return map[string]string{
		"StoryData_en.txt":          planStoryFile,
		"strings_en.json":           `{"plan_title": "Garden"}`,
		"Picnic":                    string(objctest.Plan(until, odd).Bytes()),
		"Main.storyboardc/home.nib": string(nibtest.Screen("home", "Home", "home-view")),
		"Main.storyboardc/home-view.nib": string(nibtest.Views(nibtest.View{W: 40, H: 100, Field: "view", Kids: []nibtest.View{
			{Class: "UIButton", W: 10, H: 10, Field: "planButton", Sends: "openPlan:", More: hidden}}})),
		"Main.storyboardc/plan.nib": string(nibtest.Screen("plan", "Plan", "plan-view")),
		"Main.storyboardc/plan-view.nib": string(nibtest.Views(nibtest.View{W: 40, H: 100, Field: "view", Kids: []nibtest.View{
			full("", "plan"), full("aliceView", ""), full("bobView", ""),
			{Class: "UILabel", Y: 80, W: 40, H: 10, Field: "titleView", Text: "None", Font: "Roboto-Regular"}}})),
		"garden.ttf":           string(roboto),
		"unused.png":           fill(image.Rect(0, 0, 40, 80), color.White),
		"Assets.car":           string(cartest.Catalog(asset("plan", fill(image.Rect(0, 0, 40, 80), color.NRGBA{0, 128, 0, 255})), asset("plan_alice_garden", fill(image.Rect(0, 0, 10, 10), color.NRGBA{255, 0, 0, 255})), asset("plan_alice_pond", fill(image.Rect(30, 70, 40, 80), color.NRGBA{255, 0, 0, 255})))),
		"plan_bob_pond@2x.png": fill(image.Rect(0, 70, 10, 80), color.NRGBA{0, 0, 255, 255}),
	}
}

func ipaMapOf(t *testing.T, until string, gone, odd bool) *storyMap {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.ipa": planIPA(t, until, gone, odd)})
	m, _ := readOnly(t, dir).Map.(*storyMap)
	return m
}

// TestIPAMap: an iPhone app's map is found and followed as an Android
// app's is, by its code and its interface files, and drawn with its own
// pictures.
func TestIPAMap(t *testing.T) {
	m := ipaMapOf(t, "Gate", false, false)
	if m == nil {
		t.Fatal("no map")
	}
	if !slices.Equal(m.ms.vars, []string{"alice", "bob"}) || !slices.Equal(m.unlock, []string{"Gate"}) || m.never {
		t.Errorf("map %+v %+v", m.ms, m)
	}
	for _, c := range []struct {
		vars   story.Vars
		visits story.Visits
		avail  bool
		places []string
	}{
		{story.Vars{"alice": "garden"}, story.Visits{"Start": 1}, false, nil},
		{story.Vars{"alice": "garden"}, story.Visits{"Gate": 1}, true, []string{"alice=garden"}},
		{story.Vars{"alice": "pond", "bob": "pond"}, story.Visits{"Gate": 1}, true, []string{"alice=pond", "bob=pond"}},
		{story.Vars{"alice": "pond", "bob": "nowhere"}, story.Visits{"Gate": 1}, true, []string{"alice=pond"}},
		{story.Vars{"alice": "nowhere", "bob": "nowhere"}, story.Visits{"Gate": 1}, false, nil},
	} {
		if avail, places := m.look(c.vars, c.visits); avail != c.avail || !slices.Equal(places, c.places) {
			t.Errorf("%v: %v %q", c.vars, avail, places)
		}
	}
	b, mime, err := m.render(story.Vars{"alice": "pond", "bob": "pond"})
	if err != nil || mime != "image/png" {
		t.Fatal(mime, err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	k := img.Bounds().Dx() / 40
	if img.Bounds().Dy() != 90*k {
		t.Errorf("%v", img.Bounds())
	}
	for _, c := range []struct {
		x, y int
		want color.NRGBA
	}{{20, 40, color.NRGBA{0, 128, 0, 255}}, {36, 75, color.NRGBA{255, 0, 0, 255}}, {4, 75, color.NRGBA{0, 0, 255, 255}}, {4, 4, color.NRGBA{0, 128, 0, 255}}, {38, 88, color.NRGBA{0, 0, 0, 255}}} {
		if got := color.NRGBAModel.Convert(img.At(c.x*k, c.y*k)); got != c.want {
			t.Errorf("(%d, %d): %v, not %v", c.x, c.y, got, c.want)
		}
	}
	if m := ipaMapOf(t, "", false, false); m == nil || len(m.unlock) != 0 || m.never {
		t.Errorf("open from the start: %+v", m)
	}
	if m := ipaMapOf(t, "Elsewhere", false, false); m == nil || !m.never {
		t.Errorf("hidden by what no passage is: %+v", m)
	}
	if m := ipaMapOf(t, "Gate", true, false); m == nil {
		t.Error("a button hidden in its file, that its code shows, has no map")
	}
	if m := ipaMapOf(t, "", true, false); m != nil {
		t.Error("a button always hidden has a map")
	}
	if m := ipaMapOf(t, "Gate", false, true); m != nil {
		t.Error("a map whose code can't be run")
	}
}

// TestIPAMapSlim: a slim copy keeps what the map is found and drawn with,
// and it is drawn the same.
func TestIPAMapSlim(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.ipa": planIPA(t, "Gate", false, false)})
	into := t.TempDir()
	copied := filepath.Join(into, "garden.zip")
	var out strings.Builder
	if code := slimOne(filepath.Join(dir, "garden.ipa"), copied, slimFlags{}, &out, nil); code != 0 {
		t.Fatalf("slim: %s", out.String())
	}
	zr, err := zip.OpenReader(copied)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	names := zipNames(&zr.Reader)
	for _, f := range []string{"nibs/Main.storyboardc/plan-view.nib", "fonts/garden.ttf", ipaCatalogFile, "pictures/plan_bob_pond@2x.png"} {
		if !slices.Contains(names, f) {
			t.Errorf("%s left out: %q", f, names)
		}
	}
	if slices.Contains(names, "pictures/unused.png") {
		t.Error("a picture nothing shows kept")
	}
	fm, sm := readOnly(t, dir).Map.(*storyMap), readOnly(t, into).Map.(*storyMap)
	if fm == nil || sm == nil {
		t.Fatal("no map")
	}
	vars := story.Vars{"alice": "pond", "bob": "pond"}
	a, _, err := fm.render(vars)
	b, _, err2 := sm.render(vars)
	if err != nil || err2 != nil || !bytes.Equal(a, b) {
		t.Errorf("map drawn differently: %v %v", err, err2)
	}
	// The check that both are draws each again and again: from pictures
	// it decodes once.
	check := func() string {
		var b bytes.Buffer
		mapCheck(&b, fm, readOnly(t, dir), map[string]bool{})
		return b.String()
	}
	first, pic := check(), "plan_bob_pond"
	if fm.ms.ios.kept == nil || fm.ms.ios.kept.pics[pic].m == nil {
		t.Fatal("no picture kept")
	}
	kept := fm.ms.ios.kept.pics[pic].m
	if again := check(); again != first || fm.ms.ios.kept.pics[pic].m != kept {
		t.Error("a picture decoded again, or drawn otherwise")
	}
}
