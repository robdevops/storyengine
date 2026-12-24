package objc

import (
	"debug/macho"
	"encoding/binary"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A function of a Swift app's is run by the same instructions as a
// method of Objective-C's (run.go), but its values are kept as the
// processor has them, all numbers: a string is two words, a dictionary is
// its table in memory, which the app's own code looks things up in and
// changes. What the run knows nothing of, like the object a function
// is one of, is an address nothing is at; what is read there is another
// such, the same each time, and no sum can be made of one. Only the
// functions of libraries are answered here.

// swift is the memory of a run under way, and what it knows of it.
type swift struct {
	f      *File
	pages  map[uint64]*page
	heap   uint64 // where the next thing the run makes goes
	next   uint64 // the next address of something unknown
	from   map[uint64]uint64
	at     map[uint64]*table // the story's variables', by address
	hash   map[uint64]*hash
	names  map[uint64]string // the things of libraries, by the address the run gives each
	reads  map[string]uint64
	looked *[]string // the array a string is looked up in, if it is wanted
	dirty  []uint64  // where the app's code has changed what the run didn't make
	scr    *showing  // the screen it opens, if it is one's
}

const pageSize = 1 << 12

type page struct {
	data [pageSize]byte
	set  [pageSize]bool
}

// table is a dictionary of the story's variables, filled in as the code
// looks them up.
type table struct {
	at, place uint64 // its address, and where that was read from
	end       uint64
	was       map[string]string
	get       func(string) (string, bool) // what it holds
}

// hash is a hasher of the code's: of a key looked up in the dictionary in.
type hash struct {
	in  uint64
	str *string
}

// Where a run puts what isn't in the file.
const (
	heapAt    = 1 << 42           // what it makes
	libraryAt = 0xb5c << 48       // the things of libraries, each a place of its own
	unknownAt = libraryAt + 1<<44 // what it knows nothing of
	clearedAt = unknownAt + 1<<44 // the registers a call needn't keep
	vagueEnd  = clearedAt + 1<<44 // these last where no number or string of a story's is likely to be
	apart     = 1 << 16           // between two unknown things
)

// vague is whether n is the address of what the run knows nothing of, or
// what isn't to be used.
func vague(n uint64) bool { return n >= libraryAt && n < vagueEnd }

// blind is whether no sum can be made of n: the address of something
// unknown, but the story's variables'.
func (sw *swift) blind(n uint64) bool {
	if sw == nil || !vague(n) {
		return false
	}
	if sw.scr != nil && n-sw.scr.obj < apart {
		return false
	}
	for _, t := range sw.at {
		if n >= t.at && n < t.end {
			return false
		}
	}
	return true
}

const (
	maxSwiftSteps = 1 << 17
	maxPages      = 1 << 10
)

// Func is a function of a Swift app's.
type Func struct {
	At   uint64
	app  *SwiftApp
	code []byte
}

// SwiftApp is a Swift app's functions.
type SwiftApp struct {
	f     *File
	Funcs []*Func // by address
}

// ReadSwift gives the functions of the executable b, as the linker lists
// them.
func ReadSwift(b []byte) (*SwiftApp, error) {
	f, m, err := open(b)
	if err != nil {
		return nil, err
	}
	a := &SwiftApp{f: f}
	text := m.Section("__text")
	if text == nil {
		return nil, errNoCode
	}
	code, starts := f.bytes(text.Addr, int(text.Size)), functionStarts(m)
	if code == nil || len(starts) == 0 {
		return nil, errNoCode
	}
	for i, s := range starts {
		end := text.Addr + text.Size
		if i+1 < len(starts) {
			end = min(end, starts[i+1])
		}
		if s >= text.Addr && s < end {
			a.Funcs = append(a.Funcs, &Func{s, a, code[s-text.Addr : end-text.Addr]})
		}
	}
	return a, nil
}

// functionStarts is the address each function of m starts at.
func functionStarts(m *macho.File) []uint64 {
	const starts = 0x26 // LC_FUNCTION_STARTS
	text, link := m.Segment("__TEXT"), m.Segment("__LINKEDIT")
	if text == nil || link == nil {
		return nil
	}
	for _, l := range m.Loads {
		raw := l.Raw()
		if len(raw) < 16 || m.ByteOrder.Uint32(raw) != starts {
			continue
		}
		off, size := uint64(m.ByteOrder.Uint32(raw[8:])), uint64(m.ByteOrder.Uint32(raw[12:]))
		if off < link.Offset || off+size > link.Offset+link.Filesz || size > 1<<24 {
			return nil
		}
		data := make([]byte, size)
		if _, err := link.ReadAt(data, int64(off-link.Offset)); err != nil {
			return nil
		}
		var out []uint64
		for at := text.Addr; len(data) > 0; {
			d, n := binary.Uvarint(data)
			if n <= 0 || d == 0 {
				break
			}
			at += d
			data = data[n:]
			out = append(out, at)
		}
		return out
	}
	return nil
}

// Func is the function at address at, nil if none starts there.
func (a *SwiftApp) Func(at uint64) *Func {
	i, ok := slices.BinarySearchFunc(a.Funcs, at, func(f *Func, at uint64) int {
		if f.At < at {
			return -1
		} else if f.At > at {
			return 1
		}
		return 0
	})
	if !ok {
		return nil
	}
	return a.Funcs[i]
}

// start is a run about to begin: its object unknown.
func (a *SwiftApp) start(host Host) *state {
	sw := &swift{f: a.f, pages: map[uint64]*page{}, heap: heapAt, next: unknownAt, from: map[uint64]uint64{},
		at: map[uint64]*table{}, hash: map[uint64]*hash{}, names: map[uint64]string{}, reads: map[string]uint64{}}
	s := &state{f: a.f, host: host, sw: sw}
	s.clear(0, 30)
	s.reg[20] = value{n: sw.unknown(0)}
	s.reg[30], s.reg[31] = value{n: clearedAt}, value{n: stack}
	return s
}

// Whole runs f with the whole number n, for what it does to the story's
// variables: any other change it makes is an error.
func (f *Func) Whole(host Host, n int64) error {
	s := f.app.start(host)
	s.reg[0] = value{n: uint64(n)}
	if err := s.runSwift(f.At); err != nil {
		return err
	}
	return s.keep()
}

// Text runs f, which takes nothing, for the string it returns.
func (f *Func) Text(host Host) (string, error) {
	s := f.app.start(host)
	if err := s.runSwift(f.At); err != nil {
		return "", err
	}
	if len(s.sw.dirty) > 0 {
		return "", runErr("a change where nothing was to change")
	}
	return s.pair(0)
}

// Number runs f, which takes the string t, for the whole number it
// returns.
func (f *Func) Number(t string) (int64, error) {
	s := f.app.start(Host{})
	if err := s.setText(0, t); err != nil {
		return 0, err
	}
	if err := s.runSwift(f.At); err != nil {
		return 0, err
	}
	n, err := s.num(0, true)
	return int64(n), err
}

// runSwift runs the code at address pc, and what it calls, until it
// returns.
func (s *state) runSwift(pc uint64) error {
	text, _ := s.f.in(pc, "__text")
	if text == nil {
		return runErr("none of the code is there")
	}
	for range maxSwiftSteps {
		i := pc - text.addr
		if pc < text.addr || i+4 > uint64(len(text.data)) || i%4 != 0 {
			return runErr("a jump past the code")
		}
		next, end, err := s.step(binary.LittleEndian.Uint32(text.data[i:]), pc)
		if err != nil {
			return err
		}
		if pc = next; end {
			if pc = s.reg[30].n; pc == clearedAt {
				return nil
			}
		}
	}
	return runErr("more than %d steps", maxSwiftSteps)
}

// clear makes registers from to last hold what isn't to be used.
func (s *state) clear(from, last int) {
	for r := from; r <= last; r++ {
		s.reg[r] = value{n: clearedAt + uint64(r)*8}
	}
}

// keep gives the story what the run has changed of its variables.
func (s *state) keep() error {
	sw := s.sw
	own := func(at uint64) bool {
		for _, t := range sw.at {
			if at == t.place || at >= t.at && at < t.end {
				return true
			}
		}
		return false
	}
	if slices.ContainsFunc(sw.dirty, func(at uint64) bool { return !own(at) }) {
		return runErr("a change of what is no variable")
	}
	set := map[string]string{}
	for _, t := range sw.at {
		at, err := sw.load(t.place, 8)
		if err != nil {
			return err
		}
		now, err := s.entries(at.n)
		if err != nil {
			return err
		}
		for k := range t.was {
			if _, ok := now[k]; !ok {
				return runErr("a variable taken away")
			}
		}
		for k, v := range now {
			if old, ok := t.was[k]; !ok || old != v {
				if !strings.HasPrefix(k, "$") {
					return runErr("a change of what is no variable")
				}
				set[k] = v
			}
		}
	}
	if s.host.Set != nil {
		var names []string
		for k := range set {
			names = append(names, k)
		}
		slices.Sort(names)
		for _, k := range names {
			s.host.Set(k, set[k])
		}
	}
	return nil
}

// unknown is a new address nothing is at, read from place.
func (sw *swift) unknown(place uint64) uint64 {
	at := sw.next
	sw.next += apart
	sw.from[at] = place
	return at
}

// make is the address of n bytes, each 0, the run makes.
func (sw *swift) make(n uint64) uint64 {
	at := sw.heap
	sw.heap += (n + 31) &^ 15
	for i := range n {
		sw.put(at+i, 0)
	}
	return at
}

func (sw *swift) page(at uint64, add bool) *page {
	p := sw.pages[at/pageSize]
	if p == nil && add {
		p = &page{}
		sw.pages[at/pageSize] = p
	}
	return p
}

func (sw *swift) put(at uint64, b byte) {
	p := sw.page(at, true)
	p.data[at%pageSize], p.set[at%pageSize] = b, true
}

func (sw *swift) put64(at, n uint64) {
	for i := range uint64(8) {
		sw.put(at+i, byte(n>>(8*i)))
	}
}

// load is the size bytes at address at, no more than 8.
func (sw *swift) load(at uint64, size int) (value, error) {
	n, have := uint64(0), 0
	for i := range uint64(size) {
		if p := sw.page(at+i, false); p != nil && p.set[(at+i)%pageSize] {
			n |= uint64(p.data[(at+i)%pageSize]) << (8 * i)
			have++
		}
	}
	switch {
	case have == size:
		return value{n: n}, nil
	case have > 0:
		return value{}, runErr("a part of what it has set")
	case at >= libraryAt && at < clearedAt:
		if size != 8 {
			return value{}, runErr("a number of an object's own")
		}
		return sw.read(at)
	case at >= stack/2:
		return value{}, runErr("what it hasn't set")
	}
	if name, ok := sw.f.links[at]; ok && size == 8 {
		return value{n: sw.library(name)}, nil
	}
	b := sw.f.bytes(at, size)
	if sec, _ := sw.f.in(at, ""); sec != nil && size == 8 && slices.Contains([]string{"__objc_selrefs", "__objc_classrefs", "__objc_superrefs"}, sec.name) {
		if p := sw.f.ptr(at); p != 0 {
			return value{n: p}, nil
		}
		b = nil // a library's
	}
	if b == nil && size == 1 && at >= sw.f.base && at < heapAt && sw.scr != nil { // whether the app has read something, as it has by then
		return value{n: 1}, nil
	}
	if b == nil { // the app's own, not set until it runs
		if size != 8 || at < sw.f.base {
			return value{}, runErr("an address out of the file")
		}
		return sw.read(at)
	}
	var word [8]byte
	copy(word[:], b)
	return value{n: binary.LittleEndian.Uint64(word[:])}, nil
}

// read is the unknown thing whose address is at at, the same each time.
func (sw *swift) read(at uint64) (value, error) {
	if len(sw.pages) >= maxPages {
		return value{}, runErr("more memory than it can use")
	}
	n := sw.unknown(at)
	sw.put64(at, n)
	return value{n: n}, nil
}

// store changes the size bytes at address at to n's, no more than 8.
func (sw *swift) store(at uint64, size int, n uint64) error {
	if at >= clearedAt || at < sw.f.base || len(sw.pages) >= maxPages {
		return runErr("a change of what isn't there")
	}
	if at >= libraryAt || at < stack/2 && (size != 8 || n < libraryAt || n >= unknownAt) { // a type looked up is kept, for the next time
		sw.dirty = append(sw.dirty, at)
	}
	for i := range uint64(size) {
		sw.put(at+i, byte(n>>(8*i)))
	}
	return nil
}

// library is the address the run gives a library's thing, by its name.
func (sw *swift) library(name string) uint64 {
	at, ok := sw.reads[name]
	if !ok {
		at = libraryAt + uint64(len(sw.reads))*apart
		sw.reads[name], sw.names[at] = at, name
		if sw.scr != nil {
			sw.empty(at, name)
		}
	}
	return at
}

// Swift's strings are two words. The top half byte of the second has a
// bit for one kept in the two words themselves, up to 15 bytes, the
// number of them in the next half byte; else the second is the address
// of its object, less in all but those the app makes, whose bytes start
// after its header; the first has their number, and flags.
const (
	small   = 1 << 61
	ascii   = 1 << 62
	fixed   = 1 << 63 // kept for good
	foreign = 1 << 60 // one of another kind of string's
	header  = 32
	flags   = 0xd << 60 // of ASCII, in its normal form, its bytes after the header
)

// text is the string whose two words are lo and hi.
func (sw *swift) text(lo, hi uint64) (string, error) {
	var b []byte
	switch {
	case vague(lo) || vague(hi):
		if t, ok := sw.scr.language(sw, lo, hi); ok {
			return t, nil
		}
		return "", runErr("a string it knows nothing of")
	case hi&small != 0:
		b = binary.LittleEndian.AppendUint64(nil, lo)
		b = binary.LittleEndian.AppendUint64(b, hi)[:hi>>56&15]
	case hi&foreign != 0 || lo&foreign == 0:
		return "", runErr("a string of a kind it doesn't know")
	default:
		n := lo & (1<<48 - 1)
		if n > maxString {
			return "", runErr("too long a string")
		}
		at := hi&(foreign-1) + header
		for i := range n {
			v, err := sw.load(at+i, 1)
			if err != nil {
				return "", err
			}
			b = append(b, byte(v.n))
		}
	}
	if !utf8.Valid(b) {
		return "", runErr("a string that isn't UTF-8")
	}
	return string(b), nil
}

// words is the two words of the string t.
func (sw *swift) words(t string) (lo, hi uint64, err error) {
	if len(t) > maxString {
		return 0, 0, runErr("too long a string")
	}
	plain := strings.IndexFunc(t, func(r rune) bool { return r > 0x7f }) < 0
	if len(t) < 16 {
		var b [16]byte
		copy(b[:], t)
		hi = binary.LittleEndian.Uint64(b[8:]) | fixed | small | uint64(len(t))<<56
		if plain {
			hi |= ascii
		}
		return binary.LittleEndian.Uint64(b[:]), hi, nil
	}
	at := sw.make(header + uint64(len(t)) + 1)
	for i := range len(t) {
		sw.put(at+header+uint64(i), t[i])
	}
	lo = uint64(len(t)) | flags
	if !plain {
		lo = uint64(len(t)) | foreign
	}
	return lo, at | fixed, nil
}

// pair is the string in registers r and r+1.
func (s *state) pair(r int) (string, error) { return s.sw.text(s.reg[r].n, s.reg[r+1].n) }

// setText puts the string t in registers r and r+1.
func (s *state) setText(r int, t string) error {
	lo, hi, err := s.sw.words(t)
	s.reg[r], s.reg[r+1] = value{n: lo}, value{n: hi}
	return err
}

// A dictionary's table, from its address: how many it holds, how many it
// can, the power of 2 its places are, where its keys and its values are,
// and a bit for each place that is taken. A key's place is the first free
// one from what its hash says. The keys and values here are strings.
const (
	tableCount    = 0x10
	tableCapacity = 0x18
	tableScale    = 0x20
	tableSeed     = 0x28
	tableKeys     = 0x30
	tableValues   = 0x38
	tableTaken    = 0x40
	maxScale      = 12
	ownScale      = 8 // of one the run makes for the story's variables
)

func hashOf(key string) uint64 {
	h := uint64(0xcbf29ce484222325)
	for i := range len(key) {
		h = (h ^ uint64(key[i])) * 0x100000001b3
	}
	return h ^ h>>32
}

// variables makes the unknown thing at at the story's variables'
// dictionary: with one entry more than the code can find, as the story
// has set others.
func (sw *swift) variables(at uint64, get func(string) (string, bool)) {
	const places = 1 << ownScale
	t := &table{at: at, place: sw.from[at], end: at + tableTaken + places/8, was: map[string]string{}, get: get}
	sw.at[at] = t
	sw.put64(at+tableCount, 1)
	sw.put64(at+tableCapacity, places*3/4)
	sw.put(at+tableScale, ownScale)
	sw.put64(at+tableKeys, sw.make(places*16))
	sw.put64(at+tableValues, sw.make(places*16))
	for i := at + tableTaken; i < t.end; i++ {
		sw.put(i, 0)
	}
}

// insert adds a key and its value to the table t, unless it is full.
func (sw *swift) insert(at uint64, k, v [2]uint64, h uint64) error {
	word := func(off uint64) uint64 { v, _ := sw.load(at+off, 8); return v.n }
	scale, err := sw.load(at+tableScale, 1)
	n := word(tableCount)
	if err != nil || scale.n > maxScale || n >= word(tableCapacity) {
		return runErr("a dictionary it can't add to")
	}
	mask := uint64(1)<<scale.n - 1
	for free := h & mask; ; free = (free + 1) & mask {
		b, err := sw.load(at+tableTaken+free/8, 1)
		if err != nil {
			return err
		}
		if b.n>>(free%8)&1 == 1 {
			continue
		}
		sw.put(at+tableTaken+free/8, byte(b.n|1<<(free%8)))
		for j := range uint64(2) {
			sw.put64(word(tableKeys)+free*16+j*8, k[j])
			sw.put64(word(tableValues)+free*16+j*8, v[j])
		}
		sw.put64(at+tableCount, n+1)
		return nil
	}
}

// entries is what the dictionary at address at holds.
func (s *state) entries(at uint64) (map[string]string, error) {
	sw := s.sw
	scale, err := sw.load(at+tableScale, 1)
	if err != nil {
		return nil, err
	}
	if scale.n > maxScale {
		return nil, runErr("too large a dictionary")
	}
	var words [2]uint64
	for i, off := range []uint64{tableKeys, tableValues} {
		v, err := sw.load(at+off, 8)
		if err != nil {
			return nil, err
		}
		words[i] = v.n
	}
	out := map[string]string{}
	for i := range uint64(1) << scale.n {
		b, err := sw.load(at+tableTaken+i/8, 1)
		if err != nil {
			return nil, err
		}
		if b.n>>(i%8)&1 == 0 {
			continue
		}
		var kv [2]string
		for j, base := range words {
			lo, err := sw.load(base+i*16, 8)
			if err != nil {
				return nil, err
			}
			hi, err := sw.load(base+i*16+8, 8)
			if err != nil {
				return nil, err
			}
			if kv[j], err = sw.text(lo.n, hi.n); err != nil {
				return nil, err
			}
		}
		out[kv[0]] = kv[1]
	}
	return out, nil
}

// finish is the hash of what h has been given: of a variable's name
// looked up in the story's, once the variable is there, if it is set.
func (s *state) finish(h *hash) (uint64, error) {
	if h == nil || h.str == nil {
		return 0, runErr("a hash of what it doesn't know")
	}
	key := *h.str
	n := hashOf(key)
	if vague(h.in) && s.sw.at[h.in] == nil {
		get := s.host.Get
		if !strings.HasPrefix(key, "$") {
			get = s.sw.scr.texts()
		}
		if s.sw.from[h.in] == 0 || get == nil && !strings.HasPrefix(key, "$") {
			return 0, runErr("a dictionary it knows nothing of")
		}
		s.sw.variables(h.in, get)
	}
	if t := s.sw.at[h.in]; t != nil {
		if _, ok := t.was[key]; ok || t.get == nil {
			return n, nil
		}
		v, ok := t.get(key)
		if !ok {
			return n, nil
		}
		has, err := s.entries(t.at)
		if err != nil {
			return 0, err
		} else if _, ok := has[key]; ok { // the code has set it itself
			return n, nil
		}
		var name, now [2]uint64
		if name[0], name[1], err = s.sw.words(key); err != nil {
			return 0, err
		}
		if now[0], now[1], err = s.sw.words(v); err != nil {
			return 0, err
		}
		t.was[key] = v
		return n, s.sw.insert(t.at, name, now, n)
	}
	return n, nil
}

// kept are the functions that only count who uses an object, or watch
// that two don't at once: what they are given is what they return.
var kept = []string{"_swift_retain", "_swift_release", "_swift_bridgeObjectRetain", "_swift_bridgeObjectRelease",
	"_swift_beginAccess", "_swift_endAccess", "_swift_unknownObjectRetain", "_swift_unknownObjectRelease",
	"_objc_retain", "_objc_release", "_objc_autorelease", "_objc_claimAutoreleased", "_objc_unsafeClaimAutoreleased"}

// swiftCall does the call of a library's function name.
func (s *state) swiftCall(name string) error {
	if keeps(name) {
		return nil
	}
	sw := s.sw
	if sw.scr != nil {
		if known, err := s.screenCall(name); known {
			return err
		}
	}
	give := func(ns ...uint64) error {
		s.clear(0, 17)
		for i, n := range ns {
			s.reg[i] = value{n: n}
		}
		return nil
	}
	truth := func(b bool) error {
		if b {
			return give(1)
		}
		return give(0)
	}
	switch name {
	case "_swift_isUniquelyReferenced_nonNull_native", "_swift_isUniquelyReferenced_native":
		return give(1)
	case "_swift_getTypeByMangledNameInContext":
		return give(sw.library("type " + strconv.FormatUint(s.reg[0].n, 16)))
	case "_swift_initStaticObject":
		return give(s.reg[1].n)
	case "_$ss6HasherV5_seedABSi_tcfC": // Hasher(_seed:)
		h := &hash{in: s.reg[20].n}
		if at, ok := sw.from[s.reg[0].n]; ok {
			h.in = at - tableSeed
		}
		sw.hash[s.reg[8].n] = h
		return give()
	case "_$sSS4hash4intoys6HasherVz_tF": // String.hash(into:)
		h := sw.hash[s.reg[0].n]
		t, err := s.pair(1)
		if err != nil {
			return err
		}
		if h == nil || h.str != nil {
			return runErr("a hash of more than a string")
		}
		h.str = &t
		return give()
	case "_$ss6HasherV9_finalizeSiyF": // Hasher._finalize()
		n, err := s.finish(sw.hash[s.reg[20].n])
		if err != nil {
			return err
		}
		return give(n)
	case "_$ss27_stringCompareWithSmolCheck__9expectingSbs11_StringGutsV_ADs01_G16ComparisonResultOtF":
		a, err := s.pair(0)
		if err != nil {
			return err
		}
		b, err := s.pair(2)
		if err != nil {
			return err
		}
		if s.reg[4].n&0xff != 0 {
			return truth(a < b)
		}
		return truth(a == b)
	case "_$ss30_findStringSwitchCaseWithCache5cases6string5cacheSiSays06StaticB0VG_SSs07_OpaquebcF0VztF",
		"_$ss21_findStringSwitchCase5cases6stringSiSays06StaticB0VG_SStF":
		t, err := s.pair(1)
		if err != nil {
			return err
		}
		cases := s.f.cases(s.reg[0].n)
		if sw.looked != nil {
			*sw.looked = cases
		}
		if i := slices.Index(cases, t); i >= 0 {
			return give(uint64(i))
		}
		return give(math.MaxUint64)
	case "_$ss23CustomStringConvertibleP11descriptionSSvgTj": // its description, of the type register 0 says
		if sw.names[s.reg[0].n] != "_$sSiN" { // Int
			return runErr("the text of what it doesn't know")
		}
		v, err := sw.load(s.reg[20].n, 8)
		if err != nil {
			return err
		}
		if vague(v.n) {
			return runErr("the text of an object")
		}
		s.clear(0, 17)
		return s.setText(0, strconv.FormatInt(int64(v.n), 10))
	}
	return runErr("a call it doesn't know, %s", strings.TrimPrefix(name, "_"))
}

// cases is the strings of the array at address at the app has from the
// start, that a string is looked up in: each its address, its length and
// flags; nil if there is none.
func (f *File) cases(at uint64) []string {
	const first, each = 32, 24
	b := f.bytes(at+16, 8)
	if b == nil {
		return nil
	}
	n := f.order.Uint64(b)
	if n == 0 || n > 1<<10 {
		return nil
	}
	var out []string
	for i := range n {
		e := f.bytes(at+first+i*each, 17)
		if e == nil || e[16]&1 != 0 { // a single letter
			return nil
		}
		size := f.order.Uint64(e[8:])
		if size > maxString {
			return nil
		}
		t := f.bytes(f.ptr(at+first+i*each), int(size))
		if t == nil || !utf8.Valid(t) {
			return nil
		}
		out = append(out, string(t))
	}
	return out
}
