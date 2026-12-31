package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/story"
)

// madeMP4 is a file with an MP4's headers alone, that says it plays for
// d, of a movie header of the version given, before n bytes of nothing.
func madeMP4(d time.Duration, version byte, n int) []byte {
	box := func(kind string, b []byte) []byte {
		return append(append(binary.BigEndian.AppendUint32(nil, uint32(len(b)+8)), kind...), b...)
	}
	h := []byte{version, 0, 0, 0}
	if version == 0 {
		h = append(h, make([]byte, 8)...)
		h = binary.BigEndian.AppendUint32(h, 1000)
		h = binary.BigEndian.AppendUint32(h, uint32(d.Milliseconds()))
	} else {
		h = append(h, make([]byte, 16)...)
		h = binary.BigEndian.AppendUint32(h, 1000)
		h = binary.BigEndian.AppendUint64(h, uint64(d.Milliseconds()))
	}
	return slices.Concat(box("ftyp", []byte("isom")), box("mdat", make([]byte, n)), box("moov", box("mvhd", append(h, make([]byte, 80)...))))
}

func TestMP4Duration(t *testing.T) {
	good := madeMP4(90*time.Second, 0, 10)
	for name, c := range map[string]struct {
		b    []byte
		want time.Duration
		ok   bool
	}{
		"version 0":        {good, 90 * time.Second, true},
		"version 1":        {madeMP4(1500*time.Millisecond, 1, 0), 1500 * time.Millisecond, true},
		"cut off":          {good[:len(good)-60], 0, true},
		"a box of nothing": {append(good[:12:12], 0, 0, 0, 2, 'm', 'o', 'o', 'v'), 0, true},
		"huge":             {madeMP4(1<<62, 1, 0), 0, true},
		"no MP4":           {[]byte("GIF89a, or so it says"), 0, false},
		"empty":            {nil, 0, false},
	} {
		if d, ok := mp4Duration(c.b); d != c.want || ok != c.ok {
			t.Errorf("%s: %v %v", name, d, ok)
		}
	}
}

// oneTurn is an engine whose story is one turn.
type oneTurn struct {
	*chainEngine
	r story.Result
}

func (e oneTurn) Step(_ []byte, target string, _ story.Vars) (story.Turn, error) {
	return story.Turn{Result: e.r, State: []byte{'C', 1}, Place: chainEnd}, nil
}

// videoRig is a rig, its bot taking videos of up to most bytes, playing
// the one turn res, whose videos open reads.
func videoRig(t *testing.T, most int, res story.Result, open func(string, int64) ([]byte, error)) *rig {
	t.Helper()
	r := newRig(t, nil)
	r.caps = addon.Capability{Video: most}
	st := engineStory("Chat", oneTurn{&chainEngine{version: 1}, res})
	st.Plain = ""
	st.Videos = &story.Videos{Open: open}
	st.Picture = &story.Picture{Open: func(string) ([]byte, error) { return []byte(pngA), nil }, Slow: true}
	r.restartWith(map[string]*story.Story{"chat": st})
	return r
}

// playVideos is playClips, letting each video being read finish.
func (r *rig) playVideos(d time.Duration) (ops []outboxOp, at []time.Duration) {
	r.t.Helper()
	start := r.clock.Now()
	for r.clock.Now().Sub(start) < d {
		r.clock.advance(100 * time.Millisecond)
		r.s.videos.reads.Wait()
		r.s.pictureReads.Wait()
		for _, o := range r.ops() {
			if o.Op == "post" {
				ops, at = append(ops, o), append(at, r.clock.Now().Sub(start))
			}
		}
	}
	return ops, at
}

// callTurn is a call with a still and what is said in it, then a line.
func callTurn(v story.Video) story.Result {
	v.File, v.Text = "call", "Video call: Alice"
	return story.Result{Lines: []string{"**Alice:** Hi", "Video call: Alice (as text)", "**Alice:** One", "**Alice:** Two", "**Alice:** After"},
		Pictures: map[int]string{1: "still.png"}, Videos: map[int]story.Video{1: v}, End: true}
}

