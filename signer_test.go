package main

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/story"
)

// signWith signs the APK b by the APK Signature Scheme v2, with a new key,
// and gives it with its certificate's SHA-256. The certificate says it is
// claim's, if one is given, as a forger's could.
func signWith(t *testing.T, b, claim []byte) ([]byte, []byte, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	c := &x509.Certificate{SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "Alice"}, NotAfter: time.Now().Add(time.Hour)}
	cert, err := x509.CreateCertificate(rand.Reader, c, c, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	if claim != nil {
		cert = claim
	}
	le := binary.LittleEndian
	end := bytes.LastIndex(b, []byte("PK\x05\x06"))
	dir := int(le.Uint32(b[end+16:]))
	var sums []byte
	pieces := 0
	for _, part := range [][]byte{b[:dir], b[dir:end], b[end:]} {
		for p := range slices.Chunk(part, 1<<20) {
			h := sha256.New()
			h.Write(le.AppendUint32([]byte{0xa5}, uint32(len(p))))
			h.Write(p)
			sums, pieces = h.Sum(sums), pieces+1
		}
	}
	digest := sha256.Sum256(append(le.AppendUint32([]byte{0x5a}, uint32(pieces)), sums...))
	sized := func(b ...[]byte) []byte {
		x := bytes.Join(b, nil)
		return append(le.AppendUint32(nil, uint32(len(x))), x...)
	}
	algo := le.AppendUint32(nil, 0x0103)
	signed := bytes.Join([][]byte{sized(sized(algo, sized(digest[:]))), sized(sized(cert)), sized()}, nil)
	h := sha256.Sum256(signed)
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, h[:])
	if err != nil {
		t.Fatal(err)
	}
	signer := sized(sized(sized(signed), sized(sized(algo, sized(sig))), sized(c.RawSubjectPublicKeyInfo)))
	pair := append(le.AppendUint64(nil, uint64(len(signer)+4)), append(le.AppendUint32(nil, 0x7109871a), signer...)...)
	size := le.AppendUint64(nil, uint64(len(pair)+24))
	block := bytes.Join([][]byte{size, pair, size, []byte("APK Sig Block 42")}, nil)
	out := bytes.Join([][]byte{b[:dir], block, b[dir:]}, nil)
	le.PutUint32(out[end+len(block)+16:], uint32(dir+len(block)))
	sha := sha256.Sum256(cert)
	return out, cert, hex.EncodeToString(sha[:])
}

