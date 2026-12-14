package main

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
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
	if menu.Text != menuText || !reflect.DeepEqual(menu.Buttons, want) {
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

// TestLangSignal: with no buttons, a line for the group with each
// variant's command, and the chat's language; /story language sets it,
// updating the latest list's flag, and a story on keeps its own.
func TestLangSignal(t *testing.T) {
	r := newRig(t, nil)
	r.writeTales("tale_en", "tale_de", "tale.fr")
	got := words(r.story("", aliceDM, alice, false))
	for _, want := range []string{
		"\n/story tale.fr · /story tale_de · /story tale_en · Alice and Bob\n/story test · Test Run\n",
		"\nLanguage: 🇬🇧 English · /story language de, en, fr",
	} {
		if !strings.Contains(got+"\n", want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	for _, code := range []string{"", "xx", "ja"} {
		if got := words(r.story("language "+code, aliceDM, alice, false)); got != "Language: 🇬🇧 English · /story language de, en, fr" {
			t.Errorf("language %q: %q", code, got)
		}
	}
	list := r.listPost(group, bob)
	if got := words(r.story("language DE", group, bob, true)); got != "Language: 🇩🇪 Deutsch. Stories start in it from now on." {
		t.Errorf("set: %q", got)
	}
	if b := r.buttonsOp(list.ID); b.Text != listText || b.Buttons[0][1].Label != "🇩🇪" {
		t.Errorf("flag %+v", b)
	}

	r.story("tale_en", aliceDM, alice, false)
	r.story("language de", aliceDM, alice, false)
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "tale_en" {
		t.Errorf("the story on %+v", p)
	}
	if got := words(r.story("", aliceDM, alice, false)); got != "Resuming 📖 Alice and Bob" {
		t.Errorf("resume %q", got)
	}
	r.story("stop", aliceDM, alice, false)
	if got := words(r.story("", aliceDM, alice, false)); !strings.Contains(got, "Language: 🇩🇪 Deutsch ·") {
		t.Errorf("list %q", got)
	}
	r.story("tale.fr", aliceDM, alice, false)
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "tale.fr" {
		t.Errorf("by id %+v", p)
	}
	if got := words(r.story("tale_xx", aliceDM, alice, true)); got != "There's no story called tale_xx." {
		t.Errorf("no such story %q", got)
	}

	r = newRig(t, nil)
	if got := words(r.story("language de", aliceDM, alice, false)); got != "No story is in more than one language." {
		t.Errorf("no groups %q", got)
	}
}

// TestLangEdges: a language's own code wins over its alias; 8 languages
// pack into rows; with no English, the line shows the language started;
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
	r.story("language cn", aliceDM, alice, true)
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
	if got := words(r.story("", aliceDM, alice, false)); !strings.HasSuffix(got, "\nLanguage: 🇫🇷 Français · /story language de, fr") {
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
