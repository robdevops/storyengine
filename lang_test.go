package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// The variants of the language tests' story, by id: one title, a line in
// each language.
var taleVariants = map[string]string{
	"tale_en": "Hello from Alice.",
	"tale_de": "Hallo von Alice.",
	"tale.fr": "Bonjour de la part d'Alice.",
}

// writeTales writes the variants ids of the tests' story in the rig's
// stories, and restarts it.
func (r *rig) writeTales(ids ...string) {
	r.t.Helper()
	for _, id := range ids {
		line := taleVariants[id]
		if line == "" {
			line = "Bob waves."
		}
		writeStory(r.t, filepath.Join(r.dir, "stories"), id, ":: StoryTitle\nAlice and Bob\n\n:: Start\n"+line+"\n")
	}
	r.restart(nil)
}

// chatState is a copy of chat id's state.
func (r *rig) chatState(id string) chat {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	c := r.s.chats[id]
	if c == nil {
		return chat{}
	}
	out := *c
	if c.Play != nil {
		p := *c.Play
		out.Play = &p
	}
	return out
}

// listPost is /story's list in chat, with buttons: the post op it queues,
// after an answer with no text.
func (r *rig) listPost(chat, user string) outboxOp {
	r.t.Helper()
	r.ops()
	if res := r.story("", chat, user, true); words(res) != "" || res.Meta != nil && res.Meta.Buttons != nil {
		r.t.Fatalf("the answer %+v", res)
	}
	ops := r.ops()
	if len(ops) != 1 || ops[0].Op != "post" || ops[0].Text != listText || ops[0].OnPress != pressTool {
		r.t.Fatalf("the list %+v", ops)
	}
	if why := checkButtons(ops[0].Buttons); why != "" {
		r.t.Fatalf("buttons: %s", why)
	}
	return ops[0]
}

// buttonsOp is the one op queued since the last read, a buttons op on
// post.
func (r *rig) buttonsOp(post string) outboxOp {
	r.t.Helper()
	ops := r.ops()
	if len(ops) != 1 || ops[0].Op != "buttons" || ops[0].Post != post || checkButtons(ops[0].Buttons) != "" {
		r.t.Fatalf("not a buttons op on %s: %+v", post, ops)
	}
	return ops[0]
}

func TestLangOf(t *testing.T) {
	for id, want := range map[string]string{
		"tale_en": "en", "tale.de": "de", "tale_DE": "de", "tale_cn": "zh", "tale.zh": "zh",
		"tale": "", "tale_xx": "", "my_story": "", "tale_en.x": "",
	} {
		got, ok := langOf(id)
		if got != want || ok != (want != "") {
			t.Errorf("%s: %q %v, want %q", id, got, ok, want)
		}
	}
	if langLabel("de") != "🇩🇪 Deutsch" || langFlag("en") != "🇬🇧" || langLabel("cn") != "🇨🇳 中文" {
		t.Errorf("labels %q %q", langLabel("de"), langFlag("en"))
	}
	for id, want := range map[string]bool{"tale.de": true, "a.b.c": true, ".tale": false, "tale.": false, "a..b": false, "tale_de": true} {
		if validStoryID(id) != want {
			t.Errorf("validStoryID(%q) is %v", id, !want)
		}
	}
}

