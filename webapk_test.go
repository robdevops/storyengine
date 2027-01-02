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
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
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

// apkBase is a small stand-in for the ready-made app (mobile/base.sh).
func apkBase(t *testing.T, same, page string) []byte {
	t.Helper()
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
	for _, f := range []struct{ name, data string }{
		{"AndroidManifest.xml", string(manifest)}, {"resources.arsc", string(table)}, {"classes.dex", same}, {"assets/public/default.zip", "x"},
		{"assets/capacitor.config.json", `{"appId":"x","appName":"y","webDir":"z"}`}, {"res/drawable-nodpi-v4/icon.png", "old icon"}, {"assets/public/index.html", page},
	} {
		w, err := z.Create(f.name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, f.data)
	}
	z.Close()
	return base.Bytes()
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
	same := strings.Repeat("The same. ", 300000)
	base := apkBase(t, same, "")
	const story, name = ":: Start\n[chat Alice]\nAlice: Hi.\n", "Ömlaut & <Bob> 夜 🔥"
	long := strings.Repeat("garden ", 30) + "end"
	in, _ := json.Marshal(map[string]string{"base": base64.StdEncoding.EncodeToString(base), "story": story, "name": name, "long": long})
	cmd := exec.Command(node, "-e", `
const a = require("./site/apk.js"), i = JSON.parse(require("fs").readFileSync(0, "utf8")), enc = new TextEncoder(), b64 = (b) => Buffer.from(b).toString("base64");
(async () => {
  const make = (name, keyFile) => a.build({ base: new Uint8Array(Buffer.from(i.base, "base64")), files: [...(keyFile ? [{ name: "gate_de.twee", data: enc.encode(i.story) }] : []), { name: "gate_en.twee", data: enc.encode(i.story) }, { name: "media/gate.png", data: enc.encode("pic") }], name, icon: enc.encode("new icon"), keyFile, story: { file: "gate_en.twee", title: "The\ngate" } });
  const one = await make(i.name.replace(" ", "  \u202a ")), two = await make(i.long, one.keyFile.replace(/\n/g, "\r\n")), other = await make(i.name), bad = [];
  for (const k of ["hello", one.keyFile.replace(/Id: .*/, "Id: a b"), one.keyFile.replace(/KEY-----\n..../, "KEY-----\n!!!!")]) { try { a.readKey(k); } catch (e) { bad.push(e.message); } }
  // from what is published of it, a reader's browser makes the same app, and no other
  const again = (o) => a.remake({ base: new Uint8Array(Buffer.from(i.base, "base64")), story: one.zip, app: one.app, ...o }), wrong = [];
  if (b64(await again()) !== b64(one.apk)) wrong.push("another app");
  for (const o of [{ base: enc.encode("x") }, { story: two.zip }, { app: { ...one.app, name: "Not the gate" } }, { app: { ...one.app, version: 1 } }, { app: { ...one.app, block: two.app.block } }]) await again(o).then(() => wrong.push(Object.keys(o)[0]), () => {});
  console.log(JSON.stringify({ wrong, apks: [one, two, other].map((r) => b64(r.apk)), ids: [one, two, other].map((r) => r.id), bad: bad.length, key: a.readKey(one.keyFile).name, story: a.readKey(one.keyFile).story }));
})();`)
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	var got struct {
		Wrong []string
		Apks  [][]byte
		Ids   []string
		Bad   int
		Key   string
		Story struct{ File, Title string }
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Wrong) > 0 {
		t.Errorf("made from what is published: %q", got.Wrong)
	}
	if got.Bad != 3 || got.Key != name {
		t.Errorf("%d of 3 wrong key files refused; the key is of %q", got.Bad, got.Key)
	}
	if got.Story.File != "gate_en.twee" || got.Story.Title != "The gate" {
		t.Errorf("the key file's story is %+v", got.Story)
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
		if err != nil || len(d.File) != 3+i%2 || d.File[0].Name != "gate_en.twee" || d.File[len(d.File)-2].Name != "media/gate.png" || d.File[len(d.File)-1].Name != "icon.png" {
			t.Errorf("the story's zip: %v", err)
		}
	}
	if k, ok := certs[0].PublicKey.(*rsa.PublicKey); !ok || k.N.BitLen() != 3072 || k.E != 65537 {
		t.Error("the key isn't RSA of 3072 bits")
	}
	if !certs[0].Equal(certs[1]) || certs[0].Equal(certs[2]) || certs[0].Subject.CommonName != name {
		t.Errorf("the certificates: %s, %s, %s", certs[0].Subject, certs[1].Subject, certs[2].Subject)
	}
}

// pb is a field of a Protocol Buffers message: a number, or the bytes of parts.
func pb(n int, parts ...any) string {
	if v, ok := parts[0].(int); ok {
		return string(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(n*8)), uint64(v)))
	}
	b := ""
	for _, p := range parts {
		b += p.(string)
	}
	return string(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(n*8+2)), uint64(len(b)))) + b
}

// aabParts are the manifest and the resources of an app bundle.
func aabParts(id, name string, version int) (manifest, resources string) {
	manifest = pb(1, pb(3, "manifest"), pb(4, pb(2, "versionCode"), pb(3, strconv.Itoa(version)), pb(5, 0x0101021b), pb(6, pb(7, pb(6, version)))), pb(4, pb(2, "package"), pb(3, id)),
		pb(5, pb(1, pb(3, "provider"), pb(4, pb(2, "authorities"), pb(3, id+".start"), pb(6, pb(2, pb(1, id+".start")))), pb(4, pb(2, "name"), pb(3, "ink.campfires.app.Main")), pb(4, pb(2, "flag"), pb(6, pb(7, pb(8, 1)))))), pb(5, pb(2, "campfire story name")))
	text := func(s string) string { return pb(6, pb(1, pb(1, "")), pb(2, pb(4, pb(2, pb(1, s))))) }
	resources = pb(1, "campfire story name") + pb(2, pb(1, pb(1, 127)), pb(2, id), pb(3, pb(2, "string"), pb(3, pb(2, "app_name"), text(name)), pb(3, pb(2, "other"), text("Other")))) + "\x1d\x01\x02\x03\x04"
	return
}

// aabBase is a small stand-in for the ready-made app bundle.
func aabBase(t *testing.T) string {
	t.Helper()
	manifest, resources := aabParts("ink.campfires.story", "campfire story name", 7)
	return zipOf(t, map[string]string{"BundleConfig.pb": "config", "base/manifest/AndroidManifest.xml": manifest, "base/resources.pb": resources, "base/dex/classes.dex": strings.Repeat("The same. ", 3000),
		"base/assets/public/default.zip": "x", "base/assets/capacitor.config.json": `{"appId":"x","appName":"y"}`, "base/res/drawable-nodpi-v4/icon.png": "old icon", "base/assets/public/index.html": "page",
		"base/root/" + strings.Repeat("a-long-name/", 13) + "end": "long"})
}

// TestAppBundle makes the .aab of an author's app from a small stand-in for
// the ready-made one: it has the app's name, id, version, icon and story, and
// is signed as a .jar is with the app's key.
func TestAppBundle(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	const name = "Ömlaut & <Bob> 夜 🔥"
	in, _ := json.Marshal(map[string]any{"apk": apkBase(t, "x", ""), "aab": []byte(aabBase(t)), "name": name})
	cmd := exec.Command(node, "-e", `
const a = require("./site/apk.js"), i = JSON.parse(require("fs").readFileSync(0, "utf8")), of = (s) => new Uint8Array(Buffer.from(s, "base64")), b64 = (b) => Buffer.from(b).toString("base64"), enc = new TextEncoder();
(async () => {
  const r = await a.build({ base: of(i.apk), files: [{ name: "gate_en.twee", data: enc.encode("Hi.") }], name: i.name, icon: enc.encode("new icon") });
  const aab = await a.bundle({ base: of(i.aab), story: r.zip, app: r.app, keyFile: r.keyFile, page: (p) => p + " cut" });
  console.log(JSON.stringify({ apk: b64(r.apk), aab: b64(aab), zip: b64(r.zip), id: r.id, version: r.app.version }));
})();`)
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	var got struct {
		Apk, Aab, Zip []byte
		ID            string
		Version       int
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	files := zipFiles(t, got.Aab)
	manifest, resources := aabParts(got.ID, name, got.Version)
	for n, want := range map[string]string{"base/manifest/AndroidManifest.xml": manifest, "base/resources.pb": resources, "base/res/drawable-nodpi-v4/icon.png": "new icon", "base/assets/public/default.zip": string(got.Zip),
		"base/assets/public/index.html": "page cut", "BundleConfig.pb": "config", "base/dex/classes.dex": strings.Repeat("The same. ", 3000)} {
		if string(files[n]) != want {
			t.Errorf("%s isn't as it should be: %.200q", n, files[n])
		}
	}
	// the signature: each file's sum in the list, the list's sum in what is signed, and that signed with the app's key
	list, signed, block, cert := files["META-INF/MANIFEST.MF"], files["META-INF/UPLOAD.SF"], files["META-INF/UPLOAD.RSA"], apkSigned(t, got.Apk)
	sum := func(b []byte) string { s := sha256.Sum256(b); return base64.StdEncoding.EncodeToString(s[:]) }
	for _, l := range strings.Split(string(list), "\r\n") {
		if len(l) > 70 {
			t.Errorf("a line of %d bytes", len(l))
		}
	}
	whole := strings.ReplaceAll(string(list), "\r\n ", "")
	for n, b := range files {
		if !strings.HasPrefix(n, "META-INF/") && !strings.Contains(whole, "\r\nName: "+n+"\r\nSHA-256-Digest: "+sum(b)+"\r\n\r\n") {
			t.Errorf("%s isn't in the list", n)
		}
	}
	if !strings.Contains(string(signed), "SHA-256-Digest-Manifest: "+sum(list)+"\r\n") {
		t.Error("the list's sum is wrong")
	}
	h := sha256.Sum256(signed)
	if !bytes.Contains(block, cert.Raw) || rsa.VerifyPKCS1v15(cert.PublicKey.(*rsa.PublicKey), crypto.SHA256, h[:], block[len(block)-384:]) != nil {
		t.Error("it isn't signed with the app's key")
	}
	if tool, err := exec.LookPath("jarsigner"); err == nil { // (where there is a JDK)
		f := filepath.Join(t.TempDir(), "a.aab")
		if err := os.WriteFile(f, got.Aab, 0o600); err != nil {
			t.Fatal(err)
		}
		if b, _ := exec.Command(tool, "-J-Duser.language=en", "-verify", f).CombinedOutput(); !strings.Contains(string(b), "jar verified.") {
			t.Errorf("jarsigner: %s", b)
		}
	}
}

// sitePage opens a page of the site built in out, runs script in it and
// decodes what that returns into got. flags are for the browser.
func sitePage(t *testing.T, out, page, script string, got any, flags ...string) {
	t.Helper()
	name := filepath.Join(out, page, "index.html")
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	// the page's lock (lock in scripts/site.js) stays on: it lets this script run too, by its hash
	script = `try { localStorage.setItem("campfires-tour", "1"); } catch {} (async () => {` + script + `})().catch((e) => ({ error: String(e.stack) })).then((x) => fetch("/result", { method: "POST", body: JSON.stringify(x) }));`
	sum := sha256.Sum256([]byte(script))
	locked := bytes.Replace(b, []byte("script-src 'self'"), []byte("script-src 'self' 'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'"), 1)
	if len(locked) == len(b) {
		t.Fatal("the page has no lock")
	}
	if err := os.WriteFile(name, append(locked, "<script>"+script+"</script>"...), 0o600); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.WriteFile(name, b, 0o600) }() // (for another script on the same page)
	files := http.FileServer(http.Dir(out))
	chromePage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/"+page+"/", http.StatusFound)
			return
		}
		files.ServeHTTP(w, r)
	}), got, flags...)
}

