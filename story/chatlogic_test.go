package story

import (
	"strings"
	"testing"
)

func TestChatLogic(t *testing.T) {
	known := map[string]bool{"trust": true, "key": true, "mood": true}
	for _, c := range [][2]string{
		{"[set key]", "<<set $key to true>>"},
		{"[set $key]", "<<set $key to true>>"},
		{"[set trust + 1]", "<<set $trust += 1>>"},
		{"[set trust -= key]", "<<set $trust -= $key>>"},
		{"[set trust to 3]", "<<set $trust to 3>>"},
		{"[set trust=3]", "<<set $trust to 3>>"},
		{"[set mood to very happy]", `<<set $mood to "very happy">>`},
		{"[set mood to “very happy”]", `<<set $mood to "very happy">>`},
		{"[set mood to key]", "<<set $mood to $key>>"},
		{"[if key]", "<<if $key>>"},
		{" [if not key and trust > 2] ", "<<if not $key and $trust > 2>>"},
		{"[if mood is happy or lamp]", `<<if $mood is "happy" or $lamp>>`},
		{"[if mood is not happy]", `<<if $mood is not "happy">>`},
		{"[if mood is 'happy' and visited(\"gate\") >= 2]", `<<if $mood is 'happy' and visited("gate") >= 2>>`},
		{"[set mood to fröhlich]", `<<set $mood to "fröhlich">>`},
		{"[set mood to très joyeux 猫]", `<<set $mood to "très joyeux 猫">>`},
		{"[if mood is Zoe\u0308 and key]", "<<if $mood is \"Zoe\u0308\" and $key>>"},
		{"[if\u00a0trust\u00a0is\u202f2]", "<<if $trust is 2>>"},
		{"[if mood is\u00a0not\u00a0very\u00a0happy]", `<<if $mood is not "very happy">>`},
		{"[if mood is \"a\u00a0b\"]", "<<if $mood is \"a\u00a0b\">>"},
		{"[else if (trust + 1) * 2 = 8]", "<<elseif ($trust + 1) * 2 = 8>>"},
		{"[elseif key]", "<<elseif $key>>"},
		{"[else]", "<<else>>"},
		{"[end if]", "<<endif>>"},
		{"[endif]", "<<endif>>"},
		// no such line, as it is written
		{"[set]", ""}, {"[set to 3]", ""}, {"[set trust 3]", ""}, {"[if]", ""}, {"[else trust]", ""}, {"[end]", ""}, {"[end if so]", ""},
		{"[iffy]", ""}, {"[If key]", ""}, {"Alice: [if key]", ""}, {"[[if key|Two]]", ""}, {"[Alice is busy 5m]", ""},
	} {
		want := c[1]
		if want == "" {
			want = c[0]
		}
		if got := ChatLogic(c[0], known); got != want {
			t.Errorf("%s: %s, want %s", c[0], got, want)
		}
	}
}

// A story is a chat story by the format its StoryData names, as Twine
// writes it, and an author's own by the line that opens a chat too; a
// game's never is by that.
func TestIsChat(t *testing.T) {
	const alice = ":: Start\n[chat Alice]\nAlice: Hi.\n"
	data := func(format string) string { return ":: StoryData\n{\n  \"format\": \"" + format + "\"\n}\n\n" }
	for _, c := range []struct {
		src       string
		own, game bool
	}{
		{alice, true, false}, {data("campfire") + ":: Start\nHi.\n", true, true}, {data("Campfire") + alice, true, true},
		{data("Harlowe") + alice, true, false}, {data("Harlowe") + ":: Start\nHi.\n", false, false}, {":: StoryData\n{broken\n\n" + alice, true, false},
		{":: Start\n[group Gate: Alice, Bob]\n", true, false}, {"\ufeff" + alice, true, false},
		{":: Start\nAlice: [chat Alice]\n[Chat Alice]\n[chat]\n", false, false}, {":: StoryBusy\n[chat Alice]\n\n:: Start\nHi.\n", false, false},
	} {
		if own, game := IsChat(c.src, true), IsChat(c.src, false); own != c.own || game != c.game {
			t.Errorf("%q: own %v, a game's %v", c.src, own, game)
		}
	}
}

// Check says what an author's own story was perhaps meant to be.
func TestOwnFaults(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{":: Start\n[Chat Alice]\nAlice: Hi.\n", `line 2: "[Chat Alice]" isn't written like [chat Alice]`},
		{":: Start\nAlice: Hi.\nBob: Hello.\n", "no line like [chat Alice]"},
		{":: Start\n[chat Alice]\n(if: $key)[Alice: Hi.]\n", "line 3: (if:) is of Harlowe"},
		{":: StoryData\n{\"format\": \"Harlowe\"}\n\n:: Start\n[chat Alice]\n(if: $key)[Alice: Hi.]\n", "written for the story format Harlowe: in Twine, pick campfire"},
		{":: Start\n[chat Alice]\nAlice: (if: you like) Hi.\n[else if]\n", "line 3: (if:) is of Harlowe"},
		{":: Start\n[chat Alice]\n[esle]\nAlice: Hi.\n", "Did you mean [else]?"},
		{":: Start\n[chat Alice]\nAlice: The gate is open.\n[delay 47m]\n", "Did you mean [wait …]?"},
		{":: Start\n[chat Alice]\nAlice: Hi.\n[later 5m]\n", "Did you mean [skip …]?"},
		{":: Start\n[chat Alice]\nAlice: Hi.\n[image gate.png]\n", "Did you mean [picture …]?"},
		{":: Start\n[chat Alice]\nAlice: Hi.\n[if]\n", "not written like [if key]"},
		{":: Start\n[chat Alice]\nAlice: Hi.\n[end]\n", "[end if]"},
		{":: Start\n[chat Alice]\n[if key]\nAlice: Hi.\n", "an [if] with no [end if]"},
		{":: Start\n[chat Alice]\nAlice: Hi.\n[end if]\n", "[end if] with no [if]"},
		{":: Start\n[chat Alice]\n[set key]\n[if key]\nAlice: Hi.\n[end if]\n[ending Done]\n", ""},
	} {
		st, err := ParseOwn(strings.NewReader(c.src), "x")
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(Check(st), "\n")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%q\n want %q\n check: %s", c.src, c.want, got)
		}
	}
}