// TestLangList: stories with one title in several languages are one
// button, beside it a flag that opens the language menu in place; a
// language picked shows the list again with its flag, is kept over a
// restart and starts that variant.
func TestLangList(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_en", "tale_de", "tale.fr")
	list := r.listPost(aliceDM, alice)
	want := [][]addon.Button{
		{{Label: "Alice and Bob", Data: "g:tale.fr"}, {Label: "🇬🇧", Data: "lf.1.tale.fr"}},
		{{Label: "Test Run", Data: "s:test"}},
	}
	if !reflect.DeepEqual(list.Buttons, want) {
		t.Fatalf("list %+v", list.Buttons)
	}
	if st := r.chatState(aliceDM); st.ListPost != list.ID || st.Lists != 1 {
		t.Fatalf("state %+v", st)
	}

	if got := r.press("lf.1.tale.fr", aliceDM, alice); got != "" {
		t.Fatalf("flag press %q", got)
	}
	menu := r.buttonsOp(list.ID)
	want = [][]addon.Button{
		{{Label: "🇫🇷 Français", Data: "ll.1.fr"}},
		{{Label: "🇩🇪 Deutsch", Data: "ll.1.de"}},
		{{Label: "🇬🇧 English", Data: "ll.1.en", Highlight: true}},
	}
	if menu.Text != "🌐 Pick a language for Alice and Bob:" || !reflect.DeepEqual(menu.Buttons, want) {
		t.Fatalf("menu %+v", menu)
	}

	if got := r.press("ll.1.de", aliceDM, alice); got != "" {
		t.Fatalf("language press %q", got)
	}
	back := r.buttonsOp(list.ID)
	if back.Text != listText || back.Buttons[0][1] != (addon.Button{Label: "🇩🇪", Data: "lf.1.tale.fr"}) || back.Buttons[1][0].Data != "s:test" {
		t.Fatalf("collapsed %+v", back)
	}
	if strings.Contains(r.logs.String(), "Deutsch") || !strings.Contains(r.logs.String(), "chat language set") {
		t.Errorf("log:\n%s", r.logs.String())
	}

	r.restart(nil)
	if st := r.chatState(aliceDM); st.Lang != "de" || st.ListPost != list.ID {
		t.Fatalf("after a restart %+v", st)
	}
	r.press("lf.1.tale.fr", aliceDM, alice)
	if menu := r.buttonsOp(list.ID); !menu.Buttons[1][0].Highlight || menu.Buttons[2][0].Highlight {
		t.Errorf("menu after a restart %+v", menu.Buttons)
	}
	if got := r.press("g:tale.fr", aliceDM, alice); got != "" {
		t.Fatalf("title press %q", got)
	}
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "tale_de" {
		t.Fatalf("started %+v", p)
	}
	r.clock.advance(time.Minute)
	if posts := r.posts(); !slices.Contains(posts, taleVariants["tale_de"]) {
		t.Errorf("posts %q", posts)
	}
}

// TestLangOutOfDate: only the latest list's flag and languages work; an
// older list's titles still start their stories.
func TestLangOutOfDate(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_en", "tale_de")
	if got := r.press("lf.1.tale_de", aliceDM, alice); got != "That button is out of date." {
		t.Errorf("before any list %q", got)
	}
	r.listPost(aliceDM, alice)
	second := r.listPost(aliceDM, alice)
	if second.Buttons[0][1].Data != "lf.2.tale_de" {
		t.Fatalf("second list %+v", second.Buttons)
	}
	for _, data := range []string{"lf.1.tale_de", "ll.1.de", "ll.2.ja", "ll.2.xx", "lf.2.test", "lf.x"} {
		if got := r.press(data, aliceDM, alice); got != "That button is out of date." {
			t.Errorf("%s: %q", data, got)
		}
	}
	if ops := r.ops(); len(ops) != 0 {
		t.Errorf("ops %+v", ops)
	}
	if got := r.press("g:tale_de", aliceDM, alice); got != "" {
		t.Fatalf("an older list's title %q", got)
	}
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "tale_en" {
		t.Errorf("started %+v", p)
	}
}

// TestLangDefault: with no language set, English; with no English, the
// first id.
func TestLangDefault(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_de", "tale.fr")
	list := r.listPost(aliceDM, alice)
	if list.Buttons[0][1].Label != "🇫🇷" {
		t.Fatalf("list %+v", list.Buttons)
	}
	r.press("g:tale.fr", aliceDM, alice)
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "tale.fr" {
		t.Errorf("started %+v", p)
	}
}