// TestVideoPosted: a line's video is posted in place of its picture and
// of what is said in it, and the next line waits for it to end, or for a
// minute.
func TestVideoPosted(t *testing.T) {
	for _, length := range []time.Duration{30 * time.Second, 10 * time.Minute} {
		mp4 := madeMP4(length, 0, 1000)
		r := videoRig(t, 1<<20, callTurn(story.Video{Heard: 2}), func(name string, most int64) ([]byte, error) {
			if name != "call" || most != 1<<20 {
				t.Errorf("opened %q up to %d", name, most)
			}
			return mp4, nil
		})
		r.story("chat", bobChat, bob, true)
		ops, at := r.playVideos(2 * time.Minute)
		if got := postsOf(ops); len(got) != 4 || !slices.Equal(got[:3], []string{"**Alice:** Hi", "Video call: Alice", "**Alice:** After"}) {
			t.Fatalf("posted %q", got)
		}
		v := ops[1].Video
		if v == nil || v.MimeType != "video/mp4" || v.Data != base64.StdEncoding.EncodeToString(mp4) || ops[1].Images != nil {
			t.Fatalf("the call's post: video %t, %d pictures", v != nil, len(ops[1].Images))
		}
		if gap, want := at[2]-at[1], min(length, maxClipWait); gap < want || gap > want+time.Second {
			t.Errorf("the next line came %v after a video of %v", gap, length)
		}
		if len(r.s.videos.next) != 0 {
			t.Error("the video is still kept")
		}
	}
}

// TestVideoAlong: subtitles in the reader's language stay as lines after
// a video in another, and don't wait for it.
func TestVideoAlong(t *testing.T) {
	r := videoRig(t, 1<<20, callTurn(story.Video{Along: true}), func(string, int64) ([]byte, error) { return madeMP4(50*time.Second, 1, 0), nil })
	r.story("chat", bobChat, bob, true)
	ops, at := r.playVideos(time.Minute)
	if got := postsOf(ops); len(got) != 6 || got[1] != "Video call: Alice" || got[2] != "**Alice:** One" || ops[1].Video == nil || ops[1].Images != nil {
		t.Fatalf("posted %q", got)
	}
	if gap := at[2] - at[1]; gap >= maxClipWait/6 {
		t.Errorf("the subtitles waited %v", gap)
	}
}

// TestVideoFallback: with a bot that takes no videos, or none so large,
// or with no such video, or a file that is none, the play is as it was
// without them.
func TestVideoFallback(t *testing.T) {
	var opened atomic.Int32
	for name, c := range map[string]struct {
		most int
		b    []byte
		err  error
		log  string
	}{
		"an older bot": {0, madeMP4(time.Second, 0, 0), nil, ""},
		"too large":    {10, nil, story.ErrLargeVideo, "larger than the bot takes"},
		"missing":      {1 << 20, nil, story.ErrNoVideo, "isn't there"},
		"no MP4":       {1 << 20, []byte("words, not pictures"), nil, "isn't an MP4"},
	} {
		opened.Store(0)
		r := videoRig(t, c.most, callTurn(story.Video{Heard: 2}), func(string, int64) ([]byte, error) { opened.Add(1); return c.b, c.err })
		r.story("chat", bobChat, bob, true)
		ops, _ := r.playVideos(time.Minute)
		if got := postsOf(ops); len(got) != 6 || !slices.Equal(got[:5], callTurn(story.Video{}).Lines) || ops[1].Video != nil || len(ops[1].Images) != 1 {
			t.Errorf("%s: posted %q", name, got)
		}
		if n := opened.Load(); n != min(int32(c.most), 1) {
			t.Errorf("%s: opened %d times", name, n)
		}
		if !strings.Contains(r.logs.String(), c.log) || strings.Contains(r.logs.String(), "call") {
			t.Errorf("%s: log %s", name, r.logs)
		}
	}
}

