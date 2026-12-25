package main

import (
	"cmp"
	"encoding/base64"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// A story whose app has a map screen (mapscreen.go) posts the map in
// the chat: a line saying /story map is open, as the map opens, and the
// map, as a picture alone, each time the playthrough comes to a place
// it hasn't been shown at.

// mapState is what a playthrough's map has posted: cleared by a start,
// a rewind or a past choice changed, as speakers' pictures are, so the
// map is posted again on coming to each place after one.
type mapState struct {
	Story string   `json:"story"`
	Open  bool     `json:"open,omitempty"` // the line saying /story map is open has been posted
	Seen  []string `json:"seen,omitempty"` // the places, "var=value", posted: sorted, at most maxSeen
}

// maxSeen caps a map's places kept as posted.
const maxSeen = 256

// mapper is a story's map, as the server uses it: story.Story's Map.
type mapper interface {
	// look is whether the map is available to a playthrough that has
	// visited passages and set variables so, and the places it shows.
	look(vars story.Vars, visits story.Visits) (bool, []string)
	// key is what the picture on vars depends on, besides the story.
	key(vars story.Vars) string
	// render is the picture on vars, and its MIME type.
	render(vars story.Vars) ([]byte, string, error)
}

// captioner is a map whose picture has a caption: optional on a
// mapper. caption is the text posted with the picture on vars, "" for
// none.
type captioner interface {
	caption(vars story.Vars) string
}

// mapOf is st's map, nil if it has none.
func mapOf(st *story.Story) mapper {
	if st == nil {
		return nil
	}
	m, _ := st.Map.(mapper)
	return m
}

// unlockText is the line posted as a story's map opens: fixed, the
// engine's own, in square brackets, so it shows in italics.
const unlockText = "[command unlocked: /story map]"

// A map's lines, as a play keeps them: each a line with a picture whose
// name no file has. The unlock line is a countdown's tick: a second
// after the line before, with no "typing…". The map line's picture is
// mapPicture and its places, each after a NUL; it has no text.
const (
	unlockPicture = "\x00unlock"
	mapPicture    = "\x00map"
	unlockLine    = tickMark + pictureMark + unlockPicture + pictureMark + unlockText
)

// mapLine is the line that posts the map showing places.
func mapLine(places []string) string {
	return pictureMark + mapPicture + "\x00" + strings.Join(places, "\x00") + pictureMark
}

// mapLineOf reads a line's picture, as lineParts gives it: whether it is
// one of a map's lines, whether that is the map, and the places it
// shows.
func mapLineOf(pic string) (ok, isMap bool, places []string) {
	switch {
	case pic == unlockPicture:
		return true, false, nil
	case pic == mapPicture:
		return true, true, nil
	case strings.HasPrefix(pic, mapPicture+"\x00"):
		return true, true, strings.Split(pic[len(mapPicture)+1:], "\x00")
	}
	return false, false, nil
}

// mapOfChat is ch's map state if it is story id's; nil if none.
func (ch *chat) mapOfChat(id string) *mapState {
	if ch != nil && ch.Map != nil && ch.Map.Story == id {
		return ch.Map
	}
	return nil
}

// mapFromLocked is the map state a playthrough starts with, before it
// enters passage name as p is now: nothing posted, so each place's map
// is posted again, as speakers' pictures are; but the unlock line counts
// as posted if the map was already open there, so it comes again only
// on reaching the point where the map opens. Entering the story's start
// is that point for a map open from the start. Nil if there is nothing
// to note. s.mu is held.
func (s *server) mapFromLocked(st *story.Story, p *play, name string) *mapState {
	mp := mapOf(st)
	if mp == nil || name == st.Start {
		return nil
	}
	if avail, _ := mp.look(mapVars(mp, p, p.linesLeft()), p.Visits); !avail {
		return nil
	}
	return &mapState{Story: p.Story, Open: true}
}

// mapLinesLocked is p's lines, as enterLocked has just made them, with
// its story's map's lines added: the unlock line, if the map is now
// available and m hasn't posted it, and the map, if it shows a place m
// hasn't posted and m still has room to keep one. They go just before
// the passage's question, the last line, if it has choices and that
// line no picture; else after its lines. Those of a map whose places the
// engine keeps go where the last of them is opened (placedAt). m is the
// chat's state, read only; nil reads as empty. The map's picture starts
// rendering now. s.mu is held.
func (s *server) mapLinesLocked(st *story.Story, p *play, m *mapState) []string {
	mp := mapOf(st)
	if mp == nil {
		return p.Lines
	}
	vars := mapVars(mp, p, 0)
	avail, places := mp.look(vars, p.Visits)
	if !avail {
		return p.Lines
	}
	var add []string
	if m == nil || !m.Open {
		add = append(add, unlockLine)
	}
	var seen []string
	if m != nil {
		seen = m.Seen
	}
	// Once maxSeen places are kept, no new one can be: the map is posted
	// no more, rather than after every passage.
	if len(seen) < maxSeen && slices.ContainsFunc(places, func(x string) bool { _, ok := slices.BinarySearch(seen, x); return !ok }) {
		add = append(add, mapLine(places))
		s.renderLocked(p.Story, mp, vars)
	}
	if len(add) == 0 {
		return p.Lines
	}
	at := -1
	if x, ok := mp.(placer); ok {
		at = placedAt(x, p.State, p.Lines, vars)
	}
	if at >= 0 {
		return slices.Concat(p.Lines[:at:at], add, p.Lines[at:])
	}
	at = len(p.Lines)
	if at > 0 && len(p.Choices) > 0 {
		if _, _, pic := lineParts(p.Lines[at-1]); pic == "" {
			at--
		}
	}
	return slices.Concat(p.Lines[:at:at], add, p.Lines[at:])
}

// mapPostedLocked notes in ch that a line of p's story's map was
// posted: the unlock line, or the map showing places. s.mu is held.
func (ch *chat) mapPostedLocked(id string, isMap bool, places []string) {
	m := ch.mapOfChat(id)
	if m == nil {
		m = &mapState{Story: id}
		ch.Map = m
	}
	if !isMap {
		m.Open = true
		return
	}
	for _, x := range places {
		if i, ok := slices.BinarySearch(m.Seen, x); !ok && len(m.Seen) < maxSeen {
			m.Seen = slices.Insert(m.Seen, i, x)
		}
	}
}

// The wait for a map's picture as the tick reaches its line: it looks
// again each mapRetry, up to mapPatience, then goes on without it.
const (
	mapRetry    = time.Second
	mapPatience = 15 * time.Second
)

// mapLineLocked is the tick's for p's next line, if it is one of its
// map's lines, with text and pic as lineParts reads it: it posts it, or
// drops it if its picture can't be had, and reports it was one; or, if
// the map's picture isn't ready, reports to wait for it. A map with a
// caption (captioner) posts it with the picture. s.mu is held.
func (s *server) mapLineLocked(chat string, ch *chat, p *play, text, pic string, now time.Time) (was, wait bool) {
	ok, isMap, places := mapLineOf(pic)
	if !ok {
		return false, false
	}
	if !isMap {
		s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: styled(text)})
		ch.mapPostedLocked(p.Story, false, nil)
		return true, false
	}
	mp := mapOf(s.stories[p.Story])
	if mp == nil {
		return true, false
	}
	vars := p.Vars
	if _, ok := mp.(placer); ok {
		vars = placeVars(places)
	}
	key := p.Story + "\x00" + mp.key(vars)
	e, done := s.mapImages.get(key)
	if !done {
		w, waiting := s.mapWaits[chat]
		if !waiting || w.run != p.Run || w.key != key { // another play's, or another map's, left
			w = mapWait{run: p.Run, key: key, since: now}
			s.mapWaits[chat] = w
		}
		if now.Sub(w.since) < mapPatience {
			s.renderLocked(p.Story, mp, vars) // after a restart, none is under way
			return false, true
		}
		delete(s.mapWaits, chat)
		s.log.Printf("story %s: its map took too long to draw: posted without it", p.Story)
		return true, false
	}
	delete(s.mapWaits, chat)
	if e.Data == "" {
		s.log.Printf("story %s: its map can't be drawn: posted without it", p.Story)
		return true, false
	}
	op := addon.Op{Op: "post", Chat: chat, Images: []addon.Image{e}}
	if c, ok := mp.(captioner); ok {
		op.Text = c.caption(vars)
	}
	tag := 0
	if x, ok := mp.(placer); ok && p.Buttons {
		l := x.places(vars)
		text, rows := placesUnder(&addon.Context{MaxButtons: p.MaxButtons, ButtonRows: p.ButtonRows}, s.srv.Network(), p.Story, l)
		if rows != nil {
			op.Text, op.Buttons, op.OnPress = text, rows, pressTool
			if s.swaps(p.Buttons, p.EditImages) {
				tag = ch.newSwapLocked()
				swapRows(rows, tag, "", 0)
			}
		}
	}
	if op.Buttons == nil {
		s.postLocked(p, op)
	} else { // any change to the reply keys is the next post's, as one with buttons can't have them
		op.Silent, p.Loud = !p.Loud, false
		post := s.queueLoud(op)
		if tag > 0 {
			ch.keepSwapLocked(swapPost{Tag: tag, Post: post})
		}
	}
	ch.mapPostedLocked(p.Story, true, places)
	return true, false
}

