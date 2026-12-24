package objc_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/objc"
	"github.com/robdevops/storyengine/internal/objc/objctest"
)

// TestApp: an app's methods run one from another keep what they set in
// its objects; a notification posted runs the methods that observe it;
// a label's text is what it was last given; a copy goes its own way; and
// a method that can't be run changes nothing.
func TestApp(t *testing.T) {
	var f objctest.File
	f.Method("Lamp", "label", "@16@0:8").Op(0xf9400400).Ret()       // ldr x0, [x0, #8]
	f.Method("Lamp", "glow", "q16@0:8").Op(0xf9400800).Ret()        // ldr x0, [x0, #16]
	f.Method("Lamp", "setGlow:", "v24@0:8q16").Op(0xf9000802).Ret() // str x2, [x0, #16]
	f.Method("Lamp", "lit:", "v24@0:8@16").Move(19, 0).Send("label").Move(20, 0).Str(2, "lit").Send("setText:").Ret()
	f.Method("Lamp", "load", "v16@0:8").Move(19, 0).Send("label").Move(20, 0).Str(2, "dark").Send("setText:").
		Move(0, 19).Send("center").Move(2, 19).Sel(3, "lit:").Str(4, "dusk").Num(5, 0).Send("addObserver:selector:name:object:").
		Num(2, 3).Move(0, 19).Send("setGlow:").Ret()
	f.Method("Lamp", "dusk", "v16@0:8").Send("center").Str(2, "dusk").Num(3, 0).Send("postNotificationName:object:").Ret()
	f.Method("Lamp", "broken", "v16@0:8").Num(2, 9).Send("setGlow:").Op(0).Ret()
	f.Method("Lamp", "tries", "q16@0:8").Move(19, 0).Send("broken").Move(0, 19).Send("glow").Ret()
	f.Method("Lamp", "asks:", "@24@0:8@16").Move(0, 2).Str(2, "Alice").Send("objectForKey:").Ret()
	f.Method("Lamp", "loops", "v16@0:8").Send("loops").Ret()
	got, err := objc.Read(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	app := got.App()
	run := func(a *objc.App, name string, args ...any) any {
		t.Helper()
		out, err := a.Run(a.Method("Lamp", name), args...)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return out
	}
	text := func(a *objc.App) any {
		ts := a.Texts()
		if len(ts) != 1 {
			t.Fatalf("texts %+v", ts)
		}
		return ts[0].Text
	}
	if app.Method("Lamp", "none") != nil || app.Observes("dusk") {
		t.Error("a method or an observer it hasn't")
	}
	run(app, "load")
	if text(app) != "dark" || !app.Observes("dusk") || run(app, "glow") != int64(3) {
		t.Errorf("loaded: %v, glow %v", text(app), run(app, "glow"))
	}
	other := app.Clone()
	run(other, "dusk")
	run(other, "setGlow:", int64(5))
	if text(other) != "lit" || run(other, "glow") != int64(5) {
		t.Errorf("at dusk: %v, glow %v", text(other), run(other, "glow"))
	}
	if text(app) != "dark" || run(app, "glow") != int64(3) {
		t.Errorf("its copy changed it: %v, glow %v", text(app), run(app, "glow"))
	}
	if _, err := app.Run(app.Method("Lamp", "broken")); !errors.Is(err, objc.ErrRun) || run(app, "glow") != int64(3) {
		t.Errorf("broken: %v, glow %v", err, run(app, "glow"))
	}
	if n := run(app, "tries"); n != int64(3) {
		t.Errorf("one that sends it gives %v", n)
	}
	run(app, "loops") // ends
	var asked []objc.Message
	app.Answer = func(m objc.Message) (any, bool) {
		asked = append(asked, m)
		return "Bob", m.To == "names"
	}
	if s := run(app, "asks:", objc.Object("names")); s != "Bob" {
		t.Errorf("answered %v", s)
	}
	if len(asked) != 1 || asked[0].Sel != "objectForKey:" || !slices.Equal(asked[0].Args, []any{"Alice"}) {
		t.Errorf("asked %+v", asked)
	}
}
