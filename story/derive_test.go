package story

import (
	"slices"
	"strings"
	"testing"
)

// TestReadStringsXML: an Android strings file's strings are read by name,
// with the text of the elements in them, their escapes, quotes and
// spaces read as Android does.
func TestReadStringsXML(t *testing.T) {
	m, err := ReadStrings("strings_en.xml", strings.NewReader(`<?xml version="1.0" encoding="utf-8"?>
<resources><string name="a">Bob\'s \"gate\"\nNext</string><string name="b">"  Alice &amp; Bob  "</string>
<string name="c"> Bob  <b>waits</b>\n
  \u00e9 </string></resources>`))
	if err != nil || m["a"] != "Bob's \"gate\"\nNext" || m["b"] != "  Alice & Bob  " || m["c"] != "Bob waits\n é" {
		t.Errorf("%q, %v", m, err)
	}
	if _, err := ReadStrings("strings_en.xml", strings.NewReader("<resources>")); err == nil {
		t.Error("a broken file read")
	}
}

// TestUnstamped: a title's build stamp, a last word of six or more
// digits, is cut; a shorter number is the title's own.
func TestUnstamped(t *testing.T) {
	for in, want := range map[string]string{"Alice at the Gate 240101": "Alice at the Gate", "Apollo 13": "", "Bob 2019": "", "123456": ""} {
		if got, ok := Unstamped(in); ok != (want != "") || ok && got != want {
			t.Errorf("%q: %q, %v", in, got, ok)
		}
	}
}

// TestParseLayered: a derived layer's passages replace the story's; the
// layer's title wins over the story's, and check names the layer of a
// passage, but not for one the story has twice, which it replaced.
func TestParseLayered(t *testing.T) {
	src := ":: StoryTitle\nAlice 240101\n\n:: StoryTitle\nBob\n\n:: Start\nHi.\n[[Bye]]\n\n:: Bye\nBye.\n"
	layer := ":: StoryTitle\nAlice\n\n:: StoryBusy\n[Bob is busy]\n\n:: StoryCheckpoints\n[[Bye|Nowhere]]\n"
	s, err := ParseLayered(strings.NewReader(src), "x", strings.NewReader(layer))
	if err != nil || s.Title != "Alice" || s.Busy == nil || s.Busy.File != DerivedFile {
		t.Fatalf("%v, %+v", err, s)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `derived line 7, "StoryCheckpoints"`) ||
		!strings.Contains(got, `"StoryTitle": defined more than once`) || strings.Contains(got, `derived line 1`) {
		t.Errorf("check %q", got)
	}
}

// TestWaypointsTitle: a StoryTitle waypoint nothing leads to, one text
// entry of a string, is the story's title.
func TestWaypointsTitle(t *testing.T) {
	w := wps{wp("Start", text("Hi."), theEnd), wp("StoryTitle", text("Alice's Garden"))}
	if s := parseWP(t, w, "[]"); s.Title != "Alice's Garden" {
		t.Errorf("title %q", s.Title)
	}
	// In title case, as a game's.
	w = wps{wp("Start", text("Hi."), theEnd), wp("StoryTitle", text("ALICE: Down The Garden Path 240101"))}
	if s := parseWP(t, w, "[]"); s.Title != "Alice: Down the Garden Path" {
		t.Errorf("in capitals: %q", s.Title)
	}
	// The stamp comes off first, so the word before it is the last.
	w = wps{wp("Start", text("Hi."), theEnd), wp("StoryTitle", text("A Garden To Wait For 240101"))}
	if s := parseWP(t, w, "[]"); s.Title != "A Garden to Wait For" {
		t.Errorf("stamped: %q", s.Title)
	}
}

// TestTitleCase: a word in capitals longer than three letters gets only
// a first capital, a minor word inside the title lower case, but not
// first, last or after a colon; mixed case, short capitals (but in a
// title all in capitals) and other scripts are left as they are.
func TestTitleCase(t *testing.T) {
	for in, want := range map[string]string{
		"ALICE: Bread With The Baker": "Alice: Bread with the Baker",
		"THE GARDEN OF ALICE":         "The Garden of Alice",
		"Bob: A Day In The Life":      "Bob: A Day in the Life",
		"A Tale To Wait For":          "A Tale to Wait For",
		"iPod Of BOB AND ALICE":       "iPod of BOB and Alice",
		"(ALICE) And Bob":             "(Alice) and Bob",
		"Алиса И КРОЛИК":              "Алиса И КРОЛИК",
		"Alice y el jardín":           "Alice y el jardín",
		"ALICE: ДОМ":                  "Alice: ДОМ",
		"Mr. McGREGOR's Garden Party": "Mr. McGREGOR's Garden Party",
		"Alice And The DOOR":          "Alice and the Door",
		"Bob ThE Gate":                "Bob ThE Gate",
		"ALICE: THE BIG CAT":          "Alice: The Big Cat",
		"ALİCE AND BOB":               "Alice and Bob",
	} {
		if got := TitleCase(in); got != want {
			t.Errorf("%q: %q, not %q", in, got, want)
		}
	}
}

