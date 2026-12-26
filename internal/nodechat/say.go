package nodechat

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/robdevops/storyengine/story"
)

// The engine's own words, where the game's tables have none.
const (
	groupTag    = "[group chat] "
	hiddenTag   = "[private chat] "
	levelText   = "Mini-game skipped."
	puzzleText  = "Puzzle skipped."
	askNameText = "Your name?"
	askDialText = "Type the number to call."
	askAddText  = "Type the ID of the contact to add."
	askAnyText  = "Type your answer."
	wrongText   = "That isn't it."
	againText   = "Answer again"
	skipText    = "Skip this puzzle"
	typeText    = "Type an answer"
	lookText    = "Look at item "
	leaveText   = "Go on"
	viewText    = "View "
	pageText    = "The page: "
	defaultName = "you"
)

// line posts text, after what is left of the time since the last one,
// of which typing ms are the writer's.
func (m *machine) line(text string, typing int64) int {
	i := len(m.r.Lines)
	m.r.Lines = append(m.r.Lines, text)
	gap := max(m.now-m.last, 0)
	typing = min(typing, gap)
	var w []story.Span
	if gap > typing {
		w = append(w, story.Span{D: time.Duration(gap-typing) * time.Millisecond})
	}
	if typing > 0 || len(w) == 0 {
		w = append(w, story.Span{D: time.Duration(typing) * time.Millisecond, Typing: typing > 0})
	}
	m.r.Waits = append(m.r.Waits, w)
	m.last = max(m.now, m.last)
	return i
}

// own posts a line of the app's own.
func (m *machine) own(text string) int {
	i := m.line(text, 0)
	if m.r.System == nil {
		m.r.System = map[int]bool{}
	}
	m.r.System[i] = true
	return i
}

func (m *machine) show(i int, p Pic) { m.showNamed(i, m.e.picture(p)) }

// showNamed makes line i post the picture named name, if any.
func (m *machine) showNamed(i int, name string) {
	if name != "" {
		if m.r.Pictures == nil {
			m.r.Pictures = map[int]string{}
		}
		m.r.Pictures[i] = name
	}
}

// video makes line i, whose subtitles are the lines after it, play media
// x's video where it can be shown, posted with text.
func (m *machine) video(i int, x *Media, text string) {
	name := m.e.video(m.e.fileOf(x))
	if name == "" {
		return
	}
	v := story.Video{File: name, Text: text}
	if said := len(m.r.Lines) - 1 - i; m.e.native(x) {
		v.Heard = said
	} else {
		v.Along = said > 0
	}
	if m.r.Videos == nil {
		m.r.Videos = map[int]story.Video{}
	}
	m.r.Videos[i] = v
}

// sound makes line i, whose subtitles are the lines after it, play media
// x's sound clip where it can be, posted with text.
func (m *machine) sound(i int, x *Media, text string) {
	name := m.e.sound(m.e.fileOf(x).Sound)
	if name == "" {
		return
	}
	if m.r.Audio == nil {
		m.r.Audio, m.r.Clips = map[int]string{}, map[int]story.Clip{}
	}
	m.r.Audio[i] = name
	m.r.Clips[i] = story.Clip{Text: text, Along: len(m.r.Lines)-1 > i}
}

// tag is what a chat's lines start with: nothing in a chat with one.
func (m *machine) tag(k string) string {
	switch c := m.ep.chats[k]; {
	case c.hidden:
		return hiddenTag
	case c.group:
		return groupTag
	}
	return ""
}

// name is how character w is called now.
func (m *machine) name(w int) string {
	if w < 0 || w >= len(m.e.g.People) {
		return ""
	}
	p := m.e.g.People[w]
	term := cmp.Or(m.s.M[p.Ref], m.s.R[p.Ref], p.Name)
	if t, ok := m.e.o.Text(term); ok {
		return m.clean(t)
	}
	return ""
}

func (m *machine) by(k string, who int) string {
	if n := m.name(who); n != "" {
		return m.tag(k) + "**" + n + ":** "
	}
	return m.tag(k)
}

// say posts chat n of chat p.
func (m *machine) say(p *lane, n *Node) {
	text := m.text(n.Term)
	p.By, p.Len = n.Who+1, len([]rune(text))
	if text == "" {
		return
	}
	m.met(n.Who)
	_, typing := m.times(p, n)
	i := m.line(m.by(p.K, n.Who)+text, typing)
	if x := m.captioned(n); x >= 0 && m.fresh(x) {
		m.showNamed(i, m.shot(&m.e.g.Media[x]))
	}
}

// text is a term's text as it is shown.
func (m *machine) text(term string) string {
	t, ok := m.e.o.Text(term)
	if !ok {
		return ""
	}
	return m.clean(t)
}

const (
	maleMark, femaleMark = "{♂}", "{♀}"
	womanFlag            = "woman"
)

