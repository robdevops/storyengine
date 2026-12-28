package main

import (
	"encoding/json"
	"slices"
	"testing"
)

// styledChat is a chat story with styled text in all the places it can be.
const styledChat = `:: StoryTitle
Styles

:: Start
[chat Alice]
Alice: **Run** *now*, _Bob_, ~~wait~~ <b>one</b> <i>two</i> <s>three</s> 2*3*4 a_b_c
[the **door** is shut]
[[**Go** in^I *do*|In]]
[[Stay_put|In]]

:: In
[ending Done: The **end**.]
`

// A chat story's styles are Markdown's, in the lines both players post
// and with no marks on a button.
func TestChatStylesSame(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"styles.twee": styledChat})
	if n := sameChats(t, dir, 3); n < 12 {
		t.Errorf("only %d rows", n)
	}
	var got struct{ Plays map[string][]string }
	webChat(t, webChatPlay, &got, dir, "1")
	rows := got.Plays["styles 1"]
	for _, want := range []string{
		"**Alice:** **Run** *now*, _Bob_, ~~wait~~ **one** _two_ ~~three~~ 2*3*4 a_b_c",
		"choose Go in^I *do*|Stay_put^Stay_put",
	} {
		if !slices.Contains(rows, want) {
			t.Errorf("no row %q in %q", want, rows)
		}
	}
}

// The web player's page shows them styled, and as plain words in the list
// of chats and on the buttons.
func TestWebChatStyled(t *testing.T) {
	var got []string
	js, err := json.Marshal(styledChat)
	if err != nil {
		t.Fatal(err)
	}
	webPage(t, "", `
await story(`+string(js)+`);
CHATLOOK.jump("Alice"); await sleep(500);
const html = (q) => [...document.querySelectorAll(q)].map((e) => e.innerHTML.replace(/<time>.*?<\/time>|<em .*?<\/em>/g, "").replace(/(<\/?)i>/g, "$1em>"));
const out = [...html("#csMsgs .km"), ...html("#csMsgs .ksys span"), ...html("#csTray .kopt span"), CHATLOOK.brief({ k: "say", text: "**a** <b>" })];
CSM.answer(0); await sleep(3000);
return [...out, html("#csMsgs .me .km").pop(), html("#csTray .khint")[0]];`, &got)
	want := []string{
		"<b>Run</b> <em>now</em>, <em>Bob</em>, <s>wait</s> <b>one</b> <em>two</em> <s>three</s> 2*3*4 a_b_c", "the <b>door</b> is shut",
		"Go in", "Stay_put", "a <b>", "I <em>do</em>", "The <b>end</b>.",
	}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}
