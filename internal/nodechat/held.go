package nodechat

import (
	"cmp"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/story"
)

// What a held is, its O.
const (
	heldSent   = ""  // media a character sent, or put on their profile with a line
	heldQuiet  = "q" // media an event put on a profile, with no line
	heldMet    = "m" // a character met
	heldPublic = "p" // a profile made public
)

// held is one thing a play keeps for the characters' profiles: by the
// names of the character and the media in the graph, which hold in
// another build. What isn't there any more is passed over.
type held struct {
	O string `json:"o,omitempty"`
	W string `json:"w,omitempty"`
	M string `json:"m,omitempty"`
	// B is set for what the last turn brought: it is to be seen once
	// fewer than B of that turn's lines are still to be posted.
	B int `json:"b,omitempty"`

	at int // while the turn runs: the lines it waits for, and one
}

// hold keeps h, once lines of the turn's lines are posted. What is kept
// already stays where it is, but a status or picture is now the last.
func (m *machine) hold(h held, lines int) {
	if h.W == "" {
		return
	}
	same := func(x held) bool { return x.O == h.O && x.W == h.W && x.M == h.M }
	if i := slices.IndexFunc(m.s.H, same); i >= 0 {
		if x := m.e.held(h); x == nil || x.Kind != MediaMotto && x.Kind != MediaProfile {
			return
		}
		m.drop(i)
	}
	h.at = lines + 1
	m.s.H = append(m.s.H, h)
}

// drop lets go of what is held at i.
func (m *machine) drop(i int) {
	copy(m.s.H[i:], m.s.H[i+1:])
	m.s.H = m.s.H[:len(m.s.H)-1]
	if i < m.s.K {
		m.s.K--
	}
}

// held is h's media, nil for none.
func (e *Engine) held(h held) *Media {
	if i, ok := e.media[h.M]; ok && h.M != "" {
		return &e.g.Media[i]
	}
	return nil
}

func (e *Engine) ref(who int) string {
	if who < 0 || who >= len(e.g.People) {
		return ""
	}
	return e.g.People[who].Ref
}

// met keeps that who is known, once the turn's next line is posted.
func (m *machine) met(who int) { m.hold(held{O: heldMet, W: m.e.ref(who)}, len(m.r.Lines)+1) }

// sent keeps media x, which who sends or adds to their profile with the
// turn's next line. What the player sends isn't kept.
func (m *machine) sent(who int, x *Media) {
	if who >= 0 && x.Ref != "" {
		m.met(who)
		m.hold(held{W: m.e.ref(who), M: x.Ref}, len(m.r.Lines)+1)
	}
}

// quiet does what of calls changes the profiles, or opens a place on the
// map, with no line.
func (m *machine) quiet(calls []Call) {
	m.place(calls)
	for _, c := range calls {
		switch c.Method {
		case "SetPackageViaContainer", "RemovePackageViaContainer":
			if c.Pack < 0 {
				continue
			}
			x := &m.e.g.Media[c.Pack]
			h := held{O: heldQuiet, W: m.e.ref(x.Who), M: x.Ref}
			if c.Method == "SetPackageViaContainer" {
				m.hold(h, len(m.r.Lines))
				continue
			}
			for i := len(m.s.H) - 1; i >= 0; i-- {
				if y := m.s.H[i]; y.W == h.W && y.M == h.M {
					m.drop(i)
				}
			}
		case "SetCharacterProfilePublic":
			m.hold(held{O: heldPublic, W: m.e.ref(c.Whom)}, len(m.r.Lines))
		}
	}
}

// settled is what of the turn's is held, now that its lines are counted.
func (m *machine) settled() {
	for i := range m.s.H {
		if h := &m.s.H[i]; h.at > 0 {
			h.B, h.at = max(len(m.r.Lines)-h.at+2, 1), 0
		}
	}
}

// words are what is said for what a contact has.
var words = map[MediaKind]string{
	MediaPicture: "picture", MediaVideo: "video", MediaAudio: "voice message", MediaStory: "post", MediaLink: "link",
	MediaPictures: "pictures", MediaVideos: "videos", MediaAudios: "voice messages", MediaStories: "posts", MediaLinks: "links",
}

