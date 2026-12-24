package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/objc/objctest"
	"github.com/robdevops/storyengine/story"
)

// lightObjC is lightDex's app for iPhone: its macro <<glow N>>, its line
// pattern for two choices, and its row for the line "showpic".
func lightObjC() *objctest.File {
	var f objctest.File
	f.Method("Garden", "line:", "v24@0:8@16").Move(19, 0).Str(2, `<<glow (.+?)>>`).Str(3, `\[\[(.+)\]\] \| \[\[(.+)\]\]`).Send("patternWithString:").
		Send("integerValue").Move(2, 0).Move(0, 19).Send("glow:").Ret()
	f.Method("Garden", "glow:", "v24@0:8q16").Move(19, 2).Send("vars").Move(20, 0).
		Str(2, "$light").Send("objectForKey:").Send("integerValue").Op(0x8b130002). // add x2, x0, x19
		Move(0, 20).Send("numberWithInteger:").Move(2, 0).Str(3, "$light").Move(0, 20).Send("setObject:forKeyedSubscript:").Ret()
	f.Method("Rows", "row:", "v24@0:8@16").Move(19, 0).Move(0, 2).Str(2, "showpic").Send("isEqualToString:").
		Move(0, 19).Send("pick").Move(2, 0).Move(0, 21).Send("imageNamed:").Move(2, 0).Move(0, 19).Send("setImage:").Ret()
	f.Method("Rows", "pick", "@16@0:8").Send("vars").Str(2, "$won").Send("objectForKey:").Str(2, "1").Send("isEqual:").
		Zero(0, 3).Str(0, "a.png").Ret().Str(0, "b").Ret()
	return &f
}

// xcodePNG is m as Xcode keeps a picture of an iPhone app's.
func xcodePNG(m image.Image) string {
	var out, raw, packed bytes.Buffer
	b := m.Bounds()
	for y := range b.Dy() {
		raw.WriteByte(0)
		for x := range b.Dx() {
			c := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
			times := func(v uint8) uint8 { return uint8((int(v)*int(c.A) + 127) / 255) }
			raw.Write([]byte{times(c.B), times(c.G), times(c.R), c.A})
		}
	}
	z, _ := flate.NewWriter(&packed, 9)
	z.Write(raw.Bytes())
	z.Close()
	out.WriteString(pngStart)
	chunk := func(kind string, d []byte) {
		binary.Write(&out, binary.BigEndian, uint32(len(d)))
		body := append([]byte(kind), d...)
		out.Write(body)
		binary.Write(&out, binary.BigEndian, crc32.ChecksumIEEE(body))
	}
	head := binary.BigEndian.AppendUint32(nil, uint32(b.Dx()))
	head = append(binary.BigEndian.AppendUint32(head, uint32(b.Dy())), 8, 6, 0, 0, 0)
	chunk("CgBI", []byte{0x50, 0, 0x20, 2})
	chunk("IHDR", head)
	chunk("IDAT", packed.Bytes())
	chunk("IEND", nil)
	return out.String()
}

// spots is a picture of n by 2 pixels, clear to solid.
func spots(n int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, n, 2))
	for x := range n {
		m.SetNRGBA(x, 0, color.NRGBA{255, 0, 51, uint8(255 * x / max(1, n-1))})
		m.SetNRGBA(x, 1, color.NRGBA{0, 204, 255, 255})
	}
	return m
}

// TestObjCRules: a story read from an iPhone package runs the macro its
// app's code runs, and shows, for a line with the marker its rows test
// for, the picture the code chooses, the sharpest the app has, as a
// plain PNG; a slim copy of it does the same, having only the pictures
// the code names; and check tells of both rules. It is the same for code
// written in Swift.
func TestObjCRules(t *testing.T) {
	t.Run("Objective-C", func(t *testing.T) { testAppRules(t, lightObjC()) })
	t.Run("Swift", func(t *testing.T) { testAppRules(t, objctest.Garden(false)) })
}

