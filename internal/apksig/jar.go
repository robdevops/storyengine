package apksig

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rsa"
	"encoding/asn1"
	"encoding/base64"
	"fmt"
	"io"
	"slices"
	"strings"
)

// The older signature is three kinds of file in META-INF/: MANIFEST.MF,
// with a digest of each of the app's files; NAME.SF, with digests of the
// manifest; and NAME.RSA, a PKCS #7 signature of NAME.SF.

const (
	metaInf  = "META-INF/"
	maxList  = 32 << 20 // the largest manifest read
	maxEntry = 1 << 30  // the largest file read
)

// jarHashes are the digests of the lists, the strongest first.
var jarHashes = []struct {
	name string
	hash crypto.Hash
}{
	{"SHA-512", crypto.SHA512},
	{"SHA-384", crypto.SHA384},
	{"SHA-256", crypto.SHA256},
	{"SHA1", crypto.SHA1},
	{"SHA-1", crypto.SHA1},
}

func sum(h crypto.Hash, b []byte) []byte {
	x := h.New()
	x.Write(b)
	return x.Sum(nil)
}

// section is a part of a list: its lines' values by their names in
// lower case, and the part as it stands, which its digest is of.
type section struct {
	values map[string]string
	raw    []byte
}

// digest is the strongest digest s gives under a name ending in suffix.
func (s section) digest(suffix string) (crypto.Hash, []byte, bool) {
	for _, h := range jarHashes {
		if v, ok := s.values[strings.ToLower(h.name+suffix)]; ok {
			b, err := base64.StdEncoding.DecodeString(v)
			return h.hash, b, err == nil
		}
	}
	return 0, nil, false
}

// fits is whether s's strongest digest is b's.
func (s section) fits(suffix string, b []byte) bool {
	h, want, ok := s.digest(suffix)
	return ok && bytes.Equal(sum(h, b), want)
}

// sections reads a list: its head, and its parts by the file each names.
func sections(b []byte) (head section, files map[string]section, err error) {
	files = map[string]section{}
	b = bytes.TrimLeft(b, "\r\n")
	for first := true; len(b) > 0; first = false {
		s := section{values: map[string]string{}}
		rest, last := b, ""
		for len(rest) > 0 {
			line := rest
			if i := bytes.IndexAny(rest, "\r\n"); i < 0 {
				rest = nil
			} else {
				line = rest[:i]
				i += len("\n")
				if bytes.HasPrefix(rest[i-0x01:], []byte("\r\n")) {
					i++
				}
				rest = rest[i:]
			}
			if len(line) == 0 {
				break
			}
			if line[0] == 0x20 { // the line before goes on
				if last != "" {
					s.values[last] += string(line[1:])
				} else if !first {
					return head, nil, errDamaged
				}
				continue
			}
			name, value, ok := strings.Cut(string(line), ":")
			last = strings.ToLower(name)
			if _, twice := s.values[last]; (!ok || twice) && !first { // the head can say anything
				return head, nil, errDamaged
			}
			s.values[last] = strings.TrimPrefix(value, " ")
		}
		s.raw = b[:len(b)-len(rest)]
		b = rest
		if first {
			head = s
			continue
		}
		name, ok := s.values["name"]
		if !ok {
			if len(s.values) == 0 { // a blank line more
				continue
			}
			return head, nil, errDamaged
		}
		if _, twice := files[name]; twice {
			return head, nil, errDamaged
		}
		files[name] = s
	}
	return head, files, nil
}

// isSignature is whether a file is one of the signature's own, which no
// list covers.
func isSignature(name string) bool {
	upper := strings.ToUpper(name)
	rest, ok := strings.CutPrefix(upper, metaInf)
	if !ok || strings.Contains(rest, "/") {
		return false
	}
	return rest == "MANIFEST.MF" || slices.ContainsFunc([]string{".SF", ".RSA", ".DSA", ".EC"}, func(x string) bool { return strings.HasSuffix(rest, x) })
}

