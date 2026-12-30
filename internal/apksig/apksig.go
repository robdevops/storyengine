// Package apksig checks whether an Android app is signed with one of a
// set of known certificates and unchanged since: by the APK Signature
// Schemes v2, v3 and v3.1, which cover the whole file, or, for an app
// with none of those, by the older JAR signature (v1), which covers its
// files one by one.
//
// Only the known certificates' signatures are checked. A certificate is
// public, so anyone can put one in a package: finding it there proves
// nothing until its signature fits.
package apksig

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rsa"
	_ "crypto/sha1" // old packages' digests
	"crypto/sha256"
	_ "crypto/sha512"
	"crypto/x509"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"runtime"
	"slices"
	"sync"
)

// What is wrong with a package, as errors.Is tells them apart.
var (
	ErrUnsigned = errors.New("it isn't signed")
	ErrOther    = errors.New("it is signed by someone else")
	ErrChanged  = errors.New("it was changed since it was signed")
	ErrCant     = errors.New("its signature can't be checked")
)

func changed(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrChanged, fmt.Sprintf(format, a...))
}

// The signing block's ids of the schemes that sign a whole file.
const (
	schemeV2  = 0x7109871a
	schemeV3  = 0xf05368c0
	schemeV31 = 0x1b93ad61
)

const (
	magic    = "APK Sig Block 42"
	maxBlock = 16 << 20 // the largest signing block read
	chunk    = 1 << 20  // the size of the pieces a file is hashed in

	maxSigners = 10 // the most a scheme has, as on Android
)

// Check checks the APK r, of size bytes: nil if it is signed with a
// certificate known tells by its SHA-256 (64 lowercase hex digits), and
// is as it was when signed. It also gives the SHA-256 of each
// certificate the APK says it is signed with, whatever it finds.
func Check(r io.ReaderAt, size int64, known func(cert string) bool) (certs []string, err error) {
	at, err := layoutOf(r, size)
	if err != nil {
		return nil, err
	}
	blocks, err := at.schemes(r)
	if err != nil {
		return nil, err
	}
	if len(blocks) == 0 {
		return checkJAR(r, size, known)
	}
	err = ErrOther
	for _, id := range []uint32{schemeV31, schemeV3, schemeV2} {
		b, ok := blocks[id]
		if !ok {
			continue
		}
		signers, perr := signersOf(b, id != schemeV2)
		if perr != nil {
			return certs, changed("%v", perr)
		}
		for _, s := range signers {
			if !slices.Contains(certs, s.sha) {
				certs = append(certs, s.sha)
			}
			if known(s.sha) && err != nil { // the first that fits settles it: it covers every byte but the block itself
				err = s.check(r, at)
			}
		}
	}
	return certs, err
}

// layout is where the parts of an APK are: its files up to block, the
// signing block up to dir, the zip's list of files up to end, and the
// zip's end record.
type layout struct {
	block, dir, end int64
	tail            []byte // the end record
}

func layoutOf(r io.ReaderAt, size int64) (layout, error) {
	const eocd = 22
	n := min(size, eocd+1<<16)
	b := make([]byte, n)
	if _, err := r.ReadAt(b, size-n); err != nil && err != io.EOF {
		return layout{}, err
	}
	for i := len(b) - eocd; i >= 0; i-- {
		if string(b[i:][:4]) != "PK\x05\x06" || i+eocd+int(binary.LittleEndian.Uint16(b[i+20:])) != len(b) {
			continue
		}
		at := layout{end: size - n + int64(i), tail: b[i:]}
		at.dir = int64(binary.LittleEndian.Uint32(b[i+16:]))
		at.block = at.dir
		if at.dir+int64(binary.LittleEndian.Uint32(b[i+12:])) != at.end {
			return layout{}, changed("its zip isn't laid out as an app's")
		}
		return at, nil
	}
	return layout{}, changed("its zip has no end, or more after it")
}

