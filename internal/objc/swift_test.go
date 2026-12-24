package objc

import (
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/objc/objctest"
)

func rulesOf(t *testing.T, f *objctest.File) ([]SwiftMacro, []SwiftPicture) {
	t.Helper()
	a, err := ReadSwift(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return a.Rules()
}

// TestSwiftMacro: the function a macro's word is run by, found by the
// code that turns the word into a number and jumps by it, changes the
// story's variables as its code does, by the app's own dictionary code.
func TestSwiftMacro(t *testing.T) {
	macros, _ := rulesOf(t, objctest.Garden(false))
	if len(macros) != 1 || macros[0].Name != "glow" {
		t.Fatalf("macros %+v", macros)
	}
	for _, c := range []struct {
		has, light string
		n          int64
		want       string
	}{{"yes", "2", 3, "5"}, {"yes", "-40", 7, "-33"}, {"", "", 9, "9"}, {"yes", "12", -12, "0"}, {"yes", "3", 0, ""}} {
		got := ""
		err := macros[0].Run.Whole(Host{
			Get: func(name string) (string, bool) { return c.light, name == "$light" && c.has != "" },
			Set: func(name, value string) { got += name + "=" + value },
		}, c.n)
		want := c.want
		if want != "" {
			want = "$light=" + want
		}
		if err != nil || got != want {
			t.Errorf("light %q, by %d: %q, %v; want %q", c.light, c.n, got, err, want)
		}
	}
}

// TestSwiftPicture: the row for a marker is the picture the function its
// name comes from chooses.
func TestSwiftPicture(t *testing.T) {
	_, pics := rulesOf(t, objctest.Garden(false))
	if len(pics) != 1 || pics[0].Marker != "showpic" {
		t.Fatalf("pictures %+v", pics)
	}
	for won, want := range map[string]string{"": "b", "0": "b", "1": "a.png", "one": "b"} {
		got, err := pics[0].Choose.Text(Host{Get: func(name string) (string, bool) { return won, name == "$won" && won != "" }})
		if err != nil || got != want {
			t.Errorf("won %q: %q, %v; want %q", won, got, err, want)
		}
	}
	if s := pics[0].Choose.Strings(); !slices.Contains(s, "a.png") || !slices.Contains(s, "b") {
		t.Errorf("strings %q", s)
	}
}

// TestSwiftNotRun: code that calls what the run doesn't know is an error,
// and one that would change what is no variable is.
func TestSwiftNotRun(t *testing.T) {
	macros, _ := rulesOf(t, objctest.Garden(true))
	if len(macros) != 1 {
		t.Fatalf("macros %+v", macros)
	}
	set := false
	err := macros[0].Run.Whole(Host{Set: func(string, string) { set = true }}, 1)
	if err == nil || !strings.Contains(err.Error(), "lights") || set {
		t.Errorf("%v, set %v", err, set)
	}
	f := objctest.Garden(false)
	at := f.Func().Op(0xf9001e80, 0xd65f03c0).At // str x0, [x20, #0x38]; ret
	a, err := ReadSwift(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Func(at).Whole(Host{}, 1); err == nil {
		t.Error("a change of the object's own was no error")
	}
	f.Encrypted = true
	if _, err := ReadSwift(f.Bytes()); err == nil {
		t.Error("an encrypted app was read")
	}
}

func FuzzSwift(f *testing.F) {
	f.Add(objctest.Garden(false).Bytes())
	f.Add(objctest.Garden(true).Bytes())
	f.Fuzz(func(t *testing.T, b []byte) {
		a, err := ReadSwift(b)
		if err != nil {
			return
		}
		macros, pics := a.Rules()
		host := Host{Get: func(string) (string, bool) { return "1", true }}
		for _, m := range macros {
			m.Run.Whole(host, 3)
		}
		for _, p := range pics {
			p.Choose.Text(host)
			p.Choose.Strings()
		}
	})
}
