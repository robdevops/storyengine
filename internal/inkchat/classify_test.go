package inkchat

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/ink"
)

// The fixtures are invented: Alice texts, Bob reads, and two sets of
// directive heads (A and B) must read the same.

// set is one invented set of directive heads and status words.
type set struct {
	wait, clock, pic, voice, typing, cue string
	status                               [2]string
}

var (
	setA = set{"PAUSE", "CLOCK", "SHOW", "PLAY", "TYPING", "TUNE", [2]string{"DOZING", "ERRAND"}}
	setB = set{"HOLD", "SETCLOCK", "SNAP", "CLIP", "TAPPING", "SOUNDTRACK", [2]string{"NAPPING", "OUT"}}
)

// sub writes a line template in a set: {W} {C} {P} {V} {T} {Q} are the
// heads, {S1} {S2} the status words.
func (s set) sub(t string) string {
	return strings.NewReplacer("{W}", s.wait, "{C}", s.clock, "{P}", s.pic, "{V}", s.voice,
		"{T}", s.typing, "{Q}", s.cue, "{S1}", s.status[0], "{S2}", s.status[1]).Replace(t)
}

// choice is one option of a menu: its choice-only text and its body.
type choice struct {
	text string
	body []any
}

// menu is a set of choices.
type menu []choice

// content turns items into ink JSON content: a string is a line, a menu
// a choice container, and a []any is passed as it is.
func content(items []any) []any {
	var out []any
	for _, it := range items {
		switch v := it.(type) {
		case string:
			out = append(out, "^"+v, "\n")
		case menu:
			c := []any{}
			named := map[string]any{}
			for i, ch := range v {
				name := fmt.Sprintf("c-%d", i)
				c = append(c, "ev", "str", "^"+ch.text, "/str", "/ev", map[string]any{"*": ".^." + name, "flg": 20})
				named[name] = append(content(ch.body), "done", nil)
			}
			out = append(out, append(c, named))
		case []any:
			out = append(out, v...)
		default:
			panic(fmt.Sprintf("item %T", it))
		}
	}
	return out
}