func readFile(f *zip.File, limit uint64) ([]byte, error) {
	if f.UncompressedSize64 > limit {
		return nil, fmt.Errorf("%w: a file of it is too large", ErrCant)
	}
	r, err := f.Open()
	if err != nil {
		return nil, changed("%v", err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, changed("%v", err)
	}
	return b, nil
}

// checkJAR is Check of an APK with the older signature alone.
func checkJAR(r io.ReaderAt, size int64, known func(string) bool) ([]string, error) {
	z, err := openZip(r, size)
	if err != nil {
		return nil, err
	}
	files := map[string]*zip.File{}
	for _, f := range z.File {
		if _, twice := files[f.Name]; twice {
			return nil, changed("two of its files have one name")
		}
		files[f.Name] = f
	}
	var certs []string
	err = ErrUnsigned
	for _, f := range z.File {
		upper := strings.ToUpper(f.Name)
		ext := upper[strings.LastIndex(upper, ".")+1:]
		if !isSignature(f.Name) || ext != "RSA" && ext != "DSA" && ext != "EC" {
			continue
		}
		b, rerr := readFile(f, maxBlock)
		if rerr != nil {
			return certs, rerr
		}
		s, perr := parsePKCS7(b)
		if perr != nil {
			return certs, fmt.Errorf("%w: %v", ErrCant, perr)
		}
		sha := fingerprint(s.cert)
		if !slices.Contains(certs, sha) {
			certs = append(certs, sha)
		}
		if err == ErrUnsigned {
			err = ErrOther
		}
		if known(sha) && err != nil {
			stem := f.Name[:len(f.Name)-len(ext)]
			list := files[stem+"SF"]
			if list == nil {
				list = files[stem+"sf"]
			}
			err = checkLists(z, s, list, files[metaInf+"MANIFEST.MF"])
		}
	}
	return certs, err
}

// checkLists checks that s signed the list sf, that sf is of the
// manifest, and that the manifest is of z's files, all of them.
func checkLists(z *zip.Reader, s pkcs7, sf, manifest *zip.File) error {
	if sf == nil || manifest == nil {
		return changed("a list of its signature is missing")
	}
	b, err := readFile(sf, maxList)
	if err != nil {
		return err
	}
	if err := s.check(b); err != nil {
		return err
	}
	head, parts, err := sections(b)
	if err != nil {
		return changed("%v", err)
	}
	for _, id := range strings.Split(head.values["x-android-apk-signed"], ",") {
		if id = strings.TrimSpace(id); id == "2" || id == "3" {
			return changed("its newer signature was taken out")
		}
	}
	m, err := readFile(manifest, maxList)
	if err != nil {
		return err
	}
	_, listed, err := sections(m)
	if err != nil {
		return changed("%v", err)
	}
	if !head.fits("-Digest-Manifest", m) { // else each part of it has to fit
		for name, l := range listed {
			if p, ok := parts[name]; !ok || !p.fits("-Digest", l.raw) {
				return changed("its list of files doesn't fit its signature")
			}
		}
		for name := range parts {
			if _, ok := listed[name]; !ok {
				return changed("files were taken out of it")
			}
		}
	}
	var fs []*zip.File
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "/") || isSignature(f.Name) {
			continue
		}
		if _, ok := listed[f.Name]; ok {
			fs = append(fs, f)
		} else {
			return changed("files were added to it")
		}
	}
	if len(fs) < len(listed) {
		found := map[string]bool{}
		for _, f := range z.File {
			found[f.Name] = true
		}
		for name := range listed {
			if !found[name] {
				return changed("files were taken out of it")
			}
		}
	}
	return each(len(fs), func() func(int) error {
		return func(i int) error {
			hash, want, ok := listed[fs[i].Name].digest("-Digest")
			if !ok {
				return changed("a file of it has no digest")
			}
			if fs[i].UncompressedSize64 > maxEntry {
				return fmt.Errorf("%w: a file of it is too large", ErrCant)
			}
			r, err := fs[i].Open()
			if err != nil {
				return changed("%v", err)
			}
			defer r.Close()
			h := hash.New()
			if _, err := io.Copy(h, r); err != nil {
				return changed("%v", err)
			}
			if !bytes.Equal(h.Sum(nil), want) {
				return changed("a file of it isn't the one that was signed")
			}
			return nil
		}
	})
}

// pkcs7 is a PKCS #7 signature of a file that is not in it: its
// signer's certificate, the digest it is made with, and, if it signs
// attributes in the file's place, those.
type pkcs7 struct {
	cert  []byte
	hash  crypto.Hash
	attrs asn1.RawValue
	sig   []byte
}

var (
	oidSignedData    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}
	oidMessageDigest = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 4}
	digestOIDs       = map[string]crypto.Hash{
		"1.3.14.3.2.26": crypto.SHA1,
		sha2OID + ".1":  crypto.SHA256,
		sha2OID + ".2":  crypto.SHA384,
		sha2OID + ".3":  crypto.SHA512,
	}
)

// sha2OID starts the object ids of the SHA-2 digests.
const sha2OID = "2.16.840.1.101.3.4.2"

// algorithmID is an X.509 AlgorithmIdentifier.
type algorithmID struct {
	Algorithm  asn1.ObjectIdentifier
	Parameters asn1.RawValue `asn1:"optional"`
}

