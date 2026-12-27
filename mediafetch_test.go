package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/nodechat"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
	"github.com/robdevops/storyengine/story"
)

// mediaSite is the sample game's server: its info page, and the zip of
// its second chapter's video.
type mediaSite struct {
	srv    *httptest.Server
	zip    []byte
	mu     sync.Mutex
	reqs   []string                                          // each request's address, Range and User-Agent
	handle func(w http.ResponseWriter, r *http.Request) bool // if set, answers a request first, true if it did
}

func newMediaSite(t *testing.T) *mediaSite {
	s := &mediaSite{zip: mediaZipOf(t, "Garden.MP4", madeMP4(5*time.Second, 1, 0))}
	s.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent, _, _ := strings.Cut(r.UserAgent(), "/")
		s.mu.Lock()
		s.reqs = append(s.reqs, r.URL.RequestURI()+" "+r.Header.Get("Range")+" "+agent)
		h := s.handle
		s.mu.Unlock()
		if h != nil && h(w, r) {
			return
		}
		switch r.URL.Path {
		case "/first/where.php":
			http.Error(w, "broken", http.StatusInternalServerError)
		case "/second/where.php":
			fmt.Fprint(w, "\ufeff~platform*other~en*https://example.com/wrong/~;~platform*android~de*https://example.com/x/~en*http://example.com/files/~")
		case "/files/two/own.zip":
			w.Header().Set("ETag", `"one"`)
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(s.zip))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.srv.Close)
	return s
}

func (s *mediaSite) set(handle func(w http.ResponseWriter, r *http.Request) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handle = handle
}

func (s *mediaSite) asked() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.reqs)
}

// startZip sends the first 1000 bytes of the zip, if q asks for it from
// its start, and then goes no further until more says to, cutting off.
func (s *mediaSite) startZip(w http.ResponseWriter, q *http.Request, more <-chan struct{}) bool {
	if !strings.HasSuffix(q.URL.Path, ".zip") || q.Header.Get("Range") != "" {
		return false
	}
	w.Header().Set("ETag", `"one"`)
	w.Header().Set("Content-Length", fmt.Sprint(len(s.zip)))
	w.Write(s.zip[:1000])
	w.(http.Flusher).Flush()
	<-more
	panic(http.ErrAbortHandler)
}

// fetcher is a downloader that reaches the site and nothing else.
func (s *mediaSite) fetcher(logf func(string, ...any)) *mediaFetcher {
	f := newMediaFetcher(logf)
	tr := s.srv.Client().Transport.(*http.Transport).Clone()
	tr.Proxy = nil
	tr.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", s.srv.Listener.Addr().String())
	}
	f.client.Transport = tr
	f.wait = time.Millisecond
	f.free = func(string) (int64, bool) { return 1e12, true }
	return f
}