var (
	spriteTag = regexp.MustCompile(`<sprite name="([0-9A-Za-z]+)[^">]*">`)
	styleTag  = regexp.MustCompile(`</?(?:nobr|b|i|u|s|color|#[0-9A-Fa-f]{3,8}|size|link|sprite|font|mark|align|indent|line-height|material|alpha|cspace|voffset|sub|sup|noparse|marking)(?:[= ][^>]*)?>`)
	breakTag  = regexp.MustCompile(`[ \t]*<br */?>[ \t]*`)
	spaces    = regexp.MustCompile(`[ \t]+`)
)

// clean is text with the player's name and the dates put in, in the
// form for their gender, its emoji as characters and its styles gone.
func (m *machine) clean(t string) string {
	if a, ok := strings.CutPrefix(strings.TrimSpace(t), maleMark); ok {
		him, her, both := strings.Cut(a, femaleMark)
		t = him
		if _, woman := m.s.get(womanFlag); woman && both {
			t = her
		}
	}
	for _, k := range m.e.g.Marks {
		t = strings.ReplaceAll(t, k, cmp.Or(m.s.N, defaultName))
	}
	for _, k := range slices.Backward(slices.Sorted(maps.Keys(m.e.g.Dates))) { // the longer of two that start alike first
		if months := m.e.g.Dates[k]; strings.Contains(t, k) {
			d := m.e.o.Now()
			d = time.Date(d.Year(), d.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
			t = strings.ReplaceAll(t, k, d.Format("01/2006"))
		}
	}
	t = emoji(t)
	if strings.Contains(t, "<br") { // breakTag and spaces are slow to find nothing
		t = breakTag.ReplaceAllString(t, "\n")
	}
	t = styleTag.ReplaceAllString(t, "")
	if strings.Contains(t, "  ") || strings.Contains(t, "\t") {
		t = spaces.ReplaceAllString(t, " ")
	}
	return strings.TrimSpace(t)
}

// oddSprites are the sprites whose name isn't their emoji's: part of its
// code points, or a variant's.
var oddSprites = map[string]string{
	"FE0F": "\u2639\uFE0F", "2765": "\u2764\uFE0F", "1F3FC": "\U0001F4AA", "1F3FBE": "\U0001F91E", "1F3FCA": "\u270A",
	"1F9262": "\U0001F926\u200D\u2642\uFE0F", "1F9372": "\U0001F937\u200D\u2642\uFE0F",
	"1F575W": "\U0001F575\uFE0F\u200D\u2640\uFE0F",
}

// emoji is t with its sprites as the characters their names give: a
// code point in hex, one of four digits with 1F before it at times, and
// some with a letter or digit more for a variant.
func emoji(t string) string {
	return spriteTag.ReplaceAllStringFunc(t, func(s string) string {
		h := strings.ToUpper(spriteTag.FindStringSubmatch(s)[1])
		if e, ok := oddSprites[h]; ok {
			return e
		}
		if len(h) > 5 && strings.HasPrefix(h, "1F2") {
			h = h[2:]
		}
		n := 4
		if strings.HasPrefix(h, "1") {
			n = 5
		}
		if len(h) < n {
			return ""
		}
		v, err := strconv.ParseUint(h[:n], 16, 32)
		r := rune(v)
		switch {
		case err != nil || !unicode.IsPrint(r) && r != 0xFE0F:
			return ""
		case r >= 0x1F3FB && r <= 0x1F3FF, r == 0xFE0F:
			return "" // a colour of the one before, whose joining is lost
		case r == 0x261D || r == 0x2620 || r == 0x2640 || r == 0x2642 || r == 0x2714 || r == 0x2764:
			return string(r) + "\uFE0F"
		}
		return string(r)
	})
}

// aside is whether an answer is something the player does, not says.
func aside(t string) bool { return strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") }

// format is a term of the game's own words, its {0}, {1} filled, or
// else in ours.
func (m *machine) format(term, ours string, args ...string) string {
	t, ok := m.e.o.Text(term)
	if !ok || t == "" {
		t = ours
	}
	t = m.clean(t)
	for i, a := range args {
		t = strings.ReplaceAll(t, fmt.Sprintf("{%d}", i), a)
	}
	return t
}

func (m *machine) names(who []int) string {
	var out []string
	for _, w := range who {
		if n := m.name(w); n != "" {
			out = append(out, n)
		}
	}
	return strings.Join(out, ", ")
}

// event does one of a node's events.
func (m *machine) event(p *lane, x item, ev *Event) {
	tag := strings.TrimSpace(m.tag(p.K))
	if tag != "" {
		tag += " "
	}
	who := m.name(ev.Who)
	switch ev.Kind {
	case EventMedia:
		if i, ok := m.e.media[ev.Arg]; ok {
			m.media(p, ev.Who, &m.e.g.Media[i])
		}
	case EventStory:
		if i, ok := m.e.media[ev.Arg]; ok {
			x := &m.e.g.Media[i]
			who := ev.Who
			if who < 0 {
				who = x.Who
			}
			m.sent(who, x)
			m.profile(ev.Who, x)
		}
	case EventNewContact:
		m.met(ev.Who)
		term, ours := "Scripted/CharAddsPlayerFormat", "{0} added you."
		if x.Prev >= 0 && m.ep.Nodes[x.Prev].Kind == Reply {
			term, ours = "Scripted/PlayerAddsCharFormat", "You added {0}."
		}
		m.own(m.format(term, ours, who))
	case EventNewGroup:
		m.own(tag + m.format("Scripted/GroupChatStart", "{0} started a group chat.", who))
	case EventAdd:
		m.own(tag + m.format("Scripted/CharAddFormat", "{0} added {1}.", who, m.names(ev.Them)))
	case EventRemove:
		m.own(tag + m.format("Scripted/CharRemoveFormat", "{0} removed {1}.", who, m.names(ev.Them)))
	case EventLeave:
		m.own(tag + m.format("Scripted/CharLeaveFormat", "{0} left.", who))
	case EventGroupName:
		if term := m.ep.Names[ev.Arg]; term != "" {
			name := m.text(term)
			m.own(tag + m.format("Scripted/GroupNameChanged", "{0} named the group {1}.", who, name))
		}
	case EventSystem:
		partner := m.name(m.ep.chats[p.K].partner)
		switch ev.Arg {
		case "missedCall":
			m.own(m.format("Scripted/MissedCallFormat", "Missed call from {0}.", partner))
		case "notDelivered":
			m.own(m.format("Scripted/NotDeliveredMsgFormat", "Not delivered to {0}.", partner))
		}
	case EventGeneric:
		m.quiet(m.ep.Events[ev.Arg])
		for _, c := range m.ep.Events[ev.Arg] {
			switch {
			case c.Method == "ChangeIngameCharName" && c.Text != "" && c.Who >= 0:
				if m.s.M == nil {
					m.s.M = map[string]string{}
				}
				m.s.M[m.e.g.People[c.Who].Ref] = c.Text
			case c.Method == finish:
				m.finished(c.Ref)
			}
		}
	}
}

// media posts media package x, sent in chat p by who, -1 for the player,
// and keeps it.
func (m *machine) media(p *lane, who int, x *Media) {
	m.sent(who, x)
	m.post(p, who, x)
}

// post posts media package x, sent in chat p by who, -1 for the player.
func (m *machine) post(p *lane, who int, x *Media) {
	f := m.e.fileOf(x)
	by := m.by(p.K, who)
	if who < 0 {
		by = m.tag(p.K)
	}
	i := -1
	typing := ms(2 * m.e.g.Times.Action.mid())
	switch x.Kind {
	case MediaPicture, MediaProfile:
		if m.e.picture(f.Pic) == "" {
			by += "[picture, not shown here]"
		}
		i = m.line(strings.TrimSpace(by), typing)
		m.showNamed(i, m.shot(x))
	case MediaVideo:
		i = m.line(by+"[video, not shown here]", typing)
		m.show(i, f.Pic)
		m.said(f.Said)
		m.video(i, x, by+"[video]")
	case MediaAudio:
		i = m.line(by+"[voice message, not played here]", typing)
		m.said(f.Said)
		m.sound(i, x, by+"[voice message]")
	default:
		if t := m.written(x); t != "" {
			i = m.line(by+t, typing)
			m.show(i, f.Pic)
		}
		m.page(x)
		for _, j := range x.Parts {
			m.post(p, who, &m.e.g.Media[j])
		}
	}
	if who < 0 && i >= 0 {
		if m.r.Player == nil {
			m.r.Player = map[int]bool{}
		}
		m.r.Player[i] = true
	}
	p.By, p.Len = who+1, 0
}

// album posts the photos of x one right after the other, as one gallery,
// whose text is the words on its pages.
func (m *machine) album(x *Album) {
	var out []string
	for _, t := range x.Words {
		if t = m.text(t); t != "" {
			out = append(out, t)
		}
	}
	i := -1
	if len(out) > 0 {
		i = m.own(strings.Join(out, "\n"))
	}
	for _, j := range x.Photos {
		pic := m.e.fileOf(&m.e.g.Media[j]).Pic
		if m.e.picture(pic) == "" {
			continue
		}
		if i < 0 {
			i = m.line("", 0)
		}
		m.show(i, pic)
		i = -1
	}
}

// page posts the words on the page that link x opens.
func (m *machine) page(x *Media) {
	var out []string
	for _, t := range x.Page {
		if t = m.text(t); t != "" {
			out = append(out, t)
		}
	}
	if len(out) > 0 {
		m.own(pageText + strings.Join(out, " "))
	}
}

// written is a link's or note's headline and text.
func (m *machine) written(x *Media) string {
	var out []string
	for _, t := range []string{x.Head, x.Text} {
		if t == "" {
			continue
		}
		s, ok := m.e.o.Text(t)
		if !ok {
			s = t
			if !strings.Contains(t, "://") {
				continue // a term with no text
			}
		}
		if s = m.clean(s); s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, "\n")
}

// profile posts what a character adds to their profile.
func (m *machine) profile(who int, x *Media) {
	name := cmp.Or(m.name(who), m.name(x.Who))
	what := "posted on their profile"
	switch x.Kind {
	case MediaPicture, MediaPictures:
		what = "added a picture to their profile"
	case MediaVideo:
		what = "added a video to their profile"
	case MediaMotto:
		what = "changed their status"
	case MediaProfile:
		what = "changed their profile picture"
	}
	text := strings.TrimSpace(name + " " + what)
	if t := m.written(x); t != "" {
		text += ": " + t
	} else {
		text += "."
	}
	i := m.own(text)
	m.show(i, m.e.fileOf(x).Pic)
	m.video(i, x, text)
	m.page(x)
	for _, j := range x.Parts {
		if pic := m.e.fileOf(&m.e.g.Media[j]).Pic; !pic.None() {
			m.show(m.line("", 0), pic)
		} else if t := m.written(&m.e.g.Media[j]); t != "" {
			m.own(t)
		}
	}
}

// said posts what is said in a video or call that isn't played, at its
// own pace.
func (m *machine) said(l []Said) {
	at := 0.0
	for _, s := range l {
		text := m.text(s.Term)
		if text == "" {
			continue
		}
		if s.At > at {
			m.now += ms(s.At - at)
			at = s.At
		}
		name := ""
		if t, ok := m.e.o.Text(s.Name); ok && t != "" { // (else no more than a mark)
			name = "**" + m.clean(t) + ":** "
		}
		m.line(name+text, 0)
	}
	if n := len(l); n > 0 {
		m.now += ms(clamp(l[n-1].To-at, 0, 30))
	}
}

// blockade says a level is skipped, and shows what passing it gives.
func (m *machine) blockade(p *lane, n *Node) {
	if n.Op != blockNeed && n.Op != blockReward {
		return
	}
	m.own(levelText)
	if i, ok := m.e.media[n.Props.MediaName]; ok && n.Props.MediaName != "" {
		x := &m.e.g.Media[i]
		m.media(p, x.Who, x)
	}
}

// What a callback is to the player.
const (
	asksNothing = iota // it goes on, saying so if skip
	asksName
	asksDial
	asksAdd
	asksText
	asksSolve // a puzzle, passed once nothing else is left to do
	asksHub   // which of several things to look at, till going on
	asksView  // which of several views to look at, till the one that counts
	asksPick  // which of several things to send, till the right one
)

// puzzle is a callback as it is played here.
type puzzle struct {
	kind   int
	answer string // what must be typed, "" for anything
	term   bool   // the answer is a term
	media  string // the call it plays
	skip   bool   // says that it is skipped
}

// puzzle is what callback n asks of the player.
func (ep *episode) puzzle(n *Node) puzzle {
	c := ep.contact(n)
	var z puzzle
	for _, x := range c.Start {
		switch x.Method {
		case "EnableNameEntering":
			z.kind = asksName
		case "ActivatePhoneCall":
			z.media = x.Text
		case "PrepareMakingSuccessfullPhoneCall":
			z.media = x.Text
		case "SetCallTrigger":
			z.kind, z.answer = asksDial, x.Text
		case "SetCurrentValidId":
			z.kind, z.answer = asksAdd, x.Text
		case "EnableGenericInputContacter":
			z.kind, z.answer, z.term = asksText, c.Answer, c.Term
		}
	}
	if slices.ContainsFunc(n.Links, func(l Link) bool { return ep.Nodes[l.To].Kind == Void }) {
		z.kind = asksHub
	}
	if say, ok := skipped[c.Class]; ok && z.kind == asksNothing && z.media == "" {
		z.kind, z.skip = asksSolve, say && n.Arg == ""
	}
	if len(n.Views) > 0 {
		z.kind, z.skip = asksView, false
	}
	if n.Pick != nil {
		z.kind, z.skip = asksPick, false
	}
	return z
}

// skipped are the callbacks the player ends with a puzzle or by looking
// at something, and whether its skipping is said. A piece of one, which
// has a name of its own, is never said.
var skipped = map[string]bool{
	"NoteInvestigationState": true, "BotDechivreHandler": true, "DrawWithFriendsMainContactHandler": true,
	"GenericContactWatcher": true, "GenericContactWithAlternativeWatcher": true, "GenericActionedDecissionContact": true,
	"GenericContactSubStateWatcher": false,
}

func (m *machine) callback(p *lane, x item, n *Node) {
	z := m.ep.puzzle(n)
	c := m.ep.contact(n)
	m.quiet(c.Start)
	if z.kind == asksView || z.kind == asksPick {
		p.W, p.Z = x.N+1, false
		return
	}
	m.scene(p, n)
	yes := true
	switch {
	case z.kind == asksName && m.s.N != "":
	case z.kind == asksHub:
		if len(m.hub(x.N)) > 0 {
			p.W, p.Z = x.N+1, false
			return
		}
		m.leave(x.N)
		yes = false
	case z.kind == asksSolve && len(n.Links) == 0:
	case z.kind != asksNothing:
		// The story answers a wrong one itself, and asks again; after a
		// few the player can go past it.
		wrong, _ := m.s.get(m.wrongKey(x.N))
		p.W, p.Z = x.N+1, wrong >= patience
		return
	case c.Class == "GivenMetaProofContacter":
		yes = m.proof(c)
		if c.Closes {
			m.closeSet(p, c.Value)
		}
	case z.media != "":
		m.call(p, z.media)
	}
	m.settle(p, x, yes)
}

// shownKey is where the state keeps that a side scene's picture x was
// shown: by its place in the build, as its number among the media is
// another once more of them are read. Saves from before have the number,
// which says nothing now, so that one of theirs can be posted once more.
func shownKey(x *Media) string {
	p := x.Files[""].Pic
	return fmt.Sprintf("\x02shown:%s/%d/%d", p.File, p.Index, p.ID)
}

// fresh is whether a side scene's picture i wasn't shown yet, and keeps
// that it is now.
func (m *machine) fresh(i int) bool {
	k := shownKey(&m.e.g.Media[i])
	if _, ok := m.s.get(k); ok {
		return false
	}
	m.s.set(k, 1)
	return true
}

// maxCaption is the longest message that is a picture's caption, in
// characters, which every network takes.
const maxCaption = 1000

// captions is the message that says what callback n's one picture is: its
// partner's, that comes by itself once the picture is there, with nothing
// but time between; nil for none.
func (m *machine) captions(n *Node) *Node {
	if n.Kind != Callback || n.Pick != nil || len(n.Views) > 0 || len(n.Shows) != 1 {
		return nil
	}
	x := &m.e.g.Media[n.Shows[0]]
	if x.Kind != MediaPicture || m.e.picture(m.e.fileOf(x).Pic) == "" {
		return nil
	}
	for y := n; len(y.Links) == 1; {
		at := y.Links[0].To
		y = &m.ep.Nodes[at]
		switch {
		case len(y.From) != 1:
			return nil
		case y.Kind == Wait:
			continue
		case y.Kind != Chat || y.Who < 0 || y.Who != m.ep.chats[m.ep.key(at)].partner:
			return nil
		}
		if l := len([]rune(m.text(y.Term))); l == 0 || l > maxCaption {
			return nil
		}
		return y
	}
	return nil
}

// captioned is the side scene's picture that chat n is the caption of,
// -1 for none.
func (m *machine) captioned(n *Node) int {
	for y := n; len(y.From) == 1; {
		if y = &m.ep.Nodes[y.From[0]]; y.Kind == Wait {
			continue
		}
		if m.captions(y) == n {
			return y.Shows[0]
		}
		break
	}
	return -1
}

// scene posts what the side scene callback n of chat p waits for shows:
// a picture as the partner's, once, even if the scene comes back to it,
// and with the message about it if that follows by itself.
func (m *machine) scene(p *lane, n *Node) {
	if m.captions(n) != nil {
		return
	}
	if n.Album != nil {
		m.album(n.Album)
	}
	for _, i := range n.Shows {
		x := &m.e.g.Media[i]
		what := "Recording"
		switch who := m.ep.chats[p.K].partner; {
		case x.Kind == MediaPicture && !m.fresh(i):
			continue
		case x.Kind == MediaPicture && who >= 0:
			m.post(p, who, x)
			continue
		case x.Kind == MediaPicture:
			what = "Picture"
		case x.Kind == MediaVideo:
			what = "Video"
		case m.heard(x, what):
			continue
		}
		m.play(x, what)
	}
}

// heard posts the words of recording x, which the reader comes upon in a
// scene of its own, each in square brackets, and reports whether it has
// any. Its sound isn't posted: a chat's apps would show it as a voice
// message, and nobody in the chat sent it.
func (m *machine) heard(x *Media, what string) bool {
	from := len(m.r.Lines)
	m.said(m.e.fileOf(x).Said)
	for i := from; i < len(m.r.Lines); i++ {
		text := strings.Join(strings.Fields(strings.ReplaceAll(m.r.Lines[i], "**", "")), " ")
		if i == from {
			text = what + ": " + text
		}
		m.r.Lines[i] = "[" + text + "]"
	}
	return len(m.r.Lines) > from
}

// meanwhile posts the messages of callback n's other way, which are
// already there when it is over.
func (m *machine) meanwhile(n *Node) {
	stop := n.first()
	seen := map[int]bool{}
	for at := n.alt(); at >= 0 && at != stop && !seen[at]; at = m.ep.Nodes[at].first() {
		seen[at] = true
		if x := &m.ep.Nodes[at]; x.Kind == Chat {
			m.say(m.lane(m.ep.key(at)), x)
		}
	}
}

// finished goes on from the callbacks waiting for the component ref.
func (m *machine) finished(ref string) {
	for _, p := range m.s.P {
		if p.W > 0 && ref != "" && m.ep.contact(&m.ep.Nodes[p.W-1]).Ref == ref {
			m.solved(p, true)
		}
	}
}

// release passes the first puzzle that waits, now that there is nothing
// else to do.
func (m *machine) release() bool {
	for _, p := range m.s.P {
		if p.W == 0 {
			continue
		}
		n := &m.ep.Nodes[p.W-1]
		if m.ep.puzzle(n).skip {
			m.own(puzzleText)
		}
		if m.ep.contact(n).Class == "GenericContactWithAlternativeWatcher" && n.first() >= 0 {
			// The other way is what is written elsewhere meanwhile.
			m.meanwhile(n)
		}
		m.solved(p, true)
		return true
	}
	return false
}

// hubKey is where the state keeps what was looked at from callback i.
func hubKey(i int) string { return "\x02hub" + strconv.Itoa(i) }

// keep adds i to the state's list k.
func (m *machine) keep(k string, i int) {
	if m.s.L == nil {
		m.s.L = map[string][]int{}
	}
	m.s.L[k] = append(slices.Clone(m.s.L[k]), i)
}

// pickKey is where the state keeps what was wrongly sent at callback i.
func pickKey(i int) string { return "\x02pick" + strconv.Itoa(i) }

// picks are the things left to send at callback i, by name.
func (m *machine) picks(i int) []int {
	z := m.ep.Nodes[i].Pick
	var out []int
	for t := range z.Things {
		if !slices.Contains(m.s.L[pickKey(i)], t) {
			out = append(out, t)
		}
	}
	slices.SortStableFunc(out, func(a, b int) int {
		return cmp.Compare(fold(m.thing(z.Things[a])), fold(m.thing(z.Things[b])))
	})
	return out
}

// thing is the name of something to send.
func (m *machine) thing(t Thing) string { return cmp.Or(m.text(t.Term), m.clean(t.Term)) }

// send posts thing t of callback i as the player's, and goes on as the
// story does for it.
func (m *machine) send(p *lane, i, t int) {
	z := m.ep.Nodes[i].Pick
	to := p
	if _, ok := m.ep.chats[z.Chat]; ok {
		to = m.lane(z.Chat)
	}
	n := len(m.r.Lines)
	if m.post(to, -1, &m.e.g.Media[z.Things[t].Media]); len(m.r.Lines) == n {
		// Something the game draws itself.
		m.line(m.tag(to.K)+m.thing(z.Things[t]), 0)
		if m.r.Player == nil {
			m.r.Player = map[int]bool{}
		}
		m.r.Player[n] = true
	}
	if t != z.Right {
		m.keep(pickKey(i), t)
	} else {
		delete(m.s.L, pickKey(i))
	}
	m.solved(p, t == z.Right)
}

// hub are the things left to look at from callback i, each once.
func (m *machine) hub(i int) []int {
	return slices.DeleteFunc(m.ep.Nodes[i].normal(), func(t int) bool { return slices.Contains(m.s.L[hubKey(i)], t) })
}

// leave forgets what was looked at from callback i.
func (m *machine) leave(i int) { delete(m.s.L, hubKey(i)) }

// mayLeave is whether the player can go on from callback i before
// having looked at everything: its other way can ask for a count.
func (m *machine) mayLeave(i int) bool {
	alt := m.ep.Nodes[i].alt()
	if alt < 0 {
		return false
	}
	ask := m.ep.Nodes[alt].Arg
	if ask == "" {
		return true
	}
	for _, op := range []string{"==", "<=", ">=", ">", "<"} {
		if flag, num, ok := strings.Cut(ask, op); ok {
			return m.compare(flag, op+"_"+strings.TrimSpace(num))
		}
	}
	_, ok := m.s.get(ask)
	return ok
}

// settle goes on from callback x: along its first way if it went well,
// else the other; and along the only one if it has but one.
func (m *machine) settle(p *lane, x item, yes bool) {
	n := &m.ep.Nodes[x.N]
	to, alt := n.first(), n.alt()
	if !yes && alt >= 0 || to < 0 {
		to = alt
	}
	m.goOn(x, to)
}

// call posts the video or phone call ref.
func (m *machine) call(p *lane, ref string) {
	i, ok := m.e.media[ref]
	if !ok {
		m.own("Phone call.")
		return
	}
	x := &m.e.g.Media[i]
	who := x.Who
	if who < 0 {
		who = m.ep.chats[p.K].partner
	}
	what := "Phone call"
	if x.Kind == MediaVideo {
		what = "Video call"
	}
	if n := m.name(who); n != "" {
		what += ": " + n
	}
	m.play(x, what)
}

// play posts media x, a call or what a side scene shows, as a line that
// says what it is.
func (m *machine) play(x *Media, what string) {
	f := m.e.fileOf(x)
	how := " (not played here)"
	if len(f.Said) > 0 {
		how = " (as text)"
	}
	l := m.own(what + how)
	m.showNamed(l, m.shot(x))
	m.said(f.Said)
	m.video(l, x, what)
	m.sound(l, x, what)
}

// The questions of a proof, as the game numbers them.
const (
	proofName  = 4
	proofPath  = 5
	proofPearl = 6
)

// proof answers a question about the game itself. The player has bought
// nothing, and no hearts or coins are kept here.
func (m *machine) proof(c Contact) bool {
	switch c.Proof {
	case proofName:
		v, ok := m.e.o.Text(c.Value)
		if !ok {
			v = c.Value
		}
		a, b := []rune(m.s.N), []rune(m.clean(v))
		return len(a) > 0 && len(b) > 0 && unicode.ToLower(a[0]) == unicode.ToLower(b[0])
	case proofPath:
		for _, p := range m.s.P {
			if p.K == c.Value && p.Cur > 0 {
				// A chat that ends in a puzzle has it open still.
				return p.A == nil && p.W == 0 && len(p.Q) == 0 && m.ep.Nodes[p.Cur-1].Kind != Callback
			}
		}
	case proofPearl:
		op, ok := m.s.get(pearlKey(c.Value))
		return ok && (op == pearlOpen || op == pearlClose)
	}
	return false
}

// What an offer is.
const (
	offerReply = iota
	offerType
	offerAgain
	offerSkip
	offerLook
	offerLeave
	offerView
	offerOn
	offerPick
)

// offer is one thing the player can do.
type offer struct {
	p    *lane
	kind int
	node int // the answer
	site int // where it is offered
}

// offers are what the player can do now, each chat's in turn.
func (m *machine) offers() []offer {
	var out []offer
	typed := 0
	for _, p := range m.s.P {
		if p.W > 0 {
			switch i := p.W - 1; m.ep.puzzle(&m.ep.Nodes[i]).kind {
			case asksSolve:
				continue
			case asksHub:
				for _, t := range m.hub(i) {
					out = append(out, offer{p, offerLook, t, i})
				}
				if m.mayLeave(i) {
					out = append(out, offer{p, offerLeave, m.ep.Nodes[i].alt(), i})
				}
			case asksView:
				for v := range m.ep.Nodes[i].Views {
					out = append(out, offer{p, offerView, v, i})
				}
				out = append(out, offer{p, offerOn, 0, i})
			case asksPick:
				for _, t := range m.picks(i) {
					out = append(out, offer{p, offerPick, t, i})
				}
				if len(m.s.L[pickKey(i)]) >= patience {
					out = append(out, offer{p, offerSkip, 0, i})
				}
			default:
				if p.Z {
					out = append(out, offer{p: p, kind: offerAgain}, offer{p: p, kind: offerSkip})
				} else if typed++; typed == 1 {
					out = append(out, offer{p: p, kind: offerType})
				}
			}
		}
		if p.A != nil {
			for _, o := range m.replies(p) {
				out = append(out, offer{p, offerReply, o[0], o[1]})
			}
		}
	}
	return out
}

// replies are the answers open in chat p, each with where it is offered.
func (m *machine) replies(p *lane) [][2]int {
	var out [][2]int
	add := func(to []int, site int) {
		for _, t := range to {
			if r := m.reply(t, 0); r >= 0 && !slices.ContainsFunc(out, func(o [2]int) bool { return o[0] == r }) {
				out = append(out, [2]int{r, site})
			}
		}
	}
	n := &m.ep.Nodes[p.A.N]
	if n.Kind == Loop {
		l := m.left(n)
		if len(l) == 1 {
			// The last branch's answers, its other way's too.
			var to []int
			for _, k := range m.ep.Nodes[l[0]].Links {
				to = append(to, k.To)
			}
			add(to, p.A.N)
		} else {
			for _, b := range l {
				if x := &m.ep.Nodes[b]; m.inLoop(x, len(l)) && m.holds(x.Props.Ask) {
					add(x.normal(), p.A.N)
				}
			}
		}
	} else {
		if p.A.From >= 0 {
			add(m.ep.Nodes[p.A.From].normal(), p.A.From)
		}
		if len(out) == 0 {
			add([]int{p.A.N}, max(p.A.From, 0))
		}
		if len(out) == 0 {
			// Its condition isn't met, and nothing else is offered.
			out = append(out, [2]int{p.A.N, max(p.A.From, 0)})
		}
	}
	slices.SortStableFunc(out, func(a, b [2]int) int { return cmp.Compare(m.ep.Nodes[a[0]].X, m.ep.Nodes[b[0]].X) })
	return out
}

// reply is the answer node t gives: itself, or where its condition
// leads; -1 if it isn't to be offered.
func (m *machine) reply(t, depth int) int {
	n := &m.ep.Nodes[t]
	switch {
	case n.Kind == Reply && m.holds(n.Props.Ask):
		return t
	case n.Kind == Condition && depth < 8:
		yes := true
		switch n.Op {
		case condIf:
			_, yes = m.s.get(n.Flag)
		case condComplexIf:
			yes = m.compare(n.Flag, n.Arg)
		case condNode:
			_, yes = m.s.get("\x02" + n.Arg + "_" + n.Flag)
		}
		to := n.first()
		if !yes {
			to = n.alt()
		}
		if to >= 0 {
			return m.reply(to, depth+1)
		}
	}
	return -1
}

// to names chat p before one of its answers, when several chats wait.
func (m *machine) to(p *lane) string {
	c := m.ep.chats[p.K]
	if t := m.tag(p.K); t != "" {
		return t
	}
	if n := m.name(c.partner); n != "" {
		return n + ": "
	}
	return ""
}

func (m *machine) offerText(o offer) string {
	switch o.kind {
	case offerType:
		return typeText
	case offerAgain:
		return againText
	case offerSkip:
		return skipText
	case offerLook:
		return cmp.Or(m.spotName(m.ep.Nodes[o.node].Arg),
			lookText+strconv.Itoa(slices.Index(m.ep.Nodes[o.site].normal(), o.node)+1))
	case offerLeave, offerOn:
		return leaveText
	case offerView:
		return viewText + strconv.Itoa(o.node+1)
	case offerPick:
		return cmp.Or(m.thing(m.ep.Nodes[o.site].Pick.Things[o.node]), lookText+strconv.Itoa(o.node+1))
	}
	return cmp.Or(m.text(m.ep.Nodes[o.node].Term), "…")
}

// take does what the player chose.
func (m *machine) take(o offer) {
	p := o.p
	switch o.kind {
	case offerType, offerAgain:
		p.Z = false
		m.s.I = "+" + p.K
		return
	case offerSkip:
		if z := m.ep.Nodes[p.W-1].Pick; z != nil {
			m.send(p, p.W-1, z.Right)
			return
		}
		m.solved(p, true)
		return
	case offerPick:
		m.send(p, o.site, o.node)
		return
	case offerLook:
		m.keep(hubKey(o.site), o.node)
		p.W = 0
		m.goOn(alone(o.site), o.node)
		return
	case offerLeave:
		m.leave(o.site)
		p.W = 0
		m.goOn(alone(o.site), o.node)
		return
	case offerView:
		if n := &m.ep.Nodes[o.site]; o.node != n.View {
			m.play(&m.e.g.Media[n.Views[o.node]], m.offerText(o))
			return
		}
		m.scene(p, &m.ep.Nodes[o.site])
		m.solved(p, true)
		return
	case offerOn:
		// What is left to find there is shown all the same.
		n := &m.ep.Nodes[o.site]
		m.scene(p, n)
		for to := n.first(); to >= 0 && len(m.ep.Nodes[to].Views) > 0 && m.ep.Nodes[to].Flag == n.Flag; to = n.first() {
			n, p.W = &m.ep.Nodes[to], to+1
			m.scene(p, n)
		}
		m.solved(p, true)
		return
	}
	x := item{o.node, o.site, o.site}
	p.A = nil
	n := &m.ep.Nodes[o.node]
	if k := strconv.Itoa(m.s.E+1) + "_" + n.ID; m.e.asked[k] {
		m.s.set("\x02"+k, 1)
	}
	p.Cur, p.By, p.Len = o.node+1, 0, len([]rune(m.text(n.Term)))
	m.goOn(x, n.first())
}

// input asks chat p's typed answer.
func (m *machine) input(p *lane) *story.Input {
	in := &story.Input{Var: AnswerVar, Target: story.EngineGo, Reply: "$" + AnswerVar}
	switch m.ep.puzzle(&m.ep.Nodes[p.W-1]).kind {
	case asksName:
		in.Ask, in.Max = askNameText, nameLength
	case asksDial:
		in.Ask = askDialText
	case asksAdd:
		in.Ask = askAddText
	default:
		in.Ask = askAnyText
	}
	return in
}

// patience is how many wrong answers a puzzle takes, whose story has its
// own answer to them, before it can be skipped.
const patience = 3

// wrongKey is where the state keeps how many wrong answers callback i of
// this chapter got.
func (m *machine) wrongKey(i int) string { return fmt.Sprintf("\x02wrong%d_%d", m.s.E, i) }

// fold is a typed answer as it is compared.
func fold(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// answer takes the typed text at the open question.
func (m *machine) answer(text string) {
	p := m.s.typed()
	m.s.I = ""
	n := &m.ep.Nodes[p.W-1]
	z := m.ep.puzzle(n)
	if strings.TrimSpace(text) == "" {
		return // asked again
	}
	if z.kind == asksName {
		m.s.N = trimName(text)
		m.solved(p, true)
		return
	}
	want := m.want(z)
	switch {
	case want == "" || fold(text) == want || z.kind == asksDial && digits(want) != "" && digits(text) == digits(want):
		m.solved(p, true)
	case z.kind == asksText && n.alt() >= 0:
		wrong, _ := m.s.get(m.wrongKey(p.W - 1))
		m.s.set(m.wrongKey(p.W-1), wrong+1)
		m.solved(p, false)
	default:
		m.own(wrongText)
		p.Z = true
	}
}

func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
}

// want is the answer of z, as it is compared.
func (m *machine) want(z puzzle) string {
	want := z.answer
	if z.term {
		if t, ok := m.e.o.Text(want); ok {
			want = m.clean(t)
		}
	}
	return fold(want)
}

// solved goes on from the typed answer of chat p.
func (m *machine) solved(p *lane, yes bool) {
	x := alone(p.W - 1)
	z := m.ep.puzzle(&m.ep.Nodes[x.N])
	p.W, p.Z, p.By, p.Len = 0, false, 0, 0
	if yes && z.media != "" {
		m.call(p, z.media)
	}
	m.settle(p, x, yes)
}
