package main

import (
	"archive/zip"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/story"
)

// The videos an app downloads for the later chapters of a chat story of
// node graphs (unitymedia.go) are downloaded here as the app does it,
// unless STORY_MEDIA is off: a chapter's own zip once a play reaches it,
// which then waits for it. The servers, paths and sizes all come from the
// game's own files, as they are played (nodechat.Online). The zips are
// kept whole in a folder of the package's own in the state directory, each
// video read straight out of its zip as it is posted, until no play
// needs it and none was read for mediaKeep. One is downloaded at a time,
// whatever chats wait for it, on across turns; one cut off, even by a
// restart, goes on from where it was. Only run makes a downloader: check
// and playthrough never have one.

const (
	mediaMinFree  = 500e6            // the least free disk space a download starts with
	mediaSpare    = 50e6             // and what it always leaves
	mediaTries    = 8                // tries in a row that bring nothing new
	mediaMaxReply = 64 << 10         // the most of an info page read
	mediaMaxFiles = 20000            // the most files in a zip
	mediaPoll     = 10 * time.Second // how often a waiting play looks

	mediaKeep    = 30 * 24 * time.Hour // how long a zip no play needs is kept after its last use
	mediaCheck   = 24 * time.Hour      // how often those are looked for
	mediaRecheck = time.Hour           // and after a look that couldn't tell of all of them
)

// mediaStores is the folder of the packages' downloaded media, "" for
// none.
var mediaStores atomic.Value

func setMediaStore(dir string) { mediaStores.Store(dir) }

// mediaStore is the folder of the downloaded media of the build whose
// data folder is data, "" for none. A slim copy has its package's.
func mediaStore(data string) string {
	dir, _ := mediaStores.Load().(string)
	if dir == "" {
		return ""
	}
	p, _, zipped := strings.Cut(data, "!")
	if zipped {
		p = strings.TrimSuffix(p, filepath.Ext(p))
		if n := len(p) - len(slimSuffix); n > 0 && strings.EqualFold(p[n:], slimSuffix) {
			p = p[:n]
		}
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	sum := sha256.Sum256([]byte(p))
	return filepath.Join(dir, hex.EncodeToString(sum[:8]))
}

// mediaFetcher downloads media.
type mediaFetcher struct {
	client *http.Client
	logf   func(string, ...any)
	free   func(dir string) (int64, bool)
	write  func(*os.File, []byte) (int, error)
	wait   time.Duration // before the second try, then doubled each time, up to 16 times it
	stall  time.Duration // the longest without any data

	ended func() // called after each download

	mu    sync.Mutex
	jobs  map[string]*mediaJob // the latest for each file
	queue []*mediaJob          // those not done, in the order they were asked for
}

// mediaJob is a zip to download, and how that went.
type mediaJob struct {
	mediaFrom
	path    string // from where the media is
	mb      float64
	to      string // the file it is saved to
	chapter int    // whose it is, from 0
	done    bool
	err     error
}

// mediaFrom is where the app gets its media (nodechat.Online).
type mediaFrom struct {
	lang       string
	pages      []string
	word, base string
}

// mediaNoSpace is a download the disk has no room for: need is how many
// bytes must be free.
type mediaNoSpace struct{ need int64 }

func (e mediaNoSpace) Error() string {
	return fmt.Sprintf("not enough free disk space: %s must be free", inMB(float64(e.need)))
}

func inMB(n float64) string { return fmt.Sprintf("%.0f MB", math.Ceil(n/1e6)) }

// errMediaGone is a zip that isn't at an address.
var errMediaGone = errors.New("the server doesn't have it")

func newMediaFetcher(logf func(string, ...any)) *mediaFetcher {
	return &mediaFetcher{
		client: &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return errors.New("redirected too many times")
			}
			_, err := mediaURL(req.URL.String())
			return err
		}},
		logf: logf, free: freeSpace, write: (*os.File).Write, wait: 2 * time.Second, stall: time.Minute,
		jobs: map[string]*mediaJob{},
	}
}

// mediaURL is raw, an address the game or its server gave, if it is one
// to fetch: https only, which one given as http is made.
func mediaURL(raw string) (string, error) {
	if rest, ok := strings.CutPrefix(raw, "http://"); ok {
		raw = "https://" + rest
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return "", errors.New("an address that isn't a plain https one")
	}
	return raw, nil
}

