package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// restamp is the slim copy b, stamped slimStamp(), with comment as its
// zip comment in place of the stamp.
func restamp(t *testing.T, b []byte, comment string) []byte {
	t.Helper()
	stamp := slimStamp()
	if !strings.HasSuffix(string(b), stamp) {
		t.Fatalf("copy not stamped %q", stamp)
	}
	out := append([]byte(nil), b[:len(b)-len(stamp)]...)
	at := len(out) - 22 // the end of the central directory
	out[at+20], out[at+21] = byte(len(comment)), byte(len(comment)>>8)
	return append(out, comment...)
}

// unlisted is the slim copy b without its list of the files left out
// (slimList), as copies were made before they held one.
func unlisted(t *testing.T, b []byte) []byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, f := range zr.File {
		if err := zw.Copy(f); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.SetComment(zr.Comment); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// TestSlimRevision: a slim copy is stamped with slimRevision in its zip
// comment, and plays the same as the full package. A copy without its
// list of the files left out (made before copies held one) of an older
// revision is noted, at every level of check and in the bot's log, once;
// one of today's, an unstamped one named as slim names it (revision 1),
// and a full package are not.
func TestSlimRevision(t *testing.T) {
	src := t.TempDir()
	writeFiles(t, src, map[string]string{"alice.apk": withJunk(t, facesApp(t))})
	full := filepath.Join(src, "alice.apk")
	dir := t.TempDir()
	copyPath := filepath.Join(dir, "alice.slim.zip")
	if out, code := slimOut(full, "-o", copyPath); code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	z, err := zip.OpenReader(copyPath)
	if err != nil {
		t.Fatal(err)
	}
	if z.Comment != slimStamp() {
		t.Errorf("comment %q, want %q", z.Comment, slimStamp())
	}
	z.Close()
	sameCheck(t, full, copyPath)
	listed, _ := os.ReadFile(copyPath)
	b := unlisted(t, listed)

	older := filepath.Join(t.TempDir(), "bob.zip")        // stamped, though not named as slim names a copy
	olderListed := filepath.Join(t.TempDir(), "erin.zip") // an older revision, with its list: not noted
	unstamped := filepath.Join(t.TempDir(), "carol.slim.zip")
	plain := filepath.Join(t.TempDir(), "dave.zip")
	for path, data := range map[string][]byte{older: restamp(t, b, slimStampPrefix+"0"), unstamped: restamp(t, b, ""), plain: restamp(t, b, ""), olderListed: restamp(t, listed, slimStampPrefix+"0")} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		path      string
		rev       int
		slim, old bool
	}{{copyPath, slimRevision, true, false}, {older, 0, true, true}, {olderListed, 0, true, false}, {unstamped, 1, true, false}, {plain, 1, false, false}, {full, 1, false, false}} {
		rev, slim := slimRevisionOf(c.path)
		if slim != c.slim || slim && rev != c.rev {
			t.Errorf("%s: revision %d %t, want %d %t", c.path, rev, slim, c.rev, c.slim)
		}
		note := c.path + ": " + slimStaleText
		for _, flag := range []string{"-q", "-v"} {
			out, code := checkOut(flag, c.path)
			if code != 0 || strings.Count(out, note) != btoi(c.old) || !c.old && strings.Contains(out, slimStaleText) {
				t.Errorf("check %s %s: %d\n%s", flag, c.path, code, out)
			}
		}
	}
	if _, code := checkOut("-q", older); code != 0 {
		t.Errorf("an older copy fails check")
	}

	r := newRig(t, nil)
	for name, data := range map[string][]byte{"bob.zip": restamp(t, b, slimStampPrefix+"0"), "alice.slim.zip": b, "carol.zip": restamp(t, listed, slimStampPrefix+"0")} {
		if err := os.WriteFile(filepath.Join(r.s.cfg.StoryDir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	logs := r.logs.String()
	if strings.Count(logs, "bob.zip: "+slimStaleText) != 1 || strings.Count(logs, slimStaleText) != 1 {
		t.Errorf("log:\n%s", logs)
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