// siteLogin logs an author in on a page of the site, without a passkey. The
// page's library.call must be a stand-in by then.
const siteLogin = `const login = async (name) => { await account.ready; for (const d of document.querySelectorAll("dialog.acc")) d.close(); const real = library.call; library.call = async (...a) => { if (a[3].do !== "me") return real(...a); const x = await real(...a).catch(() => ({})); return { ...x, name, at: name.toLowerCase() }; }; await account.enter({ who: { by: name, spki: new Uint8Array(1) } }); if (library.call !== real) library.call = real; };
`

// TestSecondDeviceAsked checks that an author who goes on with one device is asked for a
// second one again at each log in and each publish, and no more once there is one.
func TestSecondDeviceAsked(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const got = []; let lone = true, safe = false, out = 0; localStorage.setItem("campfires-author", "1");
  Object.assign(passkey, { can: true, call: () => {}, use: async () => ({ who: { by: "Alice", spki: new Uint8Array(1) } }) });
  library.call = async (at, path, who, m) => { if (m.do === "alone") safe = true; return { name: "Alice", at: "alice", lone, safe: safe || !lone, passkeys: 1, stories: out ? [{ id: "gate", title: "The gate", genre: "drama", langs: "en", tags: "", about: "", author: "Alice", status: "live" }] : [] }; }; library.publish = async () => { out++; return { id: "gate" }; };
  const box = () => document.querySelector("dialog.acc"), title = () => (box() ? box().querySelector("h2").textContent : "none"), idle = async (f) => { for (let n = 0; !f(); n++) { if (n > 200) throw new Error("waited: " + f + got); await new Promise((r) => setTimeout(r, 25)); } };
  const calm = async () => { await new Promise((r) => setTimeout(r, 150)); await idle(() => !now.busy || box()); }, skip = async () => { box().querySelector("button.words").click(); await idle(() => !box()); await calm(); }, off = () => $("publish").disabled;
  const login = async () => { await account.ready; await calm(); if (!box()) $("enter").click(); await idle(box); if (title() === "Sign up") box().querySelector("button.words").click(); await idle(() => title() === "Log in"); box().querySelector("button.main").click(); await idle(() => account.me && title() !== "Log in"); if (lone) await idle(box); else await new Promise((r) => setTimeout(r, 600)); await calm(); }, publish = async () => { $("genre").value = "drama"; $("own").checked = $("rules").checked = true; ready(); $("publish").click(); await calm(); return title() + " n" + out; };
  await login(); got.push(title(), !$("alone").hidden); await skip(); got.push(title(), $("alone").hidden, safe);
  await setStory([{ file: new File([":: StoryTitle\nThe gate\n\n:: Start\n[chat Alice]\nAlice: Hi.\n[ending The end: Done.]\n"], "gate_en.twee"), path: "gate_en.twee" }]);
  $("genre").value = "drama"; $("own").checked = $("rules").checked = true; ready(); got.push(off(), await publish(), await publish());
  box().querySelector("button.x").click(); await idle(() => !box()); await calm(); got.push("n" + out, off(), $("made").textContent, await publish()); await skip(); got.push("n" + out);
  // the window for the other device, closed without one: nothing goes out
  got.push(await publish()); box().querySelector("button.main").click(); await idle(() => title() === "Add another device"); box().querySelector("button.x").click(); await idle(() => !box()); await calm(); got.push("n" + out);
  lone = false; got.push(await publish()); lone = true;
  await account.out(); await login(); got.push(title()); box().querySelector("button.x").click(); await idle(() => !box()); got.push(account.me.name, $("alone").hidden, await publish()); await skip(); got.push("n" + out);
  // the window is closed while the library still answers: they are logged in, and asked
  { await account.out(); if (!box()) $("enter").click(); await idle(box); const real = library.call; library.call = async (...a) => { await new Promise((r) => setTimeout(r, 200)); return real(...a); }; box().querySelector("button.main").click(); box().querySelector("button.x").click(); await idle(() => account.me && box()); got.push(title()); library.call = real; await skip(); await new Promise((r) => setTimeout(r, 300)); got.push(title()); }
  await account.out(); lone = false; await login(); got.push(title());
  return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "publish", script, &got)
	const again = "Add a second device"
	if want := []any{again, true, "none", true, true, false, "none n1", again + " n1", "n1", false, "", again + " n1", "n2", again + " n2", "n2", "none n3",
		again, "Alice", true, again + " n3", "n4", again, "none", "none"}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}

