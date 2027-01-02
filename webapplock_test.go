package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestAppLock: the Android app's page runs its own script and no other,
// in an app made with one skin from the ready-made one too, whose page is
// changed after it was locked.
func TestAppLock(t *testing.T) {
	player := ownPlayer(t)
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	run := func(in any, script string) []byte {
		t.Helper()
		b, _ := json.Marshal(in)
		cmd := exec.Command(node, "-e", `const i = JSON.parse(require("fs").readFileSync(0, "utf8")); (async () => { process.stdout.write(await (async () => {`+script+`})()); })();`)
		var stderr bytes.Buffer
		cmd.Stdin, cmd.Stderr = bytes.NewReader(b), &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%v: %s", err, stderr.String())
		}
		return out
	}
	locked := run(string(player), `return require("./scripts/applock.js").applock(i);`)
	one := run(apkBase(t, "x", string(locked)), `const a = require("./site/apk.js"), { inkIn, storyPage } = require("./site/oneskin.js"), enc = new TextEncoder(), base = new Uint8Array(Buffer.from(i, "base64"));
const files = [{ name: "gate_en.twee", data: enc.encode(":: Start\n[chat Alice]\nAlice: Hi.\n") }], r = await a.build({ base, files, name: "Gate", icon: enc.encode("icon"), skin: "neon", ink: inkIn(files), page: storyPage({ skin: "neon", ink: inkIn(files) }) }), again = await a.remake({ base, story: r.zip, app: r.app, page: storyPage(r.app) });
if (r.app.ink !== false) throw new Error("the app plays ink");
if (Buffer.compare(Buffer.from(r.apk), Buffer.from(again))) throw new Error("a reader's browser makes another app");
const b = Buffer.from(r.apk), at = b.indexOf("<!DOCTYPE html>"), end = b.indexOf("</html>", at); return b.subarray(at, end + 7);`)
	if len(one) >= len(locked) {
		t.Error("the other skins are still there")
	}
	if bytes.Contains(one, []byte("inkVersion\" in")) || bytes.Contains(one, []byte(`id="inklicence"`)) {
		t.Error("the player of ink is still there")
	}
	for name, page := range map[string][]byte{"whole": locked, "one skin": one} {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "app"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "app", "index.html"), page, 0o600); err != nil {
			t.Fatal(err)
		}
		var got struct {
			Runs         bool
			Error, Taken string
		}
		sitePage(t, dir, "app", `
for (let n = 0; n < 50 && !document.querySelector("#start h1, #start .tabs, #startMsg")?.textContent.trim(); n++) await new Promise((r) => setTimeout(r, 100));
const s = document.createElement("script"); s.textContent = "window.taken = 'by a script in the page'"; document.head.append(s);
document.body.insertAdjacentHTML("beforeend", "<img src='x:' onerror=\"window.taken = 'by a handler'\">"); await new Promise((r) => setTimeout(r, 300));
return { runs: !!document.querySelector("#start:not([hidden])") && !!document.querySelector("#pick, #start button")?.textContent, taken: window.taken || "" };`, &got)
		if !got.Runs || got.Taken != "" || got.Error != "" {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