// file is one thing a character has given: its place in the state's
// list, and who gave it.
type file struct {
	who int
	x   *Media
}

// seen reads state b, of whose last turn left lines are still to be
// posted: the play, the characters met in order, and what they gave.
func (e *Engine) seen(b []byte, left int) (m *machine, met []int, files []file) {
	s, err := decode(b)
	if err != nil || s.E >= len(e.eps) {
		return nil, nil, nil
	}
	m = &machine{e: e, ep: &e.eps[s.E], s: s}
	s.H = slices.DeleteFunc(s.H, func(h held) bool { return h.B > 0 && left >= h.B })
	people := map[string]int{}
	for i, p := range e.g.People {
		if _, ok := people[p.Ref]; !ok {
			people[p.Ref] = i
		}
	}
	open := map[int]bool{}
	for _, h := range s.H {
		if i, ok := people[h.W]; ok && (h.O == heldPublic || e.g.People[i].Public) {
			open[i] = true
		}
	}
	for _, h := range s.H {
		who, ok := people[h.W]
		x := e.held(h)
		switch {
		case !ok:
		case h.O == heldMet:
			met = append(met, who)
		case x == nil, !m.shows(x), h.O == heldQuiet && !open[who], slices.ContainsFunc(files, func(f file) bool { return f.x == x && f.who == who }):
		default:
			files = append(files, file{who, x})
		}
	}
	files = slices.DeleteFunc(files, func(f file) bool { return !slices.Contains(met, f.who) })
	return m, met, files
}

// Contacts are the characters met by state b, as their profiles are now
// (story.Keeper).
func (e *Engine) Contacts(b []byte, left int) []story.Contact {
	m, met, files := e.seen(b, left)
	var out []story.Contact
	for _, who := range met {
		p := &e.g.People[who]
		c := story.Contact{Ref: p.Ref, Name: m.name(who), Status: m.text(p.Status), Picture: e.picture(p.Face)}
		if c.Name == "" || slices.ContainsFunc(out, func(o story.Contact) bool { return o.Name == c.Name }) {
			continue
		}
		n := 0
		for _, f := range files {
			switch f.x.Kind {
			case MediaMotto:
				if f.who == who {
					c.Status = cmp.Or(m.written(f.x), c.Status)
				}
				continue
			case MediaProfile:
				if f.who == who {
					c.Picture = cmp.Or(e.picture(e.fileOf(f.x).Pic), c.Picture)
				}
				continue
			}
			n++
			if f.who == who {
				c.Items = append(c.Items, story.ContactItem{N: n, Kind: cmp.Or(words[f.x.Kind], "item"), Title: m.title(f.x)})
			}
		}
		out = append(out, c)
	}
	return out
}

// shows reports whether posting x would show anything.
func (m *machine) shows(x *Media) bool {
	switch x.Kind {
	case MediaPicture, MediaProfile, MediaVideo, MediaAudio:
		return true
	}
	return m.written(x) != "" || slices.ContainsFunc(x.Parts, func(i int) bool { return m.shows(&m.e.g.Media[i]) })
}

// title is what media x is called: its own title, else its headline.
func (m *machine) title(x *Media) string {
	for _, t := range []string{x.Title, x.Head} {
		if t, _, _ := strings.Cut(m.text(t), "\n"); t != "" {
			return t
		}
	}
	return ""
}

// ContactItem is item n, as Contacts number them, of state b, posted
// again: false if there is none (story.Keeper).
func (e *Engine) ContactItem(b []byte, left, n int) (story.Result, bool) {
	m, _, files := e.seen(b, left)
	files = slices.DeleteFunc(files, func(f file) bool { return f.x.Kind == MediaMotto || f.x.Kind == MediaProfile })
	if m == nil || n < 1 || n > len(files) {
		return story.Result{}, false
	}
	f := files[n-1]
	m.post(&lane{K: ""}, f.who, f.x)
	return m.r, len(m.r.Lines) > 0
}