// TestLangAlone: a story with the shared title but no language, or one
// already taken, is a button of its own, labelled with its id; with no
// group, the list is a plain answer.
func TestLangAlone(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_en", "tale.de", "tale_de", "tale")
	list := r.listPost(aliceDM, alice)
	want := [][]addon.Button{
		{{Label: "Alice and Bob (tale)", Data: "s:tale"}},
		{{Label: "Alice and Bob", Data: "g:tale.de"}, {Label: "🇬🇧", Data: "lf.1.tale.de"}},
		{{Label: "Alice and Bob (tale_de)", Data: "s:tale_de"}},
		{{Label: "Test Run", Data: "s:test"}},
	}
	if !reflect.DeepEqual(list.Buttons, want) {
		t.Fatalf("list %+v", list.Buttons)
	}

	r = newRig(t, nil)
	r.writeTales("tale", "tale2")
	res := r.story("", aliceDM, alice, true)
	if words(res) != listText || res.Meta == nil || len(res.Meta.Buttons) != 3 ||
		res.Meta.Buttons[0][0].Label != "Alice and Bob (tale)" || res.Meta.Buttons[1][0].Label != "Alice and Bob (tale2)" {
		t.Fatalf("two with no language %+v", res)
	}
	if ops := r.ops(); len(ops) != 0 {
		t.Errorf("ops %+v", ops)
	}
	if got := labelWithID(strings.Repeat("Alice ", 10), "tale_de"); !strings.HasSuffix(got, "… (tale_de)") || len([]rune(got)) > 32 {
		t.Errorf("long label %q", got)
	}
}

// TestLangSignal: with no buttons, a line for each story, a story in
// several languages with its codes, and how to start one; [language]
// only with such a story.
func TestLangSignal(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_en", "tale_de", "tale.fr")
	want := "📚 Stories:\nAlice and Bob\nTest Run\n\nTo start, type:\n/story name"
	if got := words(r.story("", aliceDM, alice, false)); got != want {
		t.Errorf("list %q", got)
	}

	r = newRig(t, nil)
	r.writeTales("tale_en", "tale")
	want = "📚 Stories:\nAlice and Bob (tale)\nAlice and Bob (tale_en)\nTest Run\n\nTo start, type:\n/story name"
	if got := words(r.story("", aliceDM, alice, false)); got != want {
		t.Errorf("no group %q", got)
	}
	if got := words(r.story("alice AND bob (TALE_EN)", aliceDM, alice, false)); got != "Starting 📖 Alice and Bob\nSend /story stop to stop playing." || r.chatState(aliceDM).Play.Story != "tale_en" {
		t.Errorf("by list name %q", got)
	}
	if got := words(r.story(`"Alice and Bob"`, bobChat, bob, false)); got != "2 stories have that title: /story tale · /story tale_en" {
		t.Errorf("two with a title %q", got)
	}
}

