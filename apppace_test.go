package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/dex/dextest"
	"github.com/robdevops/storyengine/story"
)

// paceDex is an app's code, in class cls, that times a line as some
// apps do: base seconds and 4 seconds for each 120 characters of it,
// three times that in Japanese, unless the player's fast mode is on; a
// passage's first line waits 1.5 seconds.
func paceDex(f *dextest.File, cls string, base float64) {
	str := "Ljava/lang/String;"
	isFast := f.MethodSig(cls, "isFast", "Z")
	lang := f.MethodSig(cls, "lang", str)
	equals := f.MethodSig(str, "equalsIgnoreCase", "Z", str)
	length := f.MethodSig(str, "length", "I")
	add := f.MethodSig("Ljava/util/List;", "add", "Z", "Ljava/lang/Object;")
	// time(String line): this is v14, line v15; v12 the time so far.
	tail := dextest.Join(
		dextest.Const4(6, 1),
		dextest.Invoke(length, 15), dextest.MoveResultValue(7),
		dextest.Op12(0x83, 8, 7),                              // int-to-double
		dextest.ConstWide(10, 120), dextest.Op12(0xce, 8, 10), // div-double/2addr
		dextest.ConstWide(10, 4), dextest.Op12(0xcd, 8, 10), // mul-double/2addr
		dextest.Op12(0x83, 10, 6), dextest.Op12(0xcd, 8, 10),
		dextest.ConstWide(10, base), dextest.Op12(0xcb, 8, 10), // add-double/2addr
		dextest.Op12(0xcb, 12, 8),
		dextest.Invoke(add, 14, 12),
		dextest.ReturnVoid())
	ja := dextest.Join(
		dextest.Invoke(lang, 14), dextest.MoveResult(3),
		dextest.ConstString(4, f.Str("ja")), dextest.Invoke(equals, 3, 4), dextest.MoveResultValue(5),
		dextest.IfEqz(5, 4), // past the next two
		dextest.Const4(6, 3),
		dextest.Goto(2)) // past the next
	f.CodeOf(f.MethodSig(cls, "time", "V", str), 16, 2, dextest.Join(
		dextest.ConstWide(0, 1.5),
		dextest.Invoke(isFast, 14), dextest.MoveResultValue(2),
		dextest.IfNez(2, int16(2+len(ja)+len(tail))), // to the fast mode's
		ja, tail,
		dextest.ReturnVoid())...)
}

// near is whether d is within a microsecond of want.
func near(d, want time.Duration) bool { return (d - want).Abs() < time.Microsecond }

// TestCodeTiming: the pace is read from the code that times a line by
// its length, as the app runs it in the story's language with its fast
// modes off; where two classes give two, that of the app's own package.
func TestCodeTiming(t *testing.T) {
	var f dextest.File
	paceDex(&f, "Lgarden/app/Story;", 1)
	paceDex(&f, "Lold/engine/Story;", 2)
	code := readAppCode([][]byte{f.Bytes()})
	third := time.Second / 30
	for _, c := range []struct {
		id, lang string
		read     time.Duration
		char     time.Duration
	}{
		{"garden.app", "en", time.Second, third},
		{"garden.app", "", time.Second, third},
		{"garden.app", "ja", time.Second, 3 * third},
		{"old.engine.x", "de", 2 * time.Second, third},
	} {
		got, ok := timing(code.paces, c.id, c.lang)
		if !ok || got.Read != c.read || !near(got.PerChar, c.char) || got.Most != 0 || got.Weighted {
			t.Errorf("%s %s: %+v, %v", c.id, c.lang, got, ok)
		}
		if want := max(1500*time.Millisecond, c.read); c.read == time.Second && got.First != want || c.read > time.Second && got.First != c.read {
			t.Errorf("%s: first %v", c.id, got.First)
		}
	}
	if _, ok := timing(code.paces, "elsewhere", "en"); ok {
		t.Errorf("two classes alike far from the app: a pace")
	}
}

// TestEngineTiming: a waypoints app's engine.js gives its pace: so many
// characters more than a line has, at so many a second, by language.
func TestEngineTiming(t *testing.T) {
	js := []byte(`Settings.BASE_DELAY_IN_CHARS = 20;
Settings.CHARS_PER_SECOND = {"ja": 8, "default": 25};
Settings.OTHER = 1;`)
	for lang, want := range map[string][2]time.Duration{
		"en": {800 * time.Millisecond, 40 * time.Millisecond},
		"":   {800 * time.Millisecond, 40 * time.Millisecond},
		"ja": {2500 * time.Millisecond, 125 * time.Millisecond},
	} {
		got, ok := engineTiming(js, lang)
		if !ok || got.Read != want[0] || got.PerChar != want[1] || got.First != want[0] || got.From == "" {
			t.Errorf("%q: %+v, %v", lang, got, ok)
		}
	}
	if _, ok := engineTiming([]byte(`Settings.BASE_DELAY_IN_CHARS = 20;`), "en"); ok {
		t.Errorf("a pace with no rate")
	}
}

