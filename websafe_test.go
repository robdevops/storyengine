package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Story files made to hang the reader, fill the memory or take over the
// page do neither, in both players.
func TestHostileStories(t *testing.T) {
	head := ":: StoryTitle\nLamp\n\n:: Start\n[chat Alice]\n"
	list := "<<set $s to [1]>>\n" + strings.Repeat("<<set $s to [$s, $s]>>\n", 40)
	stories := map[string]string{
		"shown":  head + "<<display \"B\">>\nAlice: Hi.\n\n:: B\n" + strings.Repeat("<<display \"B\">>", 60) + "\n",
		"list":   head + list + "Alice: Hi $s\n",
		"text":   head + "[set s to \"ab\"]\n" + strings.Repeat("<<set $s to $s + $s>>\n", 40) + "Alice: $s\n",
		"stars":  head + "Alice: Hi " + strings.Repeat("*a ", 20000) + "\n",
		"strays": head + "[Bob joined]\n" + strings.Repeat("Alice: Hi.\n", 9000) + "[[Go on|Start]]\n",
		"names":  ":: StoryTitle\nLamp\n\n:: Start\n[chat constructor]\nconstructor: Hi.\n[chat toString]\ntoString: Hi.\n[group __proto__: Alice, valueOf]\n[Bob joined]\nvalueOf: Hi.\n",
	}
	for _, name := range []string{"shown", "list", "text", "names", "stars"} { // both players show the same
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name+".twee"), []byte(stories[name]), 0o600); err != nil {
			t.Fatal(err)
		}
		sameChats(t, dir, 1)
	}
	js, err := json.Marshal(stories)
	if err != nil {
		t.Fatal(err)
	}
	engine := map[string]string{"AndroidManifest.xml": "x", "assets/engine.js": "window.TAKEN = 1", "assets/waypoints_en.json": "{}", "assets/categories_en.json": "{}"}
	bare := map[string]string{"engine.js": "window.TAKEN = 1", "waypoints_en.json": "{}", "categories_en.json": "{}"}
	enc := func(m map[string]string) string { return base64.StdEncoding.EncodeToString([]byte(zipOf(t, m))) }
	var got []string
	webPage(t, "", fmt.Sprintf(`
const S = %s, zip = (b) => new File([Uint8Array.from(atob(b), (c) => c.charCodeAt(0))], "a.zip"), out = [], real = Date.now;
ask = async () => 1; await boot(); const busy = async (f) => { const t = performance.now(); try { await f(); } catch (e) { out.push("error: " + e.message); } return performance.now() - t < 9000 ? "quick" : "slow"; };
for (const k of Object.keys(S).sort()) { let n = 0; const how = await busy(async () => { await handleInput([{ file: new File([S[k]], k + ".twee") }]); await sleep(6000); }); out.push(k + " " + how + " " + CS.on + " " + (CS.S && CS.S.title) + " " + $("#startMsg").textContent.slice(0, 80) + CS.chats.map((c) => c.id + (c.group ? ":" + c.people.join("+") : "") + "=" + CS.log[c.id].filter((m) => m.who).length).join()); }
out.push(await busy(() => handleInput([{ file: new File([%q + "Alice: " + "<<".repeat(150000)], "long.twee") }])) + " " + /too long to read/.test($("#startMsg").textContent + $("#toasts").textContent));
// an ink line that never ends
const ink = JSON.stringify({ inkVersion: 21, root: [["^[chat Alice]", "\n", { "->": "k" }, null], "done", { k: ["^a", { "->": "k" }, null] }], listDefs: {} });
out.push(await busy(() => handleInput([{ file: new File([ink], "round.json") }])));
// a program passed off as a published story, and one from a file
const answers = []; confirmBox = async (text) => { answers.push(text.slice(0, 34)); return false; };
for (const [z, pub] of [[%q, "s1"], [%q, "s1"], [%q, ""]]) { await handleInput([{ file: zip(z) }], pub); out.push(!window.TAKEN + " " + answers.splice(0).join()); }
confirmBox = async () => true; await handleInput([{ file: zip(%q) }]); out.push("asked " + window.TAKEN);
// a zip that says less than it holds
const b = Uint8Array.from(atob(%q), (c) => c.charCodeAt(0)), v = new DataView(b.buffer); for (let i = 0; i < b.length - 4; i++) if (v.getUint32(i, true) === 0x02014b50) v.setUint32(i + 24, 100, true);
await handleInput([{ file: new File([b], "big.zip") }]); out.push(($("#startMsg").textContent + $("#toasts").textContent).slice(-150));
// a published story of the same name has a place of its own
const lamp = (t) => new File([%q + "Alice: " + t + "\n"], "lamp.twee"); await handleInput([{ file: lamp("Mine.") }]); const mine = G.gameId; await sleep(6000); await handleInput([{ file: lamp("Theirs.") }], "s1"); const theirs = G.gameId; await sleep(6000); await handleInput(mine); await sleep(6000);
out.push([mine !== theirs, theirs.endsWith("@s1"), G.gameId === mine, CS.S.src.lines.length, said().join()].join(" ")); await handleInput(theirs); await sleep(6000); out.push([G.gameId === theirs, said().join()].join(" "));
// a story that stopped the player twice doesn't open by itself again
await sleep(8000); out.push(String(lsGet("opening"))); lsSet("opening", "2"); await bootStory(); out.push(!$("#start").hidden + " " + $("#startMsg").textContent.slice(0, 35));
return out;`, js, head, enc(engine), enc(bare), enc(engine), enc(engine), enc(map[string]string{"a.twee": head + strings.Repeat("Alice: Hi.\n", 20000)}), head), &got)
	want := []string{
		"list quick true Lamp Alice=1", "names quick true Lamp constructor=1,toString=1,__proto__:Alice+valueOf+Bob=1", "shown quick true Lamp Alice=1",
		"stars quick true Lamp Alice=1", "strays quick true Lamp Alice=", "text quick true Lamp Alice=1",
		"quick true", "quick", "true ", "true ", "true This game has a program of its own", "asked 1", "damaged archive entry: a.twee",
		"true true true 2 Mine.", "true Theirs.", "null", "true The last story stopped the player t",
	}
	if len(got) > 4 && strings.HasPrefix(got[4], want[4]) { // (how far it got depends on the clock)
		want[4] = got[4]
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