// schemes is the signing block's parts of the schemes read here, by id;
// none if the APK has no signing block.
func (at *layout) schemes(r io.ReaderAt) (map[uint32][]byte, error) {
	foot := make([]byte, 24)
	if at.dir < 32 {
		return nil, nil
	}
	if _, err := r.ReadAt(foot, at.dir-24); err != nil {
		return nil, err
	}
	if string(foot[8:]) != magic {
		return nil, nil
	}
	n := binary.LittleEndian.Uint64(foot)
	if n < 24 || n > maxBlock || int64(n)+8 > at.dir {
		return nil, changed("its signing block is damaged")
	}
	b := make([]byte, n+8)
	if _, err := r.ReadAt(b, at.dir-int64(len(b))); err != nil {
		return nil, err
	}
	if binary.LittleEndian.Uint64(b) != n {
		return nil, changed("its signing block is damaged")
	}
	at.block = at.dir - int64(len(b))
	out := map[uint32][]byte{}
	for b = b[8 : len(b)-24]; len(b) > 0; {
		if len(b) < 12 {
			return nil, changed("its signing block is damaged")
		}
		n := binary.LittleEndian.Uint64(b)
		if n < 4 || n > uint64(len(b)-8) {
			return nil, changed("its signing block is damaged")
		}
		if id := binary.LittleEndian.Uint32(b[8:]); id == schemeV2 || id == schemeV3 || id == schemeV31 {
			if _, twice := out[id]; twice {
				return nil, changed("its signing block is damaged")
			}
			out[id] = b[12 : 8+n]
		}
		b = b[8+n:]
	}
	return out, nil
}

// signer is one signer of a scheme: what it signed, its signatures and
// the digests it signed, by algorithm, and its certificate.
type signer struct {
	signed        []byte
	sigs, digests map[uint32][]byte
	cert          []byte
	sha           string
}

// algorithm is a signature algorithm of the schemes: RSA alone, as every
// known certificate's is. Its digest is of the file in pieces.
type algorithm struct {
	hash crypto.Hash
	pss  bool
}

var algorithms = map[uint32]algorithm{
	0x0101: {crypto.SHA256, true},
	0x0102: {crypto.SHA512, true},
	0x0103: {crypto.SHA256, false},
	0x0104: {crypto.SHA512, false},
}

var errDamaged = errors.New("its signature is damaged")

// cut takes a piece off b, which starts with its length.
func cut(b *[]byte) ([]byte, error) {
	if len(*b) < 4 {
		return nil, errDamaged
	}
	n := binary.LittleEndian.Uint32(*b)
	if uint64(n) > uint64(len(*b)-4) {
		return nil, errDamaged
	}
	p := (*b)[4 : 4+n]
	*b = (*b)[4+n:]
	return p, nil
}

// pairs is a list of algorithms with a value for each.
func pairs(b []byte) (map[uint32][]byte, error) {
	out := map[uint32][]byte{}
	for len(b) > 0 {
		p, err := cut(&b)
		if err != nil || len(p) < 8 {
			return nil, errDamaged
		}
		id := binary.LittleEndian.Uint32(p)
		p = p[4:]
		if out[id], err = cut(&p); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// signersOf reads the signers of a scheme's part b; v3's and v3.1's
// also give the Android versions they are for.
func signersOf(b []byte, versions bool) ([]signer, error) {
	list, err := cut(&b)
	if err != nil {
		return nil, err
	}
	var out []signer
	for len(list) > 0 {
		b, err := cut(&list)
		if err != nil {
			return nil, err
		}
		s := signer{}
		if s.signed, err = cut(&b); err != nil {
			return nil, err
		}
		if versions {
			if len(b) < 8 {
				return nil, errDamaged
			}
			b = b[8:]
		}
		sigs, err := cut(&b)
		if err != nil {
			return nil, err
		}
		if s.sigs, err = pairs(sigs); err != nil {
			return nil, err
		}
		data := s.signed
		digests, err := cut(&data)
		if err != nil {
			return nil, err
		}
		if s.digests, err = pairs(digests); err != nil {
			return nil, err
		}
		certs, err := cut(&data)
		if err != nil {
			return nil, err
		}
		if s.cert, err = cut(&certs); err != nil { // the first is the signer's own
			return nil, err
		}
		s.sha = fingerprint(s.cert)
		if out = append(out, s); len(out) > maxSigners {
			return nil, errDamaged
		}
	}
	return out, nil
}

func fingerprint(cert []byte) string {
	h := sha256.Sum256(cert)
	return hex.EncodeToString(h[:])
}

// keyOf is the RSA key of a certificate.
func keyOf(cert []byte) (*rsa.PublicKey, error) {
	c, err := x509.ParseCertificate(cert)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCant, err)
	}
	key, ok := c.PublicKey.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("%w: its key isn't RSA", ErrCant)
	}
	return key, nil
}