func testAppRules(t *testing.T, app *objctest.File) {
	root := t.TempDir()
	pic := xcodePNG(spots(4))
	files := map[string]string{"StoryData_en.txt": strings.ReplaceAll(lightGame, "showpic Bob waves.", "showpic"), "Picnic": string(app.Bytes()),
		"a.png": pic, "a@2x.png": pic, "b@2x.png": pic, "b@3x.png": pic, "other.png": pic}
	writeFiles(t, filepath.Join(root, "whole"), map[string]string{"game.ipa": ipaOf(t, "com.example.lightaapl", files)})
	var out strings.Builder
	writeFiles(t, filepath.Join(root, "slim"), nil)
	if code := slimOne(filepath.Join(root, "whole", "game.ipa"), filepath.Join(root, "slim", "game.zip"), slimFlags{}, &out, nil); code != 0 {
		t.Fatalf("slim: %s", out.String())
	}
	zr, err := zip.OpenReader(filepath.Join(root, "slim", "game.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	kept := slices.DeleteFunc(zipNames(&zr.Reader), func(n string) bool { return !strings.HasPrefix(n, ipaPictures) })
	slices.Sort(kept)
	if !slices.Equal(kept, []string{"pictures/a@2x.png", "pictures/b@3x.png"}) {
		t.Errorf("pictures kept: %q", kept)
	}
	for _, dir := range []string{"whole", "slim"} {
		dir := filepath.Join(root, dir)
		st := readOnly(t, dir)
		if st.Macros["glow"] == nil || st.Picture == nil || st.Picture.Marker != "showpic" {
			t.Fatalf("macros %v, picture %+v", st.Macros, st.Picture)
		}
		v := story.Vars{}
		r, err := st.Render(st.Passages["Start"], v, story.Visits{})
		if err != nil || r.Lines[0] != "Alice sees 8." || v["light"] != 8.0 {
			t.Errorf("lines %q, light %#v, %v", r.Lines, v["light"], err)
		}
		for passage, want := range map[string]string{"Win": "pictures/a@2x.png", "Lose": "pictures/b@3x.png"} {
			r, err := st.Render(st.Passages[passage], story.Vars{"won": 0.0}, story.Visits{})
			if err != nil || r.Pictures[0] != want || r.Lines[0] != "" {
				t.Errorf("%s: %q %v %v", passage, r.Lines, r.Pictures, err)
			}
		}
		b, err := st.Picture.Open("pictures/a@2x.png")
		if err != nil {
			t.Fatal(err)
		}
		samePicture(t, b, spots(4))
		var out bytes.Buffer
		checkFiles([]string{"-vv", dir}, &out)
		for _, want := range []string{"derived macro <<glow>>: run from the code", "2 uses",
			`tests for, "showpic", shows the picture`, "variables, of 2;"} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("check has no %q:\n%s", want, out.String())
			}
		}
	}
}

// samePicture checks that b is a PNG any program reads, of want, each
// colour within what multiplying it by its pixel's opacity loses.
func samePicture(t *testing.T, b []byte, want *image.NRGBA) {
	t.Helper()
	m, err := png.Decode(bytes.NewReader(b))
	if err != nil || m.Bounds() != want.Bounds() {
		t.Fatalf("picture %v, %v", m, err)
	}
	for i := 0; i < len(want.Pix); i += 4 {
		x, y := i/4%want.Rect.Dx(), i/4/want.Rect.Dx()
		g, w := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA), want.NRGBAAt(x, y)
		if g.A != w.A {
			t.Errorf("pixel %d,%d: %v, want %v", x, y, g, w)
		}
		if w.A == 0 {
			continue
		}
		for _, c := range [][2]uint8{{g.R, w.R}, {g.G, w.G}, {g.B, w.B}} {
			if d := int(c[0]) - int(c[1]); d*d > 9 {
				t.Errorf("pixel %d,%d: %v, want %v", x, y, g, w)
			}
		}
	}
}

