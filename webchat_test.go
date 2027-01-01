package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/story"
)

// webChat runs script in Node with the web player's own code for chat
// stories before it, and gives what it prints, as JSON, to out. The test
// is skipped where there is no Node.
func webChat(t *testing.T, script string, out any, args ...string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	part := func(from, to string) string {
		_, code, ok := strings.Cut(page, from)
		code, _, ok2 := strings.Cut(code, to)
		if !ok || !ok2 {
			t.Fatalf("the player's code for chat stories isn't where it was: %q to %q", from, to)
		}
		return from + code
	}
	code := part("const stripBom", "\n") + "\n" + part("\nconst TWEE_SPECIAL", "\n/* ====") +
		part("\nconst SHA_K", "\n// The story's directives") + part("\nconst INKPLAY = (() =>", "\n/* ---------- chat stories: the look")
	file := filepath.Join(t.TempDir(), "run.js")
	if err := os.WriteFile(file, []byte(code+"\n"+script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, append([]string{file}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if b, err = cmd.Output(); err != nil {
		t.Fatalf("node: %v\n%s", err, stderr.String())
	}
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatalf("%v in %.300q", err, b)
	}
}

// webChatPlay is the web player's play of each story of a folder in each
// language, as chatRows gives storyengine's.
const webChatPlay = `
const fs = require("fs"), path = require("path"), [dir, seeds] = process.argv.slice(2);
const line = (S, st, e, said) => {
  if (e.k === "open" || e.k === "music" || e.k === "sound" || (e.k === "profile" && !e.said)) return null;
  if (e.k === "profile") return "[" + e.said + "]";
  if (["joined", "left", "status"].includes(e.k)) return "[" + e.text + "]";
  if (e.k === "last") return e.text;
  let t = (e.k === "location" ? "📍 " : "") + e.text;
  if (e.who && !e.me) {
    t = ("**" + e.who + ":** " + t).trim();
    if (st.groups[e.chat] && S.chats.length > 1) t = "[" + e.chat + "] " + t;
  }
  return t + (e.me ? " (me)" : "") + (e.file ? " <" + e.k + " " + e.file + ">" : "");
};
const { stories, notes } = CHATS.stories(fs.readdirSync(dir).sort().filter((n) => /\.(twee|json)$/.test(n)).map((name) => ({ name, text: fs.readFileSync(path.join(dir, name), "utf8") })));
const out = {};
for (const s of stories) for (const v of s.langs) for (let seed = 1; seed <= +seeds; seed++) {
  const rows = [];
  let S;
  try { S = v.make(); } catch (e) { out[s.id + (v.code ? "_" + v.code : "") + " " + seed] = ["" + e]; continue; }
  rows.push("reminders " + S.reminders.map((n) => n / 1000).join() + " music " + S.music);
  let r = seed, st = S.start(0), t = S.play(st, {}), back = false;
  for (let n = 0; n < 300; n++) {
    for (const e of t.events) { const l = line(S, st, e); if (l !== null) rows.push(l); }
    for (const c of t.choices || []) if (c.pic) rows.push(c.label + " <picture " + c.pic.file + ">"); // (the player shows it as the choice)
    if (t.mark) rows.push("mark " + t.mark.label);
    if (t.choices || t.input) rows.push("reminder " + S.waiting(st));
    if (t.end !== null) { rows.push(t.broken ? "ran out" : "end " + t.end); break; }
    let step = { g: 1 };
    if (t.wait) rows.push("wait " + t.wait);
    else if (t.input) { rows.push("ask " + t.input.name + " " + t.input.text); step = { a: ["Bob", "12", "x [y]"][seed % 3] }; }
    else if (t.choices) {
      r = Number((BigInt(r) * 1103515245n + 12345n) % 2147483648n);
      const i = Math.floor(r / 256) % t.choices.length;
      rows.push("choose " + t.choices.map((c) => c.label + "^" + c.reply).join("|")); step = { c: i };
    } else rows.push("checkpoint");
    // a play saved and read again goes on the same
    const x = S.replay(0, st.start, JSON.parse(JSON.stringify(st.path)), true);
    if (!x.exact || JSON.stringify([x.t.events, x.t.choices, x.t.input]) !== JSON.stringify([t.events, t.choices, t.input])) rows.push("a saved play isn't the same");
    if (n % 2) st = x.st;
    if (t.mark && seed % 4 === 0 && !back) { // gone back to
      back = true; rows.push("again"); st = S.replay(0, st.start, t.mark.path, true).st; step = { k: 1 };
    }
    t = S.play(st, step);
  }
  out[s.id + (v.code ? "_" + v.code : "") + " " + seed] = rows;
}
console.log(JSON.stringify({ plays: out, notes, chats: stories.map((s) => { const S = s.langs[0].make(); return [s.id, S.title, S.chats.join(), S.cast.join(), S.ends.join(), S.labels.join()].join(" / "); }) }));
`

// typedChat is a story of typed answers, numbers and not.
const typedChat = `:: StoryInit
<<set $age = 10>><<set $word = "9">><<set $kept = 5>><<set $five = "5">>

:: Start
[chat Alice]
[ask age How old, Bob?]
[ask word How old, in words?]
[ask late How late?]
Alice: <<print $age + 1>>, <<print $word + 1>>, <<print $late + 1>>.
Alice: <<if $age gt 9>>over<<else>>under<<endif>> <<if $word gt 9>>over<<else>>under<<endif>> <<if $word is 12>>twelve<<endif>> <<if "12" is $age>>dozen<<endif>>
Alice: <<if $five lt 10>>1<<endif>><<if $five lte 5>>2<<endif>><<if $five gte "10">>3<<endif>><<if $five gt "10">>4<<endif>><<if $five isnot 5>>5<<endif>><<if 10 gt $five>>6<<endif>>
Alice: <<if " 5.0 " is 5>>1<<endif>><<if "5.0" is $five>>2<<endif>><<if "" is 0>>3<<endif>><<if "x" gt 5>>4<<endif>><<if "0x10" is 16>>5<<endif>><<if "1e1" is 10>>6<<endif>><<if [5] is $five>>7<<endif>>
How many keys? <<textinput $kept "[[OK|Two]]">>

:: Two
Alice: <<print $kept + 1>>, <<if $kept gt 9>>many<<else>>few<<endif>>.
[ending Done]
`

// logicChat is a story that decides and counts in bracket lines, with
// nothing that says it is a chat but its first line.
const logicChat = `:: Start
[group Gate keepers: Alice, Bob]
[set key]
[set trust to 3]
[set trust + 1]
[set $trust * 2]
[set trust -= 0.5]
[set half = trust / 2]
[set mood to very happy]
[set mood2 is happy]
[set to 3]
[set colour = "sea green"]
[set hue to “sea green”]
[set twin to trust]
Alice: $key $trust $half $mood $colour $hue $twin <<print $trust + 1>>
[if key]
Alice: One
[end if]
  [if not key]  
Alice: No
[else if trust > 7 and trust is not 8]
Alice: Two $trust
[else]
Alice: No
[endif]
[if mood is very happy and key]
Alice: Three
[if trust is twin]
Alice: Four
[end if]
[if colour is hue]
Alice: Five
[end if]
[elseif key]
Alice: No
[end if]
[if (trust + 1) * 2 >= 16 or missing]
Alice: Six
[end if]
[if visited("Start") is 1]
Alice: Seven
[end if]
[if colour is “sea green” and mood isnot 'sad']
Alice: Eight
[end if]
[if key = true]
Alice: Nine
[end if]
[if trust != 3]
Alice: Ten <<if $key>>inline<<else>>never<<endif>> [if key] [else]
[end if]
[if missing is no]
Alice: No
[end if]
[ask pet Which pet?]
[if pet is one]
Alice: $pet, a number in words
[else]
Alice: $pet, then
[end if]
[else maybe]
[end if so]
[set]
[if]
[[Go on|Two]]
[if key]
[[With the key|Two]]
[else]
[[Never|Two]]
[end if]

:: Two
[set trust + 1]
Bob: $trust
[if trust > 8]
[ending Trusted]
[else]
[ending Still shut]
[end if]
`

// filesChat is a story of pictures and voice messages with words, and of
// Twee's own <<img>> and <<audio>>, which a chat story leaves out.
const filesChat = `:: StorySettings
never ask: $skipped

:: Start
[group Gate: Alice, Bob]
<<set $n = "Bob">><<set $seen = 1>>
Bob: [voice steps.mp3: I can hear <b>steps</b> &amp; keys: two]
Alice: [voice mine.mp3: $n?]
[voice bare.mp3]
Bob: [picture gate.png: Look: there!]
Bob: <<img gate.png>>Look: there!
Alice: <<audio "far steps.mp3">>
Alice: See <<img "a_b &amp; c.png">> this, $n | 
<<img alone.png>>
<<img gate.png>>Note: closed
Alice: <<img mine.png>>
Alice: <<audio b.mp3>>Both <<img a.png>>of &lt;them&gt;
Bob: <<audio b.mp3>>Both<<img c.png>><<img a.png>>
<<if $seen is 1>><<img yes.png>><<else>><<img no.png>><<endif>>Seen
<<silently>><<img quiet.png>><<endsilently>>
<<img two words.png>><<img>><<audio "">><<img "open.png>>
Alice: <<print $n>>, <<display Shown>>
<<img hat.png>>[ask hat Which hat?]<<audio hat.mp3>>
[ask skipped What?]<<img skipped.png>>
Alice: $hat<<beat 2s>><<img after.png>>
[[picture gate.png|Two]]
[[Go|Two]]

:: Shown
<<img shown.png>>I see.

:: Two
Bob: <<img gate.png>>
<<img lock.png>>How many keys?<<audio keys.mp3>> <<textinput $keys "[[OK|Three]]">> keys <<img keys.png>>

:: Three
Alice: $keys.<<img last.png>>
[ending Done]
`

// chatRows plays st with a seed: a row for each line, and for each stop.
func chatRows(t *testing.T, st *story.Story, seed uint64) (out []string) {
	t.Helper()
	var state []byte
	target, vars := story.EngineStart, story.Vars{}
	var after []string
	for _, d := range st.Chat.Reminders {
		after = append(after, fmt.Sprint(d.Seconds()))
	}
	out = append(out, "reminders "+strings.Join(after, ",")+" music "+st.Chat.Music)
	r, back := seed, false
	for range 300 {
		turn, err := st.Engine.Step(state, target, vars)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range turn.Lines {
			if turn.Player[i] {
				l += " (me)"
			}
			if f := turn.Pictures[i]; f != "" {
				l += " <picture " + f + ">"
			}
			if f := turn.Audio[i]; f != "" {
				l += " <voice " + f + ">"
			}
			if f := turn.Videos[i].File; f != "" {
				l += " <video " + f + ">"
			}
			out = append(out, l)
		}
		if turn.Mark != nil {
			out = append(out, "mark "+turn.Mark.Label)
		}
		if turn.Input != nil || len(turn.Choices) > 0 {
			out = append(out, "reminder "+st.Engine.(*story.ChatEngine).Waiting(turn.State))
		}
		state, target, vars = turn.State, story.EngineGo, nil
		switch {
		case turn.End:
			if turn.Place == story.EngineRanOut {
				return append(out, "ran out")
			}
			e, _ := st.Ending(turn.Place)
			out = append(out, "end "+e.Text)
			return out
		case turn.Delay > 0:
			out = append(out, fmt.Sprint("wait ", turn.Delay.Milliseconds()))
		case turn.Input != nil:
			out = append(out, "ask "+turn.Input.Var+" "+turn.Input.Ask)
			vars = story.Vars{turn.Input.Var: []string{"Bob", "12", "x [y]"}[seed%3]}
		case len(turn.Choices) > 0:
			var w []string
			for _, c := range turn.Choices {
				w = append(w, c.Text+"^"+c.Said())
			}
			r = (r*1103515245 + 12345) % 2147483648
			out, target = append(out, "choose "+strings.Join(w, "|")), turn.Choices[int(r/256)%len(w)].Target
		default:
			out = append(out, "checkpoint")
		}
		if turn.Mark != nil && seed%4 == 0 && !back { // gone back to
			out, back = append(out, "again"), true
			state, target, vars = turn.Mark.State, turn.Mark.ID, story.Vars{"n": 7.0, "nights": 7.0, "met": "yes", "other": 1.0}
		}
	}
	return out
}

// sameChats plays every story of dir in the web player and in
// storyengine, with seeds seeds, and reports any play that differs. It
// is how many rows the plays had.
func sameChats(t *testing.T, dir string, seeds int) (rows int) {
	t.Helper()
	var got struct {
		Plays map[string][]string
		Notes []string
		Chats []string
	}
	webChat(t, webChatPlay, &got, dir, fmt.Sprint(seeds))
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name())
	}
	vs, notes := looseVariants(dir, names)
	if len(notes) != len(got.Notes) {
		t.Errorf("notes %q, the player's %q", notes, got.Notes)
	}
	n := 0
	for _, v := range vs {
		st, err := readVariant(v)
		if err != nil {
			t.Fatal(err)
		}
		for seed := 1; seed <= seeds; seed++ {
			n++
			key := strings.ToLower(v.id) + " " + fmt.Sprint(seed)
			want, have := chatRows(t, st, uint64(seed)), got.Plays[key]
			rows += len(want)
			if !slices.Equal(want, have) {
				i := 0
				for i < len(want) && i < len(have) && want[i] == have[i] {
					i++
				}
				t.Errorf("%s: row %d of %d and %d:\nstoryengine %q\n the player %q", key, i, len(want), len(have), at(want, i), at(have, i))
				break
			}
		}
	}
	if n != len(got.Plays) {
		t.Errorf("%d plays, the player's %d", n, len(got.Plays))
	}
	return rows
}