// mapWait is a chat's tick waiting for its play's map: the play's run,
// the map's key, and since when.
type mapWait struct {
	run   int
	key   string
	since time.Time
}

// renderLocked starts drawing story id's map mp on vars, unless it is
// drawn or being drawn. s.mu is held.
func (s *server) renderLocked(id string, mp mapper, vars story.Vars) {
	key := id + "\x00" + mp.key(vars)
	if _, done := s.mapImages.get(key); done || s.mapDrawing[key] {
		return
	}
	s.mapDrawing[key] = true
	vars = maps.Clone(vars)
	s.mapRenders.Add(1)
	go func() {
		defer s.mapRenders.Done()
		img := s.draw(id, mp, vars)
		s.mu.Lock()
		delete(s.mapDrawing, key)
		s.keepMapLocked(id, mp, key, img)
		s.mu.Unlock()
	}()
}

// mapImage is story id's map mp on vars, drawn now if it isn't kept or
// couldn't be drawn last time.
func (s *server) mapImage(id string, mp mapper, vars story.Vars) addon.Image {
	key := id + "\x00" + mp.key(vars)
	s.mu.Lock()
	img, _ := s.mapImages.get(key)
	s.mu.Unlock()
	if img.Data == "" {
		img = s.draw(id, mp, vars)
		s.mu.Lock()
		s.keepMapLocked(id, mp, key, img)
		s.mu.Unlock()
	}
	return img
}

