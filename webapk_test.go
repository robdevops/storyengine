package main

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"os/exec"
	"strings"
	"testing"
	"unicode/utf16"
)

var le = binary.LittleEndian

// apkChunk is a chunk of Android's binary XML or resource table: its type,
// its header after the 8 bytes each has, and what follows.
func apkChunk(kind int, head []byte, body ...[]byte) []byte {
	b := bytes.Join(body, nil)
	out := le.AppendUint16(nil, uint16(kind))
	out = le.AppendUint16(out, uint16(8+len(head)))
	out = le.AppendUint32(out, uint32(8+len(head)+len(b)))
	return append(append(out, head...), b...)
}

// apkPool is a string pool, in UTF-8 or UTF-16.
func apkPool(utf8 bool, list ...string) []byte {
	var offs, data []byte
	for _, s := range list {
		offs = le.AppendUint32(offs, uint32(len(data)))
		if utf8 {
			data = append(append(data, byte(len(s)), byte(len(s))), s+"\x00"...)
			continue
		}
		u := utf16.Encode([]rune(s))
		data = le.AppendUint16(data, uint16(len(u)))
		for _, c := range append(u, 0) {
			data = le.AppendUint16(data, c)
		}
	}
	for len(data)%4 != 0 {
		data = append(data, 0)
	}
	flags := uint32(0)
	if utf8 {
		flags = 256
	}
	return apkChunk(1, apkWords(uint32(len(list)), 0, flags, uint32(28+len(offs)), 0), offs, data)
}

func apkWords(l ...uint32) (out []byte) {
	for _, n := range l {
		out = le.AppendUint32(out, n)
	}
	return out
}

// apkStrings reads the string pool at the start of b.
func apkStrings(t *testing.T, b []byte) (out []string) {
	t.Helper()
	size, n, flags, from := le.Uint32(b[4:]), int(le.Uint32(b[8:])), le.Uint32(b[16:]), le.Uint32(b[20:])
	if le.Uint16(b) != 1 || size%4 != 0 {
		t.Fatalf("not a string pool: % x", b[:28])
	}
	length := func(p []byte, wide bool) (int, []byte) {
		if wide {
			return int(le.Uint16(p)), p[2:]
		}
		if p[0]&128 != 0 {
			return int(p[0]&127)<<8 | int(p[1]), p[2:]
		}
		return int(p[0]), p[1:]
	}
	for i := range n {
		p := b[from+le.Uint32(b[28+4*i:]) : size]
		if flags&256 != 0 {
			chars, p := length(p, false)
			bytes, p := length(p, false)
			s := string(p[:bytes])
			if p[bytes] != 0 || len(utf16.Encode([]rune(s))) != chars {
				t.Fatalf("%q: a wrong length", s)
			}
			out = append(out, s)
			continue
		}
		l, p := length(p, true)
		u := make([]uint16, l)
		for j := range u {
			u[j] = le.Uint16(p[2*j:])
		}
		out = append(out, string(utf16.Decode(u)))
	}
	return out
}