// TestVideoSaved: a video still in the outbox isn't written to the saves:
// after a restart its line comes with its still and what is said in it.
func TestVideoSaved(t *testing.T) {
	r := videoRig(t, 1<<20, callTurn(story.Video{Heard: 2}), func(string, int64) ([]byte, error) { return madeMP4(time.Second, 0, 5000), nil })
	r.story("chat", bobChat, bob, true)
	for range 200 {
		r.clock.advance(100 * time.Millisecond)
		r.s.videos.reads.Wait()
		r.s.pictureReads.Wait()
	}
	if !slices.ContainsFunc(r.s.srv.Outbox(), func(h addon.Held) bool { return h.Op.Video != nil }) {
		t.Fatal("no video waits for the bot")
	}
	r.s.save()
	b, err := os.ReadFile(filepath.Join(r.dir, "story.json"))
	if err != nil || bytes.Contains(b, []byte(`"video"`)) || !bytes.Contains(b, []byte(`"Video call: Alice (as text)`)) {
		t.Errorf("saved %d bytes, %v", len(b), err)
	}
	r.restart(nil)
	for _, h := range r.s.srv.Outbox() {
		if strings.HasPrefix(h.Op.Text, "Video call: Alice") {
			if h.Op.Text != "Video call: Alice (as text)\n**Alice:** One\n**Alice:** Two" || len(h.Op.Images) != 1 {
				t.Errorf("after a restart %q, %d pictures", h.Op.Text, len(h.Op.Images))
			}
			return
		}
	}
	t.Error("the call's post is gone")
}

// TestVideoTurns: two chats' videos are read one at a time, and none
// while the bot leaves others unread: then the line is posted without it.
func TestVideoTurns(t *testing.T) {
	var on, most atomic.Int32
	r := videoRig(t, 1<<20, callTurn(story.Video{Heard: 2}), func(string, int64) ([]byte, error) {
		most.Store(max(most.Load(), on.Add(1)))
		defer on.Add(-1)
		return madeMP4(time.Second, 0, 0), nil
	})
	chats := []string{"c_one", "c_two", "c_three"}
	for _, c := range chats {
		r.story("chat", c, bob, true)
	}
	for range 400 { // the bot reads nothing
		r.clock.advance(100 * time.Millisecond)
		r.s.videos.reads.Wait()
		r.s.pictureReads.Wait()
	}
	with, without := 0, 0
	for _, h := range r.s.srv.Outbox() {
		switch {
		case h.Op.Video != nil:
			with++
		case h.Op.Text == "Video call: Alice (as text)":
			without++
		}
	}
	if with != videosQueued || without != len(chats)-videosQueued || most.Load() != 1 {
		t.Errorf("%d videos posted, %d calls without, %d read at once", with, without, most.Load())
	}
}

// TestVideoOutage: while one chat's network is down, the bot reads and
// sends the others' posts but lets go of none, and the other chats' videos
// still come as videos. Those it has read aren't kept, and after a restart
// each line comes with its still and what is said in it.
func TestVideoOutage(t *testing.T) {
	r := videoRig(t, 1<<20, callTurn(story.Video{Heard: 2}), func(string, int64) ([]byte, error) { return madeMP4(time.Second, 0, 5000), nil })
	chats := []string{"c_down", "c_two", "c_three", "c_four"}
	from := "0"
	for _, c := range chats {
		var ops []outboxOp
		from, ops = r.playAhead(c, from, nil)
		if n := videosOf(ops); n != 1 {
			t.Errorf("%s: %d videos, want 1", c, n)
		}
	}
	held := 0
	for _, h := range r.s.srv.Outbox() {
		if h.Op.Video != nil {
			held++
		}
	}
	if held != 1 || len(r.s.videos.without) != 1 { // the last: no other was to be read since
		t.Errorf("%d videos held, %d as without", held, len(r.s.videos.without))
	}
	r.restart(nil)
	calls := 0
	for _, h := range r.s.srv.Outbox() {
		if strings.HasPrefix(h.Op.Text, "Video call: Alice") {
			calls++
			if h.Op.Text != "Video call: Alice (as text)\n**Alice:** One\n**Alice:** Two" || len(h.Op.Images) != 1 {
				t.Errorf("after a restart %q, %d pictures", h.Op.Text, len(h.Op.Images))
			}
		}
	}
	if calls != len(chats) {
		t.Errorf("%d calls after a restart, want %d", calls, len(chats))
	}
}

