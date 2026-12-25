package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/fsb"
	"github.com/robdevops/storyengine/internal/fsb/fsbtest"
	"github.com/robdevops/storyengine/story"
)

// Frame headers of generated MP3s: MPEG-1 Layer III at 32 kbit/s and
// 44.1 kHz, 104 bytes a frame (105 padded), 1152 samples; and MPEG-2
// Layer III at 64 kbit/s and 22.05 kHz, 208 bytes, 576 samples.
var (
	mpeg1Frame = []byte{0xff, 0xfb, 0x10, 0x00}
	mpeg1Pad   = []byte{0xff, 0xfb, 0x12, 0x00}
	mpeg2Frame = []byte{0xff, 0xf3, 0x80, 0x00}
)

// frames is n frames of header h, each length bytes, their data zero.
func frames(h []byte, length, n int) []byte {
	f := make([]byte, length)
	copy(f, h)
	return bytes.Repeat(f, n)
}

// id3 is an ID3v2.4 tag holding size bytes of zeros, with a footer if
// footer.
func id3(size int, footer bool) []byte {
	flags := byte(0)
	if footer {
		flags = 0x10
	}
	h := []byte{'I', 'D', '3', 4, 0, flags, byte(size >> 21 & 0x7f), byte(size >> 14 & 0x7f), byte(size >> 7 & 0x7f), byte(size & 0x7f)}
	out := append(h, make([]byte, size)...)
	if footer {
		out = append(out, '3', 'D', 'I', 4, 0, flags, h[6], h[7], h[8], h[9])
	}
	return out
}

// mp3Of is a generated MP3 that plays about d: an ID3v2 tag, then
// MPEG-1 frames; and exactly how long it plays.
func mp3Of(d time.Duration) ([]byte, time.Duration) {
	n := int(d.Seconds() * 44100 / 1152)
	return append(id3(300, false), frames(mpeg1Frame, 104, n)...), secs(float64(n) * 1152 / 44100)
}

// secs is s seconds, to the millisecond, as mp3Duration rounds.
func secs(s float64) time.Duration {
	return time.Duration(s * float64(time.Second)).Round(time.Millisecond)
}