// TestCheckPace: check -v says the pace in use: the app's, the story's
// own or the default.
func TestCheckPace(t *testing.T) {
	dir := t.TempDir()
	writeStory(t, dir, "own", ":: StorySettings\npace: 1s + 50ms a character, at most 6s\n\n:: Start\nHi, Bob.\n")
	writeStory(t, dir, "plain", ":: Start\nHi, Bob.\n")
	writeStory(t, dir, "bad", ":: StorySettings\npace: quick\n\n:: Start\nHi, Bob.\n")
	for name, want := range map[string]string{
		"own":   "pace: the story's own, 1s + 50ms a character, at most 6s, from StorySettings",
		"plain": "pace: default, 1.5s + 40ms a character, at most 8s",
		"bad":   `pace: "quick": not "READ + TIME a character"; the story keeps the default pace`,
	} {
		var out bytes.Buffer
		checkFiles([]string{"-v", filepath.Join(dir, name+".twee")}, &out)
		if !strings.Contains(out.String(), want) {
			t.Errorf("%s:\n%s", name, out.String())
		}
	}
}

// TestParseTiming: a "pace:" setting is read, and written back the same.
func TestParseTiming(t *testing.T) {
	for in, want := range map[string]story.Timing{
		"1s + 40ms a character":                       {Read: time.Second, PerChar: 40 * time.Millisecond, First: time.Second},
		"2s + 33.3ms a character, first 2.5s":         {Read: 2 * time.Second, PerChar: 33300 * time.Microsecond, First: 2500 * time.Millisecond},
		"1.5s + 40ms a character, at most 8s":         {Read: 1500 * time.Millisecond, PerChar: 40 * time.Millisecond, Most: 8 * time.Second, First: 1500 * time.Millisecond},
		"0s + 50ms a character, at most 9s, first 1s": {PerChar: 50 * time.Millisecond, Most: 9 * time.Second, First: time.Second},
	} {
		got, err := story.ParseTiming(in)
		if err != nil || got != want || got.String() != in {
			t.Errorf("%q: %+v, %v, %q", in, got, err, got.String())
		}
	}
	for _, bad := range []string{"", "1s a character", "1s + 40ms", "1s + 40ms a character, soon", "1s + 2m a character", "-1s + 40ms a character"} {
		if _, err := story.ParseTiming(bad); err == nil {
			t.Errorf("%q read", bad)
		}
	}
	if got := story.DefaultTiming.String(); got != "1.5s + 40ms a character, at most 8s" {
		t.Errorf("the default: %q", got)
	}
}

// TestPassagePace: a passage reached by a link goes on as one: its first
// line waits for the line before it to be read; a delay starts once the
// line before it is read, and the line after it comes as it ends; a
// delay after the reader's own line starts the pace's First after it; a
// line in <<fast>> takes a third as long to read; a pace with no most
// lets a long line take longer than the default's most.
func TestPassagePace(t *testing.T) {
	const pace = ":: StorySettings\npace: 1s + 100ms a character, first 3s\n\n"
	got, at := timed(t, pace+":: Start\nHi, Bob.\n[[Next]]\n\n:: Next\nBye now, Alice.\n")
	if len(got) < 2 || at[1]-at[0] != 1800*time.Millisecond {
		t.Errorf("by a link: %q at %v", got, at)
	}
	got, at = timed(t, pace+":: Start\nHi, Bob.\n[[delay 10s|Next]]\n\n:: Next\nBye now, Alice.\n")
	if len(got) < 2 || at[1]-at[0] != 1800*time.Millisecond+10*time.Second {
		t.Errorf("after a delay: %q at %v", got, at)
	}
	got, at = timed(t, ":: StorySettings\nplayer speaker: me\npace: 1s + 100ms a character, first 3s\n\n:: Start\n<me>Hello, Bob.</me>\n[[delay 10s|Next]]\n\n:: Next\nBye now, Alice.\n")
	if len(got) < 2 || at[1]-at[0] != 3*time.Second+10*time.Second {
		t.Errorf("a delay after the reader's own line: %q at %v", got, at)
	}
	got, at = timed(t, pace+":: Start\n<<fast>>\nHi, Bob.\n<<endfast>>\nBye now, Alice.\n")
	if len(got) < 2 || at[1]-at[0] != 600*time.Millisecond {
		t.Errorf("after a line in <<fast>>: %q at %v", got, at)
	}
	long := strings.Repeat("a", 100)
	got, at = timed(t, pace+":: Start\n"+long+"\nBye now, Alice.\n")
	if len(got) < 2 || at[1]-at[0] != 11*time.Second {
		t.Errorf("after a long line: %d posts at %v", len(got), at)
	}
}

// TestDelayTyping: a delay shows "typing…" only in its last delayTyping,
// and its line comes as it ends.
func TestDelayTyping(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "wait", ":: Start\nHi, Bob.\n[[delay 25s|Next]]\n\n:: Next\nBye now, Alice.\n")
	r.restart(nil)
	r.story("wait", aliceDM, alice, false)
	r.clock.advance(2 * time.Second)
	if p := r.posts(); len(p) != 1 {
		t.Fatalf("first %q", p)
	}
	// "Hi, Bob." takes 1.82s to read; then the delay, too short for a busy line
	r.typing = 0
	r.clock.advance(1820*time.Millisecond + 25*time.Second - delayTyping - time.Millisecond)
	if p := r.posts(); len(p) != 0 || r.typing != 0 {
		t.Fatalf("before the delay's end: %q, %d typing", p, r.typing)
	}
	r.clock.advance(time.Millisecond)
	if p := r.posts(); len(p) != 0 || r.typing != 1 {
		t.Errorf("%q, %d typing at the delay's last %v", p, r.typing, delayTyping)
	}
	r.clock.advance(delayTyping - time.Millisecond)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("too soon %q", p)
	}
	r.clock.advance(time.Millisecond)
	if p := r.posts(); len(p) != 1 {
		t.Errorf("at the delay's end %q", p)
	}
}
