package unity_test

import (
	"testing"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// playerOf reads the player settings of a build whose objects of their
// class are objs.
func playerOf(t *testing.T, big bool, objs ...[]byte) (unity.PlayerSettings, error) {
	t.Helper()
	gm := unitytest.File{Big: big}
	gm.Add(1, unity.ClassBuildSettings, unitytest.BuildSettings("Assets/Gate.unity"))
	for i, o := range objs {
		gm.Add(int64(i+2), unity.ClassPlayerSettings, o)
	}
	b, err := unity.OpenBuild(unitytest.FS{"globalgamemanagers": gm.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	return b.PlayerSettings()
}

// TestPlayerSettings: the company, product and version are found in each
// layout, whatever their lengths; a version that isn't certain is left
// out.
func TestPlayerSettings(t *testing.T) {
	type P = unitytest.PlayerSettings
	for _, c := range []struct {
		name string
		p    P
		want string // the version
	}{
		{"2017.1", P{Unity: "2017.1", Company: "Alice", Product: "The Gate", Version: "1.2"}, "1.2"},
		{"2019.1", P{Company: "Alice & Bob", Product: "Gate.", Version: "0.1.10b", Logos: 2}, "0.1.10b"},
		{"2022.3", P{Unity: "2022.3", Company: "Ålice", Product: "G", Version: "3"}, "3"},
		{"another category", P{Company: "Bob", Product: "Gate", Category: "public.app-category.word-games", Version: "v2"}, "v2"},
		{"a product like a version", P{Company: "Bob", Product: "2.0", Version: "1.0"}, "1.0"},
		{"not a version", P{Company: "Bob", Product: "Gate", Version: "first"}, ""},
		{"not a version, after others", P{Unity: "2022.3", Company: "Bob", Product: "Gate", Version: "first"}, ""},
		{"no version", P{Company: "Bob", Product: "Gate"}, ""},
		{"no category", P{Company: "Bob", Product: "Gate", Category: "none", Version: "1.0"}, ""},
	} {
		ps, err := playerOf(t, false, c.p.Bytes())
		if want := (unity.PlayerSettings{Company: c.p.Company, Product: c.p.Product, Version: c.want}); err != nil || ps != want {
			t.Errorf("%s: %+v, %v", c.name, ps, err)
		}
	}
	good := unitytest.PlayerSettings{Company: "Alice", Product: "Gate", Version: "1.2"}.Bytes()
	if ps, err := playerOf(t, false, good, good); err == nil {
		t.Errorf("two objects: %+v", ps)
	}
	if ps, err := playerOf(t, false); err == nil {
		t.Errorf("no object: %+v", ps)
	}
	for _, p := range []P{{Product: "Gate"}, {Company: "Alice"}, {Company: " ", Product: "Gate"}, {Company: "Al\x01ice", Product: "Gate"}, {Company: "Alice", Product: "G\xff"}} {
		if ps, err := playerOf(t, false, p.Bytes()); err == nil {
			t.Errorf("%q, %q: %+v", p.Company, p.Product, ps)
		}
	}
}

// TestPlayerSettingsDamaged: cut short anywhere, or with any length in it
// out of range, the settings give an error or what they do hold, and
// never a version that isn't theirs.
func TestPlayerSettingsDamaged(t *testing.T) {
	good := unitytest.PlayerSettings{Company: "Alice", Product: "Gate", Version: "1.2", Logos: 1}.Bytes()
	check := func(what string, i int, b []byte) {
		ps, err := playerOf(t, false, b)
		if err != nil && ps != (unity.PlayerSettings{}) || ps.Version != "" && ps.Version != "1.2" {
			t.Errorf("%s %d: %+v, %v", what, i, ps, err)
		}
	}
	for i := range good {
		check("cut at", i, good[:i])
	}
	for i := 0; i+4 <= len(good); i += 4 {
		for _, v := range [][]byte{{0xff, 0xff, 0xff, 0xff}, {0xff, 0xff, 0xff, 0x7f}, {0, 0, 0, 0x10}} {
			b := append([]byte(nil), good...)
			copy(b[i:], v)
			check("spoiled at", i, b)
		}
	}
}