// TestAddDevice signs an author up, takes their key to a second device by a
// link and goes through the settings, with stand-ins for the library and for
// the passkeys.
func TestAddDevice(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const out = [], boxes = new Map(), lent = new Map(), sent = [], kept = []; let made = 0, name = "", more = {}, alone = false;
  const hash = async (id) => [...new Uint8Array(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(id)))].map((x) => x.toString(16).padStart(2, "0")).join(""), on = () => new Uint8Array(37).buffer;
  library.call = async (at, path, who, m) => {
    sent.push(JSON.stringify(m)); if (m.app) { kept.push(m.box); return {}; }
    if (m.do === "lock") { boxes.set(m.id, { box: m.box, name: m.name, synced: +!!m.synced, made: Date.UTC(2026, 0, ++made) }); return {}; } if (!boxes.has(who.by)) throw new Error("no passkey");
    if (m.do === "alone") alone = true; if (m.do === "lend") lent.set(m.id, m.box); if (m.do === "drop") for (const k of boxes.keys()) if (await hash(k) === m.id) boxes.delete(k); if (m.do === "profile") { name = m.name; more = { links: JSON.stringify(m.links), support: JSON.stringify(m.support) }; }
    return m.do === "passkeys" ? { passkeys: await Promise.all([...boxes].map(async ([id, x]) => ({ ...x, id: await hash(id) }))) } : { passkeys: boxes.size, safe: boxes.size > 1 || alone, lone: boxes.size < 2, name, at: name.toLowerCase(), boxes: kept, ...more };
  };
  library.send = async (url, how) => { sent.push(how.body); if (url.endsWith("/name")) return {}; const { id } = JSON.parse(how.body), box = url.endsWith("/device") ? lent.get(id) : boxes.get(id)?.box; lent.delete(id); if (!box) throw new Error("gone"); return { box, pass: "p", name }; };
  navigator.credentials.create = async () => { const first = crypto.getRandomValues(new Uint8Array(32)).buffer; navigator.credentials.get = async () => ({ rawId: new ArrayBuffer(8), response: { authenticatorData: on() }, getClientExtensionResults: () => ({ prf: { results: { first } } }) }); return { rawId: new ArrayBuffer(8), response: { getAuthenticatorData: on }, getClientExtensionResults: () => ({ prf: { enabled: true, results: { first } } }) }; };
  const idle = async (f) => { for (let n = 0; !f(); n++) { if (n > 200) throw new Error("waited: " + f + out); await new Promise((r) => setTimeout(r, 50)); } }, box = () => document.querySelector("dialog.acc"), main = () => box().querySelector("button.main"), done = () => idle(() => !$("deviceGo").disabled && !$("lend").disabled);
  // logged out, the page still has what is kept in this browser
  await idle(() => !$("outside").hidden); out.push("outside " + (box() === null));
  // a new author: first the passkey, then their name
  $("enter").click(); await idle(box); main().click(); await idle(() => box()?.querySelector("input")); out.push(["nameless", boxes.size, account.me].join(" ")); box().close(); await idle(() => !box()); $("enter").click(); await idle(() => box()?.querySelector("input")); main().click(); await idle(() => box().querySelector(".bad").textContent && !main().disabled); out.push(box().querySelector(".bad").textContent); box().querySelector("input").value = " Alice "; main().click(); await idle(() => !$("inside").hidden && !box()); const mine = account.me;
  out.push(["one", boxes.size, account.me.name, box() === null, $("alone").hidden, $("newName").value].join(" ")); const text = (await account.again()).text;
  // going on with this one device
  $("risk").click(); await idle(() => $("risk").parentElement.hidden && !$("risk").disabled); out.push(["risk", alone, $("alone").hidden].join(" "));
  // the code for a second device
  const get = navigator.credentials.get; navigator.credentials.get = async () => { throw new DOMException("", "NotAllowedError"); }; $("lend").click(); await idle(() => box()?.querySelector(".bad").textContent); out.push([main().textContent, main().hidden, box().querySelector(".bad").textContent].join(" ")); box().close(); await done(); navigator.credentials.get = get;
  $("lend").click(); await idle(() => box()?.querySelector("svg.qr path")); const link = box().querySelector(".link a").href, secret = link.split("=")[1]; out.push("link " + link.startsWith(HOME + "settings/#device=")); main().click(); await idle(() => box().querySelector(".bad").textContent); out.push([box().querySelector(".bad").textContent, box().querySelector(".link").hidden].join(" ")); box().close(); await done();
  // that device, where another account was logged in: first whose this one is, then a passkey of its own
  name = "Bo"; location.hash = "#device=" + secret; await idle(() => !$("device").hidden); $("deviceGo").click(); await done(); name = "Alice"; out.push(["asks", account.me.by === mine.by, boxes.size, $("deviceSaid").textContent].join(" ")); $("deviceGo").click(); await done(); await idle(() => !$("inside").hidden);
  out.push(["two", boxes.size, account.me.spki.join() === mine.spki.join(), $("alone").hidden, $("deviceSaid").textContent].join(" "), "hash " + location.hash, "told " + sent.some((x) => x.includes(secret) || x.includes("BEGIN")), "again " + ((await account.again()).text === text));
  const rows = () => [...document.querySelectorAll("#keyList .mine span")].map((x) => x.textContent.replace(/^\w+/, "NAME")).join(" | "); out.push(rows());
  document.querySelector("#keyList button").click(); [...$("askButtons").children].at(-1).click(); await idle(() => document.querySelectorAll("#keyList .mine").length === 1); await done(); out.push(rows(), "last " + document.querySelector("#keyList button").hidden);
  // (what somebody with the key put beside an app's key, twice the same and one that grows when it is read, doesn't stop it)
  const mill = await apkbuild.makeKey("Mill"), real = crypto.subtle.encrypt; await passkey.keep("", account.me, mill); kept.push(kept[0]); crypto.subtle.encrypt = function (how, k, data) { const more = new Uint8Array(data.length + 2500).fill(255); more.set(data); return real.call(this, how, k, more); };
  await passkey.keep("", account.me, await apkbuild.makeKey("Weir")); delete crypto.subtle.encrypt; out.push("fits " + kept.every((b) => b.length <= 1e4));
  // the keys as files: the author's and those of their apps
  const wait = window.setTimeout; let over = null; window.setTimeout = (f, ms, ...a) => { if (ms === 3e5) over = f; return wait(f, ms, ...a); };
  $("showKeys").click(); await idle(() => document.querySelector("#fileList a")); const saved = [...document.querySelectorAll("#fileList .mine")]; out.push(saved.map((r) => r.querySelector("span").textContent + " " + r.querySelector("a").download).join(" | "), "same " + (await (await fetch(saved[0].querySelector("a").href)).text() === text));
  over(); window.setTimeout = wait; out.push("over " + $("fileList").children.length + " " + $("showKeys").hidden);
  // the name, the links and the donations
  await done(); $("newName").value = "Bob"; library.setGifts($, JSON.stringify([{ label: "Mine", to: "https://bob.test/" }]), "links"); $("profile").requestSubmit(); await idle(() => $("profileSaid").textContent === "Saved."); out.push([account.me.name, account.me.at, more.links, more.support === undefined, document.getElementById("account").textContent].join(" "));
  // the link once more, and one that is cut short
  location.hash = "#device=" + secret; await idle(() => !$("deviceGo").parentElement.hidden); $("deviceGo").click(); await done(); out.push($("deviceSaid").textContent);
  $("device").hidden = true; location.hash = "#device=" + secret.slice(1); await new Promise((r) => setTimeout(r, 100)); out.push("short " + $("deviceGo").parentElement.hidden + " " + $("deviceSaid").textContent);
  // a passkey that the library didn't hear of is used at the next press
  const asked = library.call; let lone = ""; library.call = async (at, path, who, m) => { lone = m.id; throw new Error("offline"); }; await passkey.make("").catch(() => {}); library.call = asked; out.push("left over " + ((await passkey.make("")).who.by === lone));
  return { out };`
	var got struct {
		Error string
		Out   []string
	}
	sitePage(t, out, "settings", script, &got)
	want := []string{"outside true", "nameless 1 ", "Type a name first.", "one 1 Alice true false Alice", "risk true false", "Show the code false The passkey wasn't used. Press the button once more.", "link true", "Your other device isn't added yet. true",
		"asks true 1 This is the account of Bo. It takes the place of the one that is logged in here now.", "two 2 true true This device opens the account of Bo from now on.", "hash ", "told false", "again true",
		"NAME, added 1 Jan 2026 | NAME, added 2 Jan 2026. You are logged in with it.", "NAME, added 2 Jan 2026. You are logged in with it.", "last true", "fits true",
		"Your publishing key alice-campfires-key.txt | The key of the app Mill mill-key.p12 | The key of the app Mill mill-key.p12", "same true", "over 0 false",
		`Bob bob [{"label":"Mine","to":"https://bob.test/"}] true B`,
		"gone", "short true This link was used already, or it is older than 10 minutes. Make a new one on your other device.", "left over true"}
	if got.Error != "" || !reflect.DeepEqual(got.Out, want) {
		t.Errorf("%s\n got %q\nwant %q", got.Error, got.Out, want)
	}
}

// TestQR holds the drawn QR code to one that a separate reader has read.
func TestQR(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	b, err := exec.Command("node", "-e", `const q = require("./site/qr.js"); console.log(require("crypto").createHash("sha256").update(JSON.stringify(q.modules("https://campfires.ink/publish/#device=abc"))).digest("hex").slice(0, 16), q.modules("x".repeat(106)).length, q.modules("x".repeat(107)))`).CombinedOutput()
	if want := "83766e25613949d2 41 null\n"; err != nil || string(b) != want {
		t.Errorf("got %q (%v), want %q", b, err, want)
	}
}

// TestPublishPage publishes stories one after another on the library's page,
// with a stand-in for the library: each goes with its own picture, or none.
func TestPublishPage(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const sent = [], mineNow = ["lamp", "door"].map((id) => ({ id, title: "The " + id, about: "", author: "Alice", genre: "drama", tags: "", status: "live" }));
  library.call = async () => ({ safe: true, name: "Alice", at: "alice", stories: mineNow }); library.publish = async (at, who, o) => { sent.push((o.id || "new") + (o.cover ? " " + o.cover.length : "")); return { id: o.id || "gate" }; };
  const pic = async (color) => { const c = document.createElement("canvas"); c.width = c.height = 64; const x = c.getContext("2d"); x.fillStyle = color; x.fillRect(0, 0, 40, 40); return new Promise((r) => c.toBlob(r)); };
  const f = (path, ...data) => ({ file: new File(data, path.split("/").pop()), path, folder: true }), gate = f("gate/gate_en.twee", ":: StoryTitle\nThe gate\n\n:: Start\n[chat Alice]\nAlice: Hi.\n[ending The end: Done.]\n");
  const pick = (id) => { picture.own = false; become(now.mine.find((x) => x.id === id)); $("genre").value = "drama"; }, until = async (f) => { for (let n = 0; !f(); n++) { if (n > 200) throw new Error("waited for " + f + " " + $("made").textContent + JSON.stringify(sent)); await new Promise((r) => setTimeout(r, 20)); } };
  const send = async () => { const n = sent.length; ready(); if ($("publish").disabled) throw new Error("not ready " + JSON.stringify([now.busy, now.safe, now.auto, !!now.story, $("title").value, $("genre").value, $("own").checked, sent])); $("publish").click(); await until(() => sent.length > n && !now.busy); return sent[n]; };
  await login("Alice"); await until(() => now.mine.length); $("own").checked = $("rules").checked = true;
  const has = () => $("coverNow").hasAttribute("src"), got = [], asked = () => !$("cover").parentNode.hidden && $("coverHas").hidden, own = await pic("red"), icon = await pic("blue");
  await setStory([gate]); pick("lamp"); await picture.set(own, true); got.push(has(), (await send()).startsWith("lamp "), has());
  await setStory([gate]); pick("door"); got.push(await send());
  await setStory([gate, f("gate/icon.png", icon)]); pick("lamp"); await until(has); got.push((await send()).startsWith("lamp ")); got.push(asked(), $("coverHas").hidden); shelved = {}; asks(); got.push(asked(), $("coverHas").hidden); // (one from the editor has it there)
  await setStory([gate, f("gate/icon.png", icon)]); got.push(has(), !!now.update); await setStory([gate]); got.push(has(), asked(), await send()); // (the same files once more: still that story)
  mineNow.push({ ...mineNow[0], id: "gate", title: "The gate" }); become(null); await setStory([gate, f("gate/icon.png", icon)]); $("genre").value = "drama"; got.push((await send()).split(" ")[0], $("done").hidden, now.update.id, $("anew").hidden); await setStory([f("odd.txt", "x")]); await setStory([gate]); got.push(now.update.id); const mill = f("mill/mill_en.twee", ":: StoryTitle\nThe mill\n\n:: Start\n[chat Alice]\nAlice: Hi.\n[ending The end: Done.]\n"); await setStory([mill]); got.push(now.update, $("title").value);
  // the title of a story that is out already: an update, when that is pressed
  await setStory([gate]); await mine(""); got.push(now.update === null, $("same").hidden); $("sameGo").click(); got.push(now.update.id, $("same").hidden, $("publish").textContent); $("anew").firstElementChild.click(); got.push(now.update, $("anew").hidden);
  // a story from the editor: a newer version in the library is told of, till this one replaces it. Its title there stays
  const keep = { id: "r", changed: 1, title: "Lamp", webTitle: "Lamp", text: "", web: "lamp", webSha: "1", webDirty: 5 }; await shelf.put(keep); mineNow[0].sha = "2"; shelved = keep; await mine("lamp"); got.push($("hasApp").textContent.includes("newer version"), $("title").value);
  const was = library.publish; library.publish = async (...a) => ({ ...await was(...a), sha: "3" }); pick("lamp"); mineNow[0].sha = "3"; await send(); const r = await shelf.get("r"); got.push(r.webSha, r.webDirty, $("hasApp").textContent);
  // written on in another tab before it went out
  await shelf.put({ ...r, changed: 2, webDirty: 9 }); await send(); got.push((await shelf.get("r")).webDirty); await shelf.put({ ...r, changed: 3, webDirty: 0 }); await send(); got.push((await shelf.get("r")).webDirty);
  // logged out: nothing can go out, and the story stays
  await account.out(); got.push($("publish").disabled, !!now.story, now.mine.length, $("outside").hidden);
  return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "publish", siteLogin+script, &got)
	if want := []any{true, true, false, "door", true, true, true, false, false, true, true, false, true, "lamp", "new", false, "gate", false, "gate", nil, "The mill", true, false, "gate", true, "Publish the update", nil, true,
		true, "The lamp", "3", 0.0, "", 9.0, 3.0, true, true, 0.0, false}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s got %v, want %v", got.Error, got.Got, want)
	}
	// Edit details: what the library has, and what is saved of it
	got.Got = nil
	sitePage(t, out, "edit", siteLogin+`
  const got = [], sent = []; library.call = async () => ({ safe: true, name: "Alice", at: "alice", stories: [{ id: "", title: "The door", about: "A.", author: "Alice", langs: "en de", genre: "drama", tags: "", status: "live", older: 1 }] }); library.edit = async (at, who, o) => { sent.push([o.id, o.title, !!o.unlisted, o.cover || "", o.langs.join(" ")].join()); return { id: o.id }; };
  await shelf.put({ id: "r", title: "The door", text: "", changed: 1, web: "" }); await login("Alice"); for (let n = 0; n < 100 && $("form").hidden; n++) await new Promise((r) => setTimeout(r, 20)); got.push([...$("tools").children].map((b) => b.textContent).join()); got.push($("title").value, $("save").disabled); $("title").value = "The hatch"; $("unlisted").checked = true; $("form").requestSubmit(); await new Promise((r) => setTimeout(r, 100)); got.push(sent.join("|"), $("made").textContent.slice(0, 21));
  // (a new thumbnail goes to the editor's copy as well)
  { const k = document.createElement("canvas"); k.width = 60; k.height = 40; await picture.set(await new Promise((r) => k.toBlob(r)), true); $("form").requestSubmit(); await new Promise((r) => setTimeout(r, 300)); const p = await createImageBitmap(await shelf.file("r", "icon.png")); got.push(p.width, p.height); }
  await account.out(); got.push($("form").hidden, $("outside").hidden); return { got };
