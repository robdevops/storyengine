// Package apksigtest makes small Android apps signed the older way, for tests.
package apksigtest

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
	"encoding/hex"
	"math/big"
	"testing"
	"time"
)

var (
	oidSignedData    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}
	oidMessageDigest = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 4}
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

// JAR is an app of files, their names and texts in turn, with its
// signature's files after them, by a new key, with attributes if attrs is
// set; and the SHA-256 of its certificate.
func JAR(t *testing.T, files []string, attrs bool) ([]string, string) {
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
	files = append([]string{}, files...)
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
	print := sha256.Sum256(cert)
	return files, hex.EncodeToString(print[:])
}

// Zip is a zip of files, their names and texts in turn.
func Zip(t *testing.T, files []string) []byte {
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
