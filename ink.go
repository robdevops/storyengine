package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"iter"
	"maps"
	"math/rand/v2"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/internal/inkchat"
	"github.com/robdevops/storyengine/internal/xnb"
	"github.com/robdevops/storyengine/story"
)

// A compiled-ink story is played as it is interpreted (internal/inkchat):
// a package whose assets/ have ink parts (findInk) has a story in each
// language that has both parts and a strings table, NAME_XX. Its parts
// play in play order: those with no choice, prologues, by name, then
// the others by name. Its pictures are the package's XNB textures, its
// clips its MP3 files, all read through the package's shared files
// (sharedFiles), so its APK is inflated once.

// inkVariants is the variants of the story name of a package's
// compiled-ink files ink, in dir, its assets/, from pkg, its story files:
// one for each language with parts and a table, by id; and notes on the
// parts left out.
func inkVariants(dir, name string, pkg map[string][]byte, ink inkFiles) ([]variant, []string) {
	parts, tables := map[string][]string{}, map[string]string{}
	var notes []string
	for _, p := range ink.parts {
		lang := fileLang(stemOf(p))
		if lang == "" {
			notes = append(notes, filepath.Join(dir, p)+": an ink part in no language, left out")
			continue
		}
		parts[lang] = append(parts[lang], filepath.Join(dir, p))
	}
	for _, t := range ink.tables { // by name: the first of a language's
		if lang := fileLang(stemOf(t)); tables[lang] == "" {
			tables[lang] = filepath.Join(dir, t)
		}
	}
	var others []string
	for _, o := range ink.others {
		others = append(others, filepath.Join(dir, o))
	}
	var out []variant
	for _, lang := range slices.Sorted(maps.Keys(parts)) {
		if tables[lang] == "" {
			notes = append(notes, fmt.Sprintf("%s: ink parts in language %s left out, as it has no strings table", parts[lang][0], lang))
			continue
		}
		out = append(out, variant{id: strings.ToLower(name + "_" + lang), title: name, archive: filepath.Dir(dir), pkg: pkg,
			ink: parts[lang], inkStrings: tables[lang], inkOther: others})
	}
	for i, v := range out {
		out[i].inkPeers = inkPeersOf(v, out)
	}
	return out, notes
}

// inkPeersOf is, by each part of v, the files of the same name but for
// the language in all, the variants of its package.
func inkPeersOf(v variant, all []variant) map[string][]string {
	name := func(file string) string {
		stem := stemOf(file)
		return filepath.Join(filepath.Dir(file), stem[:strings.LastIndexAny(stem, "-_.")])
	}
	out := map[string][]string{}
	for _, part := range v.ink {
		for _, o := range all {
			if o.id == v.id {
				continue
			}
			for _, file := range o.ink {
				if name(file) == name(part) {
					out[part] = append(out[part], file)
				}
			}
		}
	}
	return out
}

// inkPeers is the programs of the parts at paths, read from files one at
// a time as they are asked for; any that can't be read is left out.
func inkPeers(v variant, paths []string, files *pkgFiles) iter.Seq[*ink.Program] {
	return func(yield func(*ink.Program) bool) {
		for _, file := range paths {
			b, err := files.read(inkEntry(v, file), maxEntry)
			if err != nil {
				continue
			}
			if p, err := ink.Load(b); err == nil && !yield(p) {
				return
			}
		}
	}
}

// inkEntry is the name in its package of a variant's file at path, one
// of its assets/.
func inkEntry(v variant, file string) string {
	rel, err := filepath.Rel(filepath.Join(v.archive, "assets"), file)
	if err != nil {
		return file
	}
	return "assets/" + filepath.ToSlash(rel)
}

// inkIndex is a package's textures and clips, as inkchat reads them, and
// each texture's size: indexed once per package's shared files, and kept
// with them (pkgFiles.ink).
type inkIndex struct {
	pictures inkchat.PictureIndex
	voices   inkchat.VoiceIndex
	sizes    map[string]image.Point
}