`, &got)
	if want := []any{"Open in the editor,Update files,Older versions,Delete", "The door", false, ",The hatch,true,,en de", "The changes are saved", 512.0, 512.0, true, false}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s the edit page gives %v, want %v", got.Error, got.Got, want)
	}
	// the author's own page: two buttons under a story; beside them what else can be done is on its Edit page
	got.Got = nil
	sitePage(t, out, "by", siteLogin+`
  const sent = [], got = [], at = Date.UTC(2026, 5, 20), mk = (id, o) => ({ id, title: "The " + id, about: "", author: "Alice", langs: "en", genre: "drama", tags: "", status: "live", sha: "2", changed: at, ...o });
  let live = [mk("lamp", { older: 1 }), mk("door", { older: 0 })], gone = [{ id: "well", title: "The well", changed: at }]; const old = [{ since: at - 9e6, until: at, title: "The lamp", size: 5 }, { since: at - 9e8, until: at - 9e6, title: "The torch", size: 5 }];
  library.call = async (to, path, who, m) => { sent.push([m.do, m.id, m.until].filter(Boolean).join(" ")); if (m.do === "versions") return { versions: old }; if (m.do === "restore" && m.id === "well") { live.push(mk("well", {})); gone = []; } if (m.do === "clear") throw new Error("not by the file"); return { name: "Alice", at: "alice", ...(m.do === "mine" && { passkeys: 1, safe: true, stories: live, gone }) }; };
  let again = 0; account.again = async () => { again++; }; choose = async (words, all) => { got.push(words.slice(0, 23)); return all[1].value; }; const wait = () => new Promise((r) => setTimeout(r, 40)), row = (id) => document.querySelector("[data-story=" + id + "]"), older = (r) => [...r.querySelectorAll("button")].find((b) => b.dataset.tip === "Older versions");
  let link = ""; Object.defineProperty(navigator, "clipboard", { value: { writeText: async (x) => { link = x; } } });
  await login("Alice"); await wait(); const two = row("lamp").querySelectorAll(".own > *"); two[1].click(); await wait(); got.push([...two].map((b) => b.dataset.tip + " " + (b.hash || "")).join(), link.replace(location.origin, "")); got.push(location.pathname, $("gone").hidden);
  // (the story's own tools, as that page has them)
  { const real = mine, put = () => { for (const s of live) if (s.older && row(s.id)) row(s.id).append(olderButton(s, row(s.id))); }; owned = async () => { await real(); put(); }; put(); }
  older(row("lamp")).click(); await wait(); const list = row("lamp").querySelector(".older"); got.push(list.querySelectorAll(".mine").length, list.textContent.includes("The torch"));
  list.lastChild.click(); await wait(); got.push(again, row("lamp").querySelector(".noted").textContent, !!row("lamp").querySelector(".older")); list.querySelectorAll(".mine button")[1].click(); await wait(); got.push(row("lamp").querySelector(".noted").textContent);
  older($("gone")).click(); await wait(); $("gone").querySelector(".older .mine button").click(); await wait(); got.push($("gone").hidden, !!row("well"), sent.join(","));
  // logged out it is the page everyone sees
  const real = fetch; window.fetch = async (url, how) => (how ? real(url, how) : new Response(JSON.stringify({ author: { name: "Alice", at: "alice", links: JSON.stringify([{ label: "", to: "https://alice.test/x" }, { label: "Bad", to: "javascript:1" }]), support: null }, stories: [live[0]] })));
  await account.out(); await wait(); got.push(document.querySelectorAll("#list button:not(.tags button)").length, $("yours").hidden, $("gone").hidden, [...$("links").children].map((a) => a.textContent + " " + a.href).join()); return { got };
`, &got)
	if want := []any{"Edit #lamp,Copied ", "/stories/lamp", "/by/alice", false, 2.0, true, "Delete the older versio", 1.0, "not by the file", true, "Bring this version back", "The torch is back.", true, true,
		"me,mine,versions lamp,clear lamp,restore lamp 1781904600000,mine,versions well,restore well 1781913600000,mine", 0.0, true, true, "alice.test https://alice.test/x"}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s the author's page gives %v, want %v", got.Error, got.Got, want)
	}
	// co-authors: whoever is asked has the story on top with the question, and beside their own once they accept; the author sees who hasn't answered
	got.Got = nil
	sitePage(t, out, "by", siteLogin+`
  const got = [], sent = [], wait = () => new Promise((r) => setTimeout(r, 40)), row = (id) => document.querySelector("[data-story=" + id + "]"), mk = (id, o) => ({ id, title: "The " + id, about: "", author: "Alice", langs: "en", genre: "drama", tags: "", status: "live", listed: 1, changed: 5, ...o });
  const names = (id) => [...row(id).querySelectorAll("a.by")].map((a) => a.textContent + " " + decodeURIComponent(a.href.split("/by/")[1] || "")).join(), rows = () => [...document.querySelectorAll("#list>li")].map((x) => x.dataset.story).join();
  let shared = [mk("gate", { by: "bob", author: "Bob", yes: 0 })]; choose = async (w, all) => all[1].value;
  library.call = async (to, path, who, m) => { if (m.do === "join") { sent.push(m.id + m.yes); shared = m.yes ? [{ ...shared[0], yes: 1, with: [{ name: "Alice", at: "alice" }] }] : []; return {}; } return { name: "Alice", at: "alice", passkeys: 1, safe: true, gone: [], shared, stories: [mk("lamp", { changed: 9, with: [{ name: "Cat", at: "cat" }, { name: "Dora", at: "dora", asked: true }, { name: "Eve", at: "eve", declined: true }] }), mk("door", {})] }; };
  await login("Alice"); await wait(); got.push(rows(), names("lamp"), names("door"), row("lamp").textContent.includes("No answer yet from Dora. Declined: Eve."), row("gate").textContent.includes("Bob names you"), row("gate").querySelectorAll(".own a").length);
  row("gate").querySelector(".own button").click(); await wait(); got.push(rows(), names("gate"), row("gate").querySelectorAll(".own > *").length); row("gate").querySelector(".own").lastChild.click(); await wait(); got.push(rows(), sent.join()); return { got };
