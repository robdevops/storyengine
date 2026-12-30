package apksig

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"
)

func der(t *testing.T, class, tag int, compound bool, parts ...[]byte) []byte {
	t.Helper()
	b, err := asn1.Marshal(asn1.RawValue{Class: class, Tag: tag, IsCompound: compound, Bytes: bytes.Join(parts, nil)})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func value(t *testing.T, v any) []byte {
	t.Helper()
	b, err := asn1.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// jar is a small app signed the older way, by a new key; with attributes
// if attrs is set.
type jar struct {
	files []string // names and texts, in turn
	sha   string
}

func jarOf(t *testing.T, attrs bool) jar {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	c := &x509.Certificate{SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "Bob"}, NotAfter: time.Now().Add(time.Hour)}
	cert, err := x509.CreateCertificate(rand.Reader, c, c, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	digest := func(b string) string { h := sha256.Sum256([]byte(b)); return base64.StdEncoding.EncodeToString(h[:]) }
	manifest, parts := "Manifest-Version: 1.0\r\n\r\n", ""
	files := []string{"classes.dex", "code", "assets/story.txt", "Hello there, Bob."}
	for i := 0; i < len(files); i += 0x02 {
		l := "Name: " + files[i] + "\r\nSHA-256-Digest: " + digest(files[i+0x01]) + "\r\n\r\n"
		manifest += l
		parts += "Name: " + files[i] + "\r\nSHA-256-Digest: " + digest(l) + "\r\n\r\n"
	}
	sf := "Signature-Version: 1.0\r\nSHA-256-Digest-Manifest: " + digest(manifest) + "\r\n\r\n" + parts

	seq := func(p ...[]byte) []byte { return der(t, asn1.ClassUniversal, asn1.TagSequence, true, p...) }
	set := func(p ...[]byte) []byte { return der(t, asn1.ClassUniversal, asn1.TagSet, true, p...) }
	in := func(tag int, p ...[]byte) []byte { return der(t, asn1.ClassContextSpecific, tag, true, p...) }
	data := asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}
	sha := seq(value(t, asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}), asn1.NullBytes)
	kind := seq(value(t, asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 0x01, 1}), asn1.NullBytes)
	sum := sha256.Sum256([]byte(sf))
	var signed []byte
	if attrs {
		list := bytes.Join([][]byte{
			seq(value(t, asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 3}), set(value(t, data))),
			seq(value(t, oidMessageDigest), set(value(t, sum[:]))),
		}, nil)
		signed = in(0, list)
		sum = sha256.Sum256(set(list))
	}
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(cert)
	if err != nil {
		t.Fatal(err)
	}
	signer := seq(value(t, 1), seq(parsed.RawIssuer, value(t, parsed.SerialNumber)), sha, signed, kind, value(t, sig))
	block := seq(value(t, oidSignedData), in(0, seq(value(t, 1), set(sha), seq(value(t, data)), in(0, cert), set(signer))))
	files = append(files, "META-INF/MANIFEST.MF", manifest, "META-INF/CERT.SF", sf, "META-INF/CERT.RSA", string(block))
	return jar{files, fingerprint(cert)}
}

func zipped(t *testing.T, files []string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for i := 0; i < len(files); i += 0x02 {
		w, err := z.Create(files[i])
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(files[i+0x01]))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestJAR checks the older signature, with and without attributes, and
// what is said of an app changed after it was signed.
func TestJAR(t *testing.T) {
	for _, attrs := range []bool{false, true} {
		j := jarOf(t, attrs)
		with := func(name, text string) []byte { // the app with one file's text changed, or a file more
			f := append([]string{}, j.files...)
			for i := 0; i < len(f); i += 0x02 {
				if f[i] == name {
					f[i+0x01] = text
					return zipped(t, f)
				}
			}
			return zipped(t, append(f, name, text))
		}
		sf := j.files[7]
		at, to := strings.Index(j.files[5], "Name: classes.dex"), strings.Index(j.files[5], "Name: assets/")
		less := j.files[5][:at] + j.files[5][to:]
		for _, c := range []struct {
			name string
			b    []byte
			want error
		}{
			{"whole", zipped(t, j.files), nil},
			{"a changed file", with("assets/story.txt", "Hello there, Eve."), ErrChanged},
			{"a file more", with("assets/more.txt", "Hello."), ErrChanged},
			{"a file less", zipped(t, j.files[2:]), ErrChanged},
			{"a file twice", zipped(t, append(append([]string{}, j.files...), j.files[:2]...)), ErrChanged},
			{"another list of files", with("META-INF/MANIFEST.MF", j.files[5]+"Name: x\r\nSHA-256-Digest: AAAA\r\n\r\n"), ErrChanged},
			{"another list of digests", with("META-INF/CERT.SF", sf+"Name: x\r\n\r\n"), ErrChanged},
			{"no list of files", append([]byte{}, zipped(t, append(append([]string{}, j.files[:4]...), j.files[6:]...))...), ErrChanged},
			{"something in front", append([]byte("dex\n"), zipped(t, j.files)...), ErrChanged},
			{"a file more beside the signature", with("META-INF/more.txt", "Hello."), ErrChanged},
			{"a new line in the list's head", with("META-INF/MANIFEST.MF", "Built-By:Bob\r\n"+j.files[5]), nil},
			{"a file less, and out of the list", zipped(t, append([]string{"assets/story.txt", j.files[3], "META-INF/MANIFEST.MF", less}, j.files[6:]...)), ErrChanged},
			{"no signature", zipped(t, j.files[:4]), ErrUnsigned},
		} {
			certs, err := Check(bytes.NewReader(c.b), int64(len(c.b)), func(s string) bool { return s == j.sha })
			if !errors.Is(err, c.want) || c.want == nil && (err != nil || len(certs) != 1 || certs[0] != j.sha) {
				t.Errorf("attributes %v, %s: %v, %v", attrs, c.name, certs, err)
			}
		}
		b := zipped(t, j.files)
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