// xnbHead is how much of an .xnb file inkIndexOf reads for its header:
// enough for the reader table and dimensions Header decodes of a payload,
// raw or LZ4 compressed, but for unusually long reader names.
const xnbHead = 16 << 10

// inkIndexOf is the index of files: each .xnb file's texture, by the size
// its header gives (one that can't be read is left out), and each .mp3
// file. It is built once for files, of the start of each .xnb file, all
// of one only if its header is not in that.
func inkIndexOf(files *pkgFiles) *inkIndex {
	files.inkOnce.Do(func() {
		x := &inkIndex{pictures: inkchat.PictureIndex{}, voices: inkchat.VoiceIndex{}, sizes: map[string]image.Point{}}
		for _, name := range files.names() {
			switch strings.ToLower(path.Ext(name)) {
			case ".xnb":
				w, h, err := xnbSize(files, name)
				if err != nil {
					continue
				}
				x.pictures.Add(name, w, h)
				x.sizes[name] = image.Pt(w, h)
			case ".mp3":
				x.voices.Add(name)
			}
		}
		files.ink = x
	})
	return files.ink
}

// with is x, in a new index, with each of names, the name of a file not
// in its package, as inkIndexOf would index it: an .xnb file that is a
// texture (one whose header it can't read, or that is a font's or a
// sound's, is not to be among names) with no size, as the file isn't
// there to be read, and an .mp3 file. A texture of no size is resolved
// and learnt with as any other (only a map's tiles are chosen by their
// sizes, among x's own).
func (x *inkIndex) with(names []string) *inkIndex {
	y := &inkIndex{pictures: inkchat.PictureIndex{}, voices: inkchat.VoiceIndex{}, sizes: x.sizes}
	for k, es := range x.pictures {
		y.pictures[k] = slices.Clone(es)
	}
	for k, es := range x.voices {
		y.voices[k] = slices.Clone(es)
	}
	for _, name := range names {
		switch strings.ToLower(path.Ext(name)) {
		case ".xnb":
			y.pictures.Add(name, 0, 0)
		case ".mp3":
			y.voices.Add(name)
		}
	}
	return y
}

// inkUsesWith is what the engine of v, a compiled-ink variant, learnt
// with more, textures and clips not in its package, in its index
// (buildInkWith), can put up, pictures and sounds, and the textures its
// pictures' names look at, looked (Consulted).
func inkUsesWith(v variant, more []string) (pictures, sounds, looked []string, err error) {
	b, err := buildInkWith(v, nil, more)
	if err != nil {
		return nil, nil, nil, err
	}
	pictures, sounds = b.e.Assets()
	return pictures, sounds, b.e.Consulted(), nil
}

// xnbSize is the dimensions of the texture of files' .xnb file name, from
// its first xnbHead bytes where they hold them, else from all of it.
func xnbSize(files *pkgFiles, name string) (w, h int, err error) {
	b, whole, err := files.readPrefix(name, xnbHead)
	if err != nil {
		return 0, 0, err
	}
	if whole {
		return xnb.Header(b)
	}
	if w, h, err := xnb.Header(xnbPrefix(b)); err == nil {
		return w, h, nil
	}
	if b, err = files.read(name, maxPictureEntry); err != nil {
		return 0, 0, err
	}
	return xnb.Header(b)
}

// xnbPrefix is b, the first bytes of an .xnb file, as a file of its own
// for Header: its size field (bytes 6 to 9) the bytes there are. Header
// reads a payload's start, so a header that lies in b reads the same; one
// that doesn't fails, and the whole file is read.
func xnbPrefix(b []byte) []byte {
	if len(b) < 10 {
		return b
	}
	c := slices.Clone(b)
	binary.LittleEndian.PutUint32(c[6:], uint32(len(c)))
	return c
}