// look is the latest job for the file to, as it is now; nil if none since
// the engine started.
func (f *mediaFetcher) look(to string) *mediaJob {
	f.mu.Lock()
	defer f.mu.Unlock()
	if j := f.jobs[to]; j != nil {
		now := *j
		return &now
	}
	return nil
}

// start sees to it that j is downloaded, and is it, or the one for the
// same file under way. One the disk has no room for is done at once.
func (f *mediaFetcher) start(j mediaJob) mediaJob {
	f.mu.Lock()
	defer f.mu.Unlock()
	if was := f.jobs[j.to]; was != nil && !was.done {
		j = *was
	} else {
		f.jobs[j.to] = &j
		if j.err = f.readyLocked(&j); j.err != nil {
			j.done = true
			f.logf("videos aren't downloaded: %v", j.err)
			return j
		}
		if f.queue = append(f.queue, &j); len(f.queue) == 1 {
			go f.work()
		}
	}
	return j
}

// work downloads what is in the queue, till it is empty.
func (f *mediaFetcher) work() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for len(f.queue) > 0 {
		j := f.queue[0]
		f.mu.Unlock()
		err := f.run(j)
		if err == nil {
			f.logf("videos downloaded: %s", filepath.Base(j.to))
		} else {
			f.logf("videos couldn't be downloaded: %v", err)
		}
		f.mu.Lock()
		j.done, j.err = true, err
		if f.ended != nil {
			f.mu.Unlock()
			f.ended()
			f.mu.Lock()
		}
		f.queue = f.queue[1:] // only now: start works on an empty one itself
	}
}

// readyLocked makes j's folder, and is why j can't be downloaded there.
// f.mu is held.
func (f *mediaFetcher) readyLocked(j *mediaJob) error {
	dir := filepath.Dir(j.to)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("their folder can't be made: %w", err)
	}
	err := f.room(dir, mediaMinFree)
	if err != nil && len(f.queue) == 0 { // an unfinished one gives its room back
		parts, _ := filepath.Glob(filepath.Join(dir, "*"+partExt))
		for _, p := range parts {
			dropPart(p)
		}
		err = f.room(dir, mediaMinFree)
	}
	return err
}

// partExt ends the name of an unfinished file, and noteExt that of what
// is known of a file, kept beside it (mediaNote).
const (
	partExt = ".part"
	noteExt = ".json"
)

// dropPart removes the unfinished file part, and what is known of it.
func dropPart(part string) {
	os.Remove(part)
	os.Remove(part + noteExt)
}

// room is an error unless need bytes are free on dir's disk.
func (f *mediaFetcher) room(dir string, need int64) error {
	if free, ok := f.free(dir); ok && free < need {
		return mediaNoSpace{max(need, mediaMinFree)}
	}
	return nil
}

// run downloads j.
func (f *mediaFetcher) run(j *mediaJob) error {
	if err := f.room(filepath.Dir(j.to), mediaMinFree); err != nil {
		return err
	}
	bases := f.bases(j)
	if len(bases) == 0 {
		return errors.New("no server says where they are")
	}
	f.logf("downloading videos: %s, about %.0f MB", filepath.Base(j.to), j.mb)
	err := errMediaGone
	for _, base := range bases {
		if err = f.get(strings.TrimRight(base, "/")+"/"+strings.TrimLeft(j.path, "/"), j); !errors.Is(err, errMediaGone) {
			break
		}
	}
	return err
}

// mediaName is a zip's name that is safe as a file's.
var mediaName = regexp.MustCompile(`(?i)^\w[\w.-]*\.zip$`)

// checkMediaZip is why the file name isn't a whole zip of media.
func checkMediaZip(name string) error {
	z, err := zip.OpenReader(name)
	if err != nil {
		return err
	}
	defer z.Close()
	if len(z.File) == 0 || len(z.File) > mediaMaxFiles {
		return fmt.Errorf("a zip of %d files", len(z.File))
	}
	return nil
}

