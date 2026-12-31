package main

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/assetcar/cartest"
	"github.com/robdevops/storyengine/internal/nib/nibtest"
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

// TestIPALostFaces: of an app whose code is encrypted, the pictures are
// those its styles name as "avatar", the default's the one with
// "default" on; the reader's own, one for each language, is left out as
// by the code that can be read.
func TestIPALostFaces(t *testing.T) {
	root := t.TempDir()
	styles := strings.NewReplacer(`"face"`, `"avatar"`, `"usual"`, `"default"`).Replace(facesStyles)
	pkg := facesIPA(t, facesObjC(true), styles, faceCar("ab_talking", "ab_typing", "bo", "robot", "me", "me_de"))
	zr, err := zip.NewReader(strings.NewReader(pkg), int64(len(pkg)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		b, err := readEntry(f, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		if files[f.Name] = string(b); path.Base(f.Name) == "Picnic" {
			files[f.Name] = string(arm64Code(true))
		}
	}
	writeFiles(t, root, map[string]string{"g.ipa": string(zipOf(t, files))})
	if v := readOnly(t, root).Voices; v != nil {
		t.Errorf("pictures without a kept rule: %+v", v)
	}
	old := lostRules
	defer func() { lostRules = old }()
	lostRules = []lostRule{{App: namePrint("com.example.facesaapl"), Faces: true}}
	st := readOnly(t, root)
	if v := st.Voices; v == nil || v.Default != "alice" || len(v.Speakers) != 3 || v.Speakers["bob"].Picture != "pictures/Assets.car/bo.png" {
		t.Errorf("voices %+v", v)
	}
	if !slices.ContainsFunc(st.Derived, func(s string) bool { return strings.HasPrefix(s, "derived speakers' pictures: 5 styles'") }) {
		t.Errorf("derived %q", st.Derived)
	}

	// the web player shows the reader's own in their language, too
	fills := []nibtest.Value{{Key: "UIAutoresizingMask", V: 18}}
	row := func(class, kid string) nibtest.View {
		return nibtest.View{Named: class, W: 40, H: 20, Kids: []nibtest.View{{Class: kid, W: 40, H: 20, Text: "None", Font: "Roboto-Regular", More: fills}}}
	}
	files["Main.storyboardc/home-view-a.nib"] = string(nibtest.Views(nibtest.View{W: 40, H: 100, Field: "view", Kids: []nibtest.View{
		{Class: "UIImageView", W: 40, H: 100, Picture: "robot", More: fills}, {Class: "UITableView", W: 40, H: 100, More: fills}}}))
	files["CellContentTemplates.nib"] = string(nibtest.Views(nibtest.View{W: 40, H: 100, Kids: []nibtest.View{
		row("TextCellContent", "UILabel"), row("ChoiceCellContent", "UIButton"), row("ButtonCellContent", "UIButton")}}))
	for _, n := range []string{"choice-btn-chosen-stretchable", "choice-btn-unchosen-stretchable"} {
		files[n+".png"] = pngFill(40, 80, image.Rect(0, 0, 40, 80), color.White)
	}
	for n := range files {
		if path.Base(n) == "styles.json" {
			files[n] = `{"me": {"avatar": "me"}, "bob": {"avatar": "bo"}, "alice": {"avatar": "gone"}}`
		}
	}
	files["Payload/Picnic.app/waypoints_de.json"] = "{}"
	pkg = filepath.Join(root, "look.ipa")
	writeFiles(t, root, map[string]string{"look.ipa": string(zipOf(t, files))})
	var got [3]string
	fanPage(t, pkg, nil, `const all = [];
for (const en of await listZip(pkg())) if (!en.name.endsWith("/")) { const n = en.name.split("/").pop(); all.push({ name: n, path: en.name, cls: n === "styles.json" ? "styles" : n.endsWith(".png") ? "image" : "res", phone: true, depth: 0, get: () => extractZip(en) }); }
const { skin } = await readPhoneSkin(all, null, () => {});
SK = skin; G.styles = { me: { avatar: "me" }, bob: { avatar: "bo" }, alice: { avatar: "gone" } };
const shown = nibRow; const of = (key, lang) => { G.lang = lang; let i; nibRow = (R, kind, f) => { i = f({ face: true }).look; return R; }; nibLine("Hi", key); nibRow = shown; return i?.pic; }, F = skin.faces;
return [Object.keys(F).sort().join(), String(F.me !== F.me_de && of("me", "de") === F.me_de && of("me", "en") === F.me && of("me", "fr") === F.me), String(of("bob", "de") === F.bo)];`, &got)
	if want := [3]string{"bo,me,me_de", "true", "true"}; got != want {
		t.Errorf("web player: %q, want %q", got, want)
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