// inkLearned counts the engines built by learning, not
// from a stored configuration, for tests.
var inkLearned atomic.Int64

// inkBuild is what building a variant's engine gives.
type inkBuild struct {
	e    *inkchat.Engine
	host *inkchat.Host // nil when built from a stored configuration
	m    *inkMap       // its journey map, if it has one; nil when built from a stored configuration
	// mapNotes are check's notes on the map, or on why there is none:
	// counts only.
	mapNotes []string
	// mended and dead are how many choices with nowhere to go were given
	// their link from the package's other languages, and how many weren't.
	mended, dead int
}

// buildInk builds the engine of v, a compiled-ink variant: its parts
// loaded from its package's shared files in play order, then from conf,
// a stored Engine.Conf, if it is one for them, else learned (Learn and
// the detection of New) with the package's pictures and
// clips and v's strings table. Learning, it also finds v's journey map
// (inkMapOf), whose place global the engine follows. A part that
// ink.Load or ink.New refuses refuses v. A choice that leads nowhere is
// given the link it has in the package's other languages (ink.Mend).
func buildInk(v variant, conf []byte) (inkBuild, error) {
	return buildInkWith(v, conf, nil)
}

// buildInkWith is buildInk, learning with more, names of textures and
// clips not in the package, in its index too (inkIndex.with).
func buildInkWith(v variant, conf []byte, more []string) (inkBuild, error) {
	files, err := sharedFiles(v.archive)
	if err != nil {
		return inkBuild{}, err
	}
	defer files.release()
	var progs []*ink.Program
	mended, dead := 0, 0
	for _, file := range v.ink {
		b, fixed := v.fix.file(file)
		if !fixed {
			if b, err = files.read(inkEntry(v, file), maxEntry); err != nil {
				return inkBuild{}, err
			}
		}
		p, err := ink.Load(b)
		if err != nil {
			return inkBuild{}, fmt.Errorf("%s can't be read: %v", filepath.Base(file), err)
		}
		m, d := p.Mend(inkPeers(v, v.inkPeers[file], files))
		mended, dead = mended+m, dead+d
		if _, err := ink.New(p); err != nil {
			return inkBuild{}, fmt.Errorf("%s can't run: %v", filepath.Base(file), err)
		}
		progs = append(progs, p)
	}
	parts := playOrder(progs)
	if len(conf) > 0 {
		if e, err := inkchat.New(parts, nil, inkchat.Options{Conf: conf}); err == nil {
			return inkBuild{e: e, mended: mended, dead: dead}, nil
		}
	}
	x := inkIndexOf(files)
	if len(more) > 0 {
		x = x.with(more)
	}
	lang, _ := langOf(v.id)
	table := inkStrings(v)
	opt := inkchat.Options{Lang: lang, Strings: table, Pictures: x.pictures, Voices: x.voices,
		Title: v.title, Dates: appDates(v.archive, files)}
	if opt.Dates == nil {
		opt.Dates = v.app.lostDates()
	}
	if assets := fileLang(stemOf(v.ink[0])); assets != lang { // a translation's: the parts it is made from are another's
		opt.Assets = assets
	}
	if label := v.app.label(v.id); label != "" {
		opt.Title = label
	}
	m, mapNotes := inkMapOf(v, parts, TextureIndex{Size: x.sizes, Read: files.read, tiles: &files.tiles}, table)
	if m != nil {
		opt.Track = m.variable()
	}
	h, err := inkchat.Learn(parts, opt)
	if err != nil {
		return inkBuild{}, err
	}
	e, err := inkchat.New(parts, h, opt)
	if err != nil {
		return inkBuild{}, err
	}
	inkLearned.Add(1)
	return inkBuild{e: e, host: h, m: m, mapNotes: mapNotes, mended: mended, dead: dead}, nil
}