// bases are the addresses to look for j under: what the first server to
// answer says, then the game's own.
func (f *mediaFetcher) bases(j *mediaJob) []string {
	sum := md5.Sum([]byte(j.word))
	var out []string
	for _, page := range j.pages {
		reply, err := f.ask(page + hex.EncodeToString(sum[:]))
		if err == nil && !strings.Contains(reply, "~platform*") {
			err = errors.New("its answer isn't one the app reads")
		}
		if err != nil {
			f.logf("a server doesn't say where the videos are, trying the next: %v", withoutURL(err))
			continue
		}
		if at, err := mediaURL(mediaBase(reply, j.lang)); err == nil {
			out = append(out, at)
		}
		break
	}
	if at, err := mediaURL(j.base); err == nil && !slices.Contains(out, at) {
		out = append(out, at)
	}
	return out
}

// mediaBase is the address an info page's reply gives for lang on
// Android, "" for none: its entries are parted by ";", each a platform's,
// "~platform*NAME", then "~LANG*ADDRESS" for each language.
func mediaBase(reply, lang string) string {
	for entry := range strings.SplitSeq(strings.TrimPrefix(reply, "\ufeff"), ";") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(entry), "~platform*android")
		if !ok {
			continue
		}
		for part := range strings.SplitSeq(rest, "~") {
			if k, v, ok := strings.Cut(part, "*"); ok && strings.TrimSpace(k) == lang {
				return strings.TrimSpace(v)
			}
		}
		break
	}
	return ""
}

// ask is the text at the address raw.
func (f *mediaFetcher) ask(raw string) (string, error) {
	at, err := mediaURL(raw)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), f.stall)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, at, nil)
	if err != nil {
		return "", err
	}
	r, err := f.client.Do(req)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return "", fmt.Errorf("it answered %d", r.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, mediaMaxReply))
	return string(b), err
}

// withoutURL is err without the address an *url.Error names.
func withoutURL(err error) error {
	var u *url.Error
	if errors.As(err, &u) {
		return u.Err
	}
	return err
}

// mediaNote is what is known of a downloaded file, finished or not, kept
// beside it: where it is from, the tag of the very bytes there, their
// number, and the chapter it is of. One without isn't ours.
type mediaNote struct {
	URL     string `json:"url"`
	Tag     string `json:"tag"`
	Total   int64  `json:"total"`
	Chapter int    `json:"chapter"`
}

// noteOf is the note on the file name; empty if there is none.
func noteOf(name string) (n mediaNote) {
	if b, err := os.ReadFile(name + noteExt); err == nil && json.Unmarshal(b, &n) != nil {
		return mediaNote{}
	}
	return n
}

// get downloads the zip at raw to j's file, by an unfinished one beside
// it, going on from what is in that, and checks it.
func (f *mediaFetcher) get(raw string, j *mediaJob) error {
	at, err := mediaURL(raw)
	if err != nil {
		return err
	}
	part := j.to + partExt
	wait, most := f.wait, int64(0) // most is the largest the unfinished file was
	for try := 1; ; try++ {
		final, err := f.more(at, part, j)
		var full mediaNoSpace
		switch {
		case err == nil:
			if err := checkMediaZip(part); err != nil {
				dropPart(part)
				return fmt.Errorf("what came isn't a whole zip: %w", err)
			}
			if err := os.Rename(part+noteExt, j.to+noteExt); err != nil {
				return err
			}
			return os.Rename(part, j.to)
		case errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT):
			dropPart(part)
			return mediaNoSpace{mediaMinFree}
		case errors.As(err, &full):
			dropPart(part)
			return err
		case final:
			return withoutURL(err)
		}
		if st, err := os.Stat(part); err == nil && st.Size() > most { // else it only brought again what a try before did
			try, wait, most = 1, f.wait, st.Size()
		}
		if try >= mediaTries {
			return fmt.Errorf("given up after %d tries: %w", try, withoutURL(err))
		}
		time.Sleep(wait)
		wait = min(2*wait, 16*f.wait)
	}
}