// keepMapLocked keeps img, story id's map mp as drawn, unless a reload
// has replaced mp meanwhile. s.mu is held.
func (s *server) keepMapLocked(id string, mp mapper, key string, img addon.Image) {
	if mapOf(s.stories[id]) == mp {
		s.mapImages.put(key, img)
	}
}

// draw is story id's map mp on vars, as a post's picture, drawn one at a
// time; its Data is "" if it can't be drawn, and the log says why.
func (s *server) draw(id string, mp mapper, vars story.Vars) addon.Image {
	s.mapTurn <- struct{}{}
	b, mime, err := mp.render(vars)
	<-s.mapTurn
	switch {
	case err != nil: // not err's text: it may name the app's files
		s.log.Printf("story %s: its map can't be drawn", id)
		return addon.Image{}
	case len(b) > maxPicture:
		s.log.Printf("story %s: its map is over %d MB", id, maxPicture>>20)
		return addon.Image{}
	}
	name := "map.png"
	if mime == "image/jpeg" {
		name = "map.jpg"
	}
	return addon.Image{Data: base64.StdEncoding.EncodeToString(b), MimeType: mime, Name: name}
}

// mapCache is the latest maps drawn, by story and key: at most
// mapCached, the least recently used dropped first.
type mapCache struct {
	keys []string
	imgs map[string]addon.Image
}

