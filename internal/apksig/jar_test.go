package apksig

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/apksig/apksigtest"
)

// TestJAR checks the older signature, with and without attributes, and
// what is said of an app changed after it was signed.
func TestJAR(t *testing.T) {
	for _, attrs := range []bool{false, true} {
		var j struct {
			files []string
			sha   string
		}
		j.files, j.sha = apksigtest.JAR(t, []string{"classes.dex", "code", "assets/story.txt", "Hello there, Bob."}, attrs)
		with := func(name, text string) []byte { // the app with one file's text changed, or a file more
			f := append([]string{}, j.files...)
			for i := 0; i < len(f); i += 0x02 {
				if f[i] == name {
					f[i+0x01] = text
					return apksigtest.Zip(t, f)
				}
			}
			return apksigtest.Zip(t, append(f, name, text))
		}
		sf := j.files[7]
		at, to := strings.Index(j.files[5], "Name: classes.dex"), strings.Index(j.files[5], "Name: assets/")
		less := j.files[5][:at] + j.files[5][to:]
		for _, c := range []struct {
			name string
			b    []byte
			want error
		}{
			{"whole", apksigtest.Zip(t, j.files), nil},
			{"a changed file", with("assets/story.txt", "Hello there, Eve."), ErrChanged},
			{"a file more", with("assets/more.txt", "Hello."), ErrChanged},
			{"a file less", apksigtest.Zip(t, j.files[2:]), ErrChanged},
			{"a file twice", apksigtest.Zip(t, append(append([]string{}, j.files...), j.files[:2]...)), ErrChanged},
			{"another list of files", with("META-INF/MANIFEST.MF", j.files[5]+"Name: x\r\nSHA-256-Digest: AAAA\r\n\r\n"), ErrChanged},
			{"another list of digests", with("META-INF/CERT.SF", sf+"Name: x\r\n\r\n"), ErrChanged},
			{"no list of files", append([]byte{}, apksigtest.Zip(t, append(append([]string{}, j.files[:4]...), j.files[6:]...))...), ErrChanged},
			{"something in front", append([]byte("dex\n"), apksigtest.Zip(t, j.files)...), ErrChanged},
			{"a file more beside the signature", with("META-INF/more.txt", "Hello."), ErrChanged},
			{"a new line in the list's head", with("META-INF/MANIFEST.MF", "Built-By:Bob\r\n"+j.files[5]), nil},
			{"a file less, and out of the list", apksigtest.Zip(t, append([]string{"assets/story.txt", j.files[3], "META-INF/MANIFEST.MF", less}, j.files[6:]...)), ErrChanged},
			{"no signature", apksigtest.Zip(t, j.files[:4]), ErrUnsigned},
		} {
			certs, err := Check(bytes.NewReader(c.b), int64(len(c.b)), func(s string) bool { return s == j.sha })
			if !errors.Is(err, c.want) || c.want == nil && (err != nil || len(certs) != 1 || certs[0] != j.sha) {
				t.Errorf("attributes %v, %s: %v, %v", attrs, c.name, certs, err)
			}
		}
		b := apksigtest.Zip(t, j.files)
		if _, err := Check(bytes.NewReader(b), int64(len(b)), func(string) bool { return false }); !errors.Is(err, ErrOther) {
			t.Errorf("another's: %v", err)
		}
	}
}

// TestSections checks lists with other line ends and an odd head.
func TestSections(t *testing.T) {
	list := "\nManifest-Version: 1.0\nBuilt-By:Bob\nEmpty:\nodd\nBuilt-By: Al\n ice\n\nName: one\nX: long\n er\n\nName: two\nX: y\n\n"
	for _, end := range []string{"\n", "\r", "\r\n"} {
		head, files, err := sections([]byte(strings.ReplaceAll(list, "\n", end)))
		if err != nil || head.values["built-by"] != "Alice" || len(files) != 0x02 || files["one"].values["x"] != "longer" || files["two"].values["x"] != "y" {
			t.Errorf("%q: %v, %v, %v", end, head.values, files, err)
		}
	}
	if _, _, err := sections([]byte("A: b\n\nName: one\nX: y\nX: z\n\n")); err == nil {
		t.Error("a file's part says a thing twice, and is read")
	}
}

// FuzzCheck checks that no package, however damaged, stops the check.
func FuzzCheck(f *testing.F) {
	f.Add([]byte("PK\x05\x06"))
	f.Fuzz(func(t *testing.T, b []byte) {
		Check(bytes.NewReader(b), int64(len(b)), func(string) bool { return true })
		parsePKCS7(b)
		signersOf(b, true)
		sections(b)
	})
}