// TestTitleUnstamped: a story file's title loses its build stamp,
// whether a game's package's or not, and a derived one's too.
func TestTitleUnstamped(t *testing.T) {
	src := ":: StoryTitle\nALICE at the Gate 240101\n\n:: Start\nHi.\n"
	if s := parse(t, src); s.Title != "ALICE at the Gate" {
		t.Errorf("title %q", s.Title)
	}
	if s, _ := ParseLayered(strings.NewReader(src), "x", strings.NewReader(":: StoryTitle\nBob's Gate 2401011\n")); s.Title != "Bob's Gate" {
		t.Errorf("a derived one's: %q", s.Title)
	}
	if s, _ := Parse(strings.NewReader(":: Start\nHi.\n"), "Alice 240101"); s.Title != "Alice" {
		t.Errorf("by its file's name: %q", s.Title)
	}
}

// speakersStory is a story whose speakers' tags are short: Alice's the
// start of her name, the professor's the word before his; red is a colour.
const speakersStory = `:: Start
<al>Hello? Is the prof in? It is Alice.</al>
<prof>Prof Bob here. Come in, Alice.</prof>
<red>Red alert</red>
[[Hall]]

:: Hall
<al>The hall is red and cold.</al>
<prof>Bob waves. Alice waves back.</prof>
<prof>Prof Bob sits down.</prof>
<al>Alice's tea, and Bob's.</al>
[[Shed]]

:: Shed
<prof>Bob opens the shed. Reds, and more Reds. Robes, Robes and robes.</prof>
<al>Alice looks in. Bob laughs.</al>
<al>Alice? Are you coming, Prof Bob asks.</al>
`

// TestSpeakerNames: a speaker's name is the name in the text starting
// with their tag, or else the one most often after a word that does; a
// capitalised word the text also writes in lower case, or its plural,
// is no name, and a title starting with the tag is passed over for the
// name after it.
func TestSpeakerNames(t *testing.T) {
	s := parse(t, speakersStory)
	tags, want := []string{"al", "AL", "prof", "red", "rob", "zed"}, []string{"Alice", "Alice", "Bob", "", "", ""}
	if got := s.SpeakerNames(tags); !slices.Equal(got, want) {
		t.Errorf("names %q, not %q", got, want)
	}
	// The tag's own word, never written in lower case, is a title, as it
	// is written before a name more often than not: the name after it is
	// the speaker's. A name that is a word the text writes in lower case
	// is none, nor is one written once.
	s = parse(t, strings.NewReplacer("Is the prof in?", "Is Prof Bob in?", "Robes, Robes and robes.", "I hope so. Hope and Hope.").Replace(speakersStory)+
		"\n:: Yard\n<dok>Doktor Dave hier.</dok>\n<dok>Doktor Dave geht.</dok>\n<dok>Dave und Doktor Carol.</dok>\n<ho>Hope waves.</ho>\n<wen>Wendy waves once.</wen>\n")
	tags, want = []string{"prof", "dok", "ho", "al", "wen"}, []string{"Bob", "Dave", "", "Alice", ""}
	if got := s.SpeakerNames(tags); !slices.Equal(got, want) {
		t.Errorf("with titles: %q, not %q", got, want)
	}
}

// TestSameNames: each name of a story is found in the same story in
// another language, by the lines it is in: a word, in whichever form is
// written most, or, in a script written with no spaces, the string, up
// to where its script changes, not what is always written after it, and
// in Chinese characters never a word, as nothing marks where one ends;
// the professor's lines without the word before his name.
func TestSameNames(t *testing.T) {
	en := parse(t, speakersStory)
	ru := parse(t, `:: Start
<al>Алло? Доктор здесь? Это Алиса.</al>
<prof>Доктор Боб здесь. Входи, Алиса.</prof>
<red>Красная тревога</red>
[[Hall]]

:: Hall
<al>Зал красный и холодный.</al>
<prof>Боб машет. Алиса машет в ответ.</prof>
<prof>Доктор Боб садится.</prof>
<al>Чай Алисы и Боба.</al>
[[Shed]]

:: Shed
<prof>Боб открывает сарай. Розы в порядке.</prof>
<al>Алиса заглядывает. Боб смеётся.</al>
<al>Алиса? Ты идёшь, спрашивает доктор Боб.</al>
`)
	if got := ru.SameNames(en, []string{"Alice", "Bob"}, []string{"", "prof"}); !slices.Equal(got, []string{"Алиса", "Боб"}) {
		t.Errorf("in Russian: %q", got)
	}
	en = parse(t, speakersStory+"\n:: Yard\nDave runs.\nDave sleeps.\nDave eats.\n")
	ja := parse(t, `:: Yard
デイブさんは走る。
デイブさんは寝る。
デイブさんは食べる。

:: Start
<al>もしもし？先生はいますか？アリスです。</al>
<prof>ボブ先生です。どうぞ、アリス。</prof>
<red>赤い警報</red>
[[Hall]]

:: Hall
<al>ホールは赤くて寒い。</al>
<prof>ボブが手を振る。アリスも振り返す。</prof>
<prof>ボブ先生が座る。</prof>
<al>アリスのお茶と、ボブの。</al>
[[Shed]]

:: Shed
<prof>ボブが小屋を開ける。赤いのは無事。</prof>
<al>アリスがのぞく。ボブが笑う。</al>
<al>アリス、来るの？とボブ先生が聞く。</al>
`)
	if got := ja.SameNames(en, []string{"Alice", "Bob", "Carol", "Dave"}, []string{"", "prof", "", ""}); !slices.Equal(got, []string{"アリス", "ボブ", "", "デイブ"}) {
		t.Errorf("in Japanese: %q", got)
	}
	cn := parse(t, ":: Yard\n戴夫队长！\n戴夫队长！\n戴夫在睡觉。\n")
	if got := cn.SameNames(en, []string{"Dave"}, []string{""}); !slices.Equal(got, []string{"戴夫"}) {
		t.Errorf("in Chinese: %q", got)
	}
}