// TestLangTitle: /story starts a story by its title, quoted or not, in
// any case and spacing; a language code after it starts that variant and
// sets the chat's language; else the chat's language, or, without
// buttons, a question which.
func TestLangTitle(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_en", "tale_de", "tale.fr")
	started := func(chat, want string) {
		t.Helper()
		if p := r.chatState(chat).Play; p == nil || p.Story != want {
			t.Fatalf("started %+v, want %s", p, want)
		}
	}
	if got := words(r.story("alice  and BOB", aliceDM, alice, false)); got != "Which language for Alice and Bob? Reply with a code (de, en, fr), for example en." {
		t.Errorf("no language asked %q", got)
	}
	if p := r.chatState(aliceDM).Play; p != nil {
		t.Fatalf("started %+v before a language", p)
	}
	if got := words(r.story("alice  and BOB en", aliceDM, alice, false)); got != "Starting 📖 Alice and Bob\nSend /story stop to stop playing." {
		t.Errorf("unquoted %q", got)
	}
	started(aliceDM, "tale_en")
	if got := words(r.story(`"alice and bob"`, aliceDM, alice, false)); got != "Resuming 📖 Alice and Bob" {
		t.Errorf("the one on %q", got)
	}

	list := r.listPost(bobChat, bob)
	if got := words(r.story(`"Alice and Bob" DE`, bobChat, bob, true)); got != "Starting 📖 Alice and Bob\nSend /story stop to stop playing." {
		t.Errorf("in German %q", got)
	}
	started(bobChat, "tale_de")
	if st := r.chatState(bobChat); st.Lang != "de" {
		t.Errorf("language %q", st.Lang)
	}
	var flag outboxOp
	for _, op := range r.ops() {
		if op.Op == "buttons" {
			flag = op
		}
	}
	if flag.Post != list.ID || flag.Buttons[0][1].Label != "🇩🇪" {
		t.Errorf("flag %+v", flag)
	}
	if !strings.Contains(r.logs.String(), "chat language set") || strings.Contains(r.logs.String(), "Alice") {
		t.Errorf("log:\n%s", r.logs.String())
	}
	r.story("stop", bobChat, bob, false)
	r.story("Alice and Bob", bobChat, bob, false)
	started(bobChat, "tale_de")

	for _, arg := range []string{"“Alice and Bob” fr", "„Alice and Bob“ fr", "«Alice and Bob» fr", "‘Alice and Bob’ fr"} {
		r.story("stop", bobChat, bob, false)
		if got := words(r.story(arg, bobChat, bob, false)); got != "Starting 📖 Alice and Bob\nSend /story stop to stop playing." {
			t.Errorf("%s: %q", arg, got)
		}
		started(bobChat, "tale.fr")
	}

	for arg, want := range map[string]string{
		`"Alice and Bob" ja`: "Alice and Bob is in: de, en, fr.",
		"Test Run de":        "Test Run is in one language only.",
	} {
		if got := words(r.story(arg, aliceDM, alice, false)); got != want {
			t.Errorf("%s: %q", arg, got)
		}
	}
	started(aliceDM, "tale_en")
	for arg, want := range map[string]string{
		`"Alice and Bob" xx`: "There's no story called \"Alice and Bob\" xx.",
		`"Alice and Bob de"`: "There's no story called Alice and Bob de.",
		"language de":        "There's no story called language de.",
		"tale_xx":            "There's no story called tale_xx.",
		"\"\"":               "There's no story called .",
	} {
		if got := words(r.story(arg, aliceDM, alice, true)); got != want {
			t.Errorf("%s: %q", arg, got)
		}
	}
	if got := words(r.story("language de", bobChat, bob, false)); !strings.HasPrefix(got, "There's no story called language de. 📚 Stories:\n") {
		t.Errorf("the list after %q", got)
	}

	r.story("TALE.FR", aliceDM, alice, false)
	started(aliceDM, "tale.fr")
	r.story(`"tale_de"`, aliceDM, alice, false)
	started(aliceDM, "tale_de")
	if st := r.chatState(aliceDM); st.Lang != "en" {
		t.Errorf("by id, language %q", st.Lang)
	}
}