// apkSigned checks an APK's signature, as Android does (APK Signature Scheme
// v2), and gives the certificate it is signed with.
func apkSigned(t *testing.T, apk []byte) *x509.Certificate {
	t.Helper()
	end := len(apk) - 22
	dir := int(le.Uint32(apk[end+16:]))
	if string(apk[dir-16:dir]) != "APK Sig Block 42" {
		t.Fatal("no signature")
	}
	size := int(le.Uint64(apk[dir-24:]))
	start := dir - size - 8
	if le.Uint64(apk[start:]) != uint64(size) {
		t.Fatal("the signature's two sizes differ")
	}
	next := func(b *[]byte) []byte { // a part with its length before it
		n := le.Uint32(*b)
		p := (*b)[4 : 4+n]
		*b = (*b)[4+n:]
		return p
	}
	pairs := apk[start+8 : dir-24]
	if n := le.Uint64(pairs); n != uint64(len(pairs)-8) || le.Uint32(pairs[8:]) != 0x7109871a {
		t.Fatal("not one signature of version 2")
	}
	b := pairs[12:]
	signers := next(&b)
	signer := next(&signers)
	if len(b) != 0 || len(signers) != 0 {
		t.Fatal("more than one signer")
	}
	data := next(&signer)
	sigs := next(&signer)
	pub := next(&signer)
	sig := next(&sigs)
	alg, rest := le.Uint32(sig), sig[4:]
	signed := data
	digests := next(&data)
	certs := next(&data)
	digest := next(&digests)
	cert, err := x509.ParseCertificate(next(&certs))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(cert.RawSubjectPublicKeyInfo, pub) || alg != 0x0103 || le.Uint32(digest) != alg {
		t.Fatal("the key isn't the certificate's, or the algorithm is another")
	}
	if err := cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature); err != nil {
		t.Error(err)
	}
	sum := sha256.Sum256(signed)
	if err := rsa.VerifyPKCS1v15(cert.PublicKey.(*rsa.PublicKey), crypto.SHA256, sum[:], next(&rest)); err != nil {
		t.Error(err)
	}
	last := bytes.Clone(apk[end:])
	le.PutUint32(last[16:], uint32(start))
	var sums []byte
	count := 0
	for _, part := range [][]byte{apk[:start], apk[dir:end], last} {
		for len(part) > 0 {
			c := part[:min(len(part), 1<<20)]
			part = part[len(c):]
			s := sha256.Sum256(append(append([]byte{0xa5}, apkWords(uint32(len(c)))...), c...))
			sums = append(sums, s[:]...)
			count++
		}
	}
	whole := sha256.Sum256(append(append([]byte{0x5a}, apkWords(uint32(count))...), sums...))
	rest = digest[4:]
	if !bytes.Equal(next(&rest), whole[:]) {
		t.Error("the signature is of other contents")
	}
	return cert
}

