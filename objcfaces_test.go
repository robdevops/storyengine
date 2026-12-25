package main

import (
	"archive/zip"
	"bytes"
	"image"
	"image/png"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/assetcar/cartest"
	"github.com/robdevops/storyengine/internal/objc/objctest"
	"github.com/robdevops/storyengine/story"
)

// facesObjC is facesDex's app for iPhone: its rows put up the image
// named by their style's "face", or by what nameOf:in: makes of it, and
// a block picks the style of a line in none, the one with "usual" on.
func facesObjC(made bool) *objctest.File {
	var f objctest.File
	row := f.Method("Row", "show:", "v24@0:8@16").Move(19, 0).Send("usualStyle").Move(0, 20).Str(2, "face").Send("objectForKeyedSubscript:")
	if made {
		row.Move(2, 0).Move(0, 21).Send("nameOf:in:")
	}
	row.Move(2, 0).Move(0, 22).Send("imageNamed:").Move(2, 0).Move(0, 19).Send("setImage:").Ret()
	// the name itself, but for "me", which it asks the app of
	f.Method("Names", "nameOf:in:", "@32@0:8@16@24").Move(19, 2).Move(0, 2).Str(2, "me").Send("isEqualToString:").
		Zero(0, 5).Move(0, 19).Send("ownNameOf:").Ret().Move(0, 19).Ret()
	f.Method("Game", "setUsualStyle:", "v24@0:8@16").Ret()
	f.Method("Game", "usualStyle", "@16@0:8").Ret()
	block, at := f.Block()
	block.Str(2, "usual").Send("objectForKeyedSubscript:").Send("boolValue").Move(2, 28).Move(0, 20).Send("setUsualStyle:").Ret()
	f.Method("Game", "start", "v16@0:8").Address(9, at).Send("begin:").Ret()
	return &f
}

const facesStyles = `{"alice": {"face": "ab_talking"}, "alice_typing": {"face": "ab_typing", "usual": 1, }, "bob": {"face": "bo", },
	"robot": {"face": "robot"}, "system": {"face": ""}, "me": {"face": "me"}, "plain": {}, }`