// mapCached is the most maps kept drawn.
const mapCached = 6

func (c *mapCache) get(key string) (addon.Image, bool) {
	img, ok := c.imgs[key]
	if ok { // the latest used, last
		c.keys = append(slices.DeleteFunc(c.keys, func(k string) bool { return k == key }), key)
	}
	return img, ok
}

func (c *mapCache) put(key string, img addon.Image) {
	if c.imgs == nil {
		c.imgs = map[string]addon.Image{}
	}
	c.keys = append(slices.DeleteFunc(c.keys, func(k string) bool { return k == key }), key)
	c.imgs[key] = img
	for len(c.keys) > mapCached {
		delete(c.imgs, c.keys[0])
		c.keys = c.keys[1:]
	}
}

// noMapYet answers /story map before the map is open.
const noMapYet = "The map isn't available yet."

// mapCommand is /story map in c's chat, ch: the map of the story on, as
// it is, if it is available, with its places' names where the play's
// engine keeps them: with a button for each where the chat shows buttons
// (a swap post, where it can be: swap.go), in a post of its
// own then, as the bot keeps the buttons of one answer
// alone for each watch, and an older map's are to go on working. It
// changes nothing in the play. s.mu is held, and let go.
func (s *server) mapCommand(c *addon.Context, ch *chat) addon.Result {
	if ch.Play != nil {
		if x, ok := mapOf(s.stories[ch.Play.Story]).(placer); ok {
			s.mu.Unlock()
			x.wait()
			s.mu.Lock()
		}
	}
	p := ch.Play
	var why string
	var mp mapper
	var vars story.Vars
	switch {
	case p == nil:
		why = statusLine(noStoryText)
	default:
		if mp = mapOf(s.stories[p.Story]); mp == nil {
			why = "This story has no map."
			break
		}
		vars = maps.Clone(mapVars(mp, p, p.linesLeft()))
		if avail, _ := mp.look(vars, p.Visits); !avail {
			why = noMapYet
		}
	}
	watch := s.watchLocked(c.Chat)
	if why != "" {
		s.mu.Unlock()
		return s.renew(watch, addon.Text(why))
	}
	id := p.Story
	s.mu.Unlock()
	img := s.mapImage(id, mp, vars)
	if img.Data == "" {
		return s.renew(watch, addon.Text("The map can't be drawn right now."))
	}
	var res addon.Result
	if x, ok := mp.(placer); ok {
		l := x.places(vars)
		if c.Buttons {
			if text, rows := placesUnder(c, cmp.Or(c.Network, s.srv.Network()), id, l); rows != nil {
				s.mu.Lock()
				tag := 0
				if s.swaps(c.Buttons, c.EditImages) {
					tag = ch.newSwapLocked()
					swapRows(rows, tag, "", 0)
				}
				post := s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: text, Images: []addon.Image{img}, Buttons: rows, OnPress: pressTool})
				if tag > 0 {
					ch.keepSwapLocked(swapPost{Tag: tag, Post: post})
				}
				s.mu.Unlock()
				if post != "" {
					s.save()
					return s.renew(watch, addon.Result{})
				}
			}
		}
		res = addon.Text(placesText(l))
	}
	res.Content = append(res.Content, addon.Content{Type: "image", Data: img.Data, MimeType: img.MimeType})
	return s.renew(watch, res)
}