// program builds and loads an ink program from items and knots.
func program(t *testing.T, items []any, knots map[string][]any) *ink.Program {
	t.Helper()
	root := append(content(items), "done")
	named := map[string]any{"#f": 1}
	for k, v := range knots {
		named[k] = append(content(v), "done", nil)
	}
	root = append(root, named)
	data, err := json.Marshal(map[string]any{"inkVersion": 21, "root": root, "listDefs": map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	p, err := ink.Load(data)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return p
}

func repeat(n int, f func(i int) string) []any {
	var out []any
	for i := range n {
		out = append(out, f(i))
	}
	return out
}

// pictures and voices are the fixture package's entries.
func pictures() PictureIndex {
	x := PictureIndex{}
	for _, e := range []string{
		"pics/beach.xnb", "pics/beach_v.xnb", "fg/sun.xnb", "bg/sea.xnb",
		"pics/shore_V.xnb", "pics/rock_v.xnb", "pics/rock_h.xnb",
		"a/cliff.xnb", "pics/cliff.xnb",
	} {
		x.Add(e, 64, 48)
	}
	return x
}

func voices() VoiceIndex {
	x := VoiceIndex{}
	for _, e := range []string{
		"voice/fr/hello_1.mp3", "voice/en/hello_1.mp3", "voice/en/bye_2.mp3",
		"extra/odd_3.mp3", "voice/en/notes.txt",
	} {
		x.Add(e)
	}
	return x
}

var presence = map[string]string{
	"presence-online": "Online",
	"presence-dozing": "Dozing",
	"presence-errand": "On an errand",
	"presence-shift":  "Alice is ",
}

// tables gives the strings for a set, with the set's status words.
func (s set) table() map[string]string {
	return map[string]string{
		"presence-online":                          "Online",
		"presence-" + strings.ToLower(s.status[0]): "Dozing",
		"presence-" + strings.ToLower(s.status[1]): "On an errand",
		"presence-shift":                           "Alice is ",
		"greeting":                                 "Hello there",
		"presence-away":                            "Away",
	}
}

// story is the main fixture in a set.
func (s set) story(t *testing.T) *ink.Program {
	var items []any
	add := func(n int, tpl string) {
		items = append(items, repeat(n, func(i int) string { return s.sub(strings.ReplaceAll(tpl, "{i}", fmt.Sprint(i))) })...)
	}
	add(40, "Alice = Hello number {i}")
	add(12, "Bob = Fine number {i}")
	add(3, "{W} 10m {S1}")
	add(2, "{W} 5m {S2}")
	add(3, "{W} 20s")
	add(20, "{C} 7:05")
	add(1, "Alice = {C} 7:05")
	add(20, "Alice = {P} beach")
	add(6, "Alice = {V} hello_1")
	add(6, "Alice = {T} 2000")
	add(3, "{Q} 3")
	add(2, "{Q} HUSH")
	add(3, "NO WAY")
	add(5, "GIANT TEAPOTS DANCE?")
	add(9, "WAVE 1:00")
	add(1, "WAVE big hello")
	m := menu{}
	for i := range 4 {
		m = append(m, choice{s.sub("{P} beach"), []any{fmt.Sprintf("We went there %d", i)}})
	}
	m = append(m, choice{"Tea", []any{s.sub("Alice = {T} 2000"), "Bob = Tea please"}})
	items = append(items, m)
	return program(t, items, nil)
}

func learn(t *testing.T, s set, lang string) *Host {
	t.Helper()
	h, err := Learn([]*ink.Program{s.story(t)}, Options{Lang: lang, Strings: s.table(), Pictures: pictures(), Voices: voices()})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestSpeakers(t *testing.T) {
	h := learn(t, setA, "fr")
	if !h.Convention() || h.Tag() != "Alice" {
		t.Fatalf("convention %v tag %q", h.Convention(), h.Tag())
	}
	for _, tc := range []struct {
		line           string
		texter, player bool
		text           string
	}{
		{"Alice = Hi Bob", true, false, "Hi Bob"},
		{"Bob = Hi Alice", false, true, "Hi Alice"},
		{"Hi, it's me", false, true, "Hi, it's me"},
		{"Bob = Alice = hi", false, true, "Alice = hi"},
		{"Carol =   hey", false, true, "hey"},
		{" \tAlice = Tabbed\x00 ", true, false, "Tabbed"},
	} {
		c := h.Classify(tc.line, Raw, false)
		if c.Kind != KindMessage || c.Texter != tc.texter || c.Player != tc.player || c.Text != tc.text {
			t.Errorf("%q: %+v", tc.line, c)
		}
	}
	c := h.Counts()
	// 40 Alice lines + 6 typing; Bob's 12, NO WAY ×3, the 4 replies and
	// the Tea reply. The CLOCK line after a prefix is Alice's too.
	if c.Speakers != 2 || c.TexterLines != 40+1+20+6+6+1 || c.PlayerLines != 12+3+4+1 || c.Unprefixed != 3+4 || c.UnprefixedCue != 4 {
		t.Errorf("counts %+v", c)
	}
	if c := h.Classify("Tea", InChoice, false); !c.Player || c.Texter || c.Kind != KindMessage {
		t.Errorf("choice text %+v", c)
	}
	// Each speaker's line count, most first, with no name.
	if !reflect.DeepEqual(c.SpeakerLines, []int{74, 13}) {
		t.Errorf("speaker lines %v", c.SpeakerLines)
	}
	if d := h.Derived()[0]; !strings.HasPrefix(d, "speakers: 2 (74, 13 lines), texter 74 lines") {
		t.Errorf("derived %q", d)
	}
}

func TestSpeakerTie(t *testing.T) {
	items := append(repeat(10, func(i int) string { return fmt.Sprint("Alice = a", i) }),
		repeat(10, func(i int) string { return fmt.Sprint("Bob = b", i) })...)
	h, err := Learn([]*ink.Program{program(t, items, nil)}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if h.Convention() || h.Tag() != "" {
		t.Fatal("a tie made a convention")
	}
	c := h.Classify("Alice = hi", Raw, false)
	if c.Texter || c.Player || c.Text != "Alice = hi" {
		t.Errorf("narration %+v", c)
	}
	if !strings.Contains(strings.Join(h.Derived(), "\n"), "no convention") {
		t.Errorf("derived %v", h.Derived())
	}
}

func TestSpeakerSingle(t *testing.T) {
	// One prefix token only, and a story mostly unprefixed: no convention.
	for _, items := range [][]any{
		repeat(20, func(i int) string { return fmt.Sprint("Alice = a", i) }),
		append(repeat(4, func(i int) string { return fmt.Sprint("Alice = a", i) }),
			append(repeat(2, func(i int) string { return fmt.Sprint("Bob = b", i) }),
				repeat(8, func(i int) string { return fmt.Sprint("plain ", i) })...)...),
	} {
		h, err := Learn([]*ink.Program{program(t, items, nil)}, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if h.Convention() {
			t.Errorf("convention from %d lines", len(items))
		}
	}
	// Three tokens over 1% still make one; a fourth rare one is stripped.
	items := append(repeat(30, func(i int) string { return fmt.Sprint("Alice = a", i) }),
		append(repeat(20, func(i int) string { return fmt.Sprint("Bob = b", i) }),
			repeat(5, func(i int) string { return fmt.Sprint("Carol = c", i) })...)...)
	h, err := Learn([]*ink.Program{program(t, items, nil)}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !h.Convention() || h.Tag() != "Alice" || h.Counts().Speakers != 3 {
		t.Errorf("three speakers: %v %q %d", h.Convention(), h.Tag(), h.Counts().Speakers)
	}
}

// key is what set A and set B must agree on.
type key struct {
	Kind           Kind
	Texter, Player bool
	Asset          string
	Wait           time.Duration
	Status, Clock  int
}

func keyOf(c Class) key {
	return key{c.Kind, c.Texter, c.Player, c.Asset, c.Wait, c.Status, c.Clock}
}

// probes are lines in a set, with the place they are read at and what
// they must read as.
var probes = []struct {
	line  string
	place Place
	want  key
}{
	{"{W} 10m {S1}", Raw, key{Kind: KindWait, Wait: 10 * time.Minute, Status: 1}},
	{"{W} 5m {S2}", Raw, key{Kind: KindWait, Wait: 5 * time.Minute, Status: 2}},
	{"{W} 2h", Raw, key{Kind: KindWait, Wait: 2 * time.Hour}},
	{"{W} 0s", Raw, key{Kind: KindWait}},
	{"{W} soon", Raw, key{Kind: KindMessage, Player: true}},
	{"{C} 7:05", Raw, key{Kind: KindClock, Clock: 7*3600 + 5*60}},
	{"{C} 23:50", Raw, key{Kind: KindClock, Clock: 23*3600 + 50*60}},
	{"Alice = {C} 7:05", Raw, key{Kind: KindMessage, Texter: true}},
	{"Alice = {V} hello_1", Raw, key{Kind: KindAudio, Texter: true, Asset: "voice/fr/hello_1.mp3"}},
	{"{V} hello_1", Raw, key{Kind: KindMessage, Player: true}},
	{"Alice = {V} gone_9", Raw, key{Kind: KindDrop, Texter: true}},
	{"{P} beach", InChoice, key{Kind: KindPicture, Player: true, Asset: "pics/beach.xnb"}},
	{"Alice = {P} beach", Raw, key{Kind: KindPicture, Texter: true, Asset: "pics/beach.xnb"}},
	{"Bob = {P} beach", Raw, key{Kind: KindPicture, Player: true, Asset: "pics/beach.xnb"}},
	{"{P} beach", Raw, key{Kind: KindMessage, Player: true}},
	{"Alice = {P} two words", Raw, key{Kind: KindMessage, Texter: true}},
	{"Alice = {T} 2000", Raw, key{Kind: KindTyping}},
	{"Alice = {T} soon", Raw, key{Kind: KindMessage, Texter: true}},
	{"{Q} 3", Raw, key{Kind: KindCue}},
	{"{Q} HUSH", Raw, key{Kind: KindCue}},
	{"{Q} quiet please", Raw, key{Kind: KindMessage, Player: true}},
	{"NO WAY", Raw, key{Kind: KindMessage, Player: true}},
	{"GIANT TEAPOTS DANCE?", Raw, key{Kind: KindMessage, Player: true}},
	{"WAVE 1:00", Raw, key{Kind: KindMessage, Player: true}},
	{"Alice = Hello", Raw, key{Kind: KindMessage, Texter: true}},
}

func TestSetsAgree(t *testing.T) {
	a, b := learn(t, setA, "fr"), learn(t, setB, "fr")
	for _, p := range probes {
		ca, cb := a.Classify(setA.sub(p.line), p.place, false), b.Classify(setB.sub(p.line), p.place, false)
		if keyOf(ca) != p.want {
			t.Errorf("set A %q at %v: %+v, want %+v", setA.sub(p.line), p.place, keyOf(ca), p.want)
		}
		if keyOf(ca) != keyOf(cb) {
			t.Errorf("%q: set A %+v, set B %+v", p.line, keyOf(ca), keyOf(cb))
		}
	}
	if !reflect.DeepEqual(a.Counts(), b.Counts()) {
		t.Errorf("counts differ:\n%+v\n%+v", a.Counts(), b.Counts())
	}
	if !reflect.DeepEqual(a.Derived(), b.Derived()) {
		t.Errorf("derived differs:\n%v\n%v", a.Derived(), b.Derived())
	}
	for i := 1; i <= 2; i++ {
		ba, _ := a.Busy(i)
		bb, _ := b.Busy(i)
		if ba != bb {
			t.Errorf("busy %d: %q, %q", i, ba, bb)
		}
	}
}

func TestClasses(t *testing.T) {
	h := learn(t, setA, "fr")
	c := h.Counts()
	want := map[string]int{"wait": 1, "clock": 1, "picture": 1, "voice": 1, "typing": 1, "cue": 1}
	if !reflect.DeepEqual(c.Heads, want) {
		t.Errorf("heads %v", c.Heads)
	}
	// The picture head's uses: 20 after a prefix and 4 choice texts.
	wantUses := map[string]int{"wait": 8, "clock": 20, "picture": 24, "voice": 6, "typing": 7, "cue": 5}
	if !reflect.DeepEqual(c.Uses, wantUses) {
		t.Errorf("uses %v", c.Uses)
	}
	// The one CLOCK line after a prefix is outside its anchoring; the
	// head of 10 lines at 90% agreement and the all-caps sentence of 5
	// lines are rejected; NO WAY (3 lines) is not a head at all.
	if c.OffAnchor != 1 || c.Misfit != 0 || c.Rejected != 2 || c.RejectedUses != 15 {
		t.Errorf("left as text: %+v", c)
	}
	if h.StatusWords() != 2 {
		t.Errorf("status words %d", h.StatusWords())
	}
}

// A head below 95% agreement stays text, and is counted.
func TestDisagreement(t *testing.T) {
	items := append(repeat(30, func(i int) string { return fmt.Sprint("Alice = a", i) }),
		repeat(10, func(i int) string { return fmt.Sprint("Bob = b", i) })...)
	items = append(items, repeat(18, func(int) string { return "PAUSE 10m" })...)
	items = append(items, "PAUSE for a while", "PAUSE now please")
	h, err := Learn([]*ink.Program{program(t, items, nil)}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if c := h.Classify("PAUSE 10m", Raw, false); c.Kind != KindMessage {
		t.Errorf("90%% head read as %v", c.Kind)
	}
	if c := h.Counts(); c.Rejected != 1 || c.RejectedUses != 20 {
		t.Errorf("counts %+v", c)
	}
	// At 95% it is a wait, and the one misfit is counted.
	items = append(items[:len(items)-2], "PAUSE for a while")
	items = append(items, repeat(1, func(int) string { return "PAUSE 10m" })...)
	h, err = Learn([]*ink.Program{program(t, items, nil)}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if c := h.Classify("PAUSE 10m", Raw, false); c.Kind != KindWait {
		t.Errorf("95%% head read as %v", c.Kind)
	}
	if c := h.Classify("PAUSE for a while", Raw, false); c.Kind != KindMessage {
		t.Errorf("misfit read as %v", c.Kind)
	}
	if c := h.Counts(); c.Misfit != 1 || c.Rejected != 0 {
		t.Errorf("counts %+v", c)
	}
}

func TestBusy(t *testing.T) {
	texts, src, dropped := busyTexts(presence, []string{"DOZING", "ERRAND"})
	if src != busyLeadIn || dropped != 0 || !reflect.DeepEqual(texts, []string{"Alice is dozing", "Alice is on an errand"}) {
		t.Errorf("lead-in: %q %s %d", texts, src, dropped)
	}
	h := learn(t, setA, "fr")
	if s, ok := h.Busy(1); !ok || s != "Alice is dozing" {
		t.Errorf("busy 1 %q %v", s, ok)
	}
	if s, ok := h.Busy(2); !ok || s != "Alice is on an errand" {
		t.Errorf("busy 2 %q %v", s, ok)
	}
	if _, ok := h.Busy(0); ok {
		t.Error("busy 0")
	}
	if _, ok := h.Busy(3); ok {
		t.Error("busy 3")
	}
	// A missing group gives none.
	missing := map[string]string{"presence-online": "Online", "presence-dozing": "Dozing", "presence-shift": "Alice is "}
	if texts, src, _ := busyTexts(missing, []string{"DOZING", "ERRAND"}); src != busyNoGroup || texts[0] != "" || texts[1] != "" {
		t.Errorf("missing group: %q %s", texts, src)
	}
	// No lead-in: the value itself.
	plain := map[string]string{"presence-dozing": "Dozing", "presence-errand": "Out", "presence-online": "Online"}
	if texts, src, _ := busyTexts(plain, []string{"DOZING", "ERRAND"}); src != busyValue || texts[0] != "Dozing" || texts[1] != "Out" {
		t.Errorf("plain: %q %s", texts, src)
	}
	// Two lead-ins are no lead-in.
	two := map[string]string{"presence-dozing": "Dozing", "presence-errand": "Out", "presence-a": "Alice is ", "presence-b": "Status:"}
	if texts, src, _ := busyTexts(two, []string{"DOZING", "ERRAND"}); src != busyValue || texts[0] != "Dozing" {
		t.Errorf("two lead-ins: %q %s", texts, src)
	}
	// A newline drops that text, and is counted.
	nl := map[string]string{"presence-dozing": "Dozing\nzzz", "presence-errand": "Out", "presence-shift": "Alice is "}
	if texts, src, dropped := busyTexts(nl, []string{"DOZING", "ERRAND"}); src != busyLeadIn || dropped != 1 || texts[0] != "" || texts[1] != "Alice is out" {
		t.Errorf("newline: %q %s %d", texts, src, dropped)
	}
	// Two groups covering every word: ambiguous, none.
	amb := map[string]string{"x-dozing": "a", "x-errand": "b", "y-dozing": "c", "y-errand": "d"}
	if texts, src, _ := busyTexts(amb, []string{"DOZING", "ERRAND"}); src != busyAmbiguous || texts[0] != "" {
		t.Errorf("ambiguous: %q %s", texts, src)
	}
	if _, src, _ := busyTexts(nil, []string{"DOZING"}); src != busyNoTable {
		t.Errorf("no table: %s", src)
	}
	if _, src, _ := busyTexts(presence, nil); src != busyNone {
		t.Errorf("no words: %s", src)
	}
	// With no table, a status wait posts no line, and is counted.
	hn, err := Learn([]*ink.Program{setA.story(t)}, Options{Lang: "fr", Pictures: pictures(), Voices: voices()})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := hn.Busy(1); ok {
		t.Error("busy with no table")
	}
	if c := hn.Counts(); c.BusySilent != 5 || c.BusySource != busyNoTable {
		t.Errorf("silent %+v", c)
	}
}

func TestAnchoring(t *testing.T) {
	for _, s := range []set{setA, setB} {
		h := learn(t, s, "fr")
		for _, tc := range []struct {
			line  string
			place Place
			want  Kind
		}{
			{"{C} 7:05", Raw, KindClock},
			{"Alice = {C} 7:05", Raw, KindMessage},
			{"Alice = {V} hello_1", Raw, KindAudio},
			{"{V} hello_1", Raw, KindMessage},
			{"{P} beach", InChoice, KindPicture},
			{"Alice = {P} beach", Raw, KindPicture},
			{"{P} beach", Raw, KindMessage},
			{"{C} 7:05", InChoice, KindMessage},
			{"{W} 10m {S1}", InChoice, KindMessage},
		} {
			if c := h.Classify(s.sub(tc.line), tc.place, false); c.Kind != tc.want {
				t.Errorf("%q at %v: %v, want %v", s.sub(tc.line), tc.place, c.Kind, tc.want)
			}
		}
	}
}

func TestTypingReply(t *testing.T) {
	h := learn(t, setA, "fr")
	typing := h.Classify("Alice = TYPING 2000", Raw, true)
	if typing.Kind != KindTyping || !typing.Posting() || typing.ReplyCandidate() || !typing.AfterChoice {
		t.Errorf("typing %+v", typing)
	}
	reply := h.Classify("Bob = Tea please", Raw, false)
	if !reply.ReplyCandidate() || reply.Text != "Tea please" || !reply.Player {
		t.Errorf("reply %+v", reply)
	}
	for _, k := range []Kind{KindWait, KindClock, KindCue} {
		if (Class{Kind: k}).Posting() {
			t.Errorf("%v posts", k)
		}
	}
	for _, k := range []Kind{KindMessage, KindPicture, KindAudio, KindTyping, KindDrop} {
		if !(Class{Kind: k}).Posting() {
			t.Errorf("%v does not post", k)
		}
	}
}

// pictureStory reads a set of picture names, so the majority folder and
// the counts are learned.
func pictureStory(t *testing.T) *Host {
	items := append(repeat(30, func(i int) string { return fmt.Sprint("Alice = a", i) }),
		repeat(10, func(i int) string { return fmt.Sprint("Bob = b", i) })...)
	items = append(items, repeat(20, func(int) string { return "Alice = SHOW beach" })...)
	for _, n := range []string{"beach@3", "sun-sea", "shore", "rock", "cliff", "nothing"} {
		items = append(items, "Alice = SHOW "+n)
	}
	h, err := Learn([]*ink.Program{program(t, items, nil)}, Options{Lang: "fr", Pictures: pictures(), Voices: voices()})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestPictures(t *testing.T) {
	h := pictureStory(t)
	for _, tc := range []struct {
		arg  string
		kind Kind
		want string
	}{
		{"beach", KindPicture, "pics/beach.xnb"},
		{"BEACH", KindPicture, "pics/beach.xnb"},
		{"beach@3", KindPicture, "pics/beach.xnb"},
		{"sun-sea", KindPicture, "fg/sun.xnb + bg/sea.xnb"},
		{"shore", KindPicture, "pics/shore_V.xnb"},
		{"rock", KindDrop, ""},
		{"cliff", KindPicture, "pics/cliff.xnb"},
		{"nothing", KindDrop, ""},
		{"beach-beach", KindDrop, ""}, // both halves in one folder
	} {
		c := h.Classify("Alice = SHOW "+tc.arg, Raw, false)
		if c.Kind != tc.kind || c.Asset != tc.want || c.Text != tc.arg {
			t.Errorf("%s: %+v", tc.arg, c)
		}
		if c.Kind == KindDrop && (c.Want != KindPicture || !c.Posting() || !c.Texter) {
			t.Errorf("%s drop %+v", tc.arg, c)
		}
	}
	c := h.Counts()
	if c.PicResolved != 4 || c.PicComposite != 1 || c.PicVariant != 1 || c.PicAmbiguous != 1 || c.PicDropped != 1 {
		t.Errorf("counts %+v", c)
	}
	// With no folder preference, the tie goes by path.
	x := PictureIndex{}
	x.Add("a/cliff.xnb", 1, 1)
	x.Add("b/cliff.xnb", 1, 1)
	if e := pick(x["cliff"], nil); e.Path != "a/cliff.xnb" {
		t.Errorf("tie %v", e)
	}
	if pictureKey("Beach@2x") != "beach" || pictureKey("@3") != "" {
		t.Error("pictureKey")
	}
}

func TestVoices(t *testing.T) {
	items := append(repeat(30, func(i int) string { return fmt.Sprint("Alice = a", i) }),
		repeat(10, func(i int) string { return fmt.Sprint("Bob = b", i) })...)
	for _, n := range []string{"hello_1", "hello_1", "bye_2", "odd_3", "HELLO_1"} {
		items = append(items, "Alice = PLAY "+n)
	}
	h, err := Learn([]*ink.Program{program(t, items, nil)}, Options{Lang: "fr", Pictures: pictures(), Voices: voices()})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		arg   string
		want  string
		other bool
	}{
		{"hello_1", "voice/fr/hello_1.mp3", false},
		{"hello_1.mp3", "voice/fr/hello_1.mp3", false},
		{"bye_2", "voice/en/bye_2.mp3", true},
		{"odd_3", "extra/odd_3.mp3", false},
		{"notes", "", false},
	} {
		c := h.Classify("Alice = PLAY "+tc.arg, Raw, false)
		if c.Asset != tc.want || c.Other != tc.other || (tc.want == "") != (c.Kind == KindDrop) {
			t.Errorf("%s: %+v", tc.arg, c)
		}
		if tc.want != "" && (c.Kind != KindAudio || !c.Texter) {
			t.Errorf("%s: %+v", tc.arg, c)
		}
	}
	if c := h.Counts(); c.VoiceResolved != 3 || c.VoiceOther != 1 || c.VoiceDropped != 0 {
		t.Errorf("counts %+v", c)
	}
	// In English, the en folder is the language's own.
	h.d.Lang = "en"
	if c := h.Classify("Alice = PLAY bye_2", Raw, false); c.Other || c.Asset != "voice/en/bye_2.mp3" {
		t.Errorf("en: %+v", c)
	}
	// A unique match in another language's folder is counted as one.
	h.d.Voices = VoiceIndex{}
	h.d.Voices.Add("voice/de/solo_4.mp3")
	if c := h.Classify("Alice = PLAY solo_4", Raw, false); !c.Other || c.Asset != "voice/de/solo_4.mp3" {
		t.Errorf("de: %+v", c)
	}
	for s, want := range map[string]bool{"en": true, "pt-br": true, "fra": true, "voice": false, "x": false, "en-": false, "e1": false} {
		if langLike(s) != want {
			t.Errorf("langLike(%q)", s)
		}
	}
}

func TestLabel(t *testing.T) {
	h := learn(t, setA, "fr")
	if l, ok := h.Label("SHOW beach"); l != "📷" || !ok {
		t.Errorf("picture label %q %v", l, ok)
	}
	if l, ok := h.Label("SHOW nothing"); l != "📷" || !ok {
		t.Errorf("unresolved picture label %q %v", l, ok)
	}
	if l, ok := h.Label(" Tea "); l != "Tea" || ok {
		t.Errorf("text label %q %v", l, ok)
	}
}

// Derived holds counts only: none of the fixture's words.
func TestDerivedHasNoText(t *testing.T) {
	for _, s := range []set{setA, setB} {
		h := learn(t, s, "fr")
		out := strings.Join(h.Derived(), "\n")
		for _, w := range []string{"alice", "bob", "hello", "fine", "beach", "presence", "dozing", "errand",
			"napping", "tea", "voice/", "pics/", ".xnb", ".mp3", "online"} {
			if strings.Contains(strings.ToLower(out), w) {
				t.Errorf("derived holds %q:\n%s", w, out)
			}
		}
		// Head and status words as written (the class names are
		// storyengine's own, in lower case).
		for _, w := range []string{"NO WAY", "GIANT", "WAVE", "HUSH", s.wait, s.clock, s.pic, s.voice, s.typing, s.cue, s.status[0], s.status[1]} {
			if strings.Contains(out, w) {
				t.Errorf("derived holds %q:\n%s", w, out)
			}
		}
		// The words are listed separately, for check -vv.
		ws := strings.Join(h.Words(), "\n")
		for _, w := range []string{"Alice", s.wait, s.pic, s.status[0], "WAVE"} {
			if !strings.Contains(ws, w) {
				t.Errorf("words lack %q:\n%s", w, ws)
			}
		}
	}
}

// Static lines are the text tokens that start a line: not text after an
// expression, a tag or a glued newline, and a choice's start content
// once. A right glue before a block at a line's start leaves the start
// alone; a "<>" right after a newline joins what follows to the line
// before.
func TestStaticLines(t *testing.T) {
	root := []any{
		"^Alice = I have ", "ev", map[string]any{"VAR?": "n"}, "out", "/ev", "^ roses", "\n",
		"#", "^PAUSE 1m", "/#", "^Alice = tagged", "\n",
		"^Alice = glued", "<>", "\n", "^ on", "\n",
		[]any{"ev", map[string]any{"^->": "0.$r1"}, map[string]any{"temp=": "$r"}, "str", map[string]any{"->": ".^.s"},
			[]any{map[string]any{"#n": "$r1"}}, "/str", "str", "^ and more", "/str", "/ev",
			map[string]any{"*": ".^.c-0", "flg": 22},
			map[string]any{
				"s":   []any{"^Start", map[string]any{"->": "$r", "var": true}, nil},
				"c-0": []any{map[string]any{"->": ".^.^.s"}, "^ rest", "\n", "^Bob = next", "\n", "done", nil},
			}},
		"done",
		"^Alice = one", "\n", "<>", "^ joined", "\n",
		"^Alice = two", "\n", "<>", "\n", "^ also joined", "\n",
		map[string]any{"#f": 1, "knot": []any{"^Alice = in a knot", "\n", "G>",
			[]any{"ev", true, "/ev", map[string]any{"->": ".^.b", "c": true}, map[string]any{"b": []any{"^Alice = branch", "\n", "done", nil}}},
			"done", nil}},
	}
	data, _ := json.Marshal(map[string]any{"inkVersion": 21, "root": root})
	p, err := ink.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	sc := &scanner{}
	sc.container(p.Root, true, false)
	want := []staticLine{
		{text: "Alice = I have"},
		{text: "Alice = tagged"},
		{text: "Alice = glued"},
		{text: "Alice = one"},
		{text: "Alice = two"},
		{text: "Start and more", choice: true},
		{text: "Alice = in a knot"},
		{text: "Alice = branch"},
		{text: "Bob = next"},
		{text: "Start", afterChoice: true},
	}
	got := sc.lines
	if !sameLines(got, want) {
		t.Errorf("lines\n%+v\nwant\n%+v", got, want)
	}
}

func sameLines(a, b []staticLine) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[staticLine]int{}
	for _, l := range a {
		seen[l]++
	}
	for _, l := range b {
		seen[l]--
	}
	for _, n := range seen {
		if n != 0 {
			return false
		}
	}
	return true
}

// A menu is not day-stable when a choice reaches a wait or clock line
// before its first posting line, directly, through a divert or in a
// branch.
func TestStableMenus(t *testing.T) {
	base := append(repeat(30, func(i int) string { return fmt.Sprint("Alice = a", i) }),
		repeat(10, func(i int) string { return fmt.Sprint("Bob = b", i) })...)
	base = append(base, repeat(5, func(int) string { return "PAUSE 10m DOZING" })...)
	base = append(base, repeat(5, func(int) string { return "CLOCK 7:05" })...)
	base = append(base, repeat(5, func(int) string { return "TUNE 3" })...)
	stable := menu{
		{"One", []any{"Bob = one", "PAUSE 10m DOZING"}},
		{"Two", []any{"TUNE 3", "Bob = two"}},
	}
	waits := menu{
		{"Three", []any{"Bob = three"}},
		{"Four", []any{"PAUSE 10m DOZING", "Bob = four"}},
	}
	diverts := menu{
		{"Five", []any{[]any{map[string]any{"->": "later"}}}},
	}
	branches := menu{
		{"Six", []any{[]any{[]any{"ev", true, "/ev", map[string]any{"->": ".^.b", "c": true},
			map[string]any{"b": []any{"^CLOCK 8:00", "\n", "done", nil}}}}, "Bob = six"}},
	}
	items := append(append([]any{}, base...), stable, waits, diverts, branches)
	p := program(t, items, map[string][]any{"later": {"TUNE HUSH", "CLOCK 9:00", "Alice = late"}})
	h, err := Learn([]*ink.Program{p}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	c := h.Counts()
	if c.Menus != 4 || c.UnstableMenus != 3 {
		t.Errorf("menus %d unstable %d", c.Menus, c.UnstableMenus)
	}
	var paths []string
	p.Root.Walk(func(o *ink.Object) bool {
		if o.Kind == ink.KChoice {
			paths = append(paths, o.Path())
		}
		return true
	})
	if len(paths) != 6 {
		t.Fatalf("choice points %v", paths)
	}
	wantStable := []bool{true, true, true, false, false, false}
	for i, path := range paths {
		if h.Stable(0, path) != wantStable[i] {
			t.Errorf("choice %d (%s): stable %v", i, path, h.Stable(0, path))
		}
		if !h.Stable(1, path) {
			t.Errorf("part 1 knows choice %d", i)
		}
	}
}

// A learned host is stored and rebuilt whole.
func TestStore(t *testing.T) {
	h := learn(t, setA, "fr")
	data, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	var g Host
	if err := json.Unmarshal(data, &g); err != nil {
		t.Fatal(err)
	}
	for _, p := range probes {
		if a, b := h.Classify(setA.sub(p.line), p.place, false), g.Classify(setA.sub(p.line), p.place, false); a != b {
			t.Errorf("%q: %+v, rebuilt %+v", p.line, a, b)
		}
	}
	if c := g.Classify("Alice = SHOW shore", Raw, false); c.Asset != "pics/shore_V.xnb" {
		t.Errorf("rebuilt variants: %+v", c)
	}
	if !reflect.DeepEqual(h.Derived(), g.Derived()) || !reflect.DeepEqual(h.Words(), g.Words()) {
		t.Error("derived differs")
	}
	for _, bad := range []string{`{}`, `{"heads":{"X":null},"pictures":{},"voices":{}}`, `[`} {
		if err := json.Unmarshal([]byte(bad), new(Host)); err == nil {
			t.Errorf("%s decoded", bad)
		}
	}
}

func TestLearnErrors(t *testing.T) {
	if _, err := Learn(nil, Options{}); err == nil {
		t.Error("no parts")
	}
	if _, err := Learn([]*ink.Program{nil}, Options{}); err == nil {
		t.Error("nil part")
	}
	// Lines of every part count: the speakers are learned across them.
	a := program(t, repeat(30, func(i int) string { return fmt.Sprint("Alice = a", i) }), nil)
	b := program(t, repeat(10, func(i int) string { return fmt.Sprint("Bob = b", i) }), nil)
	h, err := Learn([]*ink.Program{a, b}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !h.Convention() || h.Tag() != "Alice" {
		t.Error("parts not learned together")
	}
}

func TestShapes(t *testing.T) {
	for _, tc := range []struct {
		arg  string
		d    time.Duration
		word string
		ok   bool
	}{
		{"10m", 10 * time.Minute, "", true},
		{"10 m DOZING", 10 * time.Minute, "DOZING", true},
		{"3h", 3 * time.Hour, "", true},
		{"45s", 45 * time.Second, "", true},
		{"10m dozing", 0, "", false},
		{"10d", 0, "", false},
		{"99999999999999999999h", 0, "", false},
		{"9999999999999h", 0, "", false},
	} {
		d, w, ok := parseWait(tc.arg)
		if d != tc.d || w != tc.word || ok != tc.ok {
			t.Errorf("wait %q: %v %q %v", tc.arg, d, w, ok)
		}
	}
	if s, ok := parseClock("7:5"); !ok || s != 7*3600+5*60 {
		t.Error("clock 7:5")
	}
	if _, ok := parseClock("7:05pm"); ok {
		t.Error("clock 7:05pm")
	}
	if Clean(" a\tb\x00 \n") != "a b" {
		t.Error("Clean")
	}
	if Kind(99).String() != "kind?" || KindAudio.String() != "voice" || (Raw|InChoice).String() != "raw, choice" || Place(0).String() != "nowhere" {
		t.Error("String")
	}
}

// The static walk follows a choice's start content and back through the
// variable divert, skips tags, forks at a call and stops at printed
// values.
func TestStableFlow(t *testing.T) {
	var root []any
	root = append(root, []any{
		"ev", "str", "^One", "/str", "/ev", map[string]any{"*": ".^.c-0", "flg": 22},
		"ev", "str", "^Two", "/str", "/ev", map[string]any{"*": ".^.c-1", "flg": 20},
		"ev", "str", "^Three", "/str", "/ev", map[string]any{"*": ".^.c-2", "flg": 20},
		map[string]any{
			"s": []any{map[string]any{"->": "$r", "var": true}, nil},
			"c-0": []any{"ev", map[string]any{"^->": "0.c-0.$r2"}, "/ev", map[string]any{"temp=": "$r"},
				map[string]any{"->": "0.s"}, []any{map[string]any{"#n": "$r2"}},
				"#", "^Bob = a tag", "/#", "\n", "^PAUSE 10m DOZING", "\n", "^Bob = one", "\n", "done", nil},
			"c-1": []any{map[string]any{"f()": "fn"}, "^Bob = two", "\n", "done", nil},
			"c-2": []any{"ev", map[string]any{"VAR?": "n"}, "out", "/ev", "\n", "^PAUSE 10m DOZING", "\n", "done", nil},
		}})
	for range 6 {
		root = append(root, "^Alice = hi", "\n", "^PAUSE 10m DOZING", "\n", "^CLOCK 7:05", "\n")
	}
	root = append(root, "^Bob = yes", "\n", "^Bob = no", "\n", "done", map[string]any{
		"#f":          1,
		"fn":          []any{"^CLOCK 9:00", "\n", "ev", "void", "/ev", "~ret", nil},
		"global decl": []any{"ev", 0, map[string]any{"VAR=": "n"}, "/ev", "end", nil},
	})
	data, _ := json.Marshal(map[string]any{"inkVersion": 21, "root": root})
	p, err := ink.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	h, err := Learn([]*ink.Program{p}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{"0.5": false, "0.11": false, "0.17": true} {
		if o, err := p.At(path); err != nil || o.Kind != ink.KChoice {
			t.Fatalf("%s is %v %v", path, o, err)
		}
		if h.Stable(0, path) != want {
			t.Errorf("%s: stable %v", path, !want)
		}
	}
	if c := h.Counts(); c.Menus != 1 || c.UnstableMenus != 1 {
		t.Errorf("menus %+v", c)
	}
}

// A choice with start content prints that text again as its reply, a raw
// line: when such choices carry a head, the raw place is learned with
// them, so the reply reads as the player's picture.
func TestStartContentAnchorsRaw(t *testing.T) {
	var root []any
	for range 30 {
		root = append(root, "^Alice = hi", "\n")
	}
	for range 10 {
		root = append(root, "^Bob = ok", "\n")
	}
	for range 4 {
		root = append(root, "^Alice = SHOW beach", "\n", []any{
			"ev", map[string]any{"^->": "0.$r1"}, map[string]any{"temp=": "$r"},
			"str", map[string]any{"->": ".^.s"}, []any{map[string]any{"#n": "$r1"}}, "/str", "/ev",
			map[string]any{"*": ".^.c-0", "flg": 18},
			map[string]any{
				"s":   []any{"^SHOW beach", map[string]any{"->": "$r", "var": true}, nil},
				"c-0": []any{map[string]any{"->": ".^.^.s"}, "\n", "done", nil},
			}})
	}
	root = append(root, "done", nil)
	data, _ := json.Marshal(map[string]any{"inkVersion": 21, "root": root})
	p, err := ink.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	h, err := Learn([]*ink.Program{p}, Options{Pictures: pictures()})
	if err != nil {
		t.Fatal(err)
	}
	if c := h.Classify("SHOW beach", Raw, true); c.Kind != KindPicture || !c.Player || c.Asset != "pics/beach.xnb" {
		t.Errorf("reply %+v", c)
	}
	if l, ok := h.Label("SHOW beach"); !ok || l != "📷" {
		t.Errorf("label %q", l)
	}
	// 4 after a prefix, 4 choice texts and their 4 replies.
	if c := h.Counts(); c.Uses["picture"] != 12 || c.OffAnchor != 0 {
		t.Errorf("counts %+v", c)
	}
}

// An index with an empty list under a variant key (a stored or
// hand-built host) drops the line instead of failing.
func TestEmptyPictureList(t *testing.T) {
	x := pictures()
	x["stone_v"] = []PictureEntry{}
	x["pebble"] = nil
	h, err := Learn([]*ink.Program{program(t, []any{"Alice = hi", "Bob = hi"}, nil)}, Options{Pictures: x})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"stone", "pebble", "stone-beach"} {
		if r := h.resolvePicture(n); r.asset != "" || r.how == resVariant {
			t.Errorf("%s: %+v", n, r)
		}
	}
	data, err := json.Marshal(pictureStory(t))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	raw["pictures"].(map[string]any)["stone_v"] = []any{}
	data, _ = json.Marshal(raw)
	var back Host
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if c := back.Classify("Alice = SHOW stone", Raw, false); c.Kind != KindDrop || c.Want != KindPicture {
		t.Errorf("stored host: %+v", c)
	}
}

// Names resolved as variants and composites count for their folders too:
// with a base name in two folders tied on exact matches, the folder the
// other names come from wins.
func TestMajorityFolder(t *testing.T) {
	x := PictureIndex{}
	for _, e := range []string{"x/sun.xnb", "y/sun.xnb", "y/moon_v.xnb", "y/star.xnb", "z/cloud.xnb"} {
		x.Add(e, 1, 1)
	}
	items := append(repeat(30, func(i int) string { return fmt.Sprint("Alice = a", i) }),
		repeat(10, func(i int) string { return fmt.Sprint("Bob = b", i) })...)
	for _, n := range []string{"sun", "sun", "moon", "moon", "star-cloud"} {
		items = append(items, "Alice = SHOW "+n)
	}
	h, err := Learn([]*ink.Program{program(t, items, nil)}, Options{Pictures: x})
	if err != nil {
		t.Fatal(err)
	}
	if c := h.Classify("Alice = SHOW sun", Raw, false); c.Kind != KindPicture || c.Asset != "y/sun.xnb" {
		t.Errorf("sun: %+v", c)
	}
	if c := h.Counts(); c.PicResolved != 3 || c.PicVariant != 1 || c.PicComposite != 1 {
		t.Errorf("counts %+v", c)
	}
}

// A choice walk cut short by the budget counts as reaching a timed line:
// the menu is reported unstable, and the cut is counted.
func TestStableBudget(t *testing.T) {
	old := flowBudget
	flowBudget = 1
	defer func() { flowBudget = old }()
	h := learn(t, setA, "fr")
	c := h.Counts()
	if c.Menus != 1 || c.UnstableMenus != 1 || c.CutMenus != 1 {
		t.Errorf("menus %+v", c)
	}
	if !strings.Contains(strings.Join(h.Derived(), "\n"), "menus walk cut short: 1") {
		t.Errorf("derived %q", h.Derived())
	}
	flowBudget = old
	if c := learn(t, setA, "fr").Counts(); c.UnstableMenus != 0 || c.CutMenus != 0 {
		t.Errorf("full budget %+v", c)
	}
}

// ReadLength counts what the app counted: the text after the speaker
// prefix, one space after its "=", in UTF-16 units; the first line after
// a choice whole.
func TestReadLength(t *testing.T) {
	h := learn(t, setA, "en")
	for _, c := range []struct {
		line  string
		whole bool
		want  int
	}{
		{"Alice = Hi", false, 2},
		{"Alice = Hi", true, 10},
		{"Bob = Hello there", false, 11},
		{"Alice =  Hi", false, 3},           // the second space counts
		{"Alice =Hi", false, 9},             // no space after "=": no prefix
		{"Alice = \u00e9t\u00e9", false, 3}, // accents are one each
		{"Alice = Hi \U0001F600", false, 5}, // an emoji is two
		{"Alice = " + setA.pic + " beach", false, len(setA.pic) + 6},
		// The app trims only spaces and line breaks, then turns tabs
		// into spaces: the tab and the space before it count.
		{"  Alice = Hi \t\n", false, 4},
		{"Alice = Hi\u3000", false, 3}, // so does an ideographic space
		{"\x00Alice = Hi\x00", false, 2},
		{"Hi there", false, 8},
		{"", false, 0},
	} {
		if got := h.ReadLength(c.line, c.whole); got != c.want {
			t.Errorf("ReadLength(%q, %v) = %d, want %d", c.line, c.whole, got, c.want)
		}
	}
	// Without a speaker convention there is no prefix to take off.
	none := &Host{}
	if got := none.ReadLength("Alice = Hi", false); got != 10 {
		t.Errorf("no convention: %d", got)
	}
}
