package main

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The docs are two paths from the README: the bots' and Campfire's. A page
// of one links to no page of the other.
func docPath(f string) string {
	switch {
	case strings.HasPrefix(f, "docs/bots/"):
		return "bots"
	case strings.HasPrefix(f, "docs/campfire/"), strings.HasPrefix(f, "web/"), strings.HasPrefix(f, "mobile/"),
		strings.HasPrefix(f, "library/"):
		return "campfire"
	}
	return ""
}

var (
	docLink   = regexp.MustCompile(`\]\(([^()\s]+)\)`)
	docAnchor = regexp.MustCompile(`<a id="([^"]+)">`)
	docFence  = regexp.MustCompile("(?ms)^ *```.*?^ *```$")
	docCode   = regexp.MustCompile("`[^`\n]*`")
	docNamed  = regexp.MustCompile(`\b(?:docs|web|mobile|library)/[\w./-]*\w\.md(?:#[\w-]+)?`)
)

// Pages that moved, kept so that old links still lead somewhere.
var docMoved = map[string]bool{"docs/AUTHORS.md": true, "docs/FORMAT.md": true, "docs/DETAILS.md": true}

const docHome = "https://github.com/robdevops/storyengine/blob/main/"

func tracked(t *testing.T) []string {
	b, err := exec.Command("git", "ls-files", "-z", "-co", "--exclude-standard").Output()
	if err != nil {
		t.Skip("no git:", err)
	}
	var out []string
	for _, f := range strings.Split(string(b), "\x00") {
		if _, err := os.Stat(f); f != "" && err == nil {
			out = append(out, f)
		}
	}
	return out
}

// docFault says what is wrong with a link to the path and heading, or "".
func docFault(to, head string) string {
	st, err := os.Stat(filepath.FromSlash(to))
	if err != nil {
		return "no such file"
	}
	if head == "" || st.IsDir() || !strings.HasSuffix(to, ".md") {
		return ""
	}
	b, err := os.ReadFile(to)
	if err != nil {
		return err.Error()
	}
	s := string(b)
	for _, a := range docAnchor.FindAllStringSubmatch(s, -1) {
		if a[1] == head {
			return ""
		}
	}
	if !strings.Contains(headings(docFence.ReplaceAllString(s, "")), "\n"+head+"\n") {
		return "no such heading"
	}
	return ""
}

func TestDocLinks(t *testing.T) {
	links := 0
	for _, f := range tracked(t) {
		if !strings.HasSuffix(f, ".md") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := docCode.ReplaceAllString(docFence.ReplaceAllString(string(b), ""), "`x`")
		for _, m := range docLink.FindAllStringSubmatch(s, -1) {
			to, head, _ := strings.Cut(m[1], "#")
			switch {
			case strings.HasPrefix(to, docHome):
				to = strings.TrimPrefix(to, docHome)
			case strings.Contains(to, ":"):
				continue
			case to == "":
				to = f
			default:
				to = path.Join(path.Dir(f), to)
			}
			links++
			if e := docFault(to, head); e != "" {
				t.Errorf("%s: link to %s: %s", f, m[1], e)
			}
			a, z := docPath(f), docPath(to)
			if a != "" && z != "" && a != z {
				t.Errorf("%s: a page for %s links to one for %s: %s", f, a, z, m[1])
			}
			if a == "campfire" && strings.HasPrefix(to, "GAMES") {
				t.Errorf("%s: a page for campfire links to %s, the bots' list", f, to)
			}
			if docMoved[to] && !docMoved[f] {
				t.Errorf("%s: link to a page that moved: %s", f, m[1])
			}
		}
	}
	if links < 100 {
		t.Errorf("only %d links found", links)
	}
}

// TestDocNames checks the pages that code, scripts and the site name.
func TestDocNames(t *testing.T) {
	for _, f := range tracked(t) {
		switch path.Ext(f) {
		case ".go", ".js", ".html", ".jsonc", ".yml", ".sh", ".py", ".xml", ".sql":
		default:
			continue
		}
		if f == "docs_test.go" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range docNamed.FindAllString(string(b), -1) {
			to, head, _ := strings.Cut(m, "#")
			if docMoved[to] {
				t.Errorf("%s names a page that moved: %s", f, m)
			} else if e := docFault(to, head); e != "" {
				t.Errorf("%s names %s: %s", f, m, e)
			}
		}
	}
}
