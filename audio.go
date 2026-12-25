package main

import (
	"bytes"
	"encoding/base64"
	"slices"
	"sync"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/fsb"
)

// A story's sound clips (story.Sound, its <<audio>> lines) are posted as
// the bot's voice messages. They are read outside s.mu, one at a time,
// ahead of their lines, as slow pictures are (picture.go): as a tick
// reaches a line, the clips of the next pictureAhead lines are read, and
// kept in a small cache. A tick whose line's clip is still being read
// looks again each pictureRetry, up to picturePatience, then posts the
// line's caption alone. A clip is posted only if it is an MP3 or Ogg
// Vorbis file of at most maxClip; else its caption is posted alone, and
// the log says why. An Ogg one is posted only by a bot that takes it.
const (
	maxClip     = 2 << 20 // the bot's cap
	clipsKept   = 8
	maxClipWait = time.Minute // the longest a clip or video holds back the next line
)

// clipCache is the clips read, by story and file, least recently used
// first, those being read, and when each chat's tick started waiting for
// one. turn lets one be read at a time, and reads counts those under way.
// Its zero value is ready to use; s.mu guards it.
type clipCache struct {
	kept  map[string]clip
	order []string
	loads map[string]bool
	waits map[string]mapWait
	turn  chan struct{}
	reads sync.WaitGroup
}

// clip is a clip as posted, and how long it plays; Audio is nil if it
// can't be posted.
type clip struct {
	audio  *addon.Audio
	length time.Duration
}

// oggType is an Ogg clip's MIME type.
const oggType = "audio/ogg"

// clipTaken is whether c can be posted by the bot as it is now: there is
// a clip, and the bot takes its format.
func (s *server) clipTaken(c clip) bool {
	return c.audio != nil && (c.audio.MimeType != oggType || s.srv != nil && s.srv.Ogg())
}

// soundLocked is story id's clip reader, or nil. s.mu is held.
func (s *server) soundLocked(id string) func(string) ([]byte, error) {
	if st := s.stories[id]; st != nil && st.Sound != nil {
		return st.Sound.Open
	}
	return nil
}

// readClipsAheadLocked starts reading the clips of p's next pictureAhead
// lines. s.mu is held.
func (s *server) readClipsAheadLocked(p *play) {
	if s.soundLocked(p.Story) == nil {
		return
	}
	for _, line := range p.Lines[:min(len(p.Lines), pictureAhead)] {
		if name := lineAudio(line); name != "" {
			s.loadClipLocked(p.Story, name)
		}
	}
}

// clipWaitLocked reports whether chat's tick waits for clip name, which
// p's next line plays and which is being read: up to picturePatience.
// s.mu is held.
func (s *server) clipWaitLocked(chat string, p *play, name string, now time.Time) bool {
	c := &s.clips
	if name == "" {
		return false
	}
	if s.soundLocked(p.Story) == nil {
		s.log.Printf("story %s: no clip reader: its line is posted without the clip", p.Story)
		return false
	}
	key := p.Story + "\x00" + name
	if _, ok := c.kept[key]; ok {
		delete(c.waits, chat)
		return false
	}
	if c.waits == nil {
		c.waits = map[string]mapWait{}
	}
	w, waiting := c.waits[chat]
	if !waiting || w.run != p.Run || w.key != key {
		w = mapWait{run: p.Run, key: key, since: now}
		c.waits[chat] = w
	}
	if now.Sub(w.since) < picturePatience {
		s.loadClipLocked(p.Story, name) // after a restart, none is under way
		return true
	}
	delete(c.waits, chat)
	s.log.Printf("story %s: a clip isn't read yet, or took too long to read: its line is posted without it", p.Story)
	return false
}

// loadClipLocked starts reading story id's clip file outside s.mu,
// unless it is kept or being read. s.mu is held.
func (s *server) loadClipLocked(id, name string) {
	c := &s.clips
	key := id + "\x00" + name
	open := s.soundLocked(id)
	if _, ok := c.kept[key]; ok || c.loads[key] || open == nil {
		return
	}
	if c.loads == nil {
		c.loads = map[string]bool{}
	}
	if c.turn == nil {
		c.turn = make(chan struct{}, 1)
	}
	c.loads[key] = true
	turn := c.turn
	c.reads.Add(1)
	go func() {
		defer c.reads.Done()
		turn <- struct{}{}
		b, err := open(name)
		<-turn
		got := s.clipOf(id, b, err)
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(c.loads, key)
		s.keepClipLocked(key, got)
	}()
}

// clipOf is story id's clip as posted, from b and err as Open gave
// them. Its audio is nil when the read failed, or b is over maxClip or is
// neither an MP3 nor Ogg Vorbis; the log then says why.
func (s *server) clipOf(id string, b []byte, err error) clip {
	switch {
	case err != nil:
		s.log.Printf("story %s: a clip can't be read (%s): its line is posted without it", id, errKind(err))
	case len(b) > maxClip:
		s.log.Printf("story %s: a clip is over %d MB: its line is posted without it", id, maxClip>>20)
	case fsb.IsOgg(b) && fsb.Duration(b) > 0:
		if s.srv == nil || !s.srv.Ogg() {
			s.log.Printf("story %s: a clip is Ogg audio, which this signalbot doesn't take: its line is posted without it", id)
		}
		return clip{
			audio:  &addon.Audio{Data: base64.StdEncoding.EncodeToString(b), MimeType: oggType},
			length: fsb.Duration(b),
		}
	case !isMP3(b) || mp3Duration(b) == 0:
		s.log.Printf("story %s: a clip is no MP3 or Ogg Vorbis file: its line is posted without it", id)
	default:
		return clip{
			audio:  &addon.Audio{Data: base64.StdEncoding.EncodeToString(b), MimeType: "audio/mpeg"},
			length: mp3Duration(b),
		}
	}
	return clip{}
}