// facesIPA is facesApp's game for iPhone, with styles as its styles and
// the asset catalog car.
func facesIPA(t *testing.T, code *objctest.File, styles string, car []byte) string {
	apk := facesApp(t)
	zr, err := zip.NewReader(strings.NewReader(apk), int64(len(apk)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"Picnic": string(code.Bytes()), "styles.json": styles, "lle.js": "engine.visited();"}
	for _, f := range zr.File {
		if name, ok := strings.CutPrefix(f.Name, assetsPrefix); ok && name != "engine.js" && name != "styles.json" {
			b, err := readEntry(f, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			files[name] = string(b)
		}
	}
	if car != nil {
		files["Assets.car"] = string(car)
	}
	return ipaOf(t, "com.example.facesaapl", files)
}

// faceCar is a catalog of the names given, each of its own size, and
// twice as large for a sharper screen.
func faceCar(names ...string) []byte {
	var ps []cartest.Picture
	for i, n := range names {
		big := cartest.Raw(n, spots(2*(i+3)))
		big.Scale = 2
		ps = append(ps, cartest.Raw(n, spots(i+3)), big)
	}
	return cartest.Catalog(ps...)
}

// TestIPAFaces: a waypoints game's iPhone package, whose styles name
// their pictures, gets the Voices its Android one does, its pictures
// read out of its asset catalog, the sharpest; and so does its slim
// copy, which keeps the catalog.
func TestIPAFaces(t *testing.T) {
	all := []string{"ab_talking", "ab_typing", "bo", "robot", "other"}
	for _, made := range []bool{false, true} {
		styles := facesStyles
		if !made {
			styles = strings.Replace(styles, `"me": {"face": "me"},`, "", 1)
		}
		root := t.TempDir()
		writeFiles(t, filepath.Join(root, "whole"), map[string]string{"g.ipa": facesIPA(t, facesObjC(made), styles, faceCar(all...))})
		var out strings.Builder
		writeFiles(t, filepath.Join(root, "slim"), nil)
		if code := slimOne(filepath.Join(root, "whole", "g.ipa"), filepath.Join(root, "slim", "g.zip"), slimFlags{}, &out, nil); code != 0 {
			t.Fatalf("slim: %s", out.String())
		}
		for _, dir := range []string{"whole", "slim"} {
			st := readOnly(t, filepath.Join(root, dir))
			v := st.Voices
			if v == nil {
				t.Fatalf("%s: no voices: %q", dir, st.Derived)
			}
			if v.Default != "alice" || v.Call != "pictures/Assets.car/ab_talking.png" {
				t.Errorf("voices %+v", v)
			}
			want := map[string]story.Voice{
				"alice": {Mark: "**Alice:**"},
				"bob":   {Mark: "**BO:**", Picture: "pictures/Assets.car/bo.png", Caption: "BO"},
				"robot": {Mark: "**Robot:**", Picture: "pictures/Assets.car/robot.png", Caption: "Robot"},
			}
			if len(v.Speakers) != len(want) {
				t.Errorf("speakers %+v", v.Speakers)
			}
			for id, w := range want {
				if v.Speakers[id] != w {
					t.Errorf("%s: %+v, want %+v", id, v.Speakers[id], w)
				}
			}
			for i, n := range all[:4] {
				b, err := v.Open("pictures/Assets.car/" + n + ".png")
				if err != nil {
					t.Fatal(err)
				}
				m, err := png.Decode(bytes.NewReader(b))
				if want := spots(2 * (i + 3)); err != nil || m.Bounds() != want.Rect || !slices.EqualFunc(cartest.Pixels(m), cartest.Pixels(want), func(a, b byte) bool { return max(a, b)-min(a, b) <= 1 }) {
					t.Errorf("%s: a picture of %v differs, %v", n, m, err)
				}
			}
			if _, err := v.Open("pictures/Assets.car/nobody.png"); err == nil {
				t.Error("a picture the catalog has not: read")
			}
			if !slices.ContainsFunc(st.Derived, func(s string) bool { return strings.HasPrefix(s, "derived speakers' pictures: 5 styles'") }) {
				t.Errorf("derived %q", st.Derived)
			}
		}
	}
}

// TestIPANoFaces: styles whose picture isn't in the catalog, or without
// just one marked as the default, or a damaged catalog, make no Voices,
// and check says why, the slim copy's too; an app whose rows show no
// picture by a style has none to tell of.
func TestIPANoFaces(t *testing.T) {
	car := faceCar("ab_talking", "ab_typing", "bo", "robot")
	var none objctest.File
	none.Method("Row", "show:", "v24@0:8@16").Str(2, "bo").Send("imageNamed:").Move(2, 0).Send("setImage:").Ret()
	unread := cartest.Raw("robot", image.NewNRGBA(image.Rect(0, 0, 1, 1)))
	unread.Kind = 99
	for name, c := range map[string]struct {
		code   *objctest.File
		styles string
		car    []byte
		why    string
	}{
		"none of its own": {facesObjC(true), facesStyles, faceCar("ab_talking", "ab_typing", "bo"), "is not in the package"},
		"not read":        {facesObjC(true), facesStyles, cartest.Catalog(cartest.Raw("ab_talking", spots(3)), cartest.Raw("ab_typing", spots(3)), cartest.Raw("bo", spots(3)), unread), "is not in the package"},
		"damaged":         {facesObjC(true), facesStyles, car[:len(car)-20], "is not in the package"},
		"no catalog":      {facesObjC(true), facesStyles, nil, "is not in the package"},
		"no usual one":    {facesObjC(true), strings.Replace(facesStyles, `"usual": 1`, `"usual": 0`, 1), car, "no style with a picture for a line in none"},
		"two usual ones":  {facesObjC(true), strings.Replace(facesStyles, `"face": "bo"`, `"face": "bo", "usual": true`, 1), car, "mark two"},
		"no rule":         {&none, facesStyles, car, ""},
	} {
		root := filepath.Join(t.TempDir(), "faces")
		writeFiles(t, root, map[string]string{"g.ipa": facesIPA(t, c.code, c.styles, c.car)})
		st := readOnly(t, root)
		if st.Voices != nil {
			t.Errorf("%s: voices %+v", name, st.Voices)
		}
		said := slices.IndexFunc(st.Derived, func(s string) bool { return strings.HasPrefix(s, "derived speakers' pictures: not made") })
		if (said >= 0) != (c.why != "") || said >= 0 && !strings.Contains(st.Derived[said], c.why) {
			t.Errorf("%s: derived %q", name, st.Derived)
		}
		var out strings.Builder
		if code := slimOne(filepath.Join(root, "g.ipa"), filepath.Join(t.TempDir(), "g.zip"), slimFlags{}, &out, nil); code != 0 {
			t.Errorf("%s: slim: %s", name, out.String())
		}
	}
}

// TestCatalogRows: a picture row whose picture is in the asset catalog
// only is shown from it, a file of its own first.
func TestCatalogRows(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"game.ipa": ipaOf(t, "com.example.lightaapl", map[string]string{
		"StoryData_en.txt": strings.ReplaceAll(lightGame, "showpic Bob waves.", "showpic"), "Picnic": string(lightObjC().Bytes()),
		"a.png": xcodePNG(spots(4)), "Assets.car": string(faceCar("a", "b"))})})
	st := readOnly(t, root)
	for passage, want := range map[string]string{"Win": "pictures/a.png", "Lose": "pictures/Assets.car/b.png"} {
		r, err := st.Render(st.Passages[passage], story.Vars{"won": 0.0}, story.Visits{})
		if err != nil || r.Pictures[0] != want {
			t.Errorf("%s: %v %v", passage, r.Pictures, err)
			continue
		}
		b, err := st.Picture.Open(want)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := png.Decode(bytes.NewReader(b)); err != nil {
			t.Error(err)
		}
	}
}
