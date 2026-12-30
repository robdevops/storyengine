package main

import (
	"archive/zip"
	"bytes"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestWebPhone opens a hosted story as on a computer, where it is in a
// phone that the story's own style sheet dresses but can't cover the
// screen with, and as on a phone, where the screen is all there is.
func TestWebPhone(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	site := t.TempDir()
	if b, err := exec.Command(node, "scripts/site.js", site).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	page, err := os.ReadFile(filepath.Join(site, "example", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(site, "play", "index.html")); err != nil || bytes.Contains(b, []byte(`el("phglass"`)) {
		t.Errorf("the player for the reader's own stories has a phone around it: %v", err)
	}
	page = pageRules.ReplaceAll(page, nil)
	const bad = `
.phone { display: none !important; opacity: 0 !important; transform: scale(0) !important; animation: gone 1s forwards; --wide: 1px }
.phone-screen { visibility: hidden !important; clip-path: circle(0) !important; z-index: -5 !important }
.phone-case, .phone-room { z-index: 99999 !important; position: fixed !important; inset: 0 !important; pointer-events: auto !important; background: red !important }
.phone-case::before { content: ""; position: fixed; inset: 0; z-index: 99999; pointer-events: auto }
.phone iframe, .phone-screen * { display: none !important }
.phone-room ~ * { display: none !important }
@keyframes gone { to { opacity: 0; visibility: hidden } }
`
	story := func(bad string) []byte {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		for _, n := range []string{"field-notes_en.twee", "media/leaf.png", "media/pencil.mp3", "media/skin.css"} {
			data, err := os.ReadFile(filepath.Join("testdata", "field-notes", n))
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(n, ".css") {
				data = append(data, bad...)
			}
			w, _ := z.Create("field-notes/" + n)
			w.Write(data)
		}
		z.Close()
		return b.Bytes()
	}
	const look = `<script>addEventListener("load", async () => {
  if (window.top !== window) return;
  const wait = (f) => new Promise((ok) => { const end = Date.now() + 20000, go = () => (f() || Date.now() > end ? ok() : setTimeout(go, 50)); go(); });
  const ph = () => document.querySelector("#ph"), f = () => document.querySelector("#ph iframe"), cs = () => (f() ? f().contentDocument : document).querySelector("#cs");
  await wait(() => cs() && !cs().hidden && (!ph() || (document.getElementById("phSheet") && document.getElementById("phSheet").sheet.cssRules.length)));
  await new Promise((ok) => setTimeout(ok, 1500));
  const out = { phone: !!ph(), played: !!cs() && !cs().hidden, title: document.title };
  if (ph()) {
    const g = f().getBoundingClientRect(), s = (x) => getComputedStyle(ph().querySelector(x));
    Object.assign(out, { look: ph().className, wide: g.width, tall: g.height, top: document.elementFromPoint(g.x + g.width / 2, g.y + g.height / 2) === f() && document.elementFromPoint(g.right - 30, g.y + 30) === f(),
      seen: ["visibility", "opacity", "transform", "clipPath", "display"].map((k) => (s(".phglass")[k] === s(".phcase")[k] ? s(".phcase")[k] : "differs")).join(", "), inner: f().contentWindow.innerWidth, case: s(".phcase").paddingLeft });
    const as = (...a) => { window.campfireLook(...a); return ph().className + " " + (ph().querySelectorAll(".phroom > *").length > 0); };
    out.rooms = [as("xitter", {}, true), as("xitter", {}, true, true), as("walnut", {}, false, true)].join(", ");
  }
  fetch("/result", { method: "POST", body: JSON.stringify(out) });
});</script>`
	type got struct {
		Phone, Played, Top             bool
		Title, Look, Seen, Case, Rooms string
		Wide, Tall, Inner              float64
	}
	see := func(bad, window string) (g got) {
		data := story(bad)
		chromePage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/":
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Write(bytes.Replace(page, []byte("</body>"), []byte(look+"</body>"), 1))
			case "/story.zip":
				w.Write(data)
			default:
				http.NotFound(w, r)
			}
		}), &g, "--window-size="+window, "--screen-info={"+strings.Replace(window, ",", "x", 1)+"}")
		return g
	}
	g := see("", "1280,900")
	if !g.Phone || !g.Played || !g.Top || !strings.HasPrefix(g.Look, "plain on") || g.Case != "44px" || g.Wide < 320 || g.Wide > 440 || g.Inner != g.Wide || g.Tall < 500 || !strings.Contains(g.Title, "ield") {
		t.Errorf("on a computer: %+v", g)
	}
	// (a room behind the plain phone makes way for a story's own look, a phone of another kind doesn't)
	if g.Rooms != "xitter on dark true, plain on dark false, walnut on true" {
		t.Errorf("the rooms: %s", g.Rooms)
	}
	if h := see(bad, "1280,900"); !h.Played || !h.Top || h.Wide != 320 || h.Seen != "visible, 1, none, none, block" {
		t.Errorf("a story's rules hide or cover the screen: %+v", h)
	}
	if g := see("", "400,800"); g.Phone || !g.Played {
		t.Errorf("on a phone: %+v", g)
	}
}
