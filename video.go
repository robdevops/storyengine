package main

import (
	"cmp"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// A story's videos (story.Videos, a Result's Videos) are posted as the
// bot's, to a bot that takes them (addon.Server.Video). They can be
// large, so one is read at a time, outside s.mu, only once its line is
// next, and kept only until its line is posted. A tick whose line's video
// is still being read, or waits its turn, looks again each pictureRetry,
// up to picturePatience. Then, or if the video isn't there, is larger
// than the bot takes or is no MP4, the line is posted as it is in a story
// with no videos: its own text, its picture and the lines after it.
const (
	// videosQueued is how many videos in the outbox, unread by the bot,
	// hold back the next: with 1, only one is in memory at any time, but
	// for those of one item shown again (itemOps).
	videosQueued = 1
	// videoHold is how long a video read waits for its line's tick, which
	// looks each pictureRetry. Then another chat's video can be read.
	videoHold = 2 * time.Second
)

// videoReads is the video each chat's next line plays, by chat, whether
// one is being read, and how long each posted plays, by story and file.
// Its zero value is ready to use; s.mu guards it.
type videoReads struct {
	next    map[string]*videoRead
	busy    bool
	lengths map[string]time.Duration
	reads   sync.WaitGroup
	unread  addon.Op // the last line's posted as a video, without it (unseenLocked)
}

// withoutVideoLocked is a post with a video as saved: a video is too large
// to write with each change, so after a restart it goes without it. s.mu
// is held.
func (s *server) withoutVideoLocked(op *addon.Op) {
	op.Video = nil
	if v := s.videos.unread; v.ID == op.ID {
		op.Text, op.Images = v.Text, v.Images
	}
}

// unseenLocked is the text and picture of p's line, posted as a video, and
// the lines heard in it, as they are posted without it. s.mu is held.
func (s *server) unseenLocked(p *play, line string, heard []string) addon.Op {
	var op addon.Op
	var out []string
	for i, line := range append([]string{line}, heard...) {
		text, _, pic := lineParts(line)
		text, mine := linePlayer(text)
		text, sys := lineSystem(text)
		if i == 0 && pic != "" {
			if img, ok := s.pictureLocked(p.Story, pic); ok {
				op.Images = []addon.Image{img}
			}
		}
		if op.Images == nil || i > 0 {
			text = cmp.Or(lineWithout(line), text)
		}
		switch {
		case mine:
			text = outboundLine(text)
		case sys:
			text = italicLine(text)
		default:
			text = s.namedLocked(p, text)
		}
		out = append(out, styled(text))
	}
	op.Text = strings.Join(out, "\n")
	return op
}

// videoRead is the video of a chat's next line: since is when its tick
// started waiting for it, done that it waits no more, at since when, and
// video what it is posted as, nil if it isn't.
type videoRead struct {
	mapWait
	loading, done bool
	large         bool // it is larger than the bot takes
	at            time.Time
	video         *addon.Video
	length        time.Duration
}

// videoWaitLocked reports whether chat's tick waits for video v, which
// p's next line plays: until it is read, or can't be posted. s.mu is held.
func (s *server) videoWaitLocked(chat string, p *play, v *story.Video, now time.Time) bool {
	vr := &s.videos
	if v == nil {
		delete(vr.next, chat) // that of a line that never came
		return false
	}
	key := p.Story + "\x00" + v.File
	r := vr.next[chat]
	if r == nil || r.run != p.Run || r.key != key {
		if vr.next == nil {
			vr.next = map[string]*videoRead{}
		}
		r = &videoRead{mapWait: mapWait{run: p.Run, key: key, since: now}}
		vr.next[chat] = r
	}
	st := s.stories[p.Story]
	switch {
	case r.done:
		return false
	case s.srv.Video() <= 0 || st == nil || st.Videos == nil || st.Videos.Open == nil:
		r.done, r.at = true, now
		return false
	case now.Sub(r.since) >= picturePatience:
		s.log.Printf("story %s: a video took too long to read, or the bot hasn't read the ones before: its line is posted without it", p.Story)
		r.done, r.at = true, now
		return false
	case !r.loading && s.videoTurnLocked(chat, now, 0):
		s.loadVideoLocked(p.Story, v.File, r, st.Videos.Open)
	}
	return true
}

// videoTurnLocked is whether chat's video can be read: no other is being
// read, none read for another chat is still to be posted, and few wait
// for the bot, own aside. s.mu is held.
func (s *server) videoTurnLocked(chat string, now time.Time, own int) bool {
	vr := &s.videos
	if vr.busy {
		return false
	}
	for c, r := range vr.next {
		if c == chat || r.video == nil {
			continue
		}
		if now.Sub(r.at) < videoHold {
			return false
		}
		delete(vr.next, c) // its play ended or changed meanwhile
	}
	n := 0
	for _, h := range s.srv.Outbox() {
		if h.Op.Video != nil {
			n++
		}
	}
	return n < videosQueued+own
}

// loadVideoLocked starts reading story id's video file for r, outside
// s.mu. s.mu is held.
func (s *server) loadVideoLocked(id, file string, r *videoRead, open func(string, int64) ([]byte, error)) {
	vr := &s.videos
	r.loading, vr.busy = true, true
	most := int64(s.srv.Video())
	vr.reads.Add(1)
	go func() {
		defer vr.reads.Done()
		b, err := open(file, most)
		video, length := s.videoOf(id, b, err)
		b = nil
		s.mu.Lock()
		defer s.mu.Unlock()
		vr.busy, r.loading = false, false
		if !r.done { // else its line is posted already
			r.done, r.at, r.video, r.length, r.large = true, s.clock.Now(), video, length, errors.Is(err, story.ErrLargeVideo)
		}
	}()
}

// videoOf is story id's video as posted, from b and err as Open gave
// them, and its length; nil if it is no video to post, with the
// reason logged.
func (s *server) videoOf(id string, b []byte, err error) (*addon.Video, time.Duration) {
	var why string
	length, ok := time.Duration(0), false
	if err == nil {
		length, ok = mp4Duration(b)
	}
	switch {
	case errors.Is(err, story.ErrNoVideo):
		why = "isn't there"
	case errors.Is(err, story.ErrLargeVideo):
		why = "is larger than the bot takes"
	case err != nil:
		why = "can't be read"
	case !ok:
		why = "isn't an MP4"
	default:
		return &addon.Video{Data: base64.StdEncoding.EncodeToString(b), MimeType: "video/mp4"}, length
	}
	s.log.Printf("story %s: a video %s: its line is posted without it", id, why)
	return nil, 0
}

// takeVideoLocked is video v of p's line, to post now in chat, no longer
// kept; nil if it is posted without it. s.mu is held.
func (s *server) takeVideoLocked(chat string, p *play, v *story.Video) *addon.Video {
	vr := &s.videos
	r := vr.next[chat]
	delete(vr.next, chat)
	if v == nil || r == nil {
		return nil
	}
	if r.video == nil {
		delete(vr.lengths, r.key)
		return nil
	}
	if vr.lengths == nil {
		vr.lengths = map[string]time.Duration{}
	}
	vr.lengths[r.key] = r.length
	return r.video
}

// videoLengthLocked is how long the video line plays in story id holds
// back the next: 0 if it plays none, it wasn't posted, or the lines after
// it are read along with it. s.mu is held.
func (s *server) videoLengthLocked(id, line string) time.Duration {
	v := lineVideo(line)
	if v == nil || v.Along {
		return 0
	}
	return s.videos.lengths[id+"\x00"+v.File]
}

// mp4Duration is how long the MP4 file b plays, by its movie header, 0 if
// it doesn't say, and whether b is an MP4 at all.
func mp4Duration(b []byte) (time.Duration, bool) {
	if len(b) < 8 || string(b[4:8]) != "ftyp" {
		return 0, false
	}
	h := mp4Box(mp4Box(b, "moov"), "mvhd")
	var scale, units uint64
	switch {
	case len(h) >= 20 && h[0] == 0:
		scale, units = uint64(binary.BigEndian.Uint32(h[12:])), uint64(binary.BigEndian.Uint32(h[16:]))
		if units == 1<<32-1 { // not known
			units = 0
		}
	case len(h) >= 32 && h[0] == 1:
		scale, units = uint64(binary.BigEndian.Uint32(h[20:])), binary.BigEndian.Uint64(h[24:])
	}
	if scale == 0 || units/scale > uint64(24*time.Hour/time.Second) {
		return 0, true
	}
	return time.Duration(float64(units) / float64(scale) * float64(time.Second)).Round(time.Millisecond), true
}

// mp4Box is what the first box of the kind given holds, of those in b;
// nil if none.
func mp4Box(b []byte, kind string) []byte {
	for len(b) >= 8 {
		n, head := uint64(binary.BigEndian.Uint32(b)), 8
		switch {
		case n == 0: // to the end
			n = uint64(len(b))
		case n == 1 && len(b) >= 16:
			n, head = binary.BigEndian.Uint64(b[8:]), 16
		}
		if n < uint64(head) || n > uint64(len(b)) {
			return nil
		}
		if string(b[4:8]) == kind {
			return b[head:n]
		}
		b = b[n:]
	}
	return nil
}