// mediaZipOf is a zip of the file name, and another.
func mediaZipOf(t *testing.T, name string, b []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range []struct {
		name string
		b    []byte
	}{{name, b}, {"other/notes.txt", bytes.Repeat([]byte("tea "), 1000)}} {
		w, err := z.CreateHeader(&zip.FileHeader{Name: f.name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		w.Write(f.b)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// mediaRig is a rig with the sample chat story, whose second chapter's
// video isn't there.
func mediaRig(t *testing.T, s *mediaSite) *rig {
	t.Helper()
	resetCanvasGames(t)
	r := newRig(t, nil)
	r.caps = addon.Capability{Video: 1 << 20}
	nodesAPK(t, filepath.Join(r.dir, "stories"))
	r.restart(nil)
	r.media(s)
	return r
}

func (r *rig) media(s *mediaSite) {
	e := r.s // not r.s in ended: r.restart replaces it
	e.mu.Lock()
	defer e.mu.Unlock()
	e.media = s.fetcher(e.log.Printf)
	e.media.ended = func() { e.mediaExpire() }
}

// english is the story in English.
func (r *rig) english() string {
	for id := range r.s.stories {
		if strings.HasSuffix(id, "_en") {
			return id
		}
	}
	return ""
}

// begin starts the story in English, unless it is on, and is its play and its engine.
func (r *rig) begin(t *testing.T) (*play, *nodechat.Engine) {
	t.Helper()
	id := r.english()
	for !engineReady(r.s.stories[id].Engine) {
		time.Sleep(time.Millisecond)
	}
	if ch := r.s.chats[aliceDM]; ch != nil && ch.Play != nil {
		return ch.Play, nodesOf(r.s.stories[id].Engine)
	}
	if res := r.story(id, aliceDM, alice, true); !strings.Contains(words(res), "Starting") {
		t.Fatalf("start: %q", words(res))
	}
	return r.s.chats[aliceDM].Play, nodesOf(r.s.stories[id].Engine)
}

// toChapter starts the story, and puts the play at the end of its first
// chapter.
func (r *rig) toChapter(t *testing.T) {
	t.Helper()
	p, e := r.begin(t)
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	at, vars := story.EngineStart, story.Vars{story.ReaderName: "Bob"}
	var state []byte
	for range 100 {
		turn, err := e.Step(state, at, vars)
		if err != nil {
			t.Fatal(err)
		}
		state = turn.State
		switch {
		case turn.Input != nil:
			at = turn.Input.Target
			vars[turn.Input.Var] = "Teapot"
		case len(turn.Choices) > 0:
			at = turn.Choices[0].Target
		default:
			at = turn.Next
		}
		if nodechat.ChapterOf(state) == 1 {
			p.State, p.Next, p.Lines, p.Choices, p.Input, p.Open, p.Delay = state, at, nil, nil, nil, false, 0
			p.Due = r.s.clock.Now()
			r.s.armLocked(aliceDM, p)
			return
		}
	}
	t.Fatal("the first chapter never ends")
}

// mediaFile is the path of the second chapter's zip.
func (r *rig) mediaFile() string {
	for _, st := range r.s.stories {
		if st.Videos != nil {
			return filepath.Join(mediaStore(st.Videos.Source), "own.zip")
		}
	}
	return ""
}

// waitFor waits until ok; what names it in the error.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 5000 {
		if ok() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("never: %s", what)
}

// fetched waits for the download of the second chapter's zip to end, and
// is how it went.
func (r *rig) fetched(t *testing.T) error {
	t.Helper()
	var j *mediaJob
	waitFor(t, "the download's end", func() bool { j = r.s.media.look(r.mediaFile()); return j != nil && j.done })
	return j.err
}

// mediaPosts advances d and is the posts, and the last one's buttons'
// labels and data.
func (r *rig) mediaPosts(d time.Duration) (texts, labels, data []string) {
	r.clock.advance(d)
	for _, o := range r.ops() {
		if o.Op != "post" {
			continue
		}
		texts, labels, data = append(texts, o.Text), nil, nil
		for _, row := range o.Buttons {
			for _, b := range row {
				labels, data = append(labels, b.Label), append(data, b.Data)
			}
		}
	}
	return texts, labels, data
}

const (
	mediaWaitText = "_[Please wait: the story will continue when this episode is downloaded (about 2 MB).]_"
	mediaHereText = "_[The episode is downloaded. The story continues.]_"
	mediaFullText = "_[The videos for this episode need 500 MB of free disk space, and there isn't that much. Some of the story is only in them.]_"
	mediaFailText = "_[The videos for this episode couldn't be downloaded. Some of the story is only in them.]_"
	secondChapter = "Bye Bob"
)

func hasLine(posts []string, text string) bool {
	return slices.ContainsFunc(posts, func(p string) bool { return strings.Contains(p, text) })
}

// goesOn is whether posts are the second chapter's, saying nothing of
// videos.
func goesOn(posts []string) bool {
	return hasLine(posts, secondChapter) && !hasLine(posts, "videos") && !hasLine(posts, "download")
}

// TestMediaDownload: a play reaching a chapter whose video isn't there
// waits, saying so, while the chapter's own zip is downloaded, as the
// game's own files say, a cut-off download going on from where it was;
// then it is told and goes on, and the video is read out of the zip.
func TestMediaDownload(t *testing.T) {
	s := newMediaSite(t)
	r := mediaRig(t, s)
	more := make(chan struct{})
	s.set(func(w http.ResponseWriter, q *http.Request) bool { return s.startZip(w, q, more) })
	r.toChapter(t)
	posts, labels, _ := r.mediaPosts(time.Second)
	if !slices.Equal(posts, []string{mediaWaitText}) || !slices.Equal(labels, []string{"Skip the videos"}) {
		t.Fatalf("waiting: %q %q", posts, labels)
	}
	if posts, _, _ := r.mediaPosts(2 * time.Hour); len(posts) != 0 {
		t.Fatalf("while it waits: %q", posts)
	}
	close(more)
	if err := r.fetched(t); err != nil {
		t.Fatal(err)
	}
	posts, _, _ = r.mediaPosts(time.Minute)
	if len(posts) < 2 || posts[0] != mediaHereText || !goesOn(posts[1:]) {
		t.Fatalf("once it is there: %q\n%s", posts, r.logs)
	}
	sum := md5.Sum([]byte("askDownloadPlaceOfServer"))
	page := "where.php?key=" + hex.EncodeToString(sum[:])
	want := []string{"/first/" + page + "  Go-http-client", "/second/" + page + "  Go-http-client",
		"/files/two/own.zip  Go-http-client", "/files/two/own.zip bytes=1000- Go-http-client"}
	if got := s.asked(); !slices.Equal(got, want) {
		t.Errorf("asked %q", got)
	}
	v := r.s.stories[r.english()].Videos
	old := time.Now().Add(-100 * time.Hour)
	os.Chtimes(r.mediaFile(), old, old)
	if b, err := v.Open("media/garden.mp4", 1<<20); err != nil || !bytes.Equal(b, madeMP4(5*time.Second, 1, 0)) {
		t.Errorf("the video: %d bytes, %v", len(b), err)
	}
	if st, err := os.Stat(r.mediaFile()); err != nil || time.Since(st.ModTime()) > time.Hour {
		t.Errorf("its use isn't noted: %v", err)
	}
	if _, err := v.Open("media/garden.mp4", 10); err != story.ErrLargeVideo {
		t.Errorf("a video too large: %v", err)
	}
	r.story("stop", aliceDM, alice, true)
	r.ops()
	r.toChapter(t)
	if posts, _, _ := r.mediaPosts(time.Minute); !goesOn(posts) || len(s.asked()) != len(want) {
		t.Errorf("played again: %q", posts)
	}
}

// TestMediaEarlier: a video the chapter's own zip lacks, of an earlier
// chapter too, is looked for in that one's zip; then it is nowhere.
func TestMediaEarlier(t *testing.T) {
	sample := nct.Sample()
	first := sample.Shared[11].Fields // the first chapter's media
	first["dataList"] = []nct.Ref{{Shared: 11}, {Shared: 5}}
	first["languageTargets"] = nct.Fields{"defaultTarget": nct.Fields{"fullMediaUrl": "one/all.zip", "fullMediaMbSize": 1}}
	resetCanvasGames(t)
	r := newRig(t, nil)
	nodesAPKOf(t, filepath.Join(r.dir, "stories"), sample)
	r.restart(nil)
	st := r.s.stories[r.english()]
	for !engineReady(st.Engine) {
		time.Sleep(time.Millisecond)
	}
	for _, want := range []string{"own.zip 1", "all.zip 0", ""} {
		j, needed := mediaJobOf(st, nodesOf(st.Engine), 1)
		got := ""
		if needed {
			got = fmt.Sprint(filepath.Base(j.to), " ", j.chapter)
			os.MkdirAll(filepath.Dir(j.to), 0o700)
			if err := os.WriteFile(j.to, mediaZipOf(t, "wrong.mp4", []byte("tea")), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if got != want {
			t.Errorf("downloads %q, not %q", got, want)
		}
	}
}

// TestMediaRestart: a download a restart cuts off goes on from where it
// was, and the play waiting for it goes on once it is there.
func TestMediaRestart(t *testing.T) {
	s := newMediaSite(t)
	r := mediaRig(t, s)
	var gone atomic.Bool // whether the first engine is, which then writes no more
	r.s.media.write = func(w *os.File, b []byte) (int, error) {
		if gone.Load() {
			return 0, errors.New("gone")
		}
		return w.Write(b)
	}
	stop := make(chan struct{})
	s.set(func(w http.ResponseWriter, q *http.Request) bool { return s.startZip(w, q, stop) })
	r.toChapter(t)
	r.mediaPosts(time.Second)
	waitFor(t, "an unfinished file", func() bool {
		st, err := os.Stat(r.mediaFile() + partExt)
		return err == nil && st.Size() == 1000
	})
	gone.Store(true)
	close(stop)
	r.restart(nil)
	r.media(s)
	r.ops()
	for !engineReady(r.s.stories[r.english()].Engine) {
		time.Sleep(time.Millisecond)
	}
	r.mediaPosts(11 * time.Second)
	if err := r.fetched(t); err != nil {
		t.Fatal(err)
	}
	if posts, _, _ := r.mediaPosts(time.Minute); len(posts) < 2 || posts[0] != mediaHereText || !goesOn(posts[1:]) {
		t.Fatalf("after the restart: %q\n%s", posts, r.logs)
	}
	if got := s.asked(); !strings.Contains(got[len(got)-1], "bytes=1000-") {
		t.Errorf("asked %q", got)
	}
}

// TestMediaNoRoom: below 500 MB of free space nothing is downloaded, and
// the reader is asked: trying again looks again, and downloads at 500 MB;
// going on without is for the whole play.
func TestMediaNoRoom(t *testing.T) {
	s := newMediaSite(t)
	r := mediaRig(t, s)
	free := int64(500e6 - 1)
	var mu sync.Mutex
	r.s.media.free = func(string) (int64, bool) { mu.Lock(); defer mu.Unlock(); return free, true }
	r.toChapter(t)
	posts, labels, data := r.mediaPosts(time.Second)
	if !slices.Equal(posts, []string{mediaFullText}) || !slices.Equal(labels, []string{"Retry", "Skip the videos"}) {
		t.Fatalf("below: %q %q", posts, labels)
	}
	r.press(data[0], aliceDM, alice)
	if posts, _, data = r.mediaPosts(time.Second); !slices.Equal(posts, []string{mediaFullText}) || len(s.asked()) != 0 {
		t.Fatalf("tried again, still below: %q, asked %q", posts, s.asked())
	}
	mu.Lock()
	free++
	mu.Unlock()
	r.press(data[0], aliceDM, alice)
	if posts, _, _ = r.mediaPosts(time.Second); len(posts) == 0 || posts[0] != mediaWaitText {
		t.Fatalf("at the least: %q", posts)
	}
	if err := r.fetched(t); err != nil {
		t.Fatal(err)
	}
	if posts, _, _ = r.mediaPosts(time.Minute); posts[0] != mediaHereText || !goesOn(posts[1:]) {
		t.Fatalf("once it is there: %q", posts)
	}

	s = newMediaSite(t)
	r = mediaRig(t, s)
	r.s.media.free = func(string) (int64, bool) { return 0, true }
	r.toChapter(t)
	_, _, data = r.mediaPosts(time.Second)
	r.press(data[1], aliceDM, alice)
	if posts, _, _ = r.mediaPosts(time.Minute); !goesOn(posts) || len(s.asked()) != 0 {
		t.Fatalf("without: %q, asked %q", posts, s.asked())
	}

	f := s.fetcher(t.Logf)
	for _, x := range []struct {
		free int64
		ok   bool
	}{{500e6 - 1, false}, {500e6, true}, {500e6 + 1, true}} {
		f.free = func(string) (int64, bool) { return x.free, true }
		if err := f.readyLocked(&mediaJob{to: filepath.Join(t.TempDir(), "a.zip")}); (err == nil) != x.ok {
			t.Errorf("%d bytes free: %v", x.free, err)
		}
	}
}

// TestMediaFails: a disk that fills up part way leaves nothing behind,
// and a server that hasn't the zip any more is no reason to wait: both
// ask the reader. One who waits can skip them at any time.
func TestMediaFails(t *testing.T) {
	s := newMediaSite(t)
	r := mediaRig(t, s)
	r.s.media.write = func(f *os.File, b []byte) (int, error) {
		f.Write(b[:100])
		return 100, &os.PathError{Op: "write", Path: f.Name(), Err: syscall.ENOSPC}
	}
	r.toChapter(t)
	posts, labels, data := r.mediaPosts(time.Second)
	r.fetched(t)
	if len(posts) == 0 || posts[0] != mediaWaitText {
		t.Fatalf("waiting: %q", posts)
	}
	if posts, labels, data = r.mediaPosts(11 * time.Second); !slices.Equal(posts, []string{mediaFullText}) || len(labels) != 2 {
		t.Fatalf("full: %q %q", posts, labels)
	}
	if left, _ := os.ReadDir(filepath.Dir(r.mediaFile())); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
	s.set(func(w http.ResponseWriter, q *http.Request) bool {
		if strings.HasSuffix(q.URL.Path, ".zip") {
			http.NotFound(w, q)
			return true
		}
		return false
	})
	r.press(data[0], aliceDM, alice)
	r.mediaPosts(time.Second)
	r.fetched(t)
	if posts, _, data = r.mediaPosts(11 * time.Second); !slices.Equal(posts, []string{mediaFailText}) {
		t.Fatalf("gone: %q", posts)
	}
	if got := s.asked(); !strings.HasPrefix(got[len(got)-1], "/base/two/own.zip") {
		t.Errorf("the game's own address isn't tried last: %q", got)
	}
	hold := make(chan struct{})
	defer r.fetched(t)
	defer close(hold)
	s.set(func(http.ResponseWriter, *http.Request) bool { <-hold; return false })
	r.press(data[0], aliceDM, alice)
	_, _, data = r.mediaPosts(time.Second)
	r.press(data[0], aliceDM, alice)
	if posts, _, _ = r.mediaPosts(time.Minute); !goesOn(posts) {
		t.Errorf("without: %q", posts)
	}
}

// TestMediaOnlyThen: while a play is in the chapter before, nothing is
// asked for.
func TestMediaOnlyThen(t *testing.T) {
	s := newMediaSite(t)
	r := mediaRig(t, s)
	r.begin(t)
	for range 60 {
		if posts, _, _ := r.mediaPosts(time.Second); hasLine(posts, "download") {
			t.Fatalf("said: %q", posts)
		}
	}
	if got := s.asked(); len(got) != 0 || r.s.media.look(r.mediaFile()) != nil {
		t.Errorf("asked %q", got)
	}
}

// TestMediaOrder: one is downloaded at a time, as they were asked for,
// and one two chats wait for once.
func TestMediaOrder(t *testing.T) {
	s := newMediaSite(t)
	f := s.fetcher(t.Logf)
	more := make(chan struct{})
	s.set(func(w http.ResponseWriter, q *http.Request) bool {
		if !strings.HasSuffix(q.URL.Path, ".zip") {
			return false
		}
		<-more
		w.Write(s.zip)
		return true
	})
	dir := t.TempDir()
	job := func(name string) mediaJob {
		return mediaJob{mediaFrom: mediaFrom{base: nct.MediaHost + "/base/"}, path: name, mb: 1, to: filepath.Join(dir, name)}
	}
	f.start(job("one.zip"))
	f.start(job("two.zip"))
	f.start(job("one.zip")) // another chat's: the same one
	waitFor(t, "the first request", func() bool { return len(s.asked()) == 1 })
	close(more)
	waitFor(t, "both of them", func() bool { j := f.look(filepath.Join(dir, "two.zip")); return j != nil && j.done })
	var got []string
	for _, q := range s.asked() {
		got = append(got, strings.Fields(q)[0])
	}
	if want := []string{"/base/one.zip", "/base/two.zip"}; !slices.Equal(got, want) {
		t.Errorf("asked %q", got)
	}
}

// TestMediaRewind: a play gone back to the start of a chapter whose
// videos aren't there waits for them before it.
func TestMediaRewind(t *testing.T) {
	s := newMediaSite(t)
	r := mediaRig(t, s)
	r.s.media.free = func(string) (int64, bool) { return 0, true }
	r.toChapter(t)
	_, _, data := r.mediaPosts(time.Second)
	r.press(data[1], aliceDM, alice) // enters it
	if posts, _, _ := r.mediaPosts(time.Minute); !goesOn(posts) || !hasLine(posts, "The End") {
		t.Fatalf("without: %q", posts)
	}
	r.story("rewind", aliceDM, alice, true)
	if posts, _, _ := r.mediaPosts(5 * time.Second); !hasLine(posts, mediaFullText) || hasLine(posts, secondChapter) {
		t.Errorf("gone back: %q", posts)
	}
}

// TestMediaNotAsked: with the setting off, in fast mode, or with the
// video in a zip put in the media folder by hand, a play never waits, and
// nothing is asked for.
func TestMediaNotAsked(t *testing.T) {
	for name, set := range map[string]func(r *rig){
		"off": func(r *rig) { r.s.media = nil },
		"fast": func(r *rig) {
			ch := r.s.chats[aliceDM]
			ch.Fast = true
			ch.Found = map[string][]string{ch.Play.Story: {nodechat.Ending}}
		},
		"there": func(r *rig) {
			writeTree(t, filepath.Join(r.dir, "stories"), map[string][]byte{"media/by hand.zip": mediaZipOf(t, "garden.mp4", []byte("x"))})
		},
	} {
		s := newMediaSite(t)
		r := mediaRig(t, s)
		r.toChapter(t)
		set(r)
		if posts, _, _ := r.mediaPosts(time.Minute); !goesOn(posts) || len(s.asked()) != 0 {
			t.Errorf("%s: %q, asked %q", name, posts, s.asked())
		}
	}
	for v, want := range map[string]bool{"": true, "on": true, "off": false} {
		cfg, err := loadConfig(mediaEnv(v))
		if err != nil || cfg.Media != want {
			t.Errorf("STORY_MEDIA %q: %v, %v", v, cfg.Media, err)
		}
	}
	if _, err := loadConfig(mediaEnv("maybe")); err == nil {
		t.Error("STORY_MEDIA maybe is taken")
	}
}

func mediaEnv(v string) func(string) string {
	return func(k string) string { return map[string]string{"STORY_MEDIA": v, "STORY_STATE_DIR": "state"}[k] }
}

// TestMediaExpire: a zip the engine downloaded, finished or not, goes
// once it is 30 days unused and no play is at its chapter, that of a
// package no longer there too; one put there by hand never does, nor any
// if a play's place isn't known.
func TestMediaExpire(t *testing.T) {
	s := newMediaSite(t)
	r := mediaRig(t, s)
	r.begin(t)
	ch := r.s.chats[aliceDM]
	at := func(i int) *play {
		p := *ch.Play
		p.State = fmt.Appendf(nil, `{"v":"x","e":%d}`, i)
		return &p
	}
	lost := *ch.Play
	lost.State = []byte("?")
	gone := *at(9)
	gone.Story = "none"
	old := gone
	old.Active = r.clock.Now().Add(-31 * 24 * time.Hour)
	here := filepath.Dir(r.mediaFile())
	hand := filepath.Join(r.dir, "stories", mediaDir)
	const days = 24 * time.Hour
	for name, x := range map[string]struct {
		play *play
		age  time.Duration
		note bool
		size int64 // the note's
		busy bool  // being read
		job  bool  // being downloaded
		away bool  // of a package no longer there
		want bool  // whether it is kept
	}{
		"nobody plays":        {age: 31 * days, note: true, size: 3},
		"used lately":         {age: 29 * days, note: true, size: 3, want: true},
		"at its chapter":      {play: at(5), age: 31 * days, note: true, size: 3, want: true},
		"before it":           {play: at(4), age: 31 * days, note: true, size: 3},
		"past it":             {play: at(6), age: 31 * days, note: true, size: 3},
		"a place not known":   {play: &lost, age: 31 * days, note: true, size: 3, want: true},
		"of a story not read": {play: &gone, age: 31 * days, note: true, size: 3, away: true, want: true},
		"of one long left":    {play: &old, age: 31 * days, note: true, size: 3, away: true},
		"beside it":           {play: &gone, age: 31 * days, note: true, size: 3},
		"moved away":          {play: at(5), age: 31 * days, note: true, size: 3, away: true},
		"away, used lately":   {age: 29 * days, note: true, size: 3, away: true, want: true},
		"away, by hand":       {age: 31 * days, away: true, want: true},
		"by hand":             {age: 31 * days, want: true},
		"replaced by hand":    {age: 31 * days, note: true, size: 4, want: true},
		"being read":          {age: 31 * days, note: true, size: 3, busy: true, want: true},
		"being downloaded":    {age: 31 * days, note: true, size: 3, job: true, want: true},
	} {
		dir := here
		if x.away {
			dir = mediaStore("elsewhere.apk!assets/bin/Data")
		}
		files := []string{filepath.Join(dir, "a.zip"), filepath.Join(dir, "b.zip"+partExt)}
		if name == "replaced by hand" {
			files = files[:1]
		}
		os.RemoveAll(filepath.Dir(here))
		os.MkdirAll(dir, 0o700)
		os.MkdirAll(hand, 0o700)
		then := time.Now().Add(-x.age)
		put := func(f string) {
			os.WriteFile(f, []byte("zip"), 0o600)
			if x.note {
				b, _ := json.Marshal(mediaNote{URL: "https://example.com/" + strings.TrimSuffix(filepath.Base(f), partExt), Total: x.size, Chapter: 5})
				os.WriteFile(f+noteExt, b, 0o600)
			}
			os.Chtimes(f, then, then)
		}
		for _, f := range files {
			put(f)
		}
		byHand := filepath.Join(hand, "a.zip")
		put(byHand)
		ch.Play = x.play
		r.s.media.jobs = map[string]*mediaJob{}
		if x.job {
			r.s.media.jobs[filepath.Join(dir, "a.zip")], r.s.media.jobs[filepath.Join(dir, "b.zip")] = &mediaJob{}, &mediaJob{}
		}
		if x.busy {
			mediaUse.RLock()
		}
		r.s.mediaExpire()
		if x.busy {
			mediaUse.RUnlock()
		}
		for _, f := range files {
			if _, err := os.Stat(f); (err == nil) != x.want {
				t.Errorf("%s: %s: %v", name, filepath.Base(f), err)
			}
		}
		if _, err := os.Stat(byHand); err != nil {
			t.Errorf("%s: the user's own is gone", name)
		}
		ch.Play = nil
	}
}

// oldZip puts b at the file name as a zip downloaded of a chapter, and
// not used for 31 days.
func oldZip(t *testing.T, name string, b []byte, chapter int) {
	t.Helper()
	os.MkdirAll(filepath.Dir(name), 0o700)
	note, _ := json.Marshal(mediaNote{URL: "https://example.com/" + filepath.Base(name), Total: int64(len(b)), Chapter: chapter})
	then := time.Now().Add(-31 * 24 * time.Hour)
	if err := errors.Join(os.WriteFile(name, b, 0o600), os.WriteFile(name+noteExt, note, 0o600), os.Chtimes(name, then, then)); err != nil {
		t.Fatal(err)
	}
}

// TestMediaExpireShared: an earlier chapter's old zip stays while a play
// is at a chapter with a video in it, and while that can't be told as the
// engine isn't built; one with none of its videos goes.
func TestMediaExpireShared(t *testing.T) {
	s := newMediaSite(t)
	r := mediaRig(t, s)
	r.toChapter(t)
	dir := filepath.Dir(r.mediaFile())
	shared, other := filepath.Join(dir, "shared.zip"), filepath.Join(dir, "other.zip")
	oldZip(t, shared, s.zip, 0)
	oldZip(t, other, mediaZipOf(t, "tea.mp4", []byte("tea")), 0)
	st := r.s.stories[r.english()]
	e, hold := st.Engine, make(chan struct{})
	defer close(hold)
	st.Engine = &lazyEngine{ready: make(chan struct{}), build: func() (story.Engine, error) { <-hold; return nil, errors.New("gone") }}
	for _, built := range []bool{false, true} {
		if built {
			st.Engine = e
		}
		if all := r.s.mediaExpire(); all != built {
			t.Errorf("built %v: all told %v", built, all)
		}
		if _, err := os.Stat(shared); err != nil {
			t.Errorf("built %v: the shared one: %v", built, err)
		}
		if _, err := os.Stat(other); (err != nil) != built {
			t.Errorf("built %v: the other: %v", built, err)
		}
	}
}

// TestMediaDaily: old zips are looked for as the engine starts, and each
// day it runs, or an hour after one was being read, until it stops.
func TestMediaDaily(t *testing.T) {
	r := newRig(t, nil)
	s, st, err := openServer(config{StoryDir: filepath.Join(r.dir, "stories"), StateDir: r.dir}, r.clock, log.New(r.logs, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	s.media = newMediaFetcher(t.Logf)
	name := filepath.Join(mediaStore("garden.apk!assets/bin/Data"), "a.zip")
	there := func() bool { _, err := os.Stat(name); return err == nil }
	oldZip(t, name, []byte("zip"), 0)
	s.finish(st)
	if there() {
		t.Error("kept at the start")
	}
	oldZip(t, name, []byte("zip"), 0)
	if r.clock.advance(23 * time.Hour); !there() {
		t.Error("looked for within the day")
	}
	mediaUse.RLock()
	r.clock.advance(time.Hour)
	mediaUse.RUnlock()
	if !there() {
		t.Error("gone while one is read")
	}
	if r.clock.advance(time.Hour); there() {
		t.Error("kept an hour later")
	}
	oldZip(t, name, []byte("zip"), 0)
	s.stopTimers()
	if r.clock.advance(48 * time.Hour); !there() {
		t.Error("looked for once stopped")
	}
}

// TestMediaEnded: a zip asked for just as the last one is done is
// downloaded once.
func TestMediaEnded(t *testing.T) {
	s := newMediaSite(t)
	f, dir, ends := s.fetcher(t.Logf), t.TempDir(), make(chan int, 9)
	job := func(name string) mediaJob {
		return mediaJob{path: "two/own.zip", mb: 1, to: filepath.Join(dir, name), mediaFrom: mediaFrom{base: nct.MediaHost + "/files"}}
	}
	s.set(func(http.ResponseWriter, *http.Request) bool { time.Sleep(50 * time.Millisecond); return false })
	f.ended = func() {
		n := len(s.asked())
		if n == 1 {
			f.start(job("b.zip"))
		}
		ends <- n
	}
	f.start(job("a.zip"))
	if a, b := <-ends, <-ends; a != 1 || b != 2 {
		t.Errorf("%d requests, then %d", a, b)
	}
}

// TestMediaGet: what a server can send, and what of it is kept.
func TestMediaGet(t *testing.T) {
	s := newMediaSite(t)
	f := s.fetcher(t.Logf)
	at := nct.MediaHost + "/files/two/own.zip"
	redirect := func(to string) func(w http.ResponseWriter, r *http.Request) bool {
		return func(w http.ResponseWriter, r *http.Request) bool {
			http.Redirect(w, r, to, http.StatusFound)
			return true
		}
	}
	status := func(code int) func(w http.ResponseWriter, r *http.Request) bool {
		return func(w http.ResponseWriter, _ *http.Request) bool { w.WriteHeader(code); return true }
	}
	for name, x := range map[string]struct {
		at     string
		have   []byte // unfinished, of the tag
		tag    string
		handle func(w http.ResponseWriter, r *http.Request) bool
		want   string // in the error, "" for none
	}{
		"whole": {},
		"no length": {handle: func(w http.ResponseWriter, _ *http.Request) bool {
			w.(http.Flusher).Flush()
			w.Write(s.zip)
			return true
		}},
		"went on":   {have: s.zip[:500], tag: `"one"`},
		"all there": {have: s.zip, tag: `"one"`},
		"changed":   {have: []byte("old"), tag: `"other"`},
		"too long":  {have: append(slices.Clone(s.zip), 1), tag: `"one"`},
		"not https": {at: "ftp://example.com/a.zip", want: "https"},
		"sent on":   {handle: redirect("ftp://example.com/a.zip"), want: "https"},
		"round":     {handle: redirect("/files/two/own.zip"), want: "too many"},
		"gone":      {at: nct.MediaHost + "/none.zip", want: "doesn't have it"},
		"no zip":    {handle: func(w http.ResponseWriter, _ *http.Request) bool { fmt.Fprint(w, "sorry"); return true }, want: "whole zip"},
		"too large": {handle: func(w http.ResponseWriter, _ *http.Request) bool {
			w.Header().Set("Content-Length", "60000000")
			return true
		}, want: "where the game says"},
		"cut off, never to go on": {handle: func(w http.ResponseWriter, _ *http.Request) bool {
			w.Header().Set("Content-Length", fmt.Sprint(len(s.zip)))
			w.Write(s.zip[:1000])
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}, want: "given up after 8 tries"},
		"always down":  {handle: status(503), want: "given up after 8 tries"},
		"other answer": {handle: status(403), want: "403"},
	} {
		s.set(x.handle)
		to := filepath.Join(t.TempDir(), "a.zip")
		if x.have != nil {
			os.WriteFile(to+partExt, x.have, 0o600)
			b, _ := json.Marshal(mediaNote{URL: at, Tag: x.tag, Total: int64(len(s.zip))})
			os.WriteFile(to+partExt+noteExt, b, 0o600)
		}
		if x.at == "" {
			x.at = at
		}
		err := f.get(x.at, &mediaJob{to: to, mb: 1, chapter: 7})
		b, _ := os.ReadFile(to)
		if x.want != "" {
			if err == nil || !strings.Contains(err.Error(), x.want) || b != nil {
				t.Errorf("%s: %d bytes, %v", name, len(b), err)
			}
			continue
		}
		if n := noteOf(to); err != nil || !bytes.Equal(b, s.zip) || n.Total != int64(len(b)) || n.URL != at {
			t.Errorf("%s: %d bytes, %v, %+v", name, len(b), err, n)
		}
	}
	s.set(nil)
	j := &mediaJob{to: filepath.Join(t.TempDir(), "a.zip"), mb: 1}
	f.free = func(string) (int64, bool) { return 40e6, true }
	if err := f.get(at, j); !errors.As(err, new(mediaNoSpace)) {
		t.Errorf("no room for it: %v", err)
	}
	f.free, f.stall = func(string) (int64, bool) { return 0, false }, 20*time.Millisecond
	hold := make(chan struct{})
	defer close(hold)
	s.set(func(http.ResponseWriter, *http.Request) bool { <-hold; return true })
	if err := f.get(at, j); err == nil {
		t.Error("a server that never answers")
	}
}

// TestMediaNoVideos: a play waiting for its videos goes on without them
// after a restart onto a bot that takes none.
func TestMediaNoVideos(t *testing.T) {
	s := newMediaSite(t)
	stop := make(chan struct{})
	defer close(stop)
	s.set(func(w http.ResponseWriter, q *http.Request) bool { return s.startZip(w, q, stop) })
	r := mediaRig(t, s)
	r.toChapter(t)
	r.mediaPosts(time.Second)
	if r.playOf(aliceDM).Media == "" {
		t.Fatal("not waiting")
	}
	r.caps = addon.Capability{Network: "telegram"}
	r.restart(nil)
	r.media(s)
	r.ops()
	for !engineReady(r.s.stories[r.english()].Engine) {
		time.Sleep(time.Millisecond)
	}
	if posts, _, _ := r.mediaPosts(time.Minute); !goesOn(posts) {
		t.Errorf("after the restart: %q", posts)
	}
}