// TestMP3Duration: a frame scan sums Layer III frames, MPEG-1 and
// MPEG-2, padded or not, after any ID3v2 tags, with or without a
// footer, skipping bytes that are no frame.
func TestMP3Duration(t *testing.T) {
	cbr := frames(mpeg1Frame, 104, 100)
	padded := slices.Concat(frames(mpeg1Frame, 104, 10), frames(mpeg1Pad, 105, 10))
	junk := slices.Concat([]byte("junk"), frames(mpeg1Frame, 104, 10), []byte{0xff, 0x00, 0xff}, frames(mpeg1Frame, 104, 10), []byte("TAG trailing"))
	for name, c := range map[string]struct {
		b    []byte
		want time.Duration
	}{
		"cbr":            {cbr, secs(100 * 1152.0 / 44100)},
		"id3":            {append(id3(1000, false), cbr...), secs(100 * 1152.0 / 44100)},
		"id3 footer":     {append(id3(77, true), cbr...), secs(100 * 1152.0 / 44100)},
		"two id3":        {slices.Concat(id3(5, false), id3(9, false), cbr), secs(100 * 1152.0 / 44100)},
		"mpeg2":          {frames(mpeg2Frame, 208, 50), secs(50 * 576.0 / 22050)},
		"padding":        {padded, secs(20 * 1152.0 / 44100)},
		"junk between":   {junk, secs(20 * 1152.0 / 44100)},
		"empty":          {nil, 0},
		"tag only":       {id3(20, false), 0},
		"tag too long":   {id3(20, false)[:15], 0},
		"layer ii":       {frames([]byte{0xff, 0xfd, 0x10, 0x00}, 104, 10), 0},
		"bad rate":       {frames([]byte{0xff, 0xfb, 0x1c, 0x00}, 104, 10), 0},
		"free bitrate":   {frames([]byte{0xff, 0xfb, 0x00, 0x00}, 104, 10), 0},
		"bad bitrate":    {frames([]byte{0xff, 0xfb, 0xf0, 0x00}, 104, 10), 0},
		"reserved mpeg":  {frames([]byte{0xff, 0xeb, 0x10, 0x00}, 104, 10), 0},
		"truncated last": {frames(mpeg1Frame, 104, 10)[:104*9+50], secs(10 * 1152.0 / 44100)},
	} {
		if got := mp3Duration(c.b); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
	if b, want := mp3Of(10 * time.Second); mp3Duration(b) != want || want < 9900*time.Millisecond {
		t.Errorf("mp3Of: %v, want %v", mp3Duration(b), want)
	}
}

// TestIsMP3: an MP3 starts with an ID3v2 tag or a Layer III frame
// header; other MPEG layers, and ADTS AAC, are no MP3s.
func TestIsMP3(t *testing.T) {
	for b, want := range map[string]bool{
		"ID3\x04":          true,
		"\xff\xfb\x10\x00": true,
		"\xff\xf3\x80\x00": true,  // MPEG-2 Layer III
		"\xff\xe0":         false, // a sync, too short for a header
		"\xff\xe2\x10\x00": true,  // MPEG-2.5 Layer III
		"\xff\xe0\x10\x00": false, // a reserved layer
		"\xff\xf1\x50\x80": false, // ADTS AAC
		"\xff\xfd\x10\x00": false, // MPEG-1 Layer II
		"\xff\xff\x10\x00": false, // MPEG-1 Layer I
		"\xff\xd8\xff":     false, // a JPEG
		"RIFF....WAVE":     false,
		"OggS":             false,
		"\xff":             false,
		"":                 false,
	} {
		if isMP3([]byte(b)) != want {
			t.Errorf("%q: %v", b, !want)
		}
	}
}

// clipRig is a rig playing story id, src, with its clips read by open
// and its pictures pngA.
func clipRig(t *testing.T, id, src string, open func(string) ([]byte, error)) *rig {
	t.Helper()
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), id, src)
	r.restart(nil)
	r.s.mu.Lock()
	st := r.s.stories[id]
	st.Sound = &story.Sound{Open: open}
	st.Picture = &story.Picture{Open: func(string) ([]byte, error) { return []byte(pngA), nil }}
	r.s.mu.Unlock()
	return r
}

// playClips moves the rig's clock on by d, a tenth of a second at a time,
// letting each clip being read finish: the ops posted meanwhile, and
// when each came, from the start.
func (r *rig) playClips(d time.Duration) (ops []outboxOp, at []time.Duration) {
	r.t.Helper()
	start := r.clock.Now()
	for r.clock.Now().Sub(start) < d {
		r.clock.advance(100 * time.Millisecond)
		r.s.clips.reads.Wait()
		for _, o := range r.ops() {
			ops = append(ops, o)
			at = append(at, r.clock.Now().Sub(start))
		}
	}
	return ops, at
}

// opWith is the first post among ops whose text is text, and whether
// there is one.
func opWith(ops []outboxOp, text string) (outboxOp, bool) {
	i := slices.IndexFunc(ops, func(o outboxOp) bool { return o.Op == "post" && o.Text == text })
	if i < 0 {
		return outboxOp{}, false
	}
	return ops[i], true
}

const clipStory = `:: StorySpeakers
: Alice

:: Start
Hello.
<<audio a.mp3>>Listen.
<<audio a.mp3>>
After.
`

