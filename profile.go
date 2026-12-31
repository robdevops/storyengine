package main

import (
	"encoding/base64"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// /story profile and /story evidence look again at what the characters
// of a story that keeps it (story.Keeper) have said of themselves and
// sent. They change nothing in the play.

const (
	noProfilesText = "This story has no contact profiles."
	noItemsText    = "Nobody has sent you anything to keep yet."
	evidenceShown  = 40 // how many of the latest /story evidence lists
)

// keepTexts are the lines posted when /story profile and /story evidence
// first have something to show, by those words.
var keepTexts = map[string]string{
	"profile":  "[command unlocked: /story profile shows your contacts]",
	"evidence": "[command unlocked: /story evidence shows what you've been sent]",
}

// linesLeft is how many of the story's own lines p has yet to post.
func (p *play) linesLeft() int {
	n := 0
	for _, l := range p.Lines {
		if l == keepTexts["profile"] || l == keepTexts["evidence"] {
			continue
		}
		if _, _, pic := lineParts(l); pic != "" {
			if ok, _, _ := mapLineOf(pic); ok {
				continue
			}
		}
		n++
	}
	return n
}

// keptNowLocked is which of /story profile and /story evidence have
// something to show in p, by what it has posted: nil while its engine
// isn't built. s.mu is held.
func (s *server) keptNowLocked(p *play) (words []string) {
	st := s.stories[p.Story]
	if st == nil || p.State == nil {
		return nil
	}
	e := st.Engine
	if l, ok := e.(*lazyEngine); ok {
		e = l.built()
	}
	k, _ := e.(story.Keeper)
	if k == nil {
		return nil
	}
	people := k.Contacts(p.State, p.linesLeft())
	if len(people) > 0 {
		words = append(words, "profile")
	}
	if slices.ContainsFunc(people, func(x story.Contact) bool { return len(x.Items) > 0 }) {
		words = append(words, "evidence")
	}
	return words
}

// keepsUnlockedLocked queues, first in p's lines and so ahead of any menu,
// the notice of each command unlocked by line, which has just left p's
// lines to be posted. Each notice comes once a play, none before its first
// turn, as its engine loads, and none follows a player line, which chat
// apps can leave for the reader to type. s.mu is held.
func (s *server) keepsUnlockedLocked(p *play, line string) {
	text, _, _, _, _ := lineSplit(line)
	if _, mine := linePlayer(text); mine || p.Passage == "" || len(p.Told) == len(keepTexts) {
		return
	}
	var add []string
	for _, w := range s.keptNowLocked(p) {
		if !slices.Contains(p.Told, w) {
			p.Told, add = append(p.Told, w), append(add, keepTexts[w])
		}
	}
	p.Lines = slices.Insert(p.Lines, 0, add...)
}

// profileWord splits /story's text name into profile or evidence and
// what follows, "" for a text that is neither.
func profileWord(name string) (word, rest string) {
	word, rest, _ = strings.Cut(name, " ")
	switch strings.ToLower(word) {
	case "profile", "profiles":
		return "profile", strings.TrimSpace(rest)
	case "evidence":
		return "evidence", strings.TrimSpace(rest)
	}
	return "", ""
}

// profileAskedLocked reports whether /story's text name asks for a
// profile or the evidence, and isn't a story's title. s.mu is held.
func (s *server) profileAskedLocked(ch *chat, name string) bool {
	word, rest := profileWord(name)
	if word == "" || rest == "" {
		return word != ""
	}
	id, _, _ := s.resolveLocked(ch, name)
	return id == ""
}

// profileCommand is /story profile and /story evidence in c's chat, ch.
// s.mu is held, and let go.
func (s *server) profileCommand(c *addon.Context, ch *chat, name string) addon.Result {
	word, rest := profileWord(name)
	watch := s.watchLocked(c.Chat)
	p := ch.Play
	if p == nil {
		s.mu.Unlock()
		return s.renew(watch, addon.Text(statusLine(noStoryText)))
	}
	id, st, state, left := p.Story, s.stories[p.Story], slices.Clone(p.State), p.linesLeft()
	s.mu.Unlock()
	k := keeperOf(st)
	if k == nil || state == nil {
		return s.renew(watch, addon.Text(noProfilesText))
	}
	people := k.Contacts(state, left)
	switch {
	case word == "evidence" && (rest == "" || strings.EqualFold(rest, "all")):
		most := evidenceShown
		if rest != "" {
			most = 0
		}
		return s.renew(watch, addon.Text(evidenceText(people, most)))
	case word == "evidence":
		n, err := strconv.Atoi(strings.TrimPrefix(rest, "#"))
		r, ok := k.ContactItem(state, left, n)
		if err != nil || !ok {
			return s.renew(watch, addon.Text("There is no evidence with that number. /story evidence lists it."))
		}
		return s.renew(watch, s.itemResult(c, id, st, r))
	case rest == "":
		if s.openContacts(c, id, st, people, "") {
			return s.renew(watch, addon.Result{})
		}
		return s.renew(watch, addon.Text(profilesText(people)))
	}
	i, why := contactNamed(people, rest)
	if why != "" {
		return s.renew(watch, addon.Text(why))
	}
	x := people[i]
	if s.openContacts(c, id, st, people, contactData(id, x)) {
		return s.renew(watch, addon.Result{})
	}
	res := addon.Text(profileText(x))
	if img, ok := s.pictureNow(id, st, x.Picture); ok {
		res.Content = append(res.Content, addon.Content{Type: "image", Data: img.Data, MimeType: img.MimeType})
	}
	return s.renew(watch, res)
}

// keeperOf is st's engine as a story.Keeper, built if it isn't yet; nil
// if it is none.
func keeperOf(st *story.Story) story.Keeper {
	if st == nil {
		return nil
	}
	e := st.Engine
	if l, ok := e.(*lazyEngine); ok {
		var err error
		if e, err = l.wait(); err != nil {
			return nil
		}
	}
	k, _ := e.(story.Keeper)
	return k
}

// contactNamed is the place in people of the one called name: exactly,
// or else the single contact with a word of the name starting so; if none, the reason.
func contactNamed(people []story.Contact, name string) (int, string) {
	names := make([]string, len(people))
	for i, x := range people {
		names[i] = x.Name
	}
	i, some := oneNamed(names, name)
	switch {
	case i >= 0:
		return i, ""
	case len(some) == 0:
		return 0, "You know nobody by that name yet. /story profile lists your contacts."
	}
	return 0, "Which one: " + strings.Join(some, ", ") + "?"
}

// oneNamed is the place in names of name: exactly, or else the only one
// with a word that starts so; -1 if no one name fits, with all that do.
func oneNamed(names []string, name string) (int, []string) {
	name = strings.ToLower(unquote(name))
	at := -1
	var some []string
	for i, x := range names {
		full := strings.ToLower(x)
		if full == name {
			return i, nil
		}
		if strings.Contains(" "+full, " "+name) {
			at, some = i, append(some, x)
		}
	}
	if len(some) == 1 {
		return at, nil
	}
	return -1, some
}

// profilesText lists the contacts, with how many things each has given.
func profilesText(people []story.Contact) string {
	if len(people) == 0 {
		return "You have no contacts yet."
	}
	out := []string{bold("Contacts")}
	for _, x := range people {
		l := x.Name
		if n := len(x.Items); n > 0 {
			l += fmt.Sprintf(" (%d)", n)
		}
		out = append(out, l)
	}
	return strings.Join(append(out, "", "/story profile NAME shows one."), "\n")
}

// profileText is one contact's profile.
func profileText(x story.Contact) string {
	out := []string{bold(x.Name)}
	if x.Status != "" {
		out = append(out, x.Status)
	}
	if len(x.Items) > 0 {
		out = append(out, "")
		for _, it := range x.Items {
			out = append(out, itemText(it))
		}
		out = append(out, "", "/story evidence NUMBER shows one again.")
	}
	return strings.Join(out, "\n")
}

// itemText is an item's line in a list.
func itemText(it story.ContactItem) string {
	l := fmt.Sprintf("%d. %s", it.N, it.Kind)
	if it.Title != "" {
		l += ": " + clamp(it.Title, 60)
	}
	return l
}

// evidenceText lists what was given, as it came, with who gave it: the
// latest most, or all if that is 0.
func evidenceText(people []story.Contact, most int) string {
	type from struct {
		story.ContactItem
		name string
	}
	var all []from
	for _, x := range people {
		for _, it := range x.Items {
			all = append(all, from{it, x.Name})
		}
	}
	if len(all) == 0 {
		return noItemsText
	}
	slices.SortFunc(all, func(a, b from) int { return a.N - b.N })
	out := []string{bold("Evidence")}
	if n := len(all) - most; most > 0 && n > 0 {
		out = append(out, fmt.Sprintf("(The latest %d. /story evidence all lists %d more.)", most, n))
		all = all[n:]
	}
	for _, it := range all {
		out = append(out, itemText(it.ContactItem)+" ("+it.name+")")
	}
	return strings.Join(append(out, "", "/story evidence NUMBER shows one again."), "\n")
}

// itemResult posts r, an item of story id, again in c's chat: its first
// text and picture, or gallery (galleryOf), as the answer, and what of
// that is more than an answer takes, a clip, a video and the rest as
// posts of their own.
func (s *server) itemResult(c *addon.Context, id string, st *story.Story, r story.Result) addon.Result {
	var res addon.Result
	why := s.itemOps(c, id, st, r, func(op, without addon.Op) {
		ops := []addon.Op{op}
		if len(res.Content) == 0 && op.Audio == nil && op.Video == nil {
			ops = s.galleries(c.MaxImages, op)
			op, ops = ops[0], ops[1:]
			if op.Text != "" {
				res.Content = append(res.Content, addon.Content{Type: "text", Text: op.Text})
			}
			for _, img := range op.Images {
				res.Content = append(res.Content, addon.Content{Type: "image", Data: img.Data, MimeType: img.MimeType})
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, op := range ops {
			if id := s.galleryLocked(c.MaxImages, op); op.Video != nil {
				s.postedVideoLocked(c.Chat, id, without)
			}
		}
	})
	if why != "" {
		res.Content = append(res.Content, addon.Content{Type: "text", Text: why})
	}
	return res
}

// itemOps gives post the posts of r, an item of story id, in c's chat, a
// gallery's pictures in one, in order, each with what one with a video is
// without it (postedVideoLocked); or is why there are no more. Its own
// videos don't hold each other back.
func (s *server) itemOps(c *addon.Context, id string, st *story.Story, r story.Result, post func(op, without addon.Op)) string {
	lines, videos, size := playLines(r), 0, 0
	for i := 0; i < len(lines); i++ {
		text, _, pic, name, vid := lineSplit(lines[i])
		text, _ = linePlayer(text)
		text, _ = lineSystem(text)
		op := addon.Op{Op: "post", Chat: c.Chat, Silent: true}
		var without addon.Op
		if vid != nil {
			v, why := s.videoNow(c.Chat, id, st, vid.File, videos, size)
			if why != "" {
				return why
			}
			if op.Video = v; v != nil {
				said := []string{styled(text)}
				for _, l := range lines[i+1 : min(i+1+vid.Heard, len(lines))] {
					t, _, _ := lineParts(l)
					t, _ = linePlayer(t)
					t, _ = lineSystem(t)
					said = append(said, styled(t))
				}
				without.Text = strings.Join(said, "\n")
				if img, ok := s.pictureNow(id, st, pic); ok {
					without.Images = []addon.Image{img}
				}
				text, pic = vid.Text, ""
				i += vid.Heard
				videos++
				size += base64.StdEncoding.DecodedLen(len(v.Data))
			}
		}
		if name != "" {
			if a, ok := s.clipNow(id, st, name); ok {
				op.Audio = &a
				if t := lineClip(lines[i]).Text; t != "" {
					text = t
				}
			}
		}
		op.Text = styled(text)
		pics := []string{pic}
		if g := galleryOf(lines[i:]); len(g) > 1 && op.Audio == nil && op.Video == nil {
			pics = g
			i += len(g) - 1
		}
		for _, pic := range pics {
			if img, ok := s.pictureNow(id, st, pic); ok {
				op.Images = append(op.Images, img)
			}
		}
		post(op, without)
	}
	return ""
}

// pictureNow is the picture file of story id, st, read now if it isn't
// kept; false without one, or when reading fails.
func (s *server) pictureNow(id string, st *story.Story, file string) (addon.Image, bool) {
	if file == "" || st.Picture == nil || st.Picture.Open == nil {
		return addon.Image{}, false
	}
	key := id + "\x00" + file
	s.mu.Lock()
	img, ok := s.pictures[key]
	s.mu.Unlock()
	if !ok {
		b, err := st.Picture.Open(file)
		img = s.pictureOf(id, file, b, err)
		s.mu.Lock()
		s.keepPictureLocked(key, img)
		s.mu.Unlock()
	}
	return img, img.Data != ""
}

// clipNow is the clip name of story id, st, read now if it isn't kept:
// false when the bot takes no such clip.
func (s *server) clipNow(id string, st *story.Story, name string) (addon.Audio, bool) {
	if st.Sound == nil {
		return addon.Audio{}, false
	}
	key := id + "\x00" + name
	s.mu.Lock()
	x, ok := s.clips.kept[key]
	s.mu.Unlock()
	if !ok {
		b, err := st.Sound.Open(name)
		x = s.clipOf(id, b, err)
		s.mu.Lock()
		s.keepClipLocked(key, x)
		s.mu.Unlock()
	}
	if !s.clipTaken(x) {
		return addon.Audio{}, false
	}
	return *x.audio, true
}

// videoNow is the video file of story id, st, read now for chat: nil if it
// can't be posted (videoFitsLocked), and why if it is only not its turn (videoTurnLocked), own
// videos before it, of size bytes, being of the same item.
func (s *server) videoNow(chat, id string, st *story.Story, file string, own, size int) (*addon.Video, string) {
	if st.Videos == nil || st.Videos.Open == nil || s.srv.Video() <= 0 {
		return nil, ""
	}
	s.mu.Lock()
	if !s.videoTurnLocked("", s.clock.Now(), own) {
		s.mu.Unlock()
		return nil, "Busy with another video. Please retry shortly."
	}
	s.videos.busy = true
	s.mu.Unlock()
	b, err := st.Videos.Open(file, int64(s.srv.Video()))
	v, _ := s.videoOf(id, b, err)
	s.mu.Lock()
	s.videos.busy = false
	if v != nil && !s.videoFitsLocked(chat, id, v, size) {
		v = nil
	}
	s.mu.Unlock()
	return v, ""
}