// parsePKCS7 reads a signature with one signer, whose certificate is
// found by the issuer and serial number the signer gives.
func parsePKCS7(b []byte) (pkcs7, error) {
	var info struct {
		Type    asn1.ObjectIdentifier
		Content asn1.RawValue `asn1:"explicit,tag:0"`
	}
	var data struct {
		Version int
		Digests asn1.RawValue
		Content asn1.RawValue
		Certs   asn1.RawValue   `asn1:"optional,tag:0"`
		CRLs    asn1.RawValue   `asn1:"optional,tag:1"`
		Signers []asn1.RawValue `asn1:"set"`
	}
	var one struct {
		Version int
		Cert    struct {
			Issuer asn1.RawValue
			Serial asn1.RawValue
		}
		Digest     algorithmID
		Attributes asn1.RawValue `asn1:"optional,tag:0"`
		Algorithm  algorithmID
		Signature  []byte
		More       asn1.RawValue `asn1:"optional,tag:1"`
	}
	if _, err := asn1.Unmarshal(b, &info); err != nil || !info.Type.Equal(oidSignedData) {
		return pkcs7{}, errDamaged
	}
	if _, err := asn1.Unmarshal(info.Content.Bytes, &data); err != nil || len(data.Signers) != 1 {
		return pkcs7{}, errDamaged
	}
	if _, err := asn1.Unmarshal(data.Signers[0].FullBytes, &one); err != nil {
		return pkcs7{}, errDamaged
	}
	for rest := data.Certs.Bytes; len(rest) > 0; {
		var c asn1.RawValue
		var err error
		if rest, err = asn1.Unmarshal(rest, &c); err != nil {
			return pkcs7{}, errDamaged
		}
		if issuer, serial, ok := namesOf(c.FullBytes); ok && bytes.Equal(issuer, one.Cert.Issuer.FullBytes) && bytes.Equal(serial, one.Cert.Serial.FullBytes) {
			return pkcs7{cert: c.FullBytes, hash: digestOIDs[one.Digest.Algorithm.String()], attrs: one.Attributes, sig: one.Signature}, nil
		}
	}
	return pkcs7{}, errDamaged
}

// namesOf is a certificate's issuer and serial number, as they stand.
func namesOf(cert []byte) (issuer, serial []byte, ok bool) {
	var c struct {
		TBS struct {
			Version   asn1.RawValue `asn1:"optional,explicit,tag:0"`
			Serial    asn1.RawValue
			Algorithm asn1.RawValue
			Issuer    asn1.RawValue
			Validity  asn1.RawValue
			Subject   asn1.RawValue
			Key       asn1.RawValue
			IssuerID  asn1.RawValue `asn1:"optional,tag:1"`
			SubjectID asn1.RawValue `asn1:"optional,tag:2"`
			More      asn1.RawValue `asn1:"optional,tag:3"`
		}
		Algorithm asn1.RawValue
		Signature asn1.BitString
	}
	if _, err := asn1.Unmarshal(cert, &c); err != nil {
		return nil, nil, false
	}
	return c.TBS.Issuer.FullBytes, c.TBS.Serial.FullBytes, true
}

// check checks that s is a signature of b, by its certificate's key.
func (s pkcs7) check(b []byte) error {
	key, err := keyOf(s.cert)
	if err != nil {
		return err
	}
	if s.hash == 0 {
		return fmt.Errorf("%w: it is of a kind not known here", ErrCant)
	}
	if len(s.attrs.FullBytes) > 0 {
		if !signsDigest(s.attrs.Bytes, sum(s.hash, b)) {
			return changed("its list of digests isn't the one that was signed")
		}
		b = bytes.Clone(s.attrs.FullBytes)
		b[0] = 0x31 // signed as the SET it is
	}
	if rsa.VerifyPKCS1v15(key, s.hash, sum(s.hash, b), s.sig) != nil {
		return changed("its signature doesn't fit its certificate")
	}
	return nil
}

// signsDigest is whether the attributes attrs give the one digest want.
func signsDigest(attrs, want []byte) bool {
	n, fits := 0, false
	for len(attrs) > 0 {
		var a struct {
			Type   asn1.ObjectIdentifier
			Values [][]byte `asn1:"set"`
		}
		var raw asn1.RawValue
		rest, err := asn1.Unmarshal(attrs, &raw)
		if err != nil {
			return false
		}
		attrs = rest
		var kind struct {
			Type asn1.ObjectIdentifier
			Rest asn1.RawValue
		}
		if _, err := asn1.Unmarshal(raw.FullBytes, &kind); err != nil {
			return false
		}
		if !kind.Type.Equal(oidMessageDigest) {
			continue
		}
		if _, err := asn1.Unmarshal(raw.FullBytes, &a); err != nil || len(a.Values) != 1 {
			return false
		}
		n++
		fits = bytes.Equal(a.Values[0], want)
	}
	return n == 1 && fits
}
