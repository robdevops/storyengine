package main

import (
	"cmp"
	"regexp"
	"strings"
	"time"

	"github.com/robdevops/signalbot/addon"

	"github.com/robdevops/storyengine/story"
)

// A story's pictures that are slow to read (story.Picture.Slow), like a
// Unity build's, are read outside s.mu, one at a time, ahead of their
// lines: as a tick reaches a line, the pictures of the next
// pictureAhead lines are read. A tick whose line's picture is still
// being read looks again each pictureRetry, up to picturePatience, then
// posts the line without it. Only a line's own picture is read ahead:
// a story whose pictures are slow is to have no Voices (story.Picture).
const (
	pictureAhead    = 4
	pictureRetry    = 100 * time.Millisecond
	picturePatience = 15 * time.Second
)

// slowPicturesLocked reports whether story id's pictures are slow to
// read. s.mu is held.
func (s *server) slowPicturesLocked(id string) bool {
	st := s.stories[id]
	return st != nil && st.Picture != nil && st.Picture.Open != nil && st.Picture.Slow
}

// readAheadLocked starts reading the pictures of p's next pictureAhead
// lines, if its story's are slow to read. s.mu is held.
func (s *server) readAheadLocked(p *play) {
	if !s.slowPicturesLocked(p.Story) {
		return
	}
	for _, line := range p.Lines[:min(len(p.Lines), pictureAhead)] {
		if strings.HasPrefix(line, pictureOfferMark) { // read once it is accepted
			continue
		}
		if _, _, pic := lineParts(line); pic != "" {
			if ok, _, _ := mapLineOf(pic); !ok {
				s.loadPictureLocked(p.Story, pic)
			}
		}
	}
}

// pictureWaitLocked reports whether chat's tick is to wait for the
// first of pics, the pictures of p's line or gallery ("" for none),
// still being read: until it is, up to picturePatience. s.mu is held.
func (s *server) pictureWaitLocked(chat string, p *play, now time.Time, pics ...string) bool {
	if !s.slowPicturesLocked(p.Story) {
		return false
	}
	pic, key, shown := "", "", false
	for _, pic = range pics {
		if pic == "" {
			continue
		}
		shown, key = true, p.Story+"\x00"+pic
		if _, ok := s.pictures[key]; !ok {
			break
		}
		key = ""
	}
	if key == "" {
		if shown {
			delete(s.pictureWaits, chat)
		}
		return false
	}
	if s.pictureWaits == nil {
		s.pictureWaits = map[string]mapWait{}
	}
	w, waiting := s.pictureWaits[chat]
	if !waiting || w.run != p.Run || w.key != key {
		w = mapWait{run: p.Run, key: key, since: now}
		s.pictureWaits[chat] = w
	}
	if now.Sub(w.since) < picturePatience {
		s.loadPictureLocked(p.Story, pic) // after a restart, none is under way
		return true
	}
	delete(s.pictureWaits, chat) // pictureLocked logs that the line is posted without it
	return false
}

// loadPictureLocked starts reading story id's picture file outside s.mu,
// unless it is kept or being read. s.mu is held.
func (s *server) loadPictureLocked(id, file string) {
	key := id + "\x00" + file
	if _, ok := s.pictures[key]; ok || s.pictureLoads[key] {
		return
	}
	if s.pictureLoads == nil {
		s.pictureLoads = map[string]bool{}
	}
	if s.pictureTurn == nil {
		s.pictureTurn = make(chan struct{}, 1)
	}
	s.pictureLoads[key] = true
	open, turn := s.stories[id].Picture.Open, s.pictureTurn
	s.pictureReads.Add(1)
	go func() {
		defer s.pictureReads.Done()
		turn <- struct{}{}
		b, err := open(file)
		<-turn
		img := s.pictureOf(id, file, b, err)
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.pictureLoads, key)
		s.keepPictureLocked(key, img)
	}()
}

// Pictures a story sends at once from one sender are one post, a gallery:
// each less than galleryGap after the one before. Those it sends further
// apart stay apart, as does one with words of its own. galleryBytes is
// the most a gallery's pictures hold, in base64: what a post takes, and
// half of what keepPictureLocked keeps, so that none is let go while the
// rest are read; the pictures after are a gallery of their own.
const (
	galleryGap   = time.Second
	galleryBytes = 8 << 20
)

// senderOnly is a line's text, as lineParts gives it, that says no more
// than who sent its picture, and in which kind of chat, if that.
var senderOnly = regexp.MustCompile(`^(?:` + playerMark + `(?:\[[^\]\n]*\])?|(?:\[[^\]\n]*\] )?\*\*[^*\n]+:\*\*)?$`)

// galleryOf is the picture of each of the lines, as a play keeps them,
// that lines start with and that are one gallery: lines of a picture
// alone from the same sender, or, from the second on, ones with no text
// at all after the app's own notice of them, whose picture is "" if it
// has none. It is nil or one for no gallery. Only a line whose wait the
// story sets, and that has no more to it, is in one.
func galleryOf(lines []string) (pics []string) {
	var sender string
	for i, line := range lines {
		line, spans, ok := lineWaits(line)
		pic := ""
		if rest, found := strings.CutPrefix(line, pictureMark); found {
			pic, line, _ = strings.Cut(rest, pictureMark)
		}
		wait, _ := story.SpansWait(spans)
		switch {
		case !ok:
			return pics
		case i == 0 && strings.HasPrefix(line, systemMark): // sender is ""
		case pic == "", i == 0 && !senderOnly.MatchString(line), i > 0 && (line != sender || wait >= galleryGap):
			return pics
		case i == 0:
			sender = line
		}
		pics = append(pics, pic)
	}
	return pics
}

// fitLocked is pics, the pictures of p's gallery, up to the first that
// makes them hold more than galleryBytes, as far as they are read.
// s.mu is held.
func (s *server) fitLocked(p *play, pics []string) []string {
	size := 0
	for i, pic := range pics {
		img, ok := s.pictures[p.Story+"\x00"+pic]
		if !ok && pic != "" {
			break
		}
		if size += len(img.Data); i > 0 && size > galleryBytes {
			return pics[:i]
		}
	}
	return pics
}

// galleryLocked queues op, a post of any number of pictures, as the
// fewest posts that show them all in its chat, whose posts take most
// each (Context.MaxImages; 0 for an older bot's two), as even as can be:
// the text on the first, or with any buttons or reply keys on the last
// (addon.Server.Galleries). Each waits its turn as any post does
// (gateLocked), and none after the first notifies. It is the last's ID,
// which has the buttons. s.mu is held.
func (s *server) galleryLocked(most int, op addon.Op) (id string) {
	if len(op.Images) < 2 {
		return s.queueLoud(op)
	}
	for _, op := range s.galleries(most, op) {
		id = s.queueLoud(op)
	}
	return id
}

// galleries is op as galleryLocked posts it.
func (s *server) galleries(most int, op addon.Op) []addon.Op {
	ops := s.srv.Galleries(min(cmp.Or(most, addon.MaxImages), s.srv.MaxImages()), op)
	for i := range ops[1:] {
		ops[i+1].Silent = true
	}
	return ops
}