`, &got)
	if want := []any{"gate,lamp,door", "Alice ?alice,Cat ?cat", "", true, true, 0.0, "lamp,door,gate", "Bob ?bob,Alice ?alice", 2.0, "lamp,door", "gatetrue,gatefalse"}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s the page of a co-author gives %v, want %v", got.Error, got.Got, want)
	}
	got.Got = nil
	sitePage(t, out, "edit", siteLogin+`
  const got = [], sent = []; library.call = async () => ({ safe: true, name: "Alice", at: "alice", stories: [{ id: "", title: "The door", about: "A.", author: "Alice", langs: "en", genre: "drama", tags: "", status: "live", with: [{ name: "Bob", at: "bob", asked: true }, { name: "Cat, K", at: "cat-k" }] }] }); library.edit = async (at, who, o) => { sent.push(o.with); return { id: o.id }; };
  await login("Alice"); for (let n = 0; n < 100 && $("form").hidden; n++) await new Promise((r) => setTimeout(r, 20)); got.push($("with").value, $("withWait").textContent); $("with").value = " bob "; $("form").requestSubmit(); for (let n = 0; n < 100 && !sent.length; n++) await new Promise((r) => setTimeout(r, 20)); got.push(sent.join()); return { got };
`, &got)
	if want := []any{"Bob, cat-k", "No answer yet from Bob.", "bob"}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s the co-authors on the edit page are %v, want %v", got.Error, got.Got, want)
	}
	// what the last visit showed is there before the library answers; another author never sees it, and logging out clears it
	got.Got = nil
	sitePage(t, out, "by", siteLogin+`
  const got = [], wait = () => new Promise((r) => setTimeout(r, 40)), mk = (id) => ({ id, title: "The " + id, about: "", author: "Alice", langs: "en", genre: "drama", tags: "", status: "live", sha: "2", changed: 5 }), names = () => [...document.querySelectorAll("#list [data-story]")].map((l) => l.dataset.story).join("+") + (window.halt ? " early" : "");
  let live = [mk("lamp")]; library.call = async (to, path, who, m) => { if (m.do === "mine" && window.halt) await window.halt; return { name: who.by, at: who.by.toLowerCase(), passkeys: 1, safe: true, stories: who.by === "Alice" ? live : [mk("well")], gone: [] }; };
  await login("Alice"); await wait(); got.push(names()); const before = document.querySelector("#list li");
  live = [mk("lamp"), mk("door")]; let go; window.halt = new Promise((r) => { go = r; }); $("list").replaceChildren(); show(); await wait(); got.push(names()); go(); await wait(); window.halt = null; got.push(names());
  const same = () => { $("list").replaceChildren(); window.halt = new Promise((r) => { go = r; }); show(); }; same(); await wait(); const li = document.querySelector("#list li"); go(); await wait(); window.halt = null; got.push(li === document.querySelector("#list li"));
  const kept = localStorage.getItem("campfires-page"); await account.out(); got.push(localStorage.getItem("campfires-page")); localStorage.setItem("campfires-page", kept);
  who = ""; shown = null; window.halt = new Promise((r) => { go = r; }); await login("Bob"); await wait(); got.push(names()); go(); await wait(); window.halt = null; got.push(names()); return { got };
`, &got)
	if want := []any{"lamp", "lamp early", "lamp+door", true, nil, " early", "well"}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s the author's page, kept, gives %v, want %v", got.Error, got.Got, want)
	}
	// the owner's page: a story its author calls adult can still be marked, one the owner marked can't
	got.Got = nil
	sitePage(t, out, "admin", `
  const s = { id: "gate", title: "The gate", genre: "drama", author: "Alice", langs: "en", size: 1, changed: 1, status: "live", listed: 1, about: "", tags: "", reports: [] };
  return { got: [s, { ...s, genre: "adult" }, { ...s, genre: "adult", adult: 1 }].map((x) => ([...item(x).querySelectorAll("button")].find((b) => /adult/.test(b.textContent)) || { textContent: "" }).textContent).concat(!!$("key"), typeof passkey) };
`, &got)
	// (it opens with the owner's key file alone: that key is never kept in the library)
	if want := []any{"Mark as adult", "Keep it adult", "", true, "undefined"}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s the owner's page has %v, want %v", got.Error, got.Got, want)
	}
	// the app page tells of a newer version too, before an update replaces it
	got.Got = nil
	sitePage(t, out, "app", siteLogin+`
  library.call = async () => ({ name: "Alice", at: "alice", safe: true, stories: ["lamp", "door"].map((id) => ({ id, sha: "2", title: "The " + id, about: "", author: "Alice", langs: "en", genre: "drama", tags: "", status: "live" })) });
  const got = [], pick = (id) => { $("which").value = id; $("which").dispatchEvent(new Event("change")); got.push($("webSaid").textContent.includes("newer version")); }; shelved = { id: "r", web: "lamp", webSha: "1" };
  await login("Alice"); await webFor({ app: { id: "a.b" }, keyFile: "" }, "Lamp", []); $("webOpen").click(); for (let n = 0; n < 100 && !$("which").value; n++) await new Promise((r) => setTimeout(r, 20));
  got.push($("which").value, $("webSaid").textContent.includes("newer version")); pick("door"); pick(""); pick("lamp"); shelved.webSha = "2"; pick("lamp");
  // no list of the author's stories, no publishing: an update could go out as a new story
  for (const id of ["title", "genre", "lang"]) $(id).value ||= { genre: "drama", lang: "en" }[id] || "A"; $("own").checked = $("rules").checked = true; const off = () => { $("title").dispatchEvent(new Event("input", { bubbles: true })); got.push($("publish").disabled); }, calm = () => new Promise((r) => setTimeout(r, 50)), all = library.call; off();
  library.call = async () => { throw new Error("offline"); }; const app = { app: { id: "a.b" }, keyFile: "" }; await webFor(app, "Lamp", []); $("webOpen").click(); await calm(); off(); got.push($("webSaid").textContent);
  library.call = all; await webFor(app, "Lamp", []); $("webOpen").click(); await calm(); off(); await account.out(); off(); await login("Bob"); $("webOpen").click(); await calm(); off();
  // one passkey on one device: a second one first, or their word that they go on without it
  let safe = false; library.call = async (at, path, who, m) => { if (m.do === "alone") safe = true; return { ...await all(), safe }; }; await webFor({ app: { id: "a.c" }, keyFile: "" }, "Lamp", []); $("webOpen").click(); await calm(); off(); got.push($("alone").hidden); $("risk").click(); await calm(); off(); got.push($("alone").hidden); return { got };
`, &got)
	if want := []any{"lamp", true, false, false, true, false, false, true, "offline", false, true, false, true, false, false, true}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s the app page has %v, want %v", got.Error, got.Got, want)
	}
}

// TestPublishInfo fills the publish page's Info from the story and from the
// library, and leaves what was typed; and it takes a story from an app.
func TestPublishInfo(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  let mineNow = [["gate", "The gate", "mystery", "gate,night"], ["door", "The door", "drama", ""]].map(([id, title, genre, tags]) => ({ id, title, genre, tags, about: "Of the " + id, author: "Ally", status: "live" }));
  library.call = async () => ({ safe: true, name: "Bob", at: "bob", stories: mineNow });
  const enc = new TextEncoder(), got = [], twee = (t) => ":: StoryTitle\n" + t + "\n\n:: StoryAuthor\nAlice\n\n:: StorySubtitle\nIt hums.\n\n:: Start\n[chat Bob]\nBob: Hi.\n[ending The end: Done.]\n";
  const info = () => got.push(["title", "about", "genre", "tags"].map((id) => $(id).value).join("|") + " " + (now.update ? now.update.id : "")), pick = (id) => become(now.mine.find((x) => x.id === id), true);
  const app = (files) => ({ file: new File([apkbuild.pack([{ name: "AndroidManifest.xml", data: enc.encode("x") }, ...files])], "lamp.apk"), path: "lamp.apk", folder: false });
  const inside = (t) => app([{ name: "assets/public/default.zip", data: apkbuild.pack([{ name: "a_en.twee", data: enc.encode(twee(t)) }]) }]);
  await setStory([app([])]); got.push($("story").textContent); await setStory([inside("The gate")]); info();
  const page = (t) => ({ file: new File(["<script type=\"text/plain\" id=\"ownStory\" data-id=\"A\">" + btoa(String.fromCharCode(...apkbuild.pack([{ name: "a_en.twee", data: enc.encode(twee(t)) }]))) + "</" + "script>"], "lamp.html"), path: "lamp.html", folder: false }); await setStory([page("The gate")]); info(); await setStory([inside("The gate")]);
  $("about").value = "Mine."; $("about").dispatchEvent(new Event("input")); await login("Bob"); await mine("gate"); info();
  pick(""); info(); pick("door"); info(); await setStory([inside("The lamp")]); info(); pick(""); info(); // (an update that was asked for stays one)
  return { got };
`
	var got struct {
		Error string
		Got   []string
	}
	sitePage(t, out, "publish", siteLogin+script, &got)
	if want := []string{"lamp.apk isn't a story app: only an app made on this site's app page can be opened here.",
		"The gate|It hums.|| ",                    // from the story
		"The gate|It hums.|| ",                    // from a web page of it
		"The gate|Mine.|mystery|gate, night gate", // what the library has, but for what was typed
		"The gate|It hums.|| ",                    // a new story after all
		"The door|Of the door|drama| door",        // another one's
		"The door|Of the door|drama| door",        //
		"The lamp|It hums.|| "}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s got\n%q, want\n%q", got.Error, got.Got, want)
	}
}