// TestObjCNoRules: a class whose macro no method, or more than one,
// could run, and rows whose picture isn't one a method chooses, make no
// rule; nor does code that is encrypted.
func TestObjCNoRules(t *testing.T) {
	read := func(f *objctest.File) appCode { return readAppCode([][]byte{f.Bytes()}) }
	if c := read(lightObjC()); len(c.macros) != 1 || len(c.pics) != 1 || c.macros[0].err != nil || c.pics[0].err != nil {
		t.Fatalf("macros %+v, pictures %+v", c.macros, c.pics)
	}
	twice := lightObjC()
	twice.Method("Garden", "glow:", "v24@0:8q16").Ret()
	twice.Method("Lists", "pick", "@16@0:8").Str(0, "a.png").Ret()
	locked := lightObjC()
	locked.Encrypted = true
	var text objctest.File
	text.Method("Garden", "line:", "v24@0:8@16").Str(2, `<<glow (.+?)>>`).Send("patternWithString:").Ret()
	text.Method("Garden", "glow:", "v24@0:8q16").Ret()
	text.Method("Rows", "row:", "v24@0:8@16").Str(2, "showpic").Send("isEqualToString:").Str(2, "a.png").Send("imageNamed:").Move(2, 0).Send("setImage:").Ret()
	for name, f := range map[string]*objctest.File{"two of each": twice, "encrypted": locked, "none run": &text} {
		if c := read(f); len(c.macros) != 0 || len(c.pics) != 0 {
			t.Errorf("%s: macros %+v, pictures %+v", name, c.macros, c.pics)
		}
	}
	odd := lightObjC()
	odd.Method("Lamp", "line:", "v24@0:8@16").Str(2, `<<dim (.+?)>>`).Send("integerValue").Move(2, 0).Send("dim:").Ret()
	odd.Method("Lamp", "dim:", "v24@0:8q16").Send("waveTo:").Ret()
	if c := read(odd); len(c.macros) != 2 || c.macros[1].name != "dim" || c.macros[1].err == nil {
		t.Errorf("a macro that can't be run: %+v", c.macros)
	}
}

// TestPlainPNG: a plain picture is left as it is, and one of Xcode's
// that is cut short, or too large, is refused.
func TestPlainPNG(t *testing.T) {
	var plain bytes.Buffer
	png.Encode(&plain, spots(3))
	for _, b := range [][]byte{plain.Bytes(), []byte("Alice"), nil} {
		if got, err := plainPNG(b); err != nil || !bytes.Equal(got, b) {
			t.Errorf("a file of %d bytes changed: %v", len(b), err)
		}
	}
	x := []byte(xcodePNG(spots(3)))
	b, err := plainPNG(x)
	if err != nil {
		t.Fatal(err)
	}
	samePicture(t, b, spots(3))
	big := slices.Clone(x)
	copy(big[bytes.Index(big, []byte("IHDR"))+4:], "\xff\xff\xff\xff\xff\xff\xff\xff")
	for name, b := range map[string][]byte{"cut short": x[:len(x)-30], "cut in a chunk": x[:20], "too large": big} {
		if _, err := plainPNG(b); err == nil {
			t.Errorf("%s: read", name)
		}
	}
}

// FuzzPlainPNG: no file, however damaged, makes making it plain panic,
// and what is made can be read.
func FuzzPlainPNG(f *testing.F) {
	f.Add([]byte(xcodePNG(spots(3))))
	f.Fuzz(func(t *testing.T, b []byte) {
		got, err := plainPNG(b)
		if err != nil || bytes.Equal(got, b) {
			return
		}
		if _, err := png.Decode(bytes.NewReader(got)); err != nil {
			t.Error(err)
		}
	})
}

// TestSwiftNotRunRule: a macro whose function calls one the run doesn't
// know is left out of the story, and check says why.
func TestSwiftNotRunRule(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "game")
	writeFiles(t, dir, map[string]string{"game.ipa": ipaOf(t, "com.example.lightaapl",
		map[string]string{"StoryData_en.txt": lightGame, "Picnic": string(objctest.Garden(true).Bytes())})})
	if st := readOnly(t, dir); st.Macros["glow"] != nil {
		t.Error("the macro is run")
	}
	var out bytes.Buffer
	checkFiles([]string{"-vv", dir}, &out)
	if !strings.Contains(out.String(), "derived macro <<glow>>: not made, as its code can't be run (") {
		t.Errorf("check says:\n%s", out.String())
	}
}