// TestAudioOp: a line's clip is posted with it as the post's audio,
// base64, "audio/mpeg", in the speaker's name; a clip alone is posted
// with no text. Each clip is read once.
func TestAudioOp(t *testing.T) {
	clipBytes, _ := mp3Of(2 * time.Second)
	reads := 0
	r := clipRig(t, "clips", clipStory, func(name string) ([]byte, error) {
		reads++
		if name != "a.mp3" {
			return nil, errors.New("no such clip")
		}
		return clipBytes, nil
	})
	r.story("clips", aliceDM, alice, false)
	ops, _ := r.playClips(time.Minute)
	op, ok := opWith(ops, "**Alice:** Listen.")
	if !ok || op.Audio == nil || op.Audio.MimeType != "audio/mpeg" {
		t.Fatalf("no audio post: %+v", ops)
	}
	if b, err := base64.StdEncoding.DecodeString(op.Audio.Data); err != nil || !bytes.Equal(b, clipBytes) {
		t.Errorf("audio data: %v, %d bytes", err, len(b))
	}
	alone := slices.IndexFunc(ops, func(o outboxOp) bool { return o.Op == "post" && o.Text == "" && o.Audio != nil })
	if alone < 0 {
		t.Errorf("a clip alone isn't posted: %+v", ops)
	}
	if hello, ok := opWith(ops, "**Alice:** Hello."); !ok || hello.Audio != nil {
		t.Errorf("a line with no clip: %+v", hello)
	}
	if _, ok := opWith(ops, "**Alice:** After."); !ok {
		t.Errorf("the story didn't go on: %+v", ops)
	}
	if reads != 1 {
		t.Errorf("read %d times", reads)
	}
}

// TestAudioRefused: a clip over 2 MB, one that no MP3 or Ogg, or one that
// can't be read is left out: its caption is posted alone, and the log
// says why; a clip alone posts nothing.
func TestAudioRefused(t *testing.T) {
	big, _ := mp3Of(time.Second)
	big = append(big, make([]byte, maxClip)...)
	for name, c := range map[string]struct {
		b   []byte
		err error
		log string
	}{
		"over 2 MB": {b: big, log: "over 2 MB"},
		"not mp3":   {b: []byte("RIFF\x00\x00\x00\x00WAVEfmt "), log: "no MP3 or Ogg"},
		"adts aac":  {b: frames([]byte{0xff, 0xf1, 0x50, 0x80}, 200, 20), log: "no MP3 or Ogg"},
		"tag only":  {b: id3(100, false), log: "no MP3 or Ogg"},
		"unread":    {err: errors.New("broken"), log: "can't be read"},
	} {
		t.Run(name, func(t *testing.T) {
			r := clipRig(t, "clips", clipStory, func(string) ([]byte, error) { return c.b, c.err })
			r.story("clips", aliceDM, alice, false)
			ops, _ := r.playClips(time.Minute)
			op, ok := opWith(ops, "**Alice:** Listen.")
			if !ok || op.Audio != nil {
				t.Fatalf("the caption isn't posted alone: %+v", ops)
			}
			if slices.ContainsFunc(ops, func(o outboxOp) bool { return o.Audio != nil || o.Op == "post" && o.Text == "" && o.Images == nil }) {
				t.Errorf("an empty post: %+v", ops)
			}
			if _, ok := opWith(ops, "**Alice:** After."); !ok {
				t.Errorf("the story didn't go on: %+v", ops)
			}
			if !strings.Contains(r.logs.String(), c.log) {
				t.Errorf("log:\n%s", r.logs.String())
			}
		})
	}
}

// TestAudioBeforeChoices: a clip on the last line before a menu is
// posted on its own, then the menu, which carries no clip and no text
// of the line's.
func TestAudioBeforeChoices(t *testing.T) {
	clipBytes, _ := mp3Of(2 * time.Second)
	r := clipRig(t, "clips", ":: StorySpeakers\n: Alice\n\n:: Start\nHello.\n<<audio a.mp3>>Listen.\n[[Left|End]]\n[[Right|End]]\n\n:: End\nBye.\n",
		func(string) ([]byte, error) { return clipBytes, nil })
	r.story("clips", aliceDM, alice, false)
	ops, _ := r.playClips(time.Minute)
	var posts []outboxOp
	for _, o := range ops {
		if o.Op == "post" {
			posts = append(posts, o)
		}
	}
	if len(posts) != 3 || posts[1].Text != "**Alice:** Listen." || posts[1].Audio == nil ||
		posts[2].Audio != nil || posts[2].Text != "a. _Left_\nb. _Right_" {
		t.Fatalf("posts %+v", posts)
	}
	// The same without the clip: the line is the menu's question.
	r = clipRig(t, "plain", ":: StorySpeakers\n: Alice\n\n:: Start\nHello.\nListen.\n[[Left|End]]\n[[Right|End]]\n\n:: End\nBye.\n",
		func(string) ([]byte, error) { return clipBytes, nil })
	r.story("plain", aliceDM, alice, false)
	ops, _ = r.playClips(time.Minute)
	if q, ok := opWith(ops, "**Alice:** Listen.\n\na. _Left_\nb. _Right_"); !ok || q.Audio != nil {
		t.Fatalf("without a clip %+v", ops)
	}
}