// inkMapOf is the journey map of v, a compiled-ink variant whose parts
// are parts, found by shape (findMap) in its package's other JSON files,
// its textures, the globals of its parts that could follow the reader's
// place (inkchat.PlaceCandidates), and table, its strings table; with
// check's notes on it. A package none of whose other JSON files holds
// the tables of a map has no map and no notes on one, so that check says
// nothing of maps for a story that never had one. The map reads its
// files through the package's shared files.
func inkMapOf(v variant, parts []*ink.Program, textures TextureIndex, table map[string]string) (*inkMap, []string) {
	jsons := map[string][]byte{}
	for _, file := range v.inkOther {
		f, err := v.open(file)
		if err != nil {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(f, int64(maxEntry)))
		f.Close()
		if err == nil {
			jsons[inkEntry(v, file)] = b
		}
	}
	if !slices.ContainsFunc(slices.Collect(maps.Values(jsons)), func(b []byte) bool {
		_, ok := readMapFile(b)
		return ok
	}) {
		return nil, nil
	}
	candidates := map[string][]int{}
	for _, p := range parts {
		for name, vals := range inkchat.PlaceCandidates(p.Uses()) {
			candidates[name] = append(candidates[name], vals...)
		}
	}
	for name, vals := range candidates {
		slices.Sort(vals)
		candidates[name] = slices.Compact(vals)
	}
	m, notes := findMap(jsons, textures, candidates, table)
	if m == nil {
		return nil, notes
	}
	return newInkMap(m.layout(), sharedReader(v.archive), table), notes
}

// inkStored is what a compiled-ink story keeps as its EngineConf, which
// a cache keeps: its engine's configuration (Engine.Conf) and its
// journey map's layout, if it has one, so that a cache hit rebuilds both
// with no learning or seam scoring.
type inkStored struct {
	Engine json.RawMessage `json:"engine"`
	Map    *inkMapLayout   `json:"map,omitempty"`
}

// storeInk is the EngineConf of a compiled-ink story whose engine's
// configuration is conf and whose map is m, nil for none.
func storeInk(conf []byte, m *inkMap) []byte {
	x := inkStored{Engine: conf}
	if m != nil {
		l := m.layout()
		x.Map = &l
	}
	b, err := json.Marshal(x)
	if err != nil {
		return nil
	}
	return b
}

// storedInk reads b, a compiled-ink story's EngineConf (storeInk): its
// engine's configuration and its map's layout, nil for none; ok only if
// the configuration is one of this build's rules (inkchat.ConfOK).
func storedInk(b []byte) (conf []byte, l *inkMapLayout, ok bool) {
	var x inkStored
	if json.Unmarshal(b, &x) != nil || !inkchat.ConfOK(x.Engine) {
		return nil, nil, false
	}
	if x.Map != nil && (x.Map.Var == "" || x.Map.File == "" || len(x.Map.Tiles) == 0 || x.Map.Cols <= 0) {
		return nil, nil, false
	}
	return x.Engine, x.Map, true
}

// playOrder is parts in the order they play: those with no choice, the
// prologues, then the others, each in the order given (by name).
func playOrder(parts []*ink.Program) []*ink.Program {
	out := slices.Clone(parts)
	slices.SortStableFunc(out, func(a, b *ink.Program) int {
		switch {
		case !a.HasChoices() && b.HasChoices():
			return -1
		case a.HasChoices() && !b.HasChoices():
			return 1
		}
		return 0
	})
	return out
}

// inkStrings is v's strings table; nil when unreadable.
func inkStrings(v variant) map[string]string {
	f, err := v.open(v.inkStrings)
	if err != nil {
		return nil
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, int64(maxEntry)))
	if err != nil {
		return nil
	}
	var m map[string]string
	if json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\ufeff")), &m) != nil {
		return nil
	}
	return m
}

// inkPicture is the Picture of a compiled-ink story of the package at
// pkg: its XNB textures, read ahead as they are slow to decode.
func inkPicture(pkg string) *story.Picture {
	return &story.Picture{Open: xnbOpener(sharedReader(pkg)), Slow: true}
}