// keepClipLocked keeps c, by key, in the bounded cache of clips. s.mu is
// held.
func (s *server) keepClipLocked(key string, c clip) {
	cc := &s.clips
	if cc.kept == nil {
		cc.kept = map[string]clip{}
	}
	cc.order = slices.DeleteFunc(cc.order, func(k string) bool { return k == key })
	cc.kept[key] = c
	cc.order = append(cc.order, key)
	for len(cc.order) > clipsKept {
		delete(cc.kept, cc.order[0])
		cc.order = cc.order[1:]
	}
}

// clipLocked is story id's clip name, as a post's audio, from the cache
// only (it is read ahead, loadClipLocked); false if it isn't read, or
// can't be posted. s.mu is held.
func (s *server) clipLocked(id, name string) (addon.Audio, bool) {
	cc := &s.clips
	key := id + "\x00" + name
	c, ok := cc.kept[key]
	if !ok {
		return addon.Audio{}, false
	}
	cc.order = slices.DeleteFunc(cc.order, func(k string) bool { return k == key })
	cc.order = append(cc.order, key)
	if !s.clipTaken(c) {
		return addon.Audio{}, false
	}
	return *c.audio, true
}

// clipPauseLocked is the least wait after line, in story id, for its
// clip or video to play: its length, at most maxClipWait, by STORY_SPEED,
// in fast mode at most fastDelay, as a beat is; 0 for a line with none,
// one not posted, or one the next lines are read along with. s.mu is held.
func (s *server) clipPauseLocked(id string, fast bool, line string) time.Duration {
	length := s.videoLengthLocked(id, line)
	if name := lineAudio(line); name != "" && !lineClip(line).Along {
		if c, ok := s.clips.kept[id+"\x00"+name]; ok && s.clipTaken(c) {
			length = max(length, c.length)
		}
	}
	if length <= 0 {
		return 0
	}
	d := min(length, maxClipWait)
	if fast {
		d = min(d, fastDelay)
	}
	return s.scale(d)
}

// isMP3 is whether b is an MP3 file's: one that starts with an ID3v2
// tag, or with an MPEG audio Layer III frame's header. Other streams
// with a frame sync, as Layer I or II, or ADTS AAC, are not; nor is a
// tagged file with no Layer III frame (clipOf asks mp3Duration).
func isMP3(b []byte) bool {
	if bytes.HasPrefix(b, []byte("ID3")) {
		return true
	}
	if len(b) < 4 {
		return false
	}
	n, _ := mp3Frame(b[:4])
	return n > 0
}

// MPEG audio Layer III's bitrates, in kbit/s, by version (MPEG-1, and
// MPEG-2 and 2.5) and index; 0 is free and the last is bad, neither
// counted.
var (
	mp3Bitrates1 = [16]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 0}
	mp3Bitrates2 = [16]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160, 0}
)

// mp3Rates are MPEG audio's sample rates, in Hz, by version bits (2.5,
// reserved, 2, 1) and index.
var mp3Rates = [4][3]int{
	{11025, 12000, 8000},
	{},
	{22050, 24000, 16000},
	{44100, 48000, 32000},
}

// mp3Duration is how long the MP3 file b plays: the sum of its Layer
// III frames' lengths, after any ID3v2 tags; bytes that aren't a frame
// are skipped one at a time.
func mp3Duration(b []byte) time.Duration {
	i := 0
	for len(b)-i >= 10 && string(b[i:i+3]) == "ID3" {
		flags := b[i+5]
		size := int(b[i+6]&0x7f)<<21 | int(b[i+7]&0x7f)<<14 | int(b[i+8]&0x7f)<<7 | int(b[i+9]&0x7f)
		i += 10 + size
		if flags&0x10 != 0 { // a footer
			i += 10
		}
	}
	var samples float64 // in seconds
	for i+4 <= len(b) {
		n, secs := mp3Frame(b[i : i+4])
		if n == 0 {
			i++
			continue
		}
		samples += secs
		i += n
	}
	return time.Duration(samples * float64(time.Second)).Round(time.Millisecond)
}

// mp3Frame is the length in bytes, and in seconds, of the Layer III
// frame whose header is h; 0 if h is no such header.
func mp3Frame(h []byte) (int, float64) {
	if h[0] != 0xff || h[1]&0xe0 != 0xe0 {
		return 0, 0
	}
	version, layer := h[1]>>3&3, h[1]>>1&3
	bi, ri, pad := h[2]>>4, h[2]>>2&3, int(h[2]>>1&1)
	if version == 1 || layer != 1 || ri == 3 {
		return 0, 0
	}
	kbps := mp3Bitrates2[bi]
	samples, scale := 576, 72
	if version == 3 {
		kbps, samples, scale = mp3Bitrates1[bi], 1152, 144
	}
	rate := mp3Rates[version][ri]
	if kbps == 0 {
		return 0, 0
	}
	n := scale*kbps*1000/rate + pad
	if n < 4 {
		return 0, 0
	}
	return n, float64(samples) / float64(rate)
}