// TestAudioNotStaged: a clip on the line before the reader's own, which
// a reply keyboard stages, is posted on its own; the staged line goes
// on the keyboard after it. A line with no clip is staged with it, as
// before.
func TestAudioNotStaged(t *testing.T) {
	clipBytes, _ := mp3Of(2 * time.Second)
	src := ":: StorySettings\nplayer speaker: bob\n\n:: StorySpeakers\nalice: Alice\n\n:: Start\n<alice><<audio a.mp3>>Listen.</alice>\n<bob>Lovely.</bob>\n<alice>Glad you like it.</alice>\n"
	for _, clip := range []bool{true, false} {
		s := src
		if !clip {
			s = strings.Replace(s, "<<audio a.mp3>>", "", 1)
		}
		r := clipRig(t, "staged", s, func(string) ([]byte, error) { return clipBytes, nil })
		ctx := from(aliceDM, alice, r.clock.Now())
		ctx.Network, ctx.Buttons, ctx.Keyboard = "telegram", true, true
		r.c.tool(storyTool, map[string]string{"args": "staged"}, ctx)
		ops, _ := r.playClips(time.Minute)
		var posts []outboxOp
		for _, o := range ops {
			if o.Op == "post" {
				posts = append(posts, o)
			}
		}
		switch {
		case clip && (len(posts) != 2 || posts[0].Text != "**Alice:** Listen." || posts[0].Audio == nil || posts[0].Keyboard != nil ||
			posts[1].Audio != nil || !slices.Equal(posts[1].Keyboard, []string{"Lovely."})):
			t.Fatalf("with a clip %+v", posts)
		case !clip && (len(posts) != 1 || posts[0].Text != "**Alice:** Listen." || !slices.Equal(posts[0].Keyboard, []string{"Lovely."})):
			t.Fatalf("without a clip %+v", posts)
		}
	}
}

// TestAudioPause: the line after a clip waits at least as long as the
// clip plays, by its frames, at most a minute; a clip shorter than the
// reading time changes nothing. In fast mode, at most fastDelay.
func TestAudioPause(t *testing.T) {
	for _, d := range []time.Duration{10 * time.Second, 90 * time.Second, 100 * time.Millisecond} {
		clipBytes, length := mp3Of(d)
		r := clipRig(t, "clips", ":: Start\nHello.\n<<audio a.mp3>>Listen.\nAfter.\n", func(string) ([]byte, error) { return clipBytes, nil })
		r.story("clips", aliceDM, alice, false)
		ops, at := r.playClips(3 * time.Minute)
		i := slices.IndexFunc(ops, func(o outboxOp) bool { return o.Text == "Listen." })
		j := slices.IndexFunc(ops, func(o outboxOp) bool { return o.Text == "After." })
		if i < 0 || j < 0 {
			t.Fatalf("%v: posts %+v", d, ops)
		}
		r.s.mu.Lock()
		line := audioMark + "a.mp3" + audioMark + "Listen."
		wait, _ := r.s.linePause("clips", false, line, "After.")
		plain, _ := r.s.linePause("clips", false, "Listen.", "After.")
		fast, _ := r.s.linePause("clips", true, line, "After.")
		r.s.mu.Unlock()
		want := max(plain, min(length, maxClipWait))
		if wait != want {
			t.Errorf("%v: wait %v, want %v (clip %v, reading %v)", d, wait, want, length, plain)
		}
		if gap := at[j] - at[i]; gap < want || gap > want+200*time.Millisecond {
			t.Errorf("%v: posted %v apart, want %v", d, gap, want)
		}
		if d > time.Second && fast != fastDelay {
			t.Errorf("%v: fast %v", d, fast)
		}
	}
	if d, _ := mp3Of(90 * time.Second); mp3Duration(d) <= maxClipWait {
		t.Fatal("the long clip isn't over the cap")
	}
}