// TestLangEdges: a language's own code wins over its alias; 8 languages
// pack into rows; with no English, the list shows the codes there are;
// a story ending in a code with no other in its language is alone.
func TestLangEdges(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_cn", "tale_en", "tale_zh")
	list := r.listPost(aliceDM, alice)
	want := [][]addon.Button{
		{{Label: "Alice and Bob (tale_cn)", Data: "s:tale_cn"}},
		{{Label: "Alice and Bob", Data: "g:tale_en"}, {Label: "🇬🇧", Data: "lf.1.tale_en"}},
		{{Label: "Test Run", Data: "s:test"}},
	}
	if !reflect.DeepEqual(list.Buttons, want) {
		t.Fatalf("zh and cn %+v", list.Buttons)
	}
	r.story("Alice and Bob cn", aliceDM, alice, true)
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "tale_zh" {
		t.Errorf("by title %+v", p)
	}
	r.story("stop", aliceDM, alice, true)
	r.ops()
	r.press("g:tale_en", aliceDM, alice)
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "tale_zh" {
		t.Errorf("started %+v", p)
	}

	r = newRig(t, nil)
	codes := []string{"en", "de", "fr", "es", "it", "pt", "nl", "pl"}
	var ids []string
	for _, c := range codes {
		ids = append(ids, "tale_"+c)
	}
	r.writeTales(ids...)
	list = r.listPost(aliceDM, alice)
	r.press(list.Buttons[0][1].Data, aliceDM, alice)
	menu := r.buttonsOp(list.ID)
	n := 0
	for _, row := range menu.Buttons {
		n += len(row)
	}
	if len(menu.Buttons) != 4 || n != 8 {
		t.Errorf("menu %+v", menu.Buttons)
	}

	r = newRig(t, nil)
	r.writeTales("tale_de", "tale.fr")
	if got := words(r.story("", aliceDM, alice, false)); !strings.Contains(got, "\nAlice and Bob\n") {
		t.Errorf("no English %q", got)
	}

	r = newRig(t, nil)
	r.writeTales("tale_en", "tale")
	res := r.story("", aliceDM, alice, true)
	if res.Meta == nil || res.Meta.Buttons[0][0].Label != "Alice and Bob (tale)" || res.Meta.Buttons[1][0].Label != "Alice and Bob (tale_en)" {
		t.Fatalf("one in a language %+v", res)
	}
	if ops := r.ops(); len(ops) != 0 {
		t.Errorf("ops %+v", ops)
	}
}

// TestLangTitleCode: a title ending in a word that is a code is matched
// whole, unless the code is outside quotes; a word after the quotes that
// is no code is part of the name; a title names the variant on, not the
// chat language's.
func TestLangTitleCode(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "bobde", ":: StoryTitle\nAlice and Bob de\n\n:: Start\nBob waves.\n")
	writeStory(t, filepath.Join(r.dir, "stories"), "two", ":: StoryTitle\n\"Alice\" Two\n\n:: Start\nBob waves.\n")
	r.writeTales("tale_en", "tale_de")
	for arg, want := range map[string]string{
		"Alice and Bob de":   "bobde",
		`"Alice and Bob de"`: "bobde",
		`"Alice and Bob" de`: "tale_de",
		"“Alice and Bob” de": "tale_de",
		`"Alice" two`:        "two",
	} {
		r.story("stop", bobChat, bob, false)
		if got := words(r.story(arg, bobChat, bob, false)); !strings.HasPrefix(got, "Starting 📖 ") {
			t.Errorf("%s: %q", arg, got)
		}
		if p := r.chatState(bobChat).Play; p == nil || p.Story != want {
			t.Errorf("%s: %+v, want %s", arg, p, want)
		}
	}

	r.story("stop", aliceDM, alice, false)
	r.story("tale_de", aliceDM, alice, false)
	if got := words(r.story("alice and bob", aliceDM, alice, false)); got != "Resuming 📖 Alice and Bob" {
		t.Errorf("the variant on %q", got)
	}
	if got := words(r.story(`"Alice and Bob" en`, aliceDM, alice, false)); got != "Starting 📖 Alice and Bob\nSend /story stop to stop playing." || r.chatState(aliceDM).Play.Story != "tale_en" {
		t.Errorf("another variant %q", got)
	}
}

