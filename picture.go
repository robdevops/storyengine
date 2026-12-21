package main

import (
	"strings"
	"time"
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
// picture pic of p's line, being read: until it is, up to
// picturePatience. s.mu is held.
func (s *server) pictureWaitLocked(chat string, p *play, pic string, now time.Time) bool {
	if pic == "" || !s.slowPicturesLocked(p.Story) {
		return false
	}
	key := p.Story + "\x00" + pic
	if _, ok := s.pictures[key]; ok {
		delete(s.pictureWaits, chat)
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