// TestDonations adds and removes places for donations on an author's page and saves
// them there, and checks that a story's pages only ask whether to show them.
func TestDonations(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const got = [], more = document.querySelector("#gifts > button"), rows = () => [...document.querySelectorAll("#gifts .gift")], say = () => got.push(rows().length + " " + more.hidden + " " + $("gifts").open + " " + library.gifts($).map((g) => g.label + "=" + g.to).join());
  library.call = async () => ({ safe: true, name: "Alice", at: "alice", links: null, support: null, passkeys: [], stories: [{ id: "", title: "A", genre: "drama", tags: "", support: null }] }); await login("Alice"); await new Promise((r) => setTimeout(r, 200));
  say(); $("gifts").open = true; { const was = library.call; library.call = async () => ({ ...await was(), support: JSON.stringify({ label: "Late", to: "z" }) }); await mine(); say(); library.call = was; await mine(); } more.click(); got.push(document.activeElement === rows()[1].querySelector("input")); $("support").value = "https://pay.test/a"; const [to, label] = rows()[1].querySelectorAll("input"); to.value = " abc "; label.value = "Coin"; say();
  got.push(rows()[1].querySelectorAll("label")[1].control === label, new Set([...document.querySelectorAll("#gifts input")].map((e) => e.id)).size);
  more.click(); more.click(); more.click(); say(); rows()[2].querySelector("button").click(); say(); rows()[1].querySelector("button").click(); say();
  library.setGifts($, JSON.stringify({ label: "One", to: "x" })); say(); library.setGifts($, JSON.stringify([{ label: "", to: "https://pay.test/b" }, { label: "Two", to: "y" }])); say();
  let sent; library.call = async (...a) => { if (a[3].do === "profile") sent = a[3]; return { safe: true, name: "Alice", at: "alice", links: null, support: JSON.stringify(sent.support), stories: [] }; }; $("giftForm").requestSubmit(); await new Promise((r) => setTimeout(r, 100)); got.push(sent.do + " " + ("name" in sent) + " " + sent.support.map((g) => g.to).join() + " " + ("links" in sent));
  library.setGifts($, null); say();
  head({ name: "Alice", at: "alice", links: null, support: JSON.stringify([{ label: "", to: "https://pay.test/b" }, { label: "Coin", to: "abc" }]) }); const [link, coin] = $("give").querySelectorAll(".btn2");
  let taken = ""; Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText: async (x) => { taken = x; } } }); const named = coin.textContent; coin.click(); await new Promise((r) => setTimeout(r, 50));
  got.push([$("give").textContent.includes("abc"), link.textContent, link.href, named, coin.title, taken, coin.textContent !== named].join());
  return { got };
`
	want := []any{"1 false false ", "1 false true Late=z", true, "2 false true =https://pay.test/a,Coin=abc", true, 4.0, "5 true true =https://pay.test/a,Coin=abc",
		"4 false true =https://pay.test/a,Coin=abc", "3 false true =https://pay.test/a", "1 false true One=x", "2 false true =https://pay.test/b,Two=y",
		"profile false https://pay.test/b,y false", "1 false false ", "false,pay.test,https://pay.test/b,Coin,abc,abc,true"}
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "by", siteLogin+script, &got)
	if !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %q\nwant %q", got.Error, got.Got, want)
	}
	// on, off and as the library says; one with links of its own, from before, counts as on
	const box = `
  const got = [], b = $("gifts"), now = () => String(library.said($).support); got.push(b.checked, now()); b.click(); got.push(now(), library.noGifts(false), library.noGifts(null));
  for (const support of ["[]", null, "[]", JSON.stringify({ label: "One", to: "x" })]) { library.fill($, { title: "A", about: "", genre: "drama", tags: "", langs: "en", support }); got.push(b.checked); }
  return { got };