// TestSignerNotes checks what is said of a game's package by who signed
// it: a copy of its maker's certificate without its key is no proof.
func TestSignerNotes(t *testing.T) {
	plain := []byte(appAPK(t, "com.alice.tales.one", map[string]string{"story_en.txt": ":: Start\nHello there, Bob.\n"}))
	signed, cert, sha := signWith(t, plain, nil)
	other, _, otherSHA := signWith(t, plain, nil)
	forged, _, _ := signWith(t, plain, cert)
	ms := []maker{{apps: []string{"com.alice."}, titles: []string{"Alice's Tales: Two"}, certs: []string{sha}}}
	tampered := bytes.Clone(signed)
	tampered[bytes.Index(tampered, []byte("classes.dex"))+len("classes.dex")] ^= 1
	unlike := bytes.Replace(bytes.Clone(signed), []byte("APK Sig Block 42"), []byte("APK Sig Block 41"), 1)
	bundle := func(files map[string][]byte) []byte {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		for _, n := range []string{"Payload/A.app/Info.plist", "Payload/A.app/story_en.txt", "assets/story_en.txt", "base.apk", "config.en.apk"} {
			if files[n] == nil {
				continue
			}
			w, err := z.Create(n)
			if err != nil {
				t.Fatal(err)
			}
			w.Write(files[n])
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	elsewhere := []byte(appAPK(t, "com.bob.tales", map[string]string{"story_en.txt": ":: Start\nHello.\n"}))
	manifest := string(axmltest.Manifest("com.alice.tales.one", true, false))
	stamped := bytes.Clone(plain)
	stamp := slimStamp()
	binary.LittleEndian.PutUint16(stamped[len(stamped)-0x02:], uint16(len(stamp)))
	stamped = append(stamped, stamp...)
	named := []*story.Story{{Title: "Alice's Tales: Two"}}
	for _, c := range []struct {
		name, file    string
		b             []byte
		sts           []*story.Story
		warning, note string
	}{
		{"official", "a.apk", signed, nil, "", "official: signed by"},
		{"another signer", "a.apk", other, nil, "with the certificate " + otherSHA, ""},
		{"a copied certificate", "a.apk", forged, nil, "doesn't fit its certificate", ""},
		{"a changed file", "a.apk", tampered, nil, "changed since", ""},
		{"no signing block", "a.apk", unlike, nil, "it isn't signed", ""},
		{"unsigned", "a.apk", plain, nil, "it isn't signed", ""},
		{"data after it", "a.apk", append(bytes.Clone(signed), 0), nil, "changed since", ""},
		{"official bundle", "a.zip", bundle(map[string][]byte{"base.apk": signed, "config.en.apk": signed}), nil, "", "official: signed by"},
		{"a bundle with one part of another", "a.zip", bundle(map[string][]byte{"base.apk": signed, "config.en.apk": other}), nil, "config.en.apk: it isn't signed by", ""},
		{"loose files beside an official app", "a.zip", bundle(map[string][]byte{"base.apk": signed, "assets/story_en.txt": []byte(":: Start\nChanged.\n")}), named, "it isn't signed", ""},
		{"under another id", "a.apk", elsewhere, named, "it isn't signed", ""},
		{"a maker not known", "a.apk", elsewhere, nil, "", "isn't known: it isn't signed"},
		{"a slim copy", "a.zip", stamped, nil, "", "a slim copy has no signature"},
		{"a slim copy by its name alone", "a.slim.apk", other, nil, "it isn't signed by", ""},
		{"loose files of another title beside an official app", "a.zip", bundle(map[string][]byte{"base.apk": signed, "assets/story_en.txt": []byte(":: Start\nChanged.\n")}), nil, "it isn't signed", ""},
		{"an iPhone app's files beside an official app", "a.zip", bundle(map[string][]byte{"base.apk": signed, "Payload/A.app/Info.plist": []byte("x"), "Payload/A.app/story_en.txt": []byte("x")}), nil, "it isn't signed", ""},
		{"an iPhone app's list added", "a.apk", []byte(zipOf(t, map[string]string{"AndroidManifest.xml": manifest, "Info.plist": "x", "assets/story_en.txt": "x"})), nil, "it isn't signed", ""},
		{"no manifest", "a.apk", []byte(zipOf(t, map[string]string{"assets/story_en.txt": "x"})), named, "it isn't signed", ""},
		{"an author's zip", "a.zip", []byte(zipOf(t, map[string]string{"story_en.txt": "x"})), named, "", ""},
		{"an iPhone app", "a.ipa", []byte(zipOf(t, map[string]string{"Payload/A.app/Info.plist": "x", "Payload/A.app/story_en.txt": "x"})), named, "", ""},
	} {
		p := filepath.Join(t.TempDir(), c.file)
		if err := os.WriteFile(p, c.b, 0600); err != nil {
			t.Fatal(err)
		}
		warning, note := signerNotes(ms, p, c.sts)
		if (c.warning == "") != (warning == "") || !strings.Contains(warning, c.warning) || (c.note == "") != (note == "") || !strings.Contains(note, c.note) {
			t.Errorf("%s: warning %q, note %q", c.name, warning, note)
		}
	}
	p := filepath.Join(t.TempDir(), "a.apk")
	os.WriteFile(p, other, 0600)
	if _, note := signerNotes(nil, p, nil); !strings.Contains(note, otherSHA) {
		t.Errorf("no maker known: %q", note)
	}
}

// TestMakersInRules checks that CLAUDE.md lists the certificates the
// makers have, and no other.
func TestMakersInRules(t *testing.T) {
	b, err := os.ReadFile("CLAUDE.md")
	if err != nil {
		t.Fatal(err)
	}
	var rules, code []string
	for _, l := range strings.Split(string(b), "\n") {
		if d, err := hex.DecodeString(l); err == nil && len(d) == sha256.Size {
			rules = append(rules, l)
		}
	}
	for _, m := range makers {
		code = append(code, m.certs...)
	}
	slices.Sort(rules)
	slices.Sort(code)
	if len(code) == 0 || !slices.Equal(rules, code) {
		t.Errorf("CLAUDE.md lists %d certificates, makers has %d, or they differ", len(rules), len(code))
	}
}