// TestVideoStuck: a chat whose network is down gets a video only while
// little waits at the bot for such chats; another chat does, but not while a
// large post is on its way, which might fail too.
func TestVideoStuck(t *testing.T) {
	defer func(n int) { videosStuck = n }(videosStuck)
	videosStuck = 10_000
	down := func(n int) addon.Waiting { return addon.Waiting{Bytes: n, Down: true} }
	for _, c := range []struct {
		waits map[string]addon.Waiting
		want  int
	}{
		{map[string]addon.Waiting{bobChat: down(4000)}, 1},
		{map[string]addon.Waiting{bobChat: down(2000), "c_other": down(4000)}, 0},
		{map[string]addon.Waiting{"c_other": down(50_000_000)}, 1},
		{map[string]addon.Waiting{"c_other": {Bytes: addon.LargeWait}}, 0},
	} {
		r := videoRig(t, 1<<20, callTurn(story.Video{Heard: 2}), func(string, int64) ([]byte, error) { return madeMP4(time.Second, 0, 5000), nil })
		_, ops := r.playAhead(bobChat, "0", c.waits)
		if n := videosOf(ops); n != c.want {
			t.Errorf("waits %v: %d videos, want %d", c.waits, n, c.want)
		}
		got := strings.Join(postsOf(ops), "\n")
		if c.want == 0 && !strings.Contains(got, "Video call: Alice (as text)\n**Alice:** One\n**Alice:** Two") {
			t.Errorf("waits %v: posted %q", c.waits, got)
		}
	}
}

// TestHeldVideoSaved: a post with a video that waits for the chat's rate is
// saved without it, and once queued too.
func TestHeldVideoSaved(t *testing.T) {
	r := videoRig(t, 1<<20, story.Result{}, nil)
	s := r.s
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := s.chatLocked(bobChat)
	now := s.clock.Now()
	s.fillLocked(ch, now).Tokens = 0
	id := s.gateLocked(addon.Op{Op: "post", Chat: bobChat, Text: "Clip", Video: &addon.Video{Data: "AAAA", MimeType: "video/mp4"}})
	s.postedVideoLocked(bobChat, id, addon.Op{Text: "Clip as text"})
	b, err := json.Marshal(ch.Held)
	if err != nil || !strings.HasPrefix(id, heldPrefix) || !strings.Contains(string(b), "Clip as text") || strings.Contains(string(b), "AAAA") {
		t.Errorf("%q held as %s, %v", id, b, err)
	}
	s.fillLocked(ch, now).Tokens = float64(s.cfg.Burst)
	s.flushLocked(bobChat, ch, now.Add(time.Minute))
	out := s.srv.Outbox()
	if len(out) == 0 {
		t.Fatal("not queued")
	}
	op := out[len(out)-1].Op
	if op.Video == nil || op.Text != "Clip" {
		t.Errorf("queued %+v", op)
	}
	if s.withoutVideoLocked(&op); op.Text != "Clip as text" {
		t.Errorf("saved as %q", op.Text)
	}
}

// playAhead plays the story in chat while the bot reads ahead from from,
// an older post still waiting and with waits: the ops read, and
// where they end.
func (r *rig) playAhead(chat, from string, waits map[string]addon.Waiting) (string, []outboxOp) {
	r.t.Helper()
	r.story("chat", chat, bob, true)
	var ops []outboxOp
	for range 300 {
		var res readResult
		r.c.result("resources/read", map[string]any{"uri": addon.OutboxURI + "/0" + addon.OutboxFrom + from, "_meta": map[string]any{addon.KeyWaiting: waits}}, &res)
		var p outboxPage
		if err := json.Unmarshal([]byte(res.Contents[0].Text), &p); err != nil {
			r.t.Fatal(err)
		}
		from, ops = p.Cursor, append(ops, p.Ops...)
		r.clock.advance(100 * time.Millisecond)
		r.s.videos.reads.Wait()
		r.s.pictureReads.Wait()
	}
	return from, ops
}