`
	for _, page := range []string{"app", "edit", "publish"} {
		sitePage(t, out, page, box, &got)
		if want := []any{true, "null", "false", "[]", nil, false, true, false, true}; !reflect.DeepEqual(got.Got, want) {
			t.Errorf("%s: %s\n got %q\nwant %q", page, got.Error, got.Got, want)
		}
	}
}

// TestStoriesPage searches the list of stories, with a stand-in for the library.
func TestStoriesPage(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const asked = [], all = ["lamp", "door"].map((id) => ({ id, title: "The " + id, author: "Alice", about: "", langs: "en", genre: "drama", tags: "slow burn," + id, changed: 1, cover: 0 }));
  const real = window.fetch;
  window.fetch = async (url, how) => {
    if (how) return real(url, how); // (this test's own answer)
    const u = new URL(url), q = u.searchParams.get("q") || "", after = u.searchParams.get("after"); asked.push(u.search);
    if (q === "lam") await new Promise((r) => setTimeout(r, 600)); // (an answer that comes late)
    const some = all.filter((s) => (s.title + s.tags).includes(q)), one = q === "slow burn";
    return new Response(JSON.stringify({ stories: one ? [some[after ? 1 : 0]] : some, ...(one && !after && { after: "1~lamp" }), genres: ["drama"] }));
  };
  const list = document.getElementById("list"), q = document.getElementById("q"), genre = document.getElementById("genre"), more = document.getElementById("more"), said = document.getElementById("said"), sleep = (n) => new Promise((r) => setTimeout(r, n));
  const names = () => [...list.querySelectorAll("h2")].map((h) => h.textContent).join(), until = async (f) => { for (let n = 0; !f(); n++) { if (n > 200) throw new Error("waited for " + f + " " + names() + JSON.stringify(asked)); await sleep(20); } };
  const type = (words) => { q.value = words; q.dispatchEvent(new Event("input")); }, got = [];
  show(); await until(() => names() === "The lamp,The door"); got.push(document.querySelector("header").contains(q), more.hidden);
  type("lam"); await sleep(400); type("door"); await until(() => names() === "The door"); await sleep(700); got.push(names(), location.search);
  type("nothing"); await until(() => said.textContent); got.push(said.textContent, names());
  type(""); await until(() => names() === "The lamp,The door"); got.push(new URL(list.querySelector(".tags a").href).search); type("slow burn"); await until(() => names() === "The lamp" && !more.hidden); got.push(q.value);
  more.click(); await until(() => names() === "The lamp,The door"); got.push(more.hidden, asked.at(-1));
  const n = asked.length; if (genre.options.length < 2) genre.append(new Option("Drama", "drama")); genre.value = "drama"; genre.dispatchEvent(new Event("change")); await until(() => asked.length > n); got.push(asked.at(-1), genre.options.length);
  const m = asked.length, lang = document.getElementById("lang"); library.fillLangs(lang, [["English", "en"]]); lang.value = "en"; lang.dispatchEvent(new Event("change")); await until(() => asked.length > m); got.push(asked.at(-1));
  return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "stories", script, &got)
	if want := []any{true, true, "The door", "?q=door", "No story fits that.", "", "?q=slow%20burn", "slow burn", true, "?q=slow+burn&after=1%7Elamp", "?q=slow+burn&genre=drama", 2.0, "?q=slow+burn&genre=drama&lang=en"}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s got %v, want %v", got.Error, got.Got, want)
	}
}

// TestPublishFromEditor checks the publish page for a story that comes from the
// editor: it doesn't ask for the story again, unless that has a
// fault, and its steps wait for an author who is logged in and has a second device.
func TestPublishFromEditor(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const got = [], li = $("drop").closest("li"), come = async (id, text) => {
    li.hidden = false; const t = Date.now(); await shelf.put({ id, title: "The gate", file: "story_en.twee", text, made: t, changed: t }); history.replaceState(null, "", "#story=" + id); await fromEditor(setStory, async () => {}); got.push(li.hidden, $("drop").hidden); };
  history.replaceState(null, "", "#story=gone"); await fromEditor(setStory, async () => {}); got.push($("story").textContent.slice(0, 33), $("drop").hidden, document.querySelectorAll("script[src*='.js?v=']").length === document.querySelectorAll("script[src]").length);
  got.push(li.hidden); await come("a", ":: StoryTitle\nThe gate\n\n:: Start\n[chat Bob]\nBob: Hi.\n[ending The end: Done.]\n"); got.push(!!now.story, $("title").value);
  await come("b", ":: StoryTitle\nThe gate\n\n:: Start\n[chat Bob]\n[picture lamp.png]\n[ending The end: Done.]\n");
  await come("c", ":: StoryTitle\nThe gate\n\n:: Start\nNothing opens.\n");
  const off = () => got.push(["stepStory", "stepInfo", "stepOut"].map((id) => $(id).classList.contains("off") && $(id).lastElementChild.inert).join() + " " + $("infoFirst").textContent + $("outFirst").textContent);
  ready(); off();
  const box = $("unlisted"), to = (g) => { $("genre").value = g; $("genre").dispatchEvent(new Event("input")); got.push([box.checked, box.disabled, $("grown").hidden, library.said($).unlisted].join()); };
  to("adult"); to("drama"); box.checked = true; to("adult"); to("drama");
  box.checked = false; typed.add("unlisted").add("genre"); to("adult"); fillKnown(); ready(); to("drama"); box.checked = true; to("adult"); library.listed($); to("drama"); box.checked = true;
  const tag = (t) => { $("tags").value = t; $("tags").dispatchEvent(new Event("input")); got.push([...$("tagHints").children].map((b) => b.textContent).join()); };
  tag("snow, FIC"); tag("snow, boys l"); $("tagHints").firstElementChild.click(); got.push($("tags").value, $("tagHints").hidden, library.said($).tags.join("+")); tag("adult"); tag("fan fiction, fi");
  library.call = async () => ({ safe: false, name: "Bob", at: "bob", stories: [] }); await login("Bob"); const wait = () => new Promise((r) => setTimeout(r, 100)); await wait(); off(); got.push($("alone").hidden, $("outside").hidden);
  $("genre").value = ""; library.call = async () => ({ safe: true, name: "Bob", at: "bob", stories: [] }); await mine(); ready(); off(); got.push($("alone").hidden); $("genre").value = "drama"; ready(); off();
  $("title").value = "Mine"; typed.add("title"); await account.out(); off(); got.push($("title").value, $("outside").hidden);
  return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "publish", siteLogin+script, &got)
	if want := []any{"This story isn't in this browser.", false, true, false, true, true, true, "The gate", false, true, false, false,
		"true,true,true First sign up or log in.First sign up or log in.",
		"true,true,false,true", "false,false,true,false", "true,true,false,true", "true,false,true,true",
		"true,true,false,true", "false,false,true,false", "true,true,false,true", "false,false,true,false",
		"fan fiction,science fiction", "boys' love", "snow, boys' love, ", true, "snow+ boys' love+ ", "", "science fiction",
		"true,true,true First add a second device.First add a second device.", false, true,
		"false,false,true First fill in the main genre, under Info.", true, "false,false,false ",
		"true,true,true First sign up or log in.First sign up or log in.", "Mine", false}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}

// TestAppPage uses the app builder's page in a browser: what it says of a
// story, that making an app again gives the same one, and what an update needs.
func TestAppPage(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	dir := t.TempDir()
	base, out := filepath.Join(dir, "base.apk"), filepath.Join(dir, "out")
	if err := os.WriteFile(base, apkBase(t, "x", ""), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "base.aab"), []byte(aabBase(t)), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, err := exec.Command("node", "scripts/site.js", out, base).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  window.oneSkin = (p) => p; // (the page of the app here is no player)
  const twee = (title, more = "") => ":: StoryTitle\n" + title + "\n\n:: Start\n[chat Alice]\nAlice: Hi.\n" + more + "[ending The end: Done.]\n";
  const f = (path, ...data) => ({ file: new File(data, path.split("/").pop()), path, folder: true });
  const text = (id) => $(id).hidden ? "" : $(id).textContent, got = {}, ids = [];
  const make = async () => { await new Promise((r) => { const o = new MutationObserver(() => { if (!now.busy && !$("make").disabled) { o.disconnect(); r(); } }); o.observe($("make"), { attributes: true }); $("make").click(); }); if (text("made")) throw new Error(text("made")); };
  const key = async () => apkbuild.openKey(new Uint8Array(await (await fetch($("saveKey").href)).arrayBuffer())), id = (k) => apkbuild.readKey(k).id;
  await setStory([f("gate/gate_en.twee", twee("The gate"))]);
  got.asks = !$("iconRow").hidden + " "; await make(); const first = await key(); got.held = !$("saveApp").href && !$("wait").hidden && $("aabMake").disabled;
  $("saveKey").click(); got.free = $("saveApp").href.startsWith("blob:") && $("wait").hidden;
  const wait = async (f) => { for (let i = 0; i < 200 && !f(); i++) await new Promise((r) => setTimeout(r, 50)); };
  $("aabMake").click(); await wait(() => !$("saveAab").hidden); got.store = $("saveAab").download + " " + text("aabSaid"); got.jar = new TextDecoder().decode((await (await fetch($("saveAab").href)).arrayBuffer()).slice(0, 60)).includes("META-INF/MANIFEST.MF");
  $("name").value = "Our gate"; changed(); await make(); got.gone = $("saveAab").hidden && !$("aabMake").hidden && !$("aabMake").disabled && !text("aabSaid"); got.again = id(await key()) === id(first) && !$("doneKey").hidden && !!$("saveApp").href;
  await setStory([f("b/bell_en.twee", twee("The bell"))]); await make(); got.other = id(await key()) !== id(first) && !$("saveApp").href;
  document.querySelector("[value=update]").click(); got.lost = text("iconLost") !== "";
  now.key = first; changed(); got.file = text("placeLost");
  await setStory([f("gate/gate_en.twee", twee("A gate"))]); got.title = text("placeLost");
  await setStory([f("gate/gate_de.twee", twee("Das Tor")), f("gate/gate_en.twee", twee("The gate")), f("gate/icon.png", now.icon)]);
  got.kept = text("placeLost"); got.icon = text("iconLost"); got.asks += !$("iconRow").hidden && !$("both").hidden && $("nameOnly").hidden; await make(); got.up = $("doneKey").hidden && !!$("saveApp").href;
  // an update with a new title: its key file knows it, and the next update is held to that
  await setStory([f("gate/gate_de.twee", twee("Das Tor")), f("gate/gate_en.twee", twee("The new gate"))]); await make(); const second = await key(); got.anew = !$("doneKey").hidden && !text("keyNew") && !!text("keyAgain") && !!$("saveApp").href && id(second) === id(first);
  $("saveKey").click(); now.key = second; changed(); got.next = text("placeLost"); await make(); got.anew &&= $("doneKey").hidden;
  const png = now.icon.slice();
  await setStory([f("gate/gate.twee", twee("The gate", "Alice: [picture a.webp: A]\nAlice: [picture b.png: B]\nAlice: [picture c.png: C]\n")), f("gate/media/b.png", png, new Uint8Array(2097152))]); got.said = [...$("story").querySelectorAll("li")].map((l) => l.textContent);
  const z = await fetch("../starter/story.zip"); await setStory([{ file: new File([await z.blob()], "s.zip"), path: "s.zip" }]); got.zip = text("iconLost") === ""; // (its icon is found in the zip)
  const cut = window.oneSkin, build = apkbuild.build; let skin = ""; window.oneSkin = (p, id) => { skin = id; return p; }; const stub = (o) => { skin = ""; got.page = o.page ? o.page("p") + skin : ""; return build({ ...o, page: null }); };
  apkbuild.build = stub;
  await setStory([f("gate/gate_en.twee", twee("The gate") + "\n:: StorySettings\nskin: neon\n")]); $("name").value = "Gate"; document.querySelector("[name=way]:not([value=update])").click(); changed(); await make(); got.locked = got.page;
  await setStory([f("gate/gate_en.twee", twee("The gate") + "\n:: StorySettings\nlock skin: off\n")]); await make(); got.open = got.page; window.oneSkin = cut; apkbuild.build = build;
  // an icon chosen here stays with a story that came from the editor, which has a thumbnail from then on
  const t = Date.now(); await shelf.put({ id: "g", title: "The gate", file: "gate_en.twee", text: twee("The gate"), made: t, changed: t }); now.iconOwn = false; history.replaceState(null, "", "#story=g"); await fromEditor(setStory, async () => {});
  got.saved = !$("iconRow").hidden + " "; await setIcon(new Blob([png]), true); await make(); now.iconOwn = false; await fromEditor(setStory, async () => ready()); got.saved += $("iconRow").hidden && $("both").hidden && !$("nameOnly").hidden;
  $("make").click(); setStory([f("a.txt", "x")]); await new Promise((r) => setTimeout(r, 1500)); got.race = text("made");
  return got;
`
	var got struct {
		Error, File, Title, Kept, Icon, Race    string
		Next, Store, Asks, Saved                string
		Jar, Gone                               bool
		Anew                                    bool
		Locked, Open                            string
		Again, Other, Lost, Up, Zip, Held, Free bool
		Said                                    []string
	}
	sitePage(t, out, "app", script, &got)
	if got.Error != "" {
		t.Fatal(got.Error)
	}
	if !got.Held || !got.Free {
		t.Errorf("the app waits for its key file: %v; and is there once that is saved: %v", got.Held, got.Free)
	}
	if !strings.HasPrefix(got.Store, "the-gate.aab the-gate.aab, ") || !got.Jar || !got.Gone {
		t.Errorf("the bundle for Google Play: %q, signed: %v, away with the next app: %v", got.Store, got.Jar, got.Gone)
	}
	if got.Asks != "true true" {
		t.Errorf("a story that isn't from the editor can get another icon, with a thumbnail and without: %q", got.Asks)
	}
	if got.Saved != "true true" {
		t.Errorf("a story from the editor is asked for an icon only until it has one: %q", got.Saved)
	}
	if !got.Again || !got.Other {
		t.Errorf("the same story made again has the same app: %v; another story has another: %v", got.Again, got.Other)
	}
	if !got.Lost || !got.Zip || got.Icon != "" || !got.Up {
		t.Errorf("an update: %+v", got)
	}
	if !strings.Contains(got.File, "gate_en.twee") || !strings.Contains(got.Title, "The gate") || got.Kept != "" {
		t.Errorf("a reader's place: %q, %q, %q", got.File, got.Title, got.Kept)
	}
	if !got.Anew || got.Next != "" {
		t.Errorf("an update with a new title gives its key file: %v; the next update hears %q", got.Anew, got.Next)
	}
	if got.Locked != "pneon" || got.Open != "p" { // (without ink, that one too)
		t.Errorf("the app of a story that keeps to its skin is cut to %q, of another to %q", got.Locked, got.Open)
	}
	if len(got.Said) != 3 || !strings.HasPrefix(got.Said[0], "a.webp can't be played") || !strings.HasPrefix(got.Said[1], "b.png can't be used") || !strings.HasPrefix(got.Said[2], "c.png isn't in") {
		t.Errorf("the story's slips: %q", got.Said)
	}
	if !strings.HasPrefix(got.Race, "Something was changed meanwhile") {
		t.Errorf("a story changed meanwhile: %q", got.Race)
	}
}