// TestAppBuilder makes an author's app from a small stand-in for the ready-made
// one, then an update of it: the name, id, icon and story are the author's,
// each is signed as Android wants it, and the update has the same key and id.
func TestAppBuilder(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	const was, wasName = "ink.campfires.story", "campfire story name"
	none := uint32(0xffffffff)
	manifest := apkChunk(3, nil,
		apkPool(false, "versionCode", "package", "manifest", was, was+".start", "ink.campfires.app.Main", wasName+"s"),
		apkChunk(0x180, nil, apkWords(0x0101021b)),
		apkChunk(0x102, apkWords(1, none), apkWords(none, 2, 20|20<<16, 2, 0),
			apkWords(none, 1, 3, 3<<24|8, 3), apkWords(none, 0, none, 0x10<<24|8, 7)))
	pkg := make([]byte, 4+256+20)
	pkg[0] = 0x7f
	for i, c := range was {
		le.PutUint16(pkg[4+2*i:], uint16(c))
	}
	table := apkChunk(2, apkWords(1), apkPool(true, wasName, "Other"), apkChunk(0x200, pkg))
	var base bytes.Buffer
	z := zip.NewWriter(&base)
	same := strings.Repeat("The same. ", 300000)
	for _, f := range []struct{ name, data string }{
		{"AndroidManifest.xml", string(manifest)}, {"resources.arsc", string(table)}, {"classes.dex", same}, {"assets/public/default.zip", "x"},
		{"assets/capacitor.config.json", `{"appId":"x","appName":"y","webDir":"z"}`}, {"res/drawable-nodpi-v4/icon.png", "old icon"},
	} {
		w, err := z.Create(f.name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, f.data)
	}
	z.Close()

	const story, name = ":: Start\n[chat Alice]\nAlice: Hi.\n", "Ömlaut & <Bob> 夜 🔥"
	long := strings.Repeat("garden ", 30) + "end"
	in, _ := json.Marshal(map[string]string{"base": base64.StdEncoding.EncodeToString(base.Bytes()), "story": story, "name": name, "long": long})
	cmd := exec.Command(node, "-e", `
const a = require("./site/apk.js"), i = JSON.parse(require("fs").readFileSync(0, "utf8")), enc = new TextEncoder(), b64 = (b) => Buffer.from(b).toString("base64");
(async () => {
  const make = (name, keyFile) => a.build({ base: new Uint8Array(Buffer.from(i.base, "base64")), files: [{ name: "gate_en.twee", data: enc.encode(i.story) }, { name: "media/gate.png", data: enc.encode("pic") }], name, icon: enc.encode("new icon"), keyFile });
  const one = await make(i.name), two = await make(i.long, one.keyFile.replace(/\n/g, "\r\n")), other = await make(i.name), bad = [];
  for (const k of ["hello", one.keyFile.replace(/Id: .*/, "Id: a b"), one.keyFile.replace(/KEY-----\n..../, "KEY-----\n!!!!")]) { try { a.readKey(k); } catch (e) { bad.push(e.message); } }
  console.log(JSON.stringify({ apks: [one, two, other].map((r) => b64(r.apk)), ids: [one, two, other].map((r) => r.id), bad: bad.length, key: a.readKey(one.keyFile).name }));
})();`)
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	var got struct {
		Apks [][]byte
		Ids  []string
		Bad  int
		Key  string
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Bad != 3 || got.Key != name {
		t.Errorf("%d of 3 wrong key files refused; the key is of %q", got.Bad, got.Key)
	}
	if got.Ids[0] != got.Ids[1] || got.Ids[0] == got.Ids[2] || !strings.HasPrefix(got.Ids[0], "story.omlautbob.k") {
		t.Errorf("ids %q", got.Ids)
	}
	var certs []*x509.Certificate
	for i, apk := range got.Apks {
		id, name := got.Ids[i], []string{name, long, name}[i]
		certs = append(certs, apkSigned(t, apk))
		r, err := zip.NewReader(bytes.NewReader(apk), int64(len(apk)))
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for _, f := range r.File {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(rc) // (which checks its sum, too)
			if err != nil {
				t.Errorf("%s: %v", f.Name, err)
			}
			files[f.Name] = string(b)
			if at, _ := f.DataOffset(); f.Method == zip.Store && at%4 != 0 {
				t.Errorf("%s begins at %d, not at a multiple of 4", f.Name, at)
			}
			if f.Name == "resources.arsc" && f.Method != zip.Store {
				t.Error("resources.arsc is packed, which Android refuses")
			}
		}
		if files["classes.dex"] != same || files["res/drawable-nodpi-v4/icon.png"] != "new icon" || !strings.Contains(files["assets/capacitor.config.json"], `"appId":"`+id+`"`) {
			t.Error("the icon, the settings or what should stay is wrong")
		}
		m := []byte(files["AndroidManifest.xml"])
		if s := strings.Join(apkStrings(t, m[8:]), "|"); s != "versionCode|package|manifest|"+id+"|"+id+".start|ink.campfires.app.Main|"+wasName+"s" {
			t.Errorf("manifest: %q", s)
		}
		if v := le.Uint32(m[len(m)-4:]); int(le.Uint32(m[4:])) != len(m) || v < 29000000 {
			t.Errorf("version %d; %d bytes, said to be %d", v, len(m), le.Uint32(m[4:]))
		}
		a := []byte(files["resources.arsc"])
		if s := apkStrings(t, a[12:]); s[0] != name || s[1] != "Other" {
			t.Errorf("names %q", s)
		}
		p := a[12+le.Uint32(a[16:]):]
		var pkg []uint16
		for j := 12; le.Uint16(p[j:]) != 0; j += 2 {
			pkg = append(pkg, le.Uint16(p[j:]))
		}
		if s := string(utf16.Decode(pkg)); s != id || int(le.Uint32(a[4:])) != len(a) {
			t.Errorf("package %q", s)
		}
		d, err := zip.NewReader(strings.NewReader(files["assets/public/default.zip"]), int64(len(files["assets/public/default.zip"])))
		if err != nil || len(d.File) != 2 || d.File[0].Name != "gate_en.twee" || d.File[1].Name != "media/gate.png" {
			t.Errorf("the story's zip: %v", err)
		}
	}
	if !certs[0].Equal(certs[1]) || certs[0].Equal(certs[2]) || certs[0].Subject.CommonName != name {
		t.Errorf("the certificates: %s, %s, %s", certs[0].Subject, certs[1].Subject, certs[2].Subject)
	}
}