// TestLangOfOne: a story in one language is listed as any other game,
// with its flag, which opens a menu of that language alone.
func TestLangOfOne(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_en")
	list := r.listPost(aliceDM, alice)
	want := [][]addon.Button{
		{{Label: "Alice and Bob", Data: "g:tale_en"}, {Label: "🇬🇧", Data: "lf.1.tale_en"}},
		{{Label: "Test Run", Data: "s:test"}},
	}
	if !reflect.DeepEqual(list.Buttons, want) {
		t.Fatalf("list %+v", list.Buttons)
	}
}

func TestLanguageReply(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_de", "tale_en")
	prompt := r.story("Alice and Bob", aliceDM, alice, false)
	if prompt.Meta == nil || prompt.Meta.Watch == nil || !strings.Contains(words(prompt), "example en") {
		t.Fatalf("prompt: %+v", prompt)
	}
	r.reply("xx", aliceDM, alice)
	if !slices.Contains(r.posts(), words(prompt)) || r.chatState(aliceDM).Play != nil {
		t.Fatal("invalid code should ask again")
	}
	res := r.reply(" EN ", aliceDM, alice)
	ch := r.chatState(aliceDM)
	if ch.Play == nil || ch.Play.Story != "tale_en" || ch.Lang != "en" || res.Meta == nil || res.Meta.Watch == nil || res.Meta.Watch.ID != ch.Play.watchName() {
		t.Fatalf("language reply: %+v, %+v", ch, res)
	}
	if !slices.Contains(r.posts(), "Starting 📖 Alice and Bob\nSend /story stop to stop playing.") {
		t.Fatal("missing start notice")
	}
	r.story("Alice and Bob", bobChat, bob, false)
	r.story("end", bobChat, bob, false)
	r.reply("en", bobChat, bob)
	if r.chatState(bobChat).Play != nil {
		t.Fatal("cancelled prompt started a story")
	}
}

// TestLangQuestionLeavesStoryReplies: while the language question waits
// and a story is on, a reply that is no language code answers the
// story's open choice; a code still answers the question.
func TestLangQuestionLeavesStoryReplies(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "walk", ":: Start\nWhere to?\n<<choice [[Park|Park]]>>\n<<choice [[Beach|Beach]]>>\n:: Park\nAlice reaches the park.\n:: Beach\nAlice reaches the beach.\n")
	r.writeTales("tale_en", "tale_de")
	r.story("walk", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.ops()
	if got := words(r.story("Alice and Bob", aliceDM, alice, false)); !strings.HasPrefix(got, "Which language") {
		t.Fatalf("no language asked %q", got)
	}
	r.c.tool(replyTool, map[string]string{"text": "b"}, from(aliceDM, alice, r.clock.Now()))
	r.clock.advance(time.Minute)
	if posts := r.posts(); !slices.Contains(posts, "Alice reaches the beach.") {
		t.Fatalf("the story's choice wasn't answered: %q", posts)
	}
	r.c.tool(replyTool, map[string]string{"text": "de"}, from(aliceDM, alice, r.clock.Now()))
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "tale_de" {
		t.Fatalf("the language answer didn't start the story: %+v", p)
	}
}

// Every language a story can be in has words for a chat story's busy line.
func TestChatBusyLangs(t *testing.T) {
	for _, l := range langs {
		dir := t.TempDir()
		path := filepath.Join(dir, "walk_"+l.code+".twee")
		os.WriteFile(path, []byte(":: StorySettings\nformat: chat\n\n:: Start\n[chat Alice]\nAlice: 1\n"+"[delay 45s]\n[ending 2]\n"), 0o600)
		vs, _ := fileVariants(path)
		st, err := readOwn(vs[0])
		if err != nil {
			t.Fatal(err)
		}
		turn, err := st.Engine.Step(nil, story.EngineStart, nil)
		if err != nil || len(turn.Lines) != 2 || !strings.Contains(turn.Lines[1], "Alice") || (l.code != "en") != (turn.Lines[1] != "[Alice is busy]") {
			t.Errorf("%s: %q, %v", l.code, turn.Lines, err)
		}
	}
}