// inkSound is the Sound of a compiled-ink story of the package at pkg:
// clip NAME is its file NAME, up to maxPicture bytes.
func inkSound(pkg string) *story.Sound {
	read := sharedReader(pkg)
	return &story.Sound{Open: func(name string) ([]byte, error) { return read(name, maxPicture) }}
}

// readInk reads a compiled-ink variant: its engine, built as buildInk
// says, and the story it plays, titled by the app's name where it has
// one in the story's language, with its journey map, if it has one.
func readInk(v variant) (*story.Story, error) {
	v.fix = v.fix.afresh()
	b, err := buildInk(v, nil)
	if err != nil {
		return nil, err
	}
	st := &story.Story{
		Title: v.title, Start: story.EngineStart, Engine: b.e, EngineConf: storeInk(b.e.Conf(), b.m),
		Plain: b.host.Tag(), BusyOwn: true, Passages: map[string]*story.Passage{},
		Picture: inkPicture(v.archive), Sound: inkSound(v.archive),
	}
	if b.e.Days() {
		st.Checkpoints = []story.Link{{Target: story.EngineStart, Text: "Day 1"}}
	}
	if b.m != nil {
		st.Map = b.m
	}
	st.Notes = append(b.e.Notes(), b.mapNotes...)
	if b.mended > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("choices that led nowhere: %d given the link the package's other languages have", b.mended))
	}
	if b.dead > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("choices that lead nowhere: %d, with no link in the package's other languages to give them", b.dead))
	}
	st.Derived = b.e.Derived()
	if label := v.app.label(v.id); label != "" {
		st.Title = label
		st.Derived = append(st.Derived, labelTitle(st, v.id, v.app, label))
	}
	v.fixLines(st)
	return st, nil
}

// lazyEngine is a compiled-ink story's Engine once read: built from its
// stored configuration, with no learning, in the background once start
// is called, at its first use (Ready, or a Step, Carry, Check or Run),
// never under the server's lock. It is built from the package as it is
// on disk then (sharedFiles), not as it was read: a package file
// replaced since, with no reload, is built with the configuration
// stored for the old one, and if that doesn't fit, learned afresh, as
// on a hit.
// Until it is built (Ready), Has accepts what an Engine's ids look like,
// and Endings, Sites and Assets are none; Step, Carry, Check and Run
// wait for it. A build that fails is told to failed, if set (before
// start), and every Step, Carry, Check and Run gives its error.
type lazyEngine struct {
	ink     bool // a compiled-ink story's, not a Unity chat game's
	build   func() (story.Engine, error)
	failed  func(error)
	once    sync.Once
	ready   chan struct{}
	started atomic.Bool
	done    atomic.Bool
	e       story.Engine
	err     error
}

var _ story.Engine = (*lazyEngine)(nil)

// lazyBuilt, if set, is called after each lazy Engine is built, in its
// build's goroutine, once waiting uses have it (settleMemory sets it).
var lazyBuilt atomic.Pointer[func()]

// lazyInk is the lazy Engine of v, a compiled-ink variant, from conf, its
// stored Engine.Conf. It keeps of v's story files only its strings
// table, for a configuration that turns out not to fit its parts.
func lazyInk(v variant, conf []byte) *lazyEngine {
	if b, ok := v.pkg[v.inkStrings]; ok {
		v.pkg = map[string][]byte{v.inkStrings: b}
	} else {
		v.pkg = nil
	}
	return &lazyEngine{ink: true, ready: make(chan struct{}), build: func() (story.Engine, error) {
		v := v
		v.fix = v.fix.afresh()
		b, err := buildInk(v, conf)
		if err != nil || b.e == nil {
			return nil, err
		}
		return b.e, nil
	}}
}

// compiledInk reports whether st is a compiled-ink story, its engine
// built or not.
func compiledInk(st *story.Story) bool {
	switch e := st.Engine.(type) {
	case *inkchat.Engine:
		return true
	case *lazyEngine:
		return e.ink
	}
	return false
}