// TestAudioPauseAcrossPassages: a clip on a passage's last line, which
// flows straight on, holds back the next passage's first line for as
// long as it plays. Its pause is taken as it is posted (ClipUntil), so
// it holds even if the clip cache drops the clip, or the server
// restarts, before that line is timed.
func TestAudioPauseAcrossPassages(t *testing.T) {
	clipBytes, length := mp3Of(20 * time.Second)
	line := audioMark + "a.mp3" + audioMark + "Listen."
	for _, how := range []string{"evicted", "restarted"} {
		t.Run(how, func(t *testing.T) {
			r := clipRig(t, "clips", ":: Start\nHello.\n<<audio a.mp3>>Listen.\n[[On]]\n\n:: On\nAfter.\n", func(string) ([]byte, error) { return clipBytes, nil })
			r.story("clips", aliceDM, alice, false)
			var posted time.Time // when the clip's line is posted
			for range 600 {
				if !posted.IsZero() {
					break
				}
				from := r.clock.Now()
				ops, at := r.playClips(100 * time.Millisecond)
				if i := slices.IndexFunc(ops, func(o outboxOp) bool { return o.Audio != nil }); i >= 0 {
					posted = from.Add(at[i])
				}
			}
			if posted.IsZero() {
				t.Fatal("the clip's line isn't posted")
			}
			r.s.mu.Lock()
			p := r.s.chats[aliceDM].Play
			ok := p != nil && p.ClipUntil.Equal(posted.Add(length))
			r.s.mu.Unlock()
			if !ok {
				t.Fatalf("the clip's pause isn't kept: %+v, want until %v", p, posted.Add(length))
			}
			if how == "evicted" {
				r.s.mu.Lock()
				for i := range clipsKept {
					r.s.keepClipLocked(fmt.Sprint("other\x00", i), clip{})
				}
				r.s.mu.Unlock()
			} else {
				r.restart(nil)
			}
			// The next passage's first line, timed again with the clip no
			// longer cached, waits all the same.
			r.s.mu.Lock()
			p = r.s.chats[aliceDM].Play
			now := r.clock.Now()
			if pause := r.s.clipPauseLocked("clips", false, line); pause != 0 {
				t.Errorf("the clip is still cached: %v", pause)
			}
			r.s.dueFirst(p, false, now, line)
			if want := posted.Add(length); p.Due.Before(want) {
				t.Errorf("due %v after the clip, want %v", p.Due.Sub(posted), length)
			}
			r.s.mu.Unlock()
			from := r.clock.Now()
			ops, at := r.playClips(time.Minute)
			j := slices.IndexFunc(ops, func(o outboxOp) bool { return o.Op == "post" && strings.Contains(o.Text, "After.") })
			if j < 0 {
				t.Fatalf("posts %+v", ops)
			}
			if gap := from.Add(at[j]).Sub(posted); gap < length {
				t.Errorf("the next passage came %v after a clip of %v", gap, length)
			}
		})
	}
}

// TestAudioPauseBeforeEnd: the ending waits for the last line's clip.
func TestAudioPauseBeforeEnd(t *testing.T) {
	clipBytes, length := mp3Of(20 * time.Second)
	r := clipRig(t, "clips", ":: Start\nHello.\n<<audio a.mp3>>Listen.\n", func(string) ([]byte, error) { return clipBytes, nil })
	r.story("clips", aliceDM, alice, false)
	ops, at := r.playClips(2 * time.Minute)
	i := slices.IndexFunc(ops, func(o outboxOp) bool { return o.Text == "Listen." })
	end := slices.IndexFunc(ops, func(o outboxOp) bool { return o.Op == "post" && strings.Contains(o.Text, "The End") })
	if i < 0 || end < 0 {
		t.Fatalf("posts %+v", ops)
	}
	if gap := at[end] - at[i]; gap < length {
		t.Errorf("the ending came %v after a clip of %v", gap, length)
	}
}

