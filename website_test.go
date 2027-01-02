package main

import (
	"archive/zip"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestSite builds campfires.ink and follows the home page's links: to a file
// of the site, or to a file and heading of this repo. The lines it teaches
// must be lines a story can have.
func TestSite(t *testing.T) {
	t.Run("without the stories library", func(t *testing.T) { testSite(t, "", "index.html", "app/index.html") })
	t.Run("with it", func(t *testing.T) {
		testSite(t, "https://stories.campfires.ink", "index.html", "app/index.html", "publish/index.html", "stories/index.html", "admin/index.html", "404.html")
	})
}

func testSite(t *testing.T, library string, names ...string) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	const all = -1 // every match
	out := t.TempDir()
	cmd := exec.Command(node, "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY="+library)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	exists := func(name string) bool { _, err := os.Stat(name); return err == nil }
	pages := map[string]string{}
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		pages[name] = string(b)
		if name != "index.html" { // (the lock comes before any script)
			if before, _, _ := strings.Cut(string(b), "<script"); !strings.Contains(before, `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self' 'sha256-`) {
				t.Errorf("%s: no lock on its scripts", name)
			}
		}
		if s := string(b); strings.Contains(s, "LIBRARY") || strings.Contains(s, "<!--") || library == "" && strings.Contains(s, "publish/") {
			t.Errorf("%s: something of the library is left in it", name)
		}
	}
	// ink is played where any story can come, and nowhere else
	for name, want := range map[string]bool{"play/index.html": true, "reader.html": true, "write/play.html": false, "starter/index.html": false, "example/index.html": false} {
		b, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(b), `id="inklicence"`); got != want || strings.Contains(string(b), "const INKPLAY = null;") == want {
			t.Errorf("%s: plays ink %v, want %v", name, got, want)
		}
	}
	// a page names the player in its frame by its version, or a reload shows a browser's older one
	for _, name := range []string{"write/index.html", "de/write/index.html", "app/index.html", "de/app/index.html"} {
		b, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`<iframe [^>]*src="[./a-z]*(?:play|reader)\.html\?v=[0-9a-f]{10}"`).Match(b) {
			t.Errorf("%s: no version on the player in its frame", name)
		}
	}
	page := pages["index.html"]
	for name, page := range pages {
		ids := map[string]bool{} // (a script finds only the first of two parts with one id)
		for _, m := range regexp.MustCompile(`<[a-z][^>]* id="([^"${]*)"`).FindAllStringSubmatch(page, all) {
			if ids[m[1]] {
				t.Errorf("%s: two parts with the id %s", name, m[1])
			}
			ids[m[1]] = true
		}
		for _, m := range regexp.MustCompile(`(?:href|src)="([^"]*)"`).FindAllStringSubmatch(page, all) {
			link := m[1]
			file, frag, _ := strings.Cut(link, "#")
			file, _, _ = strings.Cut(file, "?") // (the version of a script or style, or the look of a story)
			if repo, ok := strings.CutPrefix(file, "https://github.com/robdevops/storyengine/blob/main/"); ok {
				doc, err := os.ReadFile(repo)
				if err != nil || frag != "" && !strings.Contains(headings(string(doc)), "\n"+frag+"\n") {
					t.Errorf("%s: no such file or heading", link)
				}
			} else if file == "" {
				if !strings.Contains(page, `id="`+frag+`"`) {
					t.Errorf("%s: no such part", link)
				}
			} else if link := strings.TrimPrefix(file, "/"); link != file {
				if !exists(filepath.Join(out, link)) {
					t.Errorf("%s: no such file", file)
				}
			} else if !strings.Contains(file, ":") {
				if at := filepath.Join(out, filepath.Dir(name), file); !exists(at) || at == out && frag != "" && !strings.Contains(pages["index.html"], `id="`+frag+`"`) {
					t.Errorf("%s: no such file or part", link)
				}
			}
		}
	}

	for name, want := range map[string][]string{
		"starter": {"starter/base-camp.ink", "starter/base-camp_en.twee", "starter/media/base-camp.png"},
		"example": {"between-floors/between-floors_en.twee", "between-floors/between-floors_en.twee.fix.de.json", "between-floors/media/dial.mp4"},
	} {
		z, err := zip.OpenReader(filepath.Join(out, name, "story.zip"))
		if err != nil {
			t.Fatal(err)
		}
		has := map[string]bool{}
		for _, f := range z.File {
			has[f.Name] = true
			if strings.Contains(f.Name, "results") {
				t.Errorf("%s has %s", name, f.Name)
			}
		}
		for _, n := range want {
			if !has[n] {
				t.Errorf("%s has no %s", name, n)
			}
		}
		z.Close()
	}

	_, table, _ := strings.Cut(page, "<table>")
	table, _, _ = strings.Cut(table, "</table>")
	text := ":: Start\n[chat Alice]\nAlice: Hello.\n"
	for _, m := range regexp.MustCompile(`<tr><td>(.*?)</td>`).FindAllStringSubmatch(table, all) {
		for _, c := range regexp.MustCompile(`<code>(.*?)</code>`).FindAllStringSubmatch(m[1], all) {
			if line := html.UnescapeString(c[1]); !strings.HasPrefix(line, "[[") && !strings.HasPrefix(line, "[ending") {
				text += line + "\nAlice: So.\n"
			}
		}
	}
	text += "[[Ring the bell|Hall]]\n\n:: Hall\nAlice: Here.\n[ending The hedgehog: You let it stay.]\n"
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"lines_en.twee": text})
	pic, err := os.ReadFile("starter/media/base-camp.png")
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, filepath.Join(dir, "media"), map[string]string{"gate.png": string(pic)})
	var got strings.Builder
	checkFiles([]string{"-v", dir}, &got)
	if s := got.String(); !strings.Contains(s, "lines_en.twee: ok") {
		t.Errorf("the page's lines: %s", s)
	}
}

// headings are the addresses GitHub gives a page's headings, a line each.
func headings(md string) string {
	out := "\n"
	for _, m := range regexp.MustCompile(`(?m)^#+ (.*)$`).FindAllStringSubmatch(md, -1) {
		out += strings.ReplaceAll(regexp.MustCompile(`[^a-z0-9 _-]`).ReplaceAllString(strings.ToLower(m[1]), ""), " ", "-") + "\n"
	}
	return out
}