// TestSameNamesLines: a name found after its tag's word is matched
// without the lines that word is in, where the other language writes the
// word alone for both; a name written in only a third of its lines is
// still found; and of a name's forms the one written most as a word is
// taken over a shorter string that matches its lines better.
func TestSameNamesLines(t *testing.T) {
	en := parse(t, `:: Start
Sir Dave is here.
Sir Dave waves.
Sir Dave sits.
Dave runs.
Dave sleeps.
Dave eats.
He nods.
He laughs.

:: Yard
Carol digs.
Carol hums softly.
Carol plants seeds.
Carol whistles.
Carol rests.
Alice sings.
Alice dances.
Alice reads.
Alice writes.
Alice paints.
Alice swims.
Alice cooks.
Alice knits.
`)
	ja := parse(t, `:: Start
サーがここにいる。
サーが手を振る。
サーが座る。
デイブは走る。
デイブが寝る。
デイブも食べる。
デイブがうなずく。
デイブが笑う。

:: Yard
キャロルが掘る。
そっと口ずさむ。
キャロルは種をまく。
口笛を吹く。
休む。
アリスが歌う。
アリスが踊る。
アリスが読む。
アリスが書く。
アリスが描く。
アリスが泳ぐ。
アリスが料理する。
アリスが編む。
`)
	if got := ja.SameNames(en, []string{"Dave", "Carol"}, []string{"sir", ""}); !slices.Equal(got, []string{"デイブ", "キャロル"}) {
		t.Errorf("in Japanese: %q", got)
	}
	ru := parse(t, `:: Yard
Кэрол копает.
Кэрол тихо напевает.
Кэрол сажает семена.
Кэрол свистит.
Кэрол отдыхает.
Алиса поёт.
Алиса танцует.
Алиса читает.
Алиса пишет.
Алиса рисует.
Алиса плавает.
Песня Алисы.
Подарок Алисе.
`)
	if got := ru.SameNames(en, []string{"Alice"}, []string{""}); !slices.Equal(got, []string{"Алиса"}) {
		t.Errorf("in Russian: %q", got)
	}
}

// TestLinesShared: a story's Lines, worked out once and asked again and
// again, by several stories in other languages, give the same names as
// the stories do each time, as do the Lines of a passage whose lines
// don't match one for one, its words, with typographic apostrophes,
// taken from the passage line by line. A Lines doesn't follow a change
// made to its story after it.
func TestLinesShared(t *testing.T) {
	en := parse(t, speakersStory+"\n:: Yard\nDave’s cap.\nDave runs.\nDave sleeps.\nDave eats.\n")
	de := parse(t, ":: Yard\nDaves Mütze.\nDave rennt, Dave schläft und Dave isst.\n\n:: Start\n<al>Hallo? Ist der Doktor da? Hier ist Alicia.</al>\n<prof>Doktor Bernd hier.</prof>\n")
	ru := parse(t, ":: Yard\nКепка Дэйва.\nДэйв бежит.\nДэйв спит.\nДэйв ест.\n\n:: Start\n<al>Алло? Это Алиса.</al>\n")
	lines := en.Lines()
	tags := []string{"al", "prof", "zed"}
	for _, got := range [][]string{lines.SpeakerNames(tags), lines.SpeakerNames(tags), en.SpeakerNames(tags)} {
		if want := []string{"Alice", "Bob", ""}; !slices.Equal(got, want) {
			t.Errorf("speaker names %q, not %q", got, want)
		}
	}
	names, without := []string{"Alice", "Bob", "Dave"}, []string{"", "prof", ""}
	want := map[*Story][]string{de: {"Alicia", "", "schläft"}, ru: {"Алиса", "", "Дэйв"}, en: {"Alice", "Bob", "Dave"}}
	for range 2 {
		for _, s := range []*Story{de, ru, en} {
			for _, got := range [][]string{s.Lines().SameNames(lines, names, without), s.SameNames(en, names, without)} {
				if !slices.Equal(got, want[s]) {
					t.Errorf("same names %q, not %q", got, want[s])
				}
			}
		}
	}
	en.Passages["Yard"].Body = "Carol digs.\n"
	if got := lines.SpeakerNames([]string{"dav"}); !slices.Equal(got, []string{"Dave"}) {
		t.Errorf("after a change to the story: %q", got)
	}
}