func at(rows []string, i int) string {
	if i < len(rows) {
		return rows[i]
	}
	return "nothing"
}

// The same seed gives the same random picks in ink in the player as in
// storyengine.
func TestWebChatRandom(t *testing.T) {
	c := diceChat(t)
	var got map[string][]string
	webChat(t, `
const { stories } = CHATS.stories([{ name: "dice.json", text: process.argv[2] }]), out = {};
for (const seed of [0, 1, 2, 77, 4294967219, 2147483648, 123456789]) {
  const S = stories[0].langs[0].make(), p = S.start(seed).at, rows = out[seed] = [];
  for (let k = 0; ; k++) { for (let l; (l = p.next()) !== null; ) rows.push(l); if (!p.choices().length) break; p.choose(k); }
}
console.log(JSON.stringify(out));`, &got, unseeded(t))
	for key, rows := range got {
		seed, err := strconv.ParseUint(key, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.Open(seed)
		if err != nil {
			t.Fatal(err)
		}
		want := diceLines(t, c, p)
		if !slices.Equal(want, rows) {
			t.Errorf("seed %s:\nstoryengine %q\n the player %q", key, want, rows)
		}
	}
	if len(got) != 7 {
		t.Errorf("%d plays", len(got))
	}
}

// The web player plays chat stories as storyengine does: the same lines,
// choices, questions, waits, checkpoints and endings, from Twee and ink,
// translated or not, on plays with the same choices.
func TestWebChatPlays(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"garden_en.twee": exampleFile(t, "night-garden.twee"), "inkgarden_en.json": exampleFile(t, "night-garden.json"), "window_de.json": exampleFile(t, "window.json"),
		"dice.json": exampleFile(t, "dice.json"), "starter.twee": starterStory(t), "guide.twee": guideStory, "typed.twee": typedChat, "files.twee": filesChat, "logic_en.twee": logicChat,
		"near.twee":     ":: StoryData\n{\"format\": \"campfire\"}\n\n" + strings.Replace(logicChat, "[group Gate", "[grop Gate", 1),
		"posts_en.twee": gardenChat, "features.twee": webChatStory,
		"skip.twee":  strings.Replace(webChatStory, ":: Start\n", ":: StorySettings\nskip delays: on\nbusy: every delay\n\n:: Start\n", 1),
		"twine.twee": ":: StoryData\n{\"start\": \"The gate\"}\n\n:: Another\n[ending No]\n\n:: The gate\n[chat Bob]\nBob: Here.\n[[Another]]\n",
	}
	busy := func(name, set, body string) {
		files["busy-"+name+".twee"] = ":: StorySettings\n" + set + "\n\n:: Start\n" + strings.ReplaceAll(body, " / ", "\n") + "\n\n:: Two\n[ending Done]\n"
	}
	busy("private_en", "", "[chat Alice] / Alice: Hi / [wait 0.5m]")
	busy("nobody", "", "[chat Alice] / [wait 130m]")
	busy("reader", "", "[chat Alice] / Alice: Hi / [[Yo|More]]\n\n:: More / [wait 130m]")
	busy("names", "", "[chat Alice] / Alice: / Alice: <<if $met>>Hi again<</if>> / Alice:Hello / Alice:[picture gate.png] / Me:Yo / Note: / At last: / 10:30 / https://example.com / Alice: [[On|Two]] / [[Off|Two]]")
	files["names_en.json"] = `{"inkVersion":21,"root":[["^[chat Alice]","\n","^Alice: ","\n","^Alice:Hello","\n","^Me:Yo","\n","^10:30","\n","end",null],"done",null],"listDefs":{}}`
	busy("you", "", "[chat Alice] / Alice: Awake? / You: Yes^Yes, I'm *up*. / You: [picture me.png: My tent] / You: [voice hum.mp3] / You: [wait 5s] / You: [picture me.gif] / You: [shrugs] / You: / Alice: Good. / [checkpoint The tent] / You: [location North gate] / [Tuesday] / You: Hm. / you: No. / [[Look|Two]] / [[Sleep|Two]]")
	busy("younamed", "", "[group Friends: You, Alice] / You: Hi. / [[Look|Two]]")
	files["you_en.json"] = `{"inkVersion":21,"root":[["^[chat Alice]","\n","^You: Hi","\n","^Alice: Hello","\n","^You: Bye^Bye now","\n","end",null],"done",null],"listDefs":{}}`
	// "You:" is kept by a translation, unless someone in the story has that name
	files["you_en.json.fix.de.json"] = `{"lang":"de","kind":"translation","fixes":[` + fixLine("T:#1", "You: Hi", "Du: Hallo") + "," + fixLine("T:#3", "You: Bye^Bye now", "You: Tja^Tja dann") + "]}"
	files["called_en.twee"] = ":: Start\n[group Friends: You, Alice]\nYou: Hi.\nAlice: Hello.\n[ending Done]\n"
	files["called_en.twee.fix.de.json"] = `{"lang":"de","kind":"translation","fixes":[` + fixLine("T:Start#0", "[group Friends: You, Alice]", "[group Freunde: Du, Alice]") + "," + fixLine("T:Start#1", "You: Hi.", "Du: Hallo.") + "]}"
	files["uncalled_en.twee"] = ":: Start\n[chat Alice]\nAlice: Hi.\nYou: Hi.\nYou: Bye.\n<<if 1 is 1>>You: Off.<</if>>\n[ending Done]\n"
	files["uncalled_en.twee.fix.de.json"] = `{"lang":"de","kind":"translation","fixes":[` + fixLine("T:Start#2", "You: Hi.", "Du: Hallo.") + "," + fixLine("T:Start#3", "You: Bye.", "You: Tja.") + "," + fixLine("T:Start#4", "<<if 1 is 1>>You: Off.<</if>>", "<<if 1 is 1>>Du: Los.<</if>>") + "]}"
	busy("short", "", "[chat Alice] / Alice: Hi / [wait 29s]")
	busy("own", "busy: own only", "[chat Alice] / Alice: Hi / [wait 130m]")
	busy("every", "busy: every delay", "[chat Alice] / Alice: Hi / [wait 7s]")
	busy("skipped", "skip delays: on", "[chat Alice] / Alice: Hi / [wait 130m]")
	busy("status", "", "[chat Alice] / Alice: Hi / [Alice is offline] / [wait 130m]")
	busy("since", "", "[chat Alice] / [Alice is offline] / Alice: Hi / [wait 130m]")
	busy("second", "", "[chat Alice] / Alice: Hi / [Alice is out 1s] / [wait 130m] / [chat Bob] / [wait 61m]")
	busy("group", "", "[group Team: Alice, Bob] / Alice: Hi / Bob: Hi / [wait 130m] / [chat Bob] / [wait 130m] / [chat Team] / Alice: Yes / [wait 130m] / [chat Bob] / [wait 61m]")
	busy("left", "", "[group Team: Alice, Bob] / Bob: Bye / [Bob left] / [wait 130m]")
	busy("link", "", "[chat Alice] / Alice: Hi / [[delay 25m|Two]]")
	// checkpoints before anything, beside each other and beside a day's line
	busy("days", "", "[checkpoint Day 1] / [Day 1] / [chat Alice] / Alice: Hi / [Day 2] / Alice: Up? / [checkpoint Noon] / [Day 3] / Alice: Yes / [checkpoint Day 4] / [checkpoint The gate] / Alice: Go / [Day 4] / [checkpoint Dusk] / Alice: Now / [chat Bob] / [checkpoint Day 5] / [[On|Two]] / [[Off|Two]]")
	busy("firstday", "", "[chat Alice] / [checkpoint Here] / [music rain.mp3] / [Day 1] / [Day 2] / Alice: Hi / [checkpoint Then] / [music off] / [Day 3] / Alice: So? / [ask n Name?]")
	busy("music", "music: rain.mp3\nreminders: 6h, 20m, 6h", "[chat Alice] / [music chase.mp3 once] / Alice: Hi / [music chase.mp3] / [music .mp3] / [sound lamp.mp3] / [sound loud] / Alice: [sound lamp.mp3] / [music loud] / [music off] / [[On|Two]] / [[Off|Two]]")
	busy("profile", "skin: whazzup", "[profile Alice alice.png: First] / [chat Alice] / [checkpoint Here] / [profile Alice: Up late] / [Day 1] / Alice: Hi / [profile Alcie: No one's] / [profile Alice] / [profile class starts 5m] / Alice: [profile Alice: Said] / [profile Team team.jpg] / [profile Alice:] / [[On|Two]] / [[Off|Two]]\n\n:: Else / [group Team: Bob]")
	busy("quiet_de", "reminders: Off", "[group Team: Alice, Bob] / [[On|Two]] / [[Off|Two]]")
	busy("tooshort", "reminders: 20m, 59s", "[group Team: Alice, Bob] / Bob: Hi / [[On|Two]] / [[Off|Two]]")
	busy("toomany", "reminders: 1m,2m,3m,4m,5m,6m,7m,8m,9m,10m,11m", "[chat Alice] / [[On|Two]] / [[Off|Two]]")
	// choices that are pictures
	busy("picks", "", "[chat Alice] / Alice: Which? / [[picture gate.png|Gate]] / [[Picture gate_two.jpeg|Gate]] / [[Neither|Two]] / [[picture notes.txt|Two]]\n\n:: Gate / Alice: And? / [[picture one.png: Our gate|Third]] / [[picture two.png : The pond^By the pond|Third]] / [[picture three.jpg|Third]]\n\n:: Third / Alice: Good. / [[picture gate.png|Two]] / [[On|Two]]")
	// no-break spaces, and one of no width, as an editor or a web page puts them in
	busy("spaces", "", "[chat Alice] / Alice:\u00a0Hello / Alice:&nbsp;Hi &nbsp; there / \ufeffAlice: So / \u00a0 / \ufeff / &nbsp; / &#160; / [ask x\u00a0What?] / [ask y&nbsp;And?] / Alice: $x, $y / [profile Alice\u00a0a.png] / <<img gate.png>>Alice:\u202fHere / [[picture\u00a0gate.png\u00a0: Our gate|Two]] / [[picture\u2009gate.png|Two]]")
	// words with no quotes in any script, and no-break spaces, in the lines that decide
	busy("words", "", "[chat Alice] / [set mood to fröhlich] / [set pet to 猫] / [set n to 2] / [if mood is fröhlich] / Alice: Glad / [else] / Alice: Sad / [end if] / [if pet is\u00a0猫] / Alice: A cat / [end if] / [if n\u00a0is 2] / Alice: Two / [end if] / [if mood is\u00a0not Zoë] / Alice: $mood $pet / [end if] / [[On|Two]] / [[Off|Two]]")
	// expressions: a list in a set, a list's end, either( … ) of values as written, a word in typographic quotes
	busy("values", "", "<<set $l = [1, 2], $x = 3>><<set $q to $l[5]>> / [chat Alice] / Alice: <<print $l>>, $x, <<print $l[1]>>, <<print $l[2]>>, $q, <<print $q + 1>>. / <<if $q is \"\">> / Alice: None / <<endif>> / "+
		"<<set $pet to either(big dog, big dog, ), $n to 1>> / Alice: A $pet, <<print either(\"a\" b, a b).toUpperCase()>>, <<print \"no \" + either(it's, it's)>>. / <<if either(big dog, big dog) is $pet and $n is 1>> / Alice: Same / <<endif>> / "+
		"<<set $name = ’Alice’>> / Alice: $name")
	busy("tags", "", "[chat Alice] / Alice: <b>open / Alice: <i>one / Alice: two</i> <em>and</strong> <u>on / [ask x <b>What?] / [[<b>On|Two]] / [[Off^<b>Off|Two]]")
	// a countdown's seconds pass in the delay after it
	busy("countdown", "", "[chat Alice] / Alice: The kettle<<countdown 2500>>Tea! / <<countdown soon>><<countdown -1>><<countdown 3600001>><<silently>><<countdown 1>><<endsilently>> / [[delay 10s|Cups]]\n\n:: Cups / <<countdown 9000>> / [[delay 7s^Alice pours the tea|Spoons]]\n\n:: Spoons / <<countdown 0>> / [wait 2s] / [[On|Two]]")
	// an app's end marker is an ordinary line, which a translation changes
	busy("over_en", "", "[chat Alice] / game_over / The tea is cold / [[On|Two]]")
	files["busy-over_en.twee.fix.ko.json"] = `{"kind":"translation","fixes":[` + fixLine("T:Start#1", "game_over", "차가 식었다") + "," + fixLine("T:Start#2", "The tea is cold", "게임오버") + "]}"
	// a translation can leave out a variable a line only shows, but nothing else, nor add one
	busy("shown_en", "", "<<set $lamp to 'porch'>> / [chat Alice] / Alice: The <<$lamp>> lamp, $n times. / Alice: <<print $lamp>> and <<print $n + 40>> / Alice: <<$lamp>> again / Alice: <<if $lamp is 'porch'>>Out<<endif>> / [[On|Two]]")
	files["busy-shown_en.twee.fix.fr.json"] = `{"kind":"translation","fixes":[` + strings.Join([]string{
		fixLine("T:Start#2", "Alice: The <<$lamp>> lamp, $n times.", "Alice: La lampe, $n fois."),
		fixLine("T:Start#3", "Alice: <<print $lamp>> and <<print $n + 40>>", "Alice: La lampe seule"),
		fixLine("T:Start#4", "Alice: <<$lamp>> again", "Alice: Encore $n"),
		fixLine("T:Start#5", "Alice: <<if $lamp is 'porch'>>Out<<endif>>", "Alice: Dehors")}, ",") + "]}"
	// ink: a choice whose condition is a number with a point, translated; answers to variables that start as true and false
	files["numbers_en.json"] = `{"inkVersion":21,"root":[["^[chat Alice]","\n","^[ask yes Yes?]","\n","^[ask no No?]","\n","^Alice: ","ev",{"VAR?":"yes"},1,"+","out","/ev","^, ","ev",{"VAR?":"no"},"out","/ev","\n",{"->":"pick"},null],"done",` +
		`{"pick":["ev","str","^No","/str",0.5,"/ev",{"*":".^.c-0","flg":5},"ev","str","^Yes","/str",1e-5,"/ev",{"*":".^.c-1","flg":5},{"c-0":["\n","end",null],"c-1":["\n","end",null]}],"global decl":["ev",true,{"VAR=":"yes"},false,{"VAR=":"no"},"/ev","end",null]}],"listDefs":{}}`
	files["numbers_en.json.fix.fr.json"] = `{"kind":"translation","fixes":[` + fixLine("T:pick#0", "No", "Non") + "," + fixLine("T:pick#1", "Yes", "Oui") + "]}"
	// what bracket lines do instead isn't read in a chat story
	files["ignored.twee"] = ":: StorySettings\ndefault speaker: Tom\n\n:: StoryBusy\n[Tom is out]\n\n:: StoryBusyLong\n[Tom is away]\n\n:: StoryWaiting\n[Tom waits]\n\n:: StoryStatus\nHP 3\n\n" +
		":: StorySpeakers\nalice: Alice\n\n:: StoryExtras\n[[A note|Two]]\n\n:: StoryAfterEnd\nBye\n\n:: Start\n[chat Alice]\nAlice: One<<beat 5s>> two\n<<beat 5s>>\n<<typing 1s>>\n<<slow>>Alice: Slow<<fast>>\n" +
		"<<img gate.png>>\n<<audio steps.mp3>>\n[wait 50m]\nAlice: So?\n[[On|Two]]\n[[Off|Two]]\n\n:: Two\n[ending Done]\n"
	for _, l := range langs { // in each language's own words
		busy("words_"+l.code, "", "[chat Alice] / Alice: Hi / [wait 130m] / [[On|Two]] / [[Off|Two]]")
	}
	files["garden_en.twee.fix.fr.json"] = `{"lang":"fr","kind":"translation","fixes":[` + fixLine("T:Start#3", "Alice: Are you awake?", "Alice: Tu dors ?") + "," +
		fixLine("T:Start#5", "[[I’m here. Are you inside?|inside]]", "[[Dehors ?|inside]]") + "," + fixLine("T:Start#6", "[[It’s probably just the timer|timer]]", "[[Le minuteur|look]]") + "," +
		fixLine("T:go in#1", "[Alice is in the greenhouse 4m]", "[Alice est dans la serre 4m]") + "," + fixLine("T:look#1", "Alice: [picture greenhouse-lit.png]", "Alice: [picture x.png]") + "," +
		fixLine("T:look#0", "changed since", "Quoi") + "," + fixLine("T:StoryTitle#0", "Night garden", "Jardin") + "]}"
	files["garden_en.twee.fix.it.json"] = `{"lang":"it","kind":"translation","base":"fr","fixes":[]}`
	// a translation of a story that decides in bracket lines, one line of which it would change
	files["logic_en.twee.fix.fr.json"] = `{"kind":"translation","fixes":[` + fixLine("T:Start#6", "[set mood to very happy]", "[set mood to sad]") + "," + fixLine("T:Start#13", "Alice: $key $trust $half $mood $colour $hue $twin <<print $trust + 1>>", "Alice: Voilà") + "," +
		fixLine("T:Start#15", "Alice: One", "Alice: Un") + "," + fixLine("T:Start#14", "[if key]", "[if clef]") + "," + fixLine("T:Two#1", "Bob: $trust", "Bob: Confiance") + "]}"
	files["window_de.json.fix.fr.json"] = `{"kind":"translation","fixes":[` + fixLine("T:#1", "Alice: Who shut the window?", "Alice: Qui a fermé la fenêtre ?") + "," + fixLine("T:named#3", "Bob: A young cat, then.", "Bob: Un jeune chat.") + "]}"
	writeFiles(t, dir, files)
	rows := sameChats(t, dir, 12)
	for name, want := range map[string][]string{"you_en.json": {"Hi", "Tja dann"}, "called_en.twee": {"Du", "Hallo."}, "uncalled_en.twee": {"Hi.", "Tja.", "Off."}} {
		vs, _ := looseVariants(dir, []string{name, name + ".fix.de.json"})
		for _, v := range vs {
			if !strings.HasSuffix(strings.ToLower(v.id), "de") {
				continue
			}
			st, err := readVariant(v)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(chatRows(t, st, 1), "\n")
			for _, w := range want {
				if !strings.Contains(got, w) {
					t.Errorf("%s in German lacks %q: %q", name, w, got)
				}
			}
			want = nil
		}
		if want != nil {
			t.Errorf("%s has no German", name)
		}
	}
	for _, demo := range []string{"between-floors", "between-floors-ink"} {
		rows += sameChats(t, filepath.Join("testdata", demo), 12)
	}
	t.Log(rows, "rows the same")
}