// more adds to part what it lacks of the file at the address at; final is
// whether another try can't help.
func (f *mediaFetcher) more(at, part string, j *mediaJob) (final bool, err error) {
	was := noteOf(part)
	have := int64(0)
	if st, err := os.Stat(part); err == nil && was.URL == at && was.Tag != "" {
		have = st.Size()
	}
	if have > 0 && have == was.Total {
		return true, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stall := time.AfterFunc(f.stall, cancel)
	defer stall.Stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, at, nil)
	if err != nil {
		return true, err
	}
	req.Header.Set("Accept-Encoding", "identity") // the file's own bytes
	if have > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
		req.Header.Set("If-Range", was.Tag)
	}
	r, err := f.client.Do(req)
	if err != nil {
		return false, err
	}
	defer r.Body.Close()
	now, flag := mediaNote{URL: at, Tag: r.Header.Get("ETag"), Total: r.ContentLength, Chapter: j.chapter}, os.O_TRUNC
	switch code := r.StatusCode; {
	case code == http.StatusOK:
		have = 0
		if now.Tag == "" || strings.HasPrefix(now.Tag, "W/") { // a weak tag doesn't name the very bytes
			now.Tag = r.Header.Get("Last-Modified")
		}
	case code == http.StatusPartialContent && have > 0:
		var from, to, total int64
		if n, _ := fmt.Sscanf(r.Header.Get("Content-Range"), "bytes %d-%d/%d", &from, &to, &total); n != 3 || from != have || total != was.Total {
			os.Remove(part)
			return false, errors.New("the server sent another part than was asked for")
		}
		now, flag = was, os.O_APPEND
	case code == http.StatusRequestedRangeNotSatisfiable && have > 0:
		os.Remove(part)
		return false, errors.New("the server has another file now")
	case code == http.StatusNotFound || code == http.StatusGone:
		return true, errMediaGone
	default:
		return code < 500 && code != http.StatusRequestTimeout && code != http.StatusTooManyRequests, fmt.Errorf("the server answered %d", code)
	}
	most := int64(j.mb*1.5e6) + mediaSpare // the game gives its size roughly
	if now.Total > most {
		return true, fmt.Errorf("a file of %s, where the game says %.0f MB", inMB(float64(now.Total)), j.mb)
	}
	if err := f.room(filepath.Dir(part), max(now.Total, 0)-have+mediaSpare); err != nil {
		return true, err
	}
	b, _ := json.Marshal(now)
	if err := os.WriteFile(part+noteExt, b, 0o600); err != nil {
		return true, err
	}
	w, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|flag, 0o600)
	if err != nil {
		return true, err
	}
	defer w.Close()
	buf := make([]byte, 256<<10)
	for {
		n, rerr := r.Body.Read(buf)
		if n > 0 {
			stall.Reset(f.stall)
			if have += int64(n); have > most || now.Total > 0 && have > now.Total {
				os.Remove(part)
				return true, errors.New("the server sent more than it said")
			}
			if _, err := f.write(w, buf[:n]); err != nil {
				return true, err
			}
		}
		switch {
		case rerr == io.EOF && now.Total < 0: // it is whole if it is a zip, and this long
			now.Total = have
			b, _ := json.Marshal(now)
			return true, errors.Join(w.Close(), os.WriteFile(part+noteExt, b, 0o600))
		case rerr == io.EOF && have == now.Total:
			return true, w.Close()
		case rerr == io.EOF:
			return false, io.ErrUnexpectedEOF
		case rerr != nil:
			return false, rerr
		}
	}
}

// What a play waiting for videos shows (play.Media).
const (
	mediaWaits = "wait" // their download is under way
	mediaAsks  = "ask"  // they can't be: whether to try once more
)

// The choices of a play waiting for videos.
var (
	mediaAgain   = story.Link{Text: "Retry"}
	mediaWithout = story.Link{Text: "Skip the videos"}
)

// nodesOf is e if it is a chat story of node graphs and built, else nil,
// its build started.
func nodesOf(e story.Engine) *nodechat.Engine {
	if l, ok := e.(*lazyEngine); ok {
		l.start()
		e = l.built()
	}
	n, _ := e.(*nodechat.Engine)
	return n
}

// mediaJobOf is the download of the videos of chapter i of st, whose
// engine is e, and whether one is needed: some aren't there, and the
// game's files say where a zip not there yet is. That is the chapter's
// own, then an earlier one's that has a video of it too, for a play that
// didn't come by there.
func mediaJobOf(st *story.Story, e *nodechat.Engine, i int) (j mediaJob, needed bool) {
	dir := mediaStore(st.Videos.Source)
	videos, _ := e.Chapter(i)
	gone := missingVideos(st.Videos.Source, videos)
	if dir == "" || len(gone) == 0 {
		return j, false
	}
	for k := i; k >= 0; k-- {
		videos, p := e.Chapter(k)
		name := path.Base(p.Path)
		if !mediaName.MatchString(name) || !(p.MB > 0 && p.MB < 1e5) || !slices.ContainsFunc(videos, func(v string) bool { return slices.Contains(gone, v) }) {
			continue
		}
		j = mediaJob{path: p.Path, mb: p.MB, to: filepath.Join(dir, name), chapter: k}
		if _, err := os.Stat(j.to); err != nil {
			j.lang, j.pages, j.word, j.base = e.Online()
			return j, true
		}
	}
	return j, false // what they lack is nowhere
}