// check checks s's signature with its own certificate, and that the APK
// r is what it signed.
func (s signer) check(r io.ReaderAt, at layout) error {
	key, err := keyOf(s.cert)
	if err != nil {
		return err
	}
	fits := false
	for id, sig := range s.sigs {
		a, ok := algorithms[id]
		if !ok {
			continue
		}
		h := a.hash.New()
		h.Write(s.signed)
		if a.pss {
			err = rsa.VerifyPSS(key, a.hash, h.Sum(nil), sig, &rsa.PSSOptions{SaltLength: a.hash.Size()})
		} else {
			err = rsa.VerifyPKCS1v15(key, a.hash, h.Sum(nil), sig)
		}
		if err != nil {
			return changed("its signature doesn't fit its certificate")
		}
		got, err := at.digest(r, a.hash)
		if err != nil {
			return err
		}
		if !bytes.Equal(got, s.digests[id]) {
			return changed("it doesn't hold what was signed")
		}
		fits = true
	}
	if !fits {
		return fmt.Errorf("%w: it is of a kind not known here", ErrCant)
	}
	return nil
}

// digest is the digest of all of r but its signing block, hashed in
// pieces, several at a time.
func (at layout) digest(r io.ReaderAt, hash crypto.Hash) ([]byte, error) {
	tail := bytes.Clone(at.tail)
	binary.LittleEndian.PutUint32(tail[16:], uint32(at.block)) // as it was before the signing block
	type piece struct {
		r   io.ReaderAt
		off int64
		n   int
	}
	var ps []piece
	add := func(r io.ReaderAt, from, to int64) {
		for ; from < to; from += chunk {
			ps = append(ps, piece{r, from, int(min(chunk, to-from))})
		}
	}
	add(r, 0, at.block)
	add(r, at.dir, at.end)
	add(bytes.NewReader(tail), 0, int64(len(tail)))
	sums := make([]byte, 5+len(ps)*hash.Size())
	sums[0] = 0x5a
	binary.LittleEndian.PutUint32(sums[1:], uint32(len(ps)))
	err := each(len(ps), func() func(int) error {
		buf := make([]byte, 5+chunk)
		buf[0] = 0xa5
		return func(i int) error {
			p := ps[i]
			binary.LittleEndian.PutUint32(buf[1:], uint32(p.n))
			if n, err := p.r.ReadAt(buf[5:5+p.n], p.off); n < p.n {
				return err
			}
			h := hash.New()
			h.Write(buf[:5+p.n])
			h.Sum(sums[5+hash.Size()*i:][:0])
			return nil
		}
	})
	if err != nil {
		return nil, err
	}
	h := hash.New()
	h.Write(sums)
	return h.Sum(nil), nil
}

// each runs a function on 0 to n-1, several at a time, each worker with
// one that worker makes, and gives the first error.
func each(n int, worker func() func(int) error) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first error
	next := 0
	for range min(n, runtime.GOMAXPROCS(0)) {
		wg.Go(func() {
			f := worker()
			for {
				mu.Lock()
				i, stop := next, first != nil
				next++
				mu.Unlock()
				if stop || i >= n {
					return
				}
				if err := f(i); err != nil {
					mu.Lock()
					if first == nil {
						first = err
					}
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return first
}

// openZip is r as a zip whose files start at its first byte: a program
// put in front of an app signed the older way would run in its place.
func openZip(r io.ReaderAt, size int64) (*zip.Reader, error) {
	head := make([]byte, 4)
	if _, err := r.ReadAt(head, 0); err != nil || string(head) != "PK\x03\x04" {
		return nil, changed("something was put in front of it")
	}
	z, err := zip.NewReader(r, size)
	if err != nil {
		return nil, changed("%v", err)
	}
	return z, nil
}