// TestWebTweeRender: the web player renders a passage of a Twee story that
// is no chat as storyengine does, a countdown's lines a second apart, by
// the player's pace and by an app's.
func TestWebTweeRender(t *testing.T) {
	const src = ":: Start\nReady, <b>Bob.\n<<countdown 2500>>\n[[delay 4s|Two]]\n\n:: Two\n"
	st, err := story.ParseOwn(strings.NewReader(src), "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := st.Render(st.Passages["Start"], story.Vars{}, story.Visits{})
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprint(r.Lines, r.Ticks, r.Delay.Milliseconds(), " 1000 1000 1000 1000")
	want += want
	var got string
	webChat(t, `
const s = parseTwee(process.argv[2]);
console.log(JSON.stringify([null, tweeAppPace()].map((appPace) => {
  const E = newTweeEngine(s, { appPace }); E.triggerWaypoint("Start");
  const q = E.getSequence(), said = q.filter((n) => n.type === "text"), ticks = q.filter((n) => n.tick);
  return "[" + said.map((n) => n.processedValue).join(" ") + "] [" + ticks.map((n) => said.indexOf(n)).join(" ") + "] " + q.find((n) => n.type === "delay").d + " " +
    ticks.map((n) => n.availableTime - q[q.indexOf(n) - 1].availableTime).join(" ");
}).join("")));`, &got, src)
	if got != want {
		t.Errorf("the player %q, want storyengine's %q", got, want)
	}
}

// Nobody joins or leaves a private chat: such a line shows nothing in
// either player, and both say so of it, wherever its chat was opened.
func TestChatStrayMoves(t *testing.T) {
	const twee = ":: Start\n[Bob joined]\n[group Team: Alice]\n[Bob joined]\nBob: Hi\n[[On|Private]]\n[[Stay|Group]]\n\n" +
		":: Private\n[chat Alice]\n[[Go|Next]]\n\n:: Next\n[Carol joined]\nAlice: Hm\n[Alice left]\n[ending A]\n\n:: Group\n[Alice left]\n[ending B]\n"
	st, err := story.ParseOwn(strings.NewReader(twee), "x")
	if err != nil {
		t.Fatal(err)
	}
	got := story.Check(st)
	if len(got) != 3 || !strings.Contains(got[0], "[Bob joined]: before any chat is open") ||
		!strings.Contains(got[1], `"Next": [Carol joined]: in the private chat with Alice, where nobody`) || !strings.Contains(got[2], "[Alice left]: in the private chat with Alice") {
		t.Errorf("check: %q", got)
	}
	var web struct{ Slips, Moves []string }
	webChat(t, `
const S = CHATS.stories([{ name: "a.twee", text: process.argv[2] }]).stories[0].langs[0].make(), Moves = [];
const step = (st, x) => { const t = S.play(st, x); for (const e of t.events) if (e.k === "joined" || e.k === "left") Moves.push(e.text); return t; };
const st = S.start(0, {}); step(st, {}); step(st, { c: 0 }); step(st, { c: 0 }); step(st, { g: 1 });
console.log(JSON.stringify({ Slips: CHATS.faults(process.argv[2], S), Moves }));`, &web, twee)
	if len(web.Slips) != 3 || !strings.Contains(web.Slips[1], "[Carol joined]  is in the private chat with Alice") {
		t.Errorf("the web player: %q", web.Slips)
	}
	if !slices.Equal(web.Moves, []string{"Bob joined"}) {
		t.Errorf("shown: %q", web.Moves)
	}
}

// A line after an [ending] and a choice just before one, which nobody
// gets to, are said by both players, but not one another way leads to.
func TestChatUnreached(t *testing.T) {
	for body, want := range map[string]string{
		"Alice: Hi\n[ending A]\nAlice: Late\n[[Go]]":                           "Alice: Late",
		"[[Go]]\n[ending A]":                                                   "[[Go]]",
		"[if key]\n[ending A]\nBob: Late\n[else]\nAlice: Hm\n[end if]\n[[Go]]": "Bob: Late",
		"[if key]\n[ending A]\n[else if key2]\n[[Go]]\n[else]\n[if key]\n[ending A]\n[else]\n[ending B]\n[end if]\nAlice: Late\n[end if]": "Alice: Late",
		"[if key]\n[ending A]\n[else if key2]\n[ending B]\n[end if]\nAlice: Hm\n[[Go]]":                                                   "",
		"[[Go]]\n[if key]\n[ending A]\n[end if]": "",
		"// Carol: hm\n// Carol: [picture a.png]\n// (if: $key)[Hm]\n// [pictrue a.png]\n// [if key\n[[Go]]\n// [end if]\n// [wait soon]": "",
		"[if key]\n[[Go]]\n[else]\nAlice: Hi\n// [[Go]]\n[ending A]\n// Alice: Late\n[end if]":                                            "",
		"[if key]\n[if key2]\n[ending A]\n[end if]\n[else]\n[ending B]\n[end if]\n[[Go]]":                                                 "",
	} {
		twee := ":: Start\n[group Team: Alice, Bob]\n[set key]\n[set key2]\n" + body + "\n\n:: Go\n[ending C]\n"
		st, err := story.ParseOwn(strings.NewReader(twee), "x")
		if err != nil {
			t.Fatal(err)
		}
		var web []string
		webChat(t, `console.log(JSON.stringify(CHATS.faults(process.argv[2], null)));`, &web, twee)
		for i, got := range [][]string{story.Check(st), web} {
			if want == "" && len(got) != 0 || want != "" && (len(got) != 1 || !strings.Contains(got[0], want) || !strings.Contains(got[0], "where the story stops")) {
				t.Errorf("%q, player %d: %q, want %q", body, i, got, want)
			}
		}
	}
}

// Someone who has written is said to have changed their profile, in the
// chat that is open if they are in it, or else where they last wrote.
func TestWebChatProfileSaid(t *testing.T) {
	var got []string
	webChat(t, `
const S = CHATS.stories([{ name: "a_de.twee", text: process.argv[2] }]).stories[0].langs[0].make();
console.log(JSON.stringify(S.play(S.start(0, {}), {}).events.filter((e) => e.said).map((e) => e.to + ": " + e.said)));`, &got, ":: Start\n[chat Alice]\n[profile Alice a.png]\nAlice: Hi\n[profile Alice: One]\n[chat Bob]\n[profile Bob: Two]\nBob: Hi\n[profile Alice: Three]\n[group Team: Alice, Bob]\n[profile Alice: Four]\n[profile Team t.jpg]\n[ending Done]\n")
	if want := []string{"Alice: Alice hat das Profil aktualisiert", "Alice: Alice hat das Profil aktualisiert", "Team: Alice hat das Profil aktualisiert"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// The web player has each profile as the story has come to it, also gone
// back to a checkpoint, and does without the ones of nobody in the story.
func TestWebChatProfiles(t *testing.T) {
	var got []string
	webChat(t, `
const S = CHATS.stories([{ name: "a.twee", text: process.argv[2] }]).stories[0].langs[0].make(), out = [];
const said = (t) => t.events.filter((e) => e.k === "profile").map((e) => e.name + "=" + e.file + "|" + e.text).join();
let st = S.start(0), t = S.play(st, {}), path; out.push(said(t));
t = S.play(st, { g: 1 }); path = t.mark.path; out.push(said(t));
const seen = []; S.replay(0, st.start, path, true, (x) => seen.push(said(x))); out.push("back: " + seen.join(";"), S.faces.join());
console.log(JSON.stringify(out));`, &got, ":: Start\n[profile Alice a.png: One: early]\n[chat Alice]\nAlice: Hi\n[profile Alcie x.png]\n[checkpoint Noon]\n[profile Alice: Two]\n[profile Our group g.jpg]\n[profile Alice:]\nAlice: Bye\n[group Our group: Alice]\n[ending Done]\n")
	if want := []string{"Alice=a.png|One: early", "Alice=|Two,Our group=g.jpg|null,Alice=|", "back: Alice=a.png|One: early", "a.png,g.jpg"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// The web player's skin of a story's settings, from Twee and ink, with a
// note on each that can't be.
func TestWebChatSkin(t *testing.T) {
	var got []struct {
		ID    string
		Own   json.RawMessage
		Lock  string
		Mode  string
		Notes []string
	}
	twee := func(set string) string {
		return ":: StorySettings\n" + set + "\n\n:: Start\n[chat Alice]\nAlice: Hi\n[ending Done]\n"
	}
	inkJSON := `{"inkVersion":21,"root":[["#","^skin name: Dusk","/#","#","^dark bubble text: ABC","/#","^[chat Alice]","\n","end",null],"done",null],"listDefs":{}}`
	all := "skin: telegrim\nskin name: All"
	for _, c := range []string{"background", "panel", "text", "muted", "line", "button", "bubble", "bubble text", "mine", "mine text", "accent", "accent text", "active", "wait", "wait text"} {
		all += "\nlight " + c + ": fff"
	}
	webChat(t, webCode(t, []string{"const LOOKS = {", "const LOOK_VARS = ", "const LOOK_SHAPES = ", "const SHEET = ", "function chatSkinRead("})+`
const out = process.argv.slice(2).map((text, i) => { const S = CHATS.stories([{ name: "a" + (text[0] === "{" ? ".json" : ".twee"), text }]).stories[0].langs[0].make(); return chatSkinRead(S.skin, "The gate", (n, kind) => n === "tap.mp3" && kind === "sound" || n === "skin.css" && kind === "style" && i === 3); });
console.log(JSON.stringify(out));`, &got, twee("skin: WhazzUp"), twee("skin: chatty\nlight mineText: #A1B2C3\ndark sky: fff"), twee("message sound: tap.mp3\ntext font: a.woff2\nbubbles: oval"),
		twee("choice sound: tap.mp3\nlayout: log")+"\n:: Look [stylesheet]\n.a { color: red }\n", twee("layout: grid"), inkJSON, twee(all),
		twee("Lock Skin: ON\nskin: neon\nmode: Dark"), strings.Replace(inkJSON, "^skin name: Dusk", "^lock skin: on", 1), twee("lock skin: neon\nmode: night"))
	type want struct {
		id, own string
		notes   int
		told    string // the lock and the mode
	}
	for i, w := range []want{{"whazzup", "null", 0, "yes"},
		{"default", `{"name":"The gate","light":{"mineText":"#a1b2c3"},"dark":{},"fonts":{},"sounds":{},"bubbles":"","pictures":"","sheet":"","layout":""}`, 2, "yes"},
		{"default", `{"name":"The gate","light":{},"dark":{},"fonts":{},"sounds":{"message":"tap.mp3"},"bubbles":"","pictures":"","sheet":"","layout":""}`, 2, "yes"},
		{"default", `{"name":"The gate","light":{},"dark":{},"fonts":{},"sounds":{"choice":"tap.mp3"},"bubbles":"","pictures":"","sheet":"skin.css","layout":"log"}`, 0, "yes"},
		{"default", "null", 1, "yes"},
		{"default", `{"name":"Dusk","light":{},"dark":{"bubbleText":"#abc"},"fonts":{},"sounds":{},"bubbles":"","pictures":"","sheet":"","layout":""}`, 0, "yes"}, {"telegrim", "", 0, "yes"},
		{"neon", "null", 0, "on dark"}, {"default", "", 0, "on"}, {"default", "null", 2, "yes"}} {
		if g := got[i]; g.ID != w.id || w.own != "" && string(g.Own) != w.own || len(g.Notes) != w.notes || w.told != strings.TrimSpace(fmt.Sprint(g.Lock, " ", g.Mode)) {
			t.Errorf("%d: %s %s %v %q %q", i, g.ID, g.Own, g.Lock, g.Mode, g.Notes)
		}
	}
}

// The web player finds a chat story among other files, a Twee file before
// an ink one, and says which translations it leaves out.
func TestWebChatNotes(t *testing.T) {
	var got struct{ Chats, Notes []string }
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"night-garden.twee": exampleFile(t, "night-garden.twee"), "night-garden.json": "{}", "plain.twee": ":: Start\nAlice: Hi\n",
		"night-garden.twee.fix.fr.json": `{"kind":"translation","fixes":[]}`, "lost_en.twee.fix.fr.json": `{"kind":"translation","fixes":[]}`})
	webChat(t, webChatPlay, &got, dir, "1")
	if want := []string{"night-garden / Night garden / Garden keepers,Alice,Bob / Alice,Bob / The new tenant,Three keepers,Still on,A midnight snack / "}; !slices.Equal(got.Chats, want) || len(got.Notes) != 2 {
		t.Errorf("stories %q, want %q; notes %q", got.Chats, want, got.Notes)
	}
}

// webChatStory has what the example doesn't: checkpoints
// and endings listed apart, several questions in a passage, HTML, links
// that wait, typed answers to a <<textinput>>, joined links, loops.
const webChatStory = `:: StoryTitle
Gate &amp; key

:: StorySettings
never ask: $skipped

:: StoryInit
<<set $met = "no">><<set $n = 1>>

:: StoryCheckpoints
[[The morning|Morning]]
[[Start]]

:: StoryEndings
[[A key found|Found]]
[[Lost]]

:: Start
[group Gate: Alice, Bob]
Alice: Hello &lt;you&gt; &amp; <b>all</b>, <i>really</i>.
Tom: no one's name
Nobody speaks here
[picture gate.png]
[picture gate.png:  Look: here ]
Bob: [Alice, look]
Alice: [location The gate]
[ask skipped What?]
[ask name Your name?]
[ask $age Your age, $name?]
Alice: $name, $age. <<if $age gt 10>>Old.<<else>>Young.<<endif>>
Bob: 😀
[Tom joined]
Tom: Hi.
[Alice left]
[signal lost 90s]
[wait 1.5s]
[wait soon]
[Friday]
[[Yes^Oh yes|Morning]]
[[😀|Smile]]
[[Go &amp; see|See]]

:: Smile
Bob: Here, 😀.
<<set $n += 1>><<set $met = "yes">>
[[delay 40s^Tom is at the gate|See]]

:: See
[chat Tom]
[video fox.mp4]
[[delay 45s|Morning]]

:: Morning
[chat Tom]
Tom: Met: <<print $met>>, <<$n>>.
Tom: Which word? <<textinput $word "[[Say it|Said]]">>

:: Said
<<set $n = $n * 2>>
Tom: $word?
[checkpoint Noon $n]
Tom: Again?
<<if $n lt 5>>[[Again|Morning]]<<endif>>
[[Look for it|Found]]
[[Turn round|Lost]]

:: Found
Tom: There.

:: Lost
Tom: Well.
game over
`

// TestWebChatWords checks that the player's own words are there in every
// language, with the same things to fill in.
func TestWebChatWords(t *testing.T) {
	var bad []string
	webChat(t, `
const { LANGS, ALL } = CHATWORDS, bad = [], holes = (s) => (s.match(/\{\w+\}/g) || []).sort().join();
for (const [k, l] of Object.entries(ALL)) {
  if (l.length !== LANGS.length) bad.push(k + ": " + l.length + " words");
  const want = holes(typeof l[0] === "string" ? l[0] : l[0].other);
  LANGS.forEach((lang, i) => {
    const w = l[i], rules = new Intl.PluralRules(lang), forms = w && typeof w === "object" ? w : { other: w };
    if (typeof w === "object") for (let n = 0; n <= 200; n++) if (!(rules.select(n) in forms)) { bad.push(k + " " + lang + ": no form for " + n); break; }
    for (const f of Object.values(forms)) if (!f || f !== f.trim() || holes(f) !== want) bad.push(k + " " + lang + ": " + f);
  });
}
for (const lang of [...LANGS, "es-419", "zh-TW", "xx"]) {
  CHATWORDS.use(lang); const as = lang === "xx" ? 0 : LANGS.indexOf(lang.split("-")[0]);
  if (word("settings") !== ALL.settings[as]) bad.push(lang + ": other words");
  for (const m of [0.2, 1, 25, 480]) if (!/\S/.test(CHATWORDS.long(m * 60000))) bad.push(lang + ": no length");
}
console.log(JSON.stringify(bad));`, &bad)
	if len(bad) > 0 {
		t.Errorf("the player's words:\n%s", strings.Join(bad, "\n"))
	}
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	// every word asked for is in the table, and so is each of the Unity engine's own
	_, table, _ := strings.Cut(page, "\nconst CHATWORDS = ")
	table, _, _ = strings.Cut(table, "\n})();")
	for _, m := range regexp.MustCompile(`\b(?:word|chatSay|chatGuess)\("(\w+)"`).FindAllStringSubmatch(page, -1) {
		if !strings.Contains(table, "\n    "+m[1]+": [") {
			t.Errorf("no words for %q", m[1])
		}
	}
	_, say, _ := strings.Cut(page, "\n  const SAY = {")
	say, _, _ = strings.Cut(say, "};")
	for _, m := range regexp.MustCompile(`(\w+): "([^"]+)"`).FindAllStringSubmatch(say, -1) {
		if want := strings.ReplaceAll(m[2], "\x27", "\u2019"); m[1] != "group" && m[1] != "hidden" && !strings.Contains(table, `: ["`+want) {
			t.Errorf("no words for the engine's %s, %q", m[1], want)
		}
	}
}

// TestWebChatMood checks what the bead beside a person's status says: away for
// those who are away or busy, in the story's language or English, online for
// those who are, and neither for any other words.
func TestWebChatMood(t *testing.T) {
	var bad []string
	webChat(t, `
const { LANGS, ALL, mood } = CHATWORDS, bad = [], SAID = {
  en: ["online|back online|now online|available", "away|busy|still busy|idle|be right back|Do not disturb|very busy right now|not available|no longer available", "offline|not busy|isn't busy|isn\u2019t away|no longer away|not online|isn't online|last seen online|was online|online 2 hours ago|asleep|busybody"],
  de: ["online|wieder online|verfügbar", "abwesend|beschäftigt|noch beschäftigt|gerade nicht verfügbar|bitte nicht stören", "offline|nicht beschäftigt|nicht online|niemals online|zuletzt online um 5|war online"],
  fr: ["en ligne|de nouveau en ligne|disponible", "absente|absent|occupé|toujours occupée|n'est plus disponible|ne pas déranger", "hors ligne|pas occupée|n'est jamais en ligne|était en ligne"],
  es: ["en línea|conectada|disponible", "ausente|ocupada|ocupado|muy ocupado|ya no está disponible|no molestar", "desconectada|no está ocupada|nunca está en línea|estaba en línea"],
  it: ["online|connessa", "assente|occupata|impegnato|non disponibile", "offline|mai online|nemmeno online|era online"],
  pt: ["online|conectada", "ausente|ocupada|indisponível|não disponível", "offline|nunca está online|estava online"],
  nl: ["online|weer online", "afwezig|bezig|nog bezig|niet bereikbaar|niet storen", "offline|niet bezig|laatst online"],
  pl: ["online|dostępna", "zajęta|nieobecny|niedostępna|nie jest dostępna|nie może odpisać", "offline|nigdy online|była online|ostatnio online"],
  sv: ["online|tillgänglig", "borta|upptagen|otillgänglig|stör ej", "offline|inte upptagen|ej online|senast online"],
  tr: ["çevrimiçi|şu an çevrimiçi", "uzakta|meşgul|çok meşgul|müsait değil", "çevrimdışı|çevrimiçi değil|artık çevrimiçi değil|meşgul değil"],
  ru: ["в сети|снова в сети|онлайн", "отошла|занята|занят|очень занята|сейчас не может ответить|не беспокоить|нет на месте", "не в сети|не занята|была в сети 5 минут назад|был онлайн"],
  uk: ["у мережі|онлайн", "відійшла|зайнята|зайнятий|зараз не може відповісти|не на місці|немає на місці", "не в мережі|не у мережі|була в мережі 5 хвилин тому"],
  ja: ["オンライン|オンラインです|再びオンライン", "離席中|取り込み中|まだ取り込み中|とても忙しい|今ちょっと忙しい", "オフライン|オンラインではありません|オンラインじゃない|忙しくない"],
  ko: ["온라인|다시 온라인|현재 온라인", "자리 비움|지금 바빠요|너무 바빠요|현재 바쁨|방해 금지", "오프라인|온라인이 아니에요|온라인 아님|바쁘지 않아요"],
  zh: ["在线|目前在线|刚上线", "离开|忙碌|正在忙|很忙|非常忙|还在忙|暂时离开|请勿打扰", "已离线|离线|不在线|不忙|在帮忙"],
};
LANGS.forEach((l, i) => {
  CHATWORDS.use(l); if (!SAID[l]) return bad.push(l + ": not tried");
  const own = ALL.busy[i].replace("{name}", "Alice"); if (mood(own, "Alice") !== "away") bad.push(l + ": its own busy line, " + own);
  SAID[l].forEach((all, k) => { const want = ["on", "away", "off"][k]; for (const t of all.split("|")) for (const f of ["NFC", "NFD"]) if (mood(t.normalize(f), "Alice") !== want) bad.push(l + " " + f + ": " + t + " is " + mood(t, "Alice")); });
  for (const [t, want] of [["Alice is away", "away"], ["Alice is offline", "off"], ["Alice is online", "on"]]) if (mood(t, "Alice") !== want) bad.push(l + ": in English, " + t + " is " + mood(t, "Alice"));
});
console.log(JSON.stringify(bad));`, &bad)
	if len(bad) > 0 {
		t.Errorf("the bead beside a status:\n%s", strings.Join(bad, "\n"))
	}
}

// webChatCarry takes the steps before of each case's play in the web
// player, reads the play again on the story as edited, and takes those
// after, as chatCarry does in storyengine.
const webChatCarry = `
const make = (text) => CHATS.stories([{ name: "a.twee", text }]).stories[0].langs[0].make();
console.log(JSON.stringify(JSON.parse(process.argv[2]).map((c) => {
  let S = make(c.story), st = S.start(1), t = S.play(st, {}); const marks = {}, out = [];
  const take = (step) => {
    if (t.mark) marks[t.mark.label] = t.mark.path;
    if (step[0] === "<") { st = S.replay(1, st.start, marks[step.slice(1)], true).st; t = S.play(st, { k: 1 }); }
    else t = S.play(st, step === "." ? { g: 1 } : { c: +step });
  };
  (c.before || []).forEach(take);
  const path = JSON.parse(JSON.stringify(st.path));
  if (c.old) for (const p of path) if (p.k) { delete p.m; delete p.n; }
  S = make(c.edited);
  const r = S.replay(1, st.start, path, c.edited === c.story); ({ st, t } = r);
  if (!r.exact) return ["not exact"];
  for (const step of c.after || []) { take(step); out.push(...t.events.filter((e) => e.k === "say").map((e) => e.text)); }
  return out;
})));`

type carriedChat struct {
	Story  string   `json:"story"`
	Edited string   `json:"edited"`
	Before []string `json:"before"` // a choice's number, "." on, "<LABEL" back to a checkpoint
	After  []string `json:"after"`
	Old    bool     `json:"old"` // the web player's play is one saved before its path had the checkpoints' labels
}

func chatCarry(t *testing.T, c carriedChat) (out []string) {
	t.Helper()
	engine := func(text string) story.Engine {
		st, err := story.ParseOwn(strings.NewReader(text), "a")
		if err != nil {
			t.Fatal(err)
		}
		return st.Engine
	}
	e, marks := engine(c.Story), map[string]*story.Mark{}
	turn, err := e.Step(nil, story.EngineStart, nil)
	take := func(step string) {
		if turn.Mark != nil {
			marks[turn.Mark.Label] = turn.Mark
		}
		state, target := turn.State, story.EngineGo
		if label, ok := strings.CutPrefix(step, "<"); ok {
			state, target = marks[label].State, marks[label].ID
		} else if n, err := strconv.Atoi(step); err == nil {
			target = story.EngineChoice(n)
		}
		if turn, err = e.Step(state, target, turn.Vars); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range c.Before {
		take(step)
	}
	e = engine(c.Edited)
	state, exact, _, err := e.Carry(turn.State)
	if err != nil {
		t.Fatal(err)
	}
	if !exact {
		return []string{"not exact"}
	}
	turn.State = state
	for _, step := range c.After {
		take(step)
		for _, l := range turn.Lines {
			if _, said, ok := strings.Cut(l, ":** "); ok {
				out = append(out, said)
			}
		}
	}
	return out
}

// Reading a play again keeps its place, in both alike, also on an edited
// story or, in the web player, in another language: the branch of two
// choices with one label, and the checkpoint a rewind led to.
func TestWebChatCarry(t *testing.T) {
	const top = ":: Start\n[chat Alice]\nAlice: Which way?\n"
	const ways = top + "[[Wait|Gate]]\n[[Wait|Pond]]\n\n:: Gate\nAlice: At the gate.\n[wait 1s]\nAlice: Gate it is.\n[ending Gate]\n\n:: Pond\nAlice: At the pond.\n[wait 1s]\nAlice: Pond it is.\n[ending Pond]\n"
	const days = top + `[checkpoint Day 2]
Alice: Two.
[wait 1s]
[checkpoint Day 3]
<<set $found = 1>>
[[Left|Shed]]
[[Right|Shed]]

:: Shed
<<set $found = $found + 1>>
Alice: $found apples.
[ending Done]
`
	edit := func(s string, oldnew ...string) string { return strings.NewReplacer(oldnew...).Replace(s) }
	back := []string{".", ".", ".", "0", "<Day 3"}
	cases := []struct {
		name string
		carriedChat
		want string
	}{
		{"unchanged", carriedChat{Story: ways, Edited: ways, Before: []string{"1"}, After: []string{"."}}, "Pond it is."},
		{"edited", carriedChat{Story: ways, Edited: edit(ways, "Which", "What"), Before: []string{"1"}, After: []string{"."}}, "Pond it is."},
		{"not taken yet", carriedChat{Story: ways, Edited: edit(ways, "Which", "What"), After: []string{"1", "."}}, "At the pond. Pond it is."},
		{"moved", carriedChat{Story: edit(ways, "[[Wait|Gate]]", "[[Go|Gate]]"), Edited: edit(ways, "[[Wait|Gate]]", "[[Go|Gate]]\n[[Stay|Gate]]"), Before: []string{"1"}, After: []string{"."}}, "Pond it is."},
		{"one of two", carriedChat{Story: ways, Edited: edit(ways, "[[Wait|Gate]]", "[[Go|Gate]]\n[[Wait|Gate]]", "[[Wait|Pond]]", "[[Wait|Pond]]"), Before: []string{"0"}}, "not exact"},
		{"the other put in before", carriedChat{Story: ways, Edited: edit(ways, "[[Wait|Gate]]", "[[Go|Gate]]\n[[Wait|Gate]]"), Before: []string{"1"}}, "not exact"},
		{"itself reworded", carriedChat{Story: ways, Edited: edit(ways, "[[Wait|Pond]]", "[[Stay|Pond]]"), Before: []string{"1"}}, "not exact"},
		{"reworded", carriedChat{Story: ways, Edited: edit(ways, "[[Wait|Pond]]", "[[Stay|Pond]]"), Before: []string{"0"}, After: []string{"."}}, "Gate it is."},
		{"back", carriedChat{Story: days, Edited: edit(days, "Two.", "Two!"), Before: back, After: []string{"0"}}, "2 apples."},
		{"back twice", carriedChat{Story: days, Edited: edit(days, "Two.", "Two!"), Before: append(slices.Clone(back), "1", "<Day 2", ".", "."), After: []string{"0"}}, "2 apples."},
		{"back, a day put in", carriedChat{Story: days, Edited: edit(days, "Alice: Two.", "Alice: Two.\n[checkpoint Day 2b]\nAlice: Hm."), Before: back, After: []string{"0"}}, "2 apples."},
		{"back, in other words", carriedChat{Story: days, Edited: edit(days, "Day ", "Tag ", "[[Left", "[[Links", "[[Right", "[[Rechts"), Before: back, After: []string{"0"}}, "2 apples."},
		{"back to one taken out", carriedChat{Story: days, Edited: edit(days, "[checkpoint Day 3]\n", ""), Before: back}, "not exact"},
	}
	var in []carriedChat
	for _, c := range cases {
		in = append(in, c.carriedChat)
	}
	old := carriedChat{Story: days, Edited: edit(days, "Two.", "Two!"), Before: []string{".", ".", ".", "0", "<Day 2"}, After: []string{".", ".", "0"}, Old: true}
	b, err := json.Marshal(append(in, old))
	if err != nil {
		t.Fatal(err)
	}
	var got [][]string
	webChat(t, webChatCarry, &got, string(b))
	for i, c := range cases {
		if s := strings.Join(chatCarry(t, c.carriedChat), " "); s != c.want {
			t.Errorf("%s: storyengine %q, want %q", c.name, s, c.want)
		}
		if s := strings.Join(got[i], " "); s != c.want {
			t.Errorf("%s: the player %q, want %q", c.name, s, c.want)
		}
	}
	if s := strings.Join(got[len(cases)], " "); s != "2 apples." {
		t.Errorf("a play saved before: %q", s)
	}
}

// TestWebInkNumbers: the web player's own ink engine writes a number with
// a point as storyengine's does.
func TestWebInkNumbers(t *testing.T) {
	const doc = `{"inkVersion":21,"root":[["ev",0.0001,"out","/ev","^ ","ev",0.00001,"out","/ev","^ ","ev",0.000015,"out","/ev","^ ","ev",1234567.0,"out","/ev","^ ","ev",12345678.0,"out","/ev","\n","end",null],"done",null],"listDefs":{}}`
	p, err := ink.Load([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	s, err := ink.New(p)
	if err != nil {
		t.Fatal(err)
	}
	want, err := s.Continue()
	if err != nil {
		t.Fatal(err)
	}
	var got string
	webChat(t, "console.log(JSON.stringify(new INKPLAY.Play(INKPLAY.load(INKPLAY.parseJson(process.argv[2]))).next()));", &got, doc)
	if got != want || !strings.Contains(got, "0.0001 1E-05 1.5E-05 1234567 1.234568E+07") {
		t.Errorf("got %q, want storyengine's %q", got, want)
	}
}

// TestWebNumberFinite: the player's sums keep no number JSON can't hold
// either, and are the bot's.
func TestWebNumberFinite(t *testing.T) {
	sets := []string{`$x = "inf" - 7`, `$x = "nan" * 7`, `$x = "1e999" - 7`, `$x = "12" - 7`, `$x *= $big`, `$x /= 0.001`, `$x += $x`, `$x -= 7`, `$x = [$big * $big]`}
	list, err := json.Marshal(sets)
	if err != nil {
		t.Fatal(err)
	}
	var got []any
	webChat(t, `console.log(JSON.stringify(JSON.parse(process.argv[2]).map((s) => { const e = { vars: { big: 1e300, x: 1e306 }, temp: {} }; tweeApply(tweeSets(s)[0], e); return e.vars.x; })));`, &got, string(list))
	for i, set := range sets {
		s, err := story.ParseSet(set)
		if err != nil {
			t.Fatal(err)
		}
		v := story.Vars{"big": 1e300, "x": 1e306}
		if s[0].Apply(v); !reflect.DeepEqual(got[i], v["x"]) {
			t.Errorf("%s: %v, the bot's %v", set, got[i], v["x"])
		}
	}
}

// starterStory is the story docs/campfire/first-story.md begins with.
func starterStory(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("starter/base-camp_en.twee")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// guideStory has each form of [set …] and [if …] that docs/campfire/chat-format.md lists.
const guideStory = `:: Start
[group Garden keepers: Alice, Bob]
[if trust < 1]
Alice: A number never set is 0.
[end if]
[if not has_key]
Bob: No key yet.
[end if]
[set has_key]
[set trust to 3]
[set trust + 1]
[set trust - 2]
[set pet to "Rose"]
[if has_key and trust is 2]
Alice: Come here, $pet!
[if pet is "Rose"]
Bob: $pet has the key.
[else]
Bob: Who?
[end if]
[else if trust > 0]
Alice: Not this one.
[else]
Alice: Nor this.
[end if]
[[Go in]]
[if trust >= 5 or pet is not "Rose"]
[[Never offered|Go in]]
[end if]

:: Go in
[ask cat What is the other's name?]
[if cat is "Tom"]
Alice: Hello, $cat.
[end if]
[ending Dusk]
`