// mediaNeedLocked is the download of the videos p can't go on without, as
// the chapter it is in, or goes on to, lacks some; ok is whether there is
// one. s.mu is held.
func (s *server) mediaNeedLocked(p *play) (j mediaJob, ok bool) {
	st := s.stories[p.Story]
	if s.media == nil || p.NoMedia || p.State == nil || s.srv.Video() <= 0 || st == nil || st.Videos == nil {
		return j, false
	}
	e := nodesOf(st.Engine)
	i := nodechat.ChapterOf(p.State)
	if e == nil || i < 0 || p.mediaSeen == i+1 {
		return j, false
	}
	if j, ok = mediaJobOf(st, e, i); !ok {
		p.mediaSeen = i + 1
	}
	return j, ok
}

// mediaHoldLocked is whether p, about to go on, stays where it is as the
// chapter's videos aren't there: they are downloaded, and it waits for
// them, or it asks what to do if they can't be. s.mu is held.
func (s *server) mediaHoldLocked(chat string, p *play, fast bool) bool {
	if fast || p.Next == "" {
		return false
	}
	j, ok := s.mediaNeedLocked(p)
	if !ok {
		return false
	}
	if j = s.media.start(j); j.done {
		s.mediaAskLocked(chat, p, j.err)
		return true
	}
	p.Media, p.Choices = mediaWaits, []story.Link{mediaWithout}
	s.offerLocked(chat, p, statusLine(fmt.Sprintf("Please wait: the story will continue when this episode is downloaded (about %.0f MB).", j.mb)))
	return true
}

// mediaAskLocked asks p's reader what to do as the videos can't be
// downloaded for err. s.mu is held.
func (s *server) mediaAskLocked(chat string, p *play, err error) {
	if p.Open {
		s.markDataLocked(chat, p, "↓ Asked again below", "again")
		p.Open = false // a new question: a late press of the old one's button isn't this one's
	}
	text := "The videos for this episode couldn't be downloaded."
	if full := (mediaNoSpace{}); errors.As(err, &full) {
		text = "The videos for this episode need " + inMB(float64(full.need)) + " of free disk space, and there isn't that much."
	}
	p.Media, p.Choices, p.Loud = mediaAsks, []story.Link{mediaAgain, mediaWithout}, true
	s.offerLocked(chat, p, statusLine(text+" Some of the story is only in them."))
}

// mediaTickLocked looks how the download p waits for goes, and whether p
// changed. After a restart it takes the download up again. s.mu is held.
func (s *server) mediaTickLocked(chat string, p *play, fast bool, now time.Time) bool {
	st := s.stories[p.Story]
	off := s.media == nil || fast || st == nil || s.srv.Network() != "" && s.srv.Video() <= 0 // a bot that is there, and takes none
	if !off && (s.srv.Video() <= 0 || nodesOf(st.Engine) == nil && !engineBuilt(st.Engine)) {
		return false // just started: the bot or the engine isn't ready
	}
	j, ok := s.mediaNeedLocked(p)
	switch {
	case !ok && !off:
		s.mediaGoLocked(chat, p, "[The episode is downloaded. The story continues.]", now)
		return true
	case off || !now.Before(p.Active.Add(postWindow)): // past it the bot would refuse a question: /story asks it
		s.mediaGoLocked(chat, p, "", now)
		return true
	}
	if was := s.media.look(j.to); was != nil && was.done {
		j = *was
	} else {
		j = s.media.start(j)
	}
	if !j.done {
		return false
	}
	s.mediaAskLocked(chat, p, j.err)
	return true
}

// mediaDaily is mediaExpire now and each mediaCheck from now on, or
// sooner if it couldn't tell of all of them, until the timers stop.
func (s *server) mediaDaily() {
	s.mu.Lock()
	off := s.stopped || s.media == nil
	s.mu.Unlock()
	if off {
		return
	}
	next := mediaCheck
	if !s.mediaExpire() {
		next = mediaRecheck
	}
	s.clock.AfterFunc(next, s.mediaDaily)
}