// start starts building the engine, in the background, once.
func (l *lazyEngine) start() {
	l.once.Do(func() {
		l.started.Store(true)
		go func() {
			l.e, l.err = l.build()
			if l.err != nil {
				l.e = nil
			} else if l.e == nil {
				l.err = errors.New("no engine")
			}
			if l.err != nil && l.failed != nil {
				l.failed(l.err) // before any waiting use gives the error
			}
			l.done.Store(true)
			close(l.ready)
			if f := lazyBuilt.Load(); f != nil && l.err == nil {
				(*f)()
			}
		}()
	})
}

// Ready reports whether the engine is built (or failed to be), starting
// its build if it hasn't started.
func (l *lazyEngine) Ready() bool {
	l.start()
	return l.done.Load()
}

// Built reports whether the engine is built (or failed to be), starting
// no build (peeker).
func (l *lazyEngine) Built() bool {
	return l.done.Load()
}

// wait waits for the engine and is it; nil with its error if it failed.
func (l *lazyEngine) wait() (story.Engine, error) {
	l.start()
	<-l.ready
	return l.e, l.err
}

// waitFor starts the build, if it hasn't started, and waits at most d
// for it, reporting whether it is done (waiter).
func (l *lazyEngine) waitFor(d time.Duration) bool {
	l.start()
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-l.ready:
		return true
	case <-t.C:
		return false
	}
}

// built is the engine if it is built, else nil.
func (l *lazyEngine) built() story.Engine {
	if !l.done.Load() {
		return nil
	}
	return l.e
}

func (l *lazyEngine) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	e, err := l.wait()
	if err != nil {
		return story.Turn{}, err
	}
	return e.Step(state, target, vars)
}

func (l *lazyEngine) Carry(state []byte) ([]byte, bool, *story.Mark, error) {
	e, err := l.wait()
	if err != nil {
		return nil, false, nil, err
	}
	return e.Carry(state)
}

func (l *lazyEngine) Has(id string) bool {
	if e := l.built(); e != nil {
		return e.Has(id)
	}
	return story.EngineToken(id) || id == story.EngineRanOut || strings.HasPrefix(id, "\x01end:")
}

func (l *lazyEngine) Endings() []string {
	if e := l.built(); e != nil {
		return e.Endings()
	}
	return nil
}

func (l *lazyEngine) Sites() []string {
	if e := l.built(); e != nil {
		return e.Sites()
	}
	return nil
}

func (l *lazyEngine) Assets() (pictures, sounds []string) {
	if e := l.built(); e != nil {
		return e.Assets()
	}
	return nil, nil
}

func (l *lazyEngine) Check(each bool) []string {
	e, err := l.wait()
	if err != nil {
		return []string{"the story can't be built: " + err.Error()}
	}
	return e.Check(each)
}

// TakesNames is the built engine's (story.NameTaker); false until it
// is built.
func (l *lazyEngine) TakesNames() bool {
	nt, ok := l.built().(story.NameTaker)
	return ok && nt.TakesNames()
}

// NameAsked is the built engine's (story.NameTaker); 0 until it is
// built.
func (l *lazyEngine) NameAsked(state []byte) int {
	if nt, ok := l.built().(story.NameTaker); ok {
		return nt.NameAsked(state)
	}
	return 0
}

func (l *lazyEngine) Run(rng *rand.Rand, limit int, kept story.Vars) story.RunResult {
	e, err := l.wait()
	if err != nil {
		return story.RunResult{Err: err}
	}
	return e.Run(rng, limit, kept)
}

// waitStarted waits for every lazy Engine of sts whose build has
// started; those not started are left so.
func waitStarted(sts []*story.Story) {
	for _, st := range sts {
		if l, ok := st.Engine.(*lazyEngine); ok && l.started.Load() {
			<-l.ready
		}
	}
}