// TestAppKeyKept checks the app page's other way to keep an app's key: with the
// author's account, which gives it again for an update by itself. The passkey and
// the library are stood in for.
func TestAppKeyKept(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	dir := t.TempDir()
	base, out := filepath.Join(dir, "base.apk"), filepath.Join(dir, "out")
	if err := os.WriteFile(base, apkBase(t, "x", ""), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", "scripts/site.js", out, base)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	var got struct {
		Error string
		Out   []string
	}
	sitePage(t, out, "app", siteLogin+`
  window.oneSkin = (p) => p; // (the page of the app here is no player)
  const out = [], boxes = []; let used = 0, full = false;
  library.call = async () => ({ name: "Alice", at: "alice", stories: [] }); const need = account.need; account.need = async () => { if (!account.me) { used++; await login("Alice"); } return need(); };
  Object.assign(passkey, { can: true, keep: async (at, a, text) => { if (a.by !== "Alice") throw new Error("another author"); if (full) throw new Error("full"); boxes.unshift(text); }, apps: async () => [...boxes] });
  const put = (title, file) => setStory([{ file: new File([":: StoryTitle\n" + title + "\n\n:: Start\n[chat Alice]\nAlice: Hi.\n[ending The end: Done.]\n"], file), path: file }]);
  const idle = async (f) => { for (let n = 0; n < 200; n++) { if (f()) return; await new Promise((r) => setTimeout(r, 50)); } throw new Error("waited: " + f); };
  const make = async () => { $("make").click(); await idle(() => !now.busy && !$("make").disabled); if (!$("made").hidden && $("made").textContent) throw new Error($("made").textContent); }, free = () => $("saveApp").href.startsWith("blob:"), offers = () => ["saveKey", "keyNew", "keyKept", "keyAgain", "keepUse"].filter((id) => $(id).offsetParent !== null).join();
  const found = () => idle(() => !$("keySaid").textContent.startsWith("Looking")), ways = () => [$("keyPass"), $("keyFile"), $("keyWhich")].filter((e) => e.offsetParent !== null).map((e) => e.id === "keyWhich" ? "which" : e.textContent).join(", ");
  await put("The gate", "gate_en.twee"); await make(); out.push("held " + !free()); $("keepUse").click(); await idle(() => !$("keepUse").disabled); out.push("free " + free() + ", offers " + offers());
  await put("The lamp", "lamp_en.twee"); await make(); out.push("kept " + boxes.length + ", logged in " + used + ", free " + free() + ", offers " + offers());
  await put("The gate", "gate_en.twee"); document.querySelector("[name=way][value=update]").click(); await found(); out.push(ways());
  out.push([...$("keyWhich").options].map((o) => o.text) + ": " + $("keyWhich").selectedOptions[0].text + " " + (now.key === boxes[1])); await make(); out.push("asks " + !$("doneKey").hidden);
  await put("The bell", "bell_en.twee"); await found(); out.push($("keyWhich").selectedOptions[0].text + " " + (now.key === "") + " " + !$("keyWhichRow").hidden);
  // an update whose key file changes: the account has it, and its file is offered only if the account can't take it
  $("keyWhich").value = 1; $("keyWhich").dispatchEvent(new Event("change")); let n = boxes.length; await make(); out.push("up " + (boxes.length - n) + " " + apkbuild.readKey(boxes[0]).story.title + " " + free() + ", offers " + offers());
  full = true; await put("The horn", "horn_en.twee"); await make(); out.push("full " + free() + ", offers " + offers() + " " + $("keepSaid").textContent);
  full = false; $("keepUse").click(); await idle(() => !$("keepUse").disabled); out.push("then " + offers() + " " + $("keepSaid").textContent);
  // the same when the key file is as it was: that it isn't in the account is said; and what is changed while it is sent counts
  full = true; now.key = boxes[0]; changed(); await make(); out.push("quiet " + free() + ", offers " + offers() + " " + $("keepSaid").textContent);
  full = false; { const real = passkey.keep; passkey.keep = async (...a) => { $("name").value = "Else"; changed(); return real(...a); }; $("make").click(); await idle(() => !now.busy); out.push($("done").hidden + " " + $("made").textContent); passkey.keep = real; }
  full = true; document.querySelector("[name=way][value=new]").click(); await put("The drum", "drum_en.twee"); await make(); out.push("new " + free() + ", offers " + offers());
  document.querySelector("[name=way][value=update]").click();
  const kept = boxes.splice(0); $("keyPass").click(); await idle(() => !$("keyPass").disabled); out.push($("keySaid").textContent + " " + ways());
  // the library doesn't answer; then a key file, and back to the account; logged out, its key goes, and comes back with the author
  const real = passkey.apps; passkey.apps = async () => { throw new Error("no answer"); }; $("keyPass").click(); await idle(() => !$("keyPass").disabled); out.push($("keySaid").textContent + ": " + ways());
  passkey.apps = real; boxes.push(...kept); await put("The lamp", "lamp_en.twee"); await found(); out.push(apkbuild.readKey(now.key).story.title + ": " + ways());
  useKey(kept[0], "file"); out.push(ways()); await put("The lamp", "lamp_en.twee"); out.push("file " + (now.key === kept[0])); $("keyPass").click(); await idle(() => !$("keyPass").disabled); out.push(apkbuild.readKey(now.key).story.title);
  await account.out(); await idle(() => !now.key); out.push(ways()); $("keyPass").click(); await idle(() => now.key); out.push(apkbuild.readKey(now.key).story.title);
  return { out };`, &got)
	want := []string{"held true", "free true, offers saveKey,keyKept", "kept 2, logged in 1, free true, offers saveKey,keyKept", "Use a key file instead, which", "The lamp,The gate: The gate true", "asks false", "Choose the app true true",
		"up 1 The bell true, offers ", "full true, offers saveKey,keyAgain,keepUse full", "then  It is in your account.", "quiet true, offers keepUse full", "true Something was changed meanwhile. Make the app again.", "new false, offers saveKey,keyNew,keepUse", "No app's key is kept in your account. Choose the key file. Choose the key file",
		"no answer: Get it from my account, Choose the key file", "The lamp: Use a key file instead, which", "Get it from my account, Choose the key file", "file true", "The lamp", "Log in to get it, Choose the key file", "The lamp"}
	if got.Error != "" || !reflect.DeepEqual(got.Out, want) {
		t.Errorf("%s\n got %q\nwant %q", got.Error, got.Out, want)
	}
}

// TestAppKeyFiles saves an app's key as a keystore and reads it back, and
// locks it for Google Play as Google's own tool does: the key wrapped with
// AES (RFC 5649), and that key with Google's.
func TestAppKeyFiles(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	const script = `
const a = require("./site/apk.js"), c = require("crypto"), fs = require("fs");
const no = (p) => p.then(() => "taken", (e) => e.message.slice(0, 16));
(async () => {
  const text = await a.makeKey("Älice's gate"), b = await a.keystore(text), bent = b.slice(), was = new TextEncoder().encode(text); bent[700] ^= 4;
  const { publicKey, privateKey } = c.generateKeyPairSync("rsa", { modulusLength: 4096 }), zip = Buffer.from(await a.forPlay(text, publicKey.export({ type: "spki", format: "pem" })));
  const at = zip.indexOf("encryptedPrivateKey") + 19 + zip.readUInt16LE(28), size = zip.readUInt32LE(22), sealed = zip.subarray(at, at + size);
  const raw = c.privateDecrypt({ key: privateKey, padding: c.constants.RSA_PKCS1_OAEP_PADDING, oaepHash: "sha1" }, sealed.subarray(0, 512));
  const open = c.createDecipheriv("id-aes256-wrap-pad", raw, Buffer.from("a65959a6", "hex")), key = Buffer.concat([open.update(sealed.subarray(512)), open.final()]);
  const cert = /-----BEGIN CERT[^]*-----\n/.exec(text)[0];
  fs.writeFileSync(process.argv[1], b);
  console.log([await a.openKey(b) === text, await a.openKey(was) === text, await no(a.openKey(bent)), await no(a.openKey(b.slice(0, 900))),
    key.equals(Buffer.from(a.readKey(text).secret)), zip.includes("certificate.pem"), zip.includes(cert), await no(a.forPlay(text, cert))].join(" | "));
})();`
	file := filepath.Join(t.TempDir(), "key.p12")
	b, err := exec.Command("node", "-e", script, file).CombinedOutput()
	const want = "true | true | This isn't a key | This isn't a key | true | true | true | This isn't the e\n"
	if err != nil || string(b) != want {
		t.Fatalf("%v: %s\nwant %s", err, b, want)
	}
	if _, err := exec.LookPath("openssl"); err == nil {
		b, err := exec.Command("openssl", "pkcs12", "-in", file, "-passin", "pass:campfires", "-nodes").CombinedOutput()
		if err != nil || !strings.Contains(string(b), "friendlyName: campfires") || !strings.Contains(string(b), "BEGIN PRIVATE KEY") {
			t.Errorf("openssl: %v, %d bytes", err, len(b))
		}
	}
}