// mediaExpire removes each downloaded zip, finished or not, that wasn't
// used for mediaKeep, unless a play is at its chapter, or at another with
// a video in it. It removes only what the engine downloaded, as its note
// says, of packages no longer there too, and nothing of a package while a
// play's place in it isn't known, or, of one not read, for as long after
// that play's last use. all is whether it could tell of each:
// not while one is read, or an engine it needs is being built.
func (s *server) mediaExpire() (all bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.media == nil || !mediaUse.TryLock() {
		return false
	}
	defer mediaUse.Unlock()
	type place struct {
		e       story.Engine
		chapter int
	}
	at := map[string][]place{} // where plays are, by folder, for each story read
	for _, st := range s.stories {
		if st.Videos != nil && st.Videos.Source != "" {
			at[mediaStore(st.Videos.Source)] = nil
		}
	}
	unsure, unread := map[string]bool{}, false // the folders of plays whose place isn't known, and whether one is of a package that isn't read
	var plays []*play
	for _, ch := range s.chats {
		plays = append(plays, ch.plays()...)
	}
	for _, p := range plays {
		st, i := s.stories[p.Story], 0
		if p.State != nil {
			i = nodechat.ChapterOf(p.State)
		}
		if st == nil {
			unread = unread || i >= 0 && p.State != nil && s.clock.Now().Sub(p.Active) < mediaKeep
			continue
		}
		if st.Videos == nil || st.Videos.Source == "" {
			continue
		}
		dir := mediaStore(st.Videos.Source)
		unsure[dir] = unsure[dir] || i < 0
		at[dir] = append(at[dir], place{st.Engine, i})
	}
	all = true
	store, _ := mediaStores.Load().(string)
	dirs, _ := os.ReadDir(store)
	for _, in := range dirs {
		dir := filepath.Join(store, in.Name())
		places, read := at[dir]
		if unsure[dir] || unread && !read {
			continue
		}
		files, _ := os.ReadDir(dir)
		for _, d := range files {
			name := filepath.Join(dir, d.Name())
			to, part := strings.CutSuffix(name, partExt)
			st, err := d.Info()
			if err != nil || !st.Mode().IsRegular() || !mediaName.MatchString(filepath.Base(to)) || time.Since(st.ModTime()) < mediaKeep {
				continue
			}
			note := noteOf(name)
			ours := note.URL != "" && path.Base(note.URL) == filepath.Base(to) && (part || st.Size() == note.Total)
			if j := s.media.look(to); !ours || j != nil && !j.done {
				continue
			}
			if slices.ContainsFunc(places, func(p place) bool {
				if p.chapter == note.Chapter {
					return true
				}
				e := nodesOf(p.e)
				if e == nil {
					all = false
					return true
				}
				videos, _ := e.Chapter(p.chapter)
				return zipHasAny(name, videos)
			}) {
				continue
			}
			if os.Remove(name) == nil {
				os.Remove(name + noteExt)
				s.log.Printf("videos not used for %d days removed: %s", mediaKeep/(24*time.Hour), d.Name())
			}
		}
	}
	return all
}

// mediaGoLocked ends p's wait for videos, or its question, and lets it go
// on, saying line first, notifying, unless it is "". s.mu is held.
func (s *server) mediaGoLocked(chat string, p *play, line string, now time.Time) {
	s.markLocked(chat, p, "✓")
	p.Media, p.Choices, p.Open = "", nil, false
	p.Ask, p.AskPost, p.AskText = "", "", ""
	if line != "" {
		p.Lines, p.Loud = []string{line}, true
	}
	p.Due, p.Typing = now, now
}

// mediaChoseLocked takes choice n of p's, made as it waits for videos:
// what to say was chosen. s.mu is held.
func (s *server) mediaChoseLocked(chat string, p *play, n int, now time.Time) string {
	choice := p.Choices[n-1].Text
	s.markLocked(chat, p, chosenLabel(p.Choices, n))
	p.NoMedia = choice == mediaWithout.Text
	s.mediaGoLocked(chat, p, "", now)
	s.armLocked(chat, p)
	return choice
}