func videosOf(ops []outboxOp) (n int) {
	for _, o := range ops {
		if o.Video != nil {
			n++
		}
	}
	return n
}

// TestOpenUnityVideo: a video is found in the media folder beside the
// package, or for a packed one in the package, by its name whatever its
// case, and never outside them.
func TestOpenUnityVideo(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, filepath.Join(dir, "game"), map[string][]byte{
		"chat.zip": zipBytes(t, map[string][]byte{"base.apk": zipBytes(t, map[string][]byte{
			unityAndroidData + "/x": []byte("x"), "assets/en/Day_1/hi.mp4": []byte("packed in a split"), "secret.mp4": []byte("no")}, false)}, false),
		"chat.apk":                             zipBytes(t, map[string][]byte{unityAndroidData + "/x": []byte("x"), "assets/en/Day_1/hi.mp4": []byte("packed")}, true),
		"media/en/day_2/Garden.mp4":            []byte("a garden"),
		"media/en/empty.mp4":                   nil,
		"assets/en/Day_1/hi.mp4":               []byte("unpacked"),
		"assets/bin/Data/x":                    []byte("x"),
		"plain_Data/x":                         []byte("x"),
		"plain_Data/StreamingAssets/en/hi.mp4": []byte("streamed"),
	})
	writeTree(t, dir, map[string][]byte{"outside.mp4": []byte("outside")})
	game := filepath.Join(dir, "game")
	if err := os.Symlink(filepath.Join(dir, "outside.mp4"), filepath.Join(game, "media", "link.mp4")); err != nil {
		t.Fatal(err)
	}
	split, one := filepath.Join(game, "chat.zip")+"!base.apk!"+unityAndroidData, filepath.Join(game, "chat.apk")+"!"+unityAndroidData
	folder, plain := filepath.Join(game, "assets", "bin", "Data"), filepath.Join(game, "plain_Data")
	for _, c := range []struct{ data, name, want string }{
		{split, "app/en/Day_1/hi.mp4", "packed in a split"},
		{one, "app/en/Day_1/hi.mp4", "packed"},
		{folder, "app/en/Day_1/hi.mp4", "unpacked"},
		{plain, "app/en/hi.mp4", "streamed"},
		{split, "media/en/day_2/Garden.mp4", "a garden"},
		{one, "media/en/Day_2/garden.MP4", "a garden"},
		{folder, "media/en/Day_2/garden.mp4", "a garden"},
		{plain, "media/en/Day_2/garden.mp4", "a garden"},
		{split, "media/en/Day_1/hi.mp4", ""},
		{split, "app/en/Day_2/Garden.mp4", ""},
		{split, "app/../secret.mp4", ""},
		{split, "media/../chat.zip", ""},
		{split, "media/en/../../chat.zip", ""},
		{split, "media//chat.zip", ""},
		{split, "media/", ""},
		{split, "media/en", ""},
		{split, "media/en/empty.mp4", ""},
		{split, "media/link.mp4", ""},
		{filepath.Join(dir, "none.zip") + "!" + unityAndroidData, "media/a.mp4", ""},
	} {
		b, err := nodesVideos(variant{unity: c.data}).Open(c.name, 100)
		if string(b) != c.want || (err == nil) != (c.want != "") {
			t.Errorf("%s of %s: %q, %v", c.name, filepath.Base(c.data), b, err)
		}
	}
	if _, err := nodesVideos(variant{unity: split}).Open("media/en/day_2/Garden.mp4", 7); err != story.ErrLargeVideo {
		t.Errorf("a video over the most: %v", err)
	}
	for _, c := range []struct {
		f    nodechat.File
		want string
	}{
		{nodechat.File{Video: "en/garden"}, "media/en/garden.mp4"},
		{nodechat.File{Video: "en/garden.mov"}, "media/en/garden.mov"},
		{nodechat.File{Video: "en/a.long name"}, "media/en/a.long name.mp4"},
		{nodechat.File{Video: "hi", Packed: true}, "app/hi.mp4"},
	} {
		if got := nodesVideoName(c.f); got != c.want {
			t.Errorf("%q is named %q", c.f.Video, got)
		}
	}
}