// TestAudioOutsideLock: a clip is read without the server's lock: while
// one chat's clip is being read, another chat's story goes on, and the
// line waits for it. One not read within picturePatience is left out,
// its caption posted alone, which is logged once.
func TestAudioOutsideLock(t *testing.T) {
	clipBytes, _ := mp3Of(time.Second)
	opened, release := make(chan string, 4), make(chan struct{})
	r := clipRig(t, "clips", ":: Start\nHello.\n<<audio a.mp3>>Listen.\nAfter.\n", func(name string) ([]byte, error) {
		opened <- name
		<-release
		return clipBytes, nil
	})
	defer func() {
		close(release)
		r.s.clips.reads.Wait()
	}()
	r.story("clips", aliceDM, alice, false)
	got := false
	for range 100 {
		r.clock.advance(100 * time.Millisecond)
		select {
		case <-opened:
			got = true
		default:
		}
		if got {
			break
		}
	}
	if !got {
		t.Fatal("the clip isn't read ahead of its line")
	}
	locked := false
	for range 100 {
		if r.s.mu.TryLock() {
			r.s.mu.Unlock()
			locked = true
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !locked {
		t.Fatal("the lock is held while a clip is read")
	}
	r.story("test", bobChat, bob, false)
	r.clock.advance(5 * time.Second)
	ops := r.ops()
	if !slices.ContainsFunc(ops, func(o outboxOp) bool { return o.Chat == bobChat && o.Text == "Line one." }) {
		t.Fatalf("the other chat's story waited for the clip: %+v", ops)
	}
	if len(posted(ops, "Hello.")) != 1 || len(posted(ops, "Listen.")) != 0 {
		t.Fatalf("the clip's line didn't wait for it: %+v", ops)
	}
	r.clock.advance(picturePatience + time.Minute)
	ops = r.ops()
	if got := posted(ops, "Listen."); len(got) != 1 || got[0].Audio != nil {
		t.Fatalf("the line waited past its patience: %+v", ops)
	}
	if len(posted(ops, "After.")) != 1 {
		t.Errorf("the story didn't go on: %+v", ops)
	}
	if n := strings.Count(r.logs.String(), "took too long to read"); n != 1 {
		t.Errorf("logged %d times:\n%s", n, r.logs.String())
	}
}

// TestClipCache: at most clipsKept clips are kept, the least recently
// used let go first.
func TestClipCache(t *testing.T) {
	s := &server{}
	a := addon.Audio{Data: "AA==", MimeType: "audio/mpeg"}
	for i := range clipsKept + 2 {
		s.keepClipLocked(string(rune('a'+i)), clip{audio: &a, length: time.Second})
		if i == 1 {
			s.clipLocked("", "") // nothing kept by that name
		}
	}
	if len(s.clips.kept) != clipsKept || len(s.clips.order) != clipsKept {
		t.Fatalf("kept %d, order %d", len(s.clips.kept), len(s.clips.order))
	}
	if _, ok := s.clips.kept["a"]; ok {
		t.Error("the oldest is kept")
	}
	// A use moves a clip to the end.
	s.clips.kept["\x00x"] = clip{audio: &a}
	s.clips.order = append(s.clips.order[1:], "\x00x")
	if _, ok := s.clipLocked("", "x"); !ok || s.clips.order[len(s.clips.order)-1] != "\x00x" {
		t.Errorf("order %q", s.clips.order)
	}
	s.keepClipLocked("\x00bad", clip{})
	if _, ok := s.clipLocked("", "bad"); ok {
		t.Error("a clip that can't be posted is posted")
	}
}

// TestOggClip: an Ogg clip is posted as one, its line saying what it
// says when it is played, to a bot that takes them, and the line after it
// waits for it unless read along with it; to another bot the line is as
// it was without a clip.
func TestOggClip(t *testing.T) {
	const samples = 20 * 44100
	ogg, err := fsb.Ogg(fsbtest.Clip(fsbtest.Setup, samples, fsbtest.Packets(samples/1024+2, 50)...))
	if err != nil {
		t.Fatal(err)
	}
	const length = 20 * time.Second
	for _, c := range []struct{ takes, along bool }{{false, false}, {true, false}, {true, true}} {
		r := newRig(t, nil)
		r.caps = addon.Capability{Ogg: c.takes}
		st := engineStory("Chat", oneTurn{&chainEngine{version: 1}, story.Result{Lines: []string{"**Alice:** Hi", "**Alice:** (a clip, not played)", "**Alice:** After"},
			Audio: map[int]string{1: "hum"}, Clips: map[int]story.Clip{1: {Text: "**Alice:** (a clip)", Along: c.along}}, End: true}})
		st.Plain = ""
		st.Sound = &story.Sound{Open: func(string) ([]byte, error) { return ogg, nil }}
		r.restartWith(map[string]*story.Story{"chat": st})
		r.story("chat", bobChat, bob, true)
		all, when := r.playClips(2 * time.Minute)
		var ops []outboxOp
		var at []time.Duration
		for i, o := range all {
			if o.Op == "post" {
				ops, at = append(ops, o), append(at, when[i])
			}
		}
		text := "**Alice:** (a clip, not played)"
		if c.takes {
			text = "**Alice:** (a clip)"
		}
		if got := postsOf(ops); len(got) < 3 || !slices.Equal(got[:3], []string{"**Alice:** Hi", text, "**Alice:** After"}) {
			t.Fatalf("%+v: posted %q", c, got)
		}
		a := ops[1].Audio
		if c.takes != (a != nil) || a != nil && (a.MimeType != "audio/ogg" || a.Data != base64.StdEncoding.EncodeToString(ogg)) {
			t.Errorf("%+v: its audio: %t", c, a != nil)
		}
		if gap := at[2] - at[1]; gap >= length != (c.takes && !c.along) {
			t.Errorf("%+v: the next line came %v after it", c, gap)
		}
		if strings.Contains(r.logs.String(), "doesn't take") == c.takes {
			t.Errorf("%+v: log %s", c, r.logs)
		}
	}
}

// TestAudioMark: a line's clip is kept beside its picture, pace, beat
// and player mark, read back by lineAudio, and kept out of the text
// lineParts gives; a line with a clip is no system line.
func TestAudioMark(t *testing.T) {
	r := story.Result{
		Lines:    []string{"Listen.", "", "Look.", "[Alice is dozing]", "Plain."},
		Audio:    map[int]string{0: "a.mp3", 1: "b.mp3", 3: "c.mp3"},
		Clips:    map[int]story.Clip{0: {Text: "Heard \x16 \x00 it.", Along: true}},
		Pictures: map[int]string{0: "a.png"},
		Player:   map[int]bool{0: true},
		Pace:     []float64{2, 1, 1, 1, 1},
		Beats:    []time.Duration{time.Second, 0, 0, 0, 0},
	}
	lines := playLines(r)
	for i, want := range []struct{ text, pic, clip string }{
		{playerMark + "Listen.", "a.png", "a.mp3"},
		{"", "", "b.mp3"},
		{"Look.", "", ""},
		{"[Alice is dozing]", "", "c.mp3"},
		{"Plain.", "", ""},
	} {
		text, _, pic := lineParts(lines[i])
		if text != want.text || pic != want.pic || lineAudio(lines[i]) != want.clip {
			t.Errorf("line %d: %q, %q, %q; want %+v", i, text, pic, lineAudio(lines[i]), want)
		}
	}
	if lineClip(lines[0]) != r.Clips[0] || lineClip(lines[1]) != (story.Clip{}) || lineClip(lines[2]) != (story.Clip{}) {
		t.Errorf("clips: %+v, %+v", lineClip(lines[0]), lineClip(lines[1]))
	}
	if _, pace, _ := lineParts(lines[0]); pace != 2 || !playerLine(lines[0]) {
		t.Errorf("pace %v, player %v", pace, playerLine(lines[0]))
	}
	if systemLine(lines[3]) || !systemLine("[Alice is dozing]") {
		t.Error("a bracketed line with a clip is a system line")
	}
	if got := playLines(story.Result{Lines: []string{"Hi."}}); !slices.Equal(got, []string{"Hi."}) {
		t.Errorf("no marks %q", got)
	}
}
