// Package story reads interactive stories written in Twee, the text form
// of Twine 1 and Tweego stories, with real-time delays and choices, and
// renders their passages one at a time for a chat to play.
//
// A story is passages, each starting with a ":: Name" line. Passage text
// is shown a line at a time; links move on: [[delay 2h|Target]] after a
// real-time wait, [[Target]] or [[text|Target]] at once, and choices
// (<<choice [[text|Target]]>>, or two or more plain links) for the reader
// to pick. Macros keep memory: <<set $v = 1>>, <<if …>>…<<elseif …>>…
// <<else>>…<<endif>>, <<silently>>…<<endsilently>>; <<display>> shows
// another passage, <<textinput>> asks for a typed answer and <<d id>>
// names a line's speaker. A passage with no links ends the story. See
// docs/bots/twee.md. Stories in some other formats, like a Unity game's
// SceneCanvas graphs (ParseSceneCanvas), are read as Twee.
package story

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// startLabel is Start's checkpoint label when StoryCheckpoints gives none.
const startLabel = "Start of Story"

// Story is a parsed story.
type Story struct {
	// Drafts says the story's lines edit messages already posted
	// (Result's Drafts), with struck-through words: it plays only where
	// the chat's network can do both.
	Drafts bool
	Title  string   // from the StoryTitle passage, or the caller's name, without a build stamp (Unstamped)
	Start  string   // the passage played first: Start, else the first
	Init   *Passage // StoryInit, run once before Start, if there is one
	Busy   *Passage // StoryBusy: posted at each delay of 30s or more, if there is one
	// BusyLong is StoryBusyLong: posted in place of Busy at a delay of an
	// hour or more, if there is one.
	BusyLong *Passage
	// BusyAlways is StorySettings' "busy: every delay": the busy line is
	// posted at every delay, however short. A waypoints story has it, as
	// its apps do.
	BusyAlways bool
	// BusyOwn is StorySettings' "busy: own only": no busy line is posted
	// at a delay, however long, unless its link has its own (OwnBusy).
	BusyOwn bool
	// BadBusy is a "busy:" value that is neither "every delay" nor "own
	// only", for Check to report; "" if there is none.
	BadBusy string
	Wait    *Passage // StoryWaiting: posted to remind a chat of a question unanswered, if there is one
	// Status is StoryStatus: what the story's app shows in a header,
	// posted with a question when it has changed, if there is one.
	Status *Passage
	// AfterEnd is StoryAfterEnd: what is posted after an ending, in
	// order, each so long after it, as an app's reminders to play again.
	AfterEnd []Later
	// badAfterEnd is why each line of StoryAfterEnd that looks like a
	// delay but isn't one, or has another link, is wrong, for Check.
	badAfterEnd []string
	// Checkpoints are where a story can be rewound to, from StoryCheckpoints,
	// in its order; Start is always the first, labelled startLabel
	// unless StoryCheckpoints gives it a label.
	Checkpoints []Link
	// Ends are the passages StoryEndings lists: the story ends at each,
	// whatever links it has, and its link's text, if any, names it.
	Ends []Link
	// sheets are the passages of Twine's own style sheet, by name; a
	// chat story is read without them (asChat).
	sheets []string
	// Speakers are the tags StorySpeakers names, by lowercase tag, and
	// the name each line in one is shown after: <alice>…</alice> is
	// "**Alice:** …".
	Speakers map[string]string
	// Plain is the name of the speaker whose lines have no tag, from a
	// StorySpeakers line with none (": Alice"), "" if not known. Where
	// the reader's own lines are posted beside them, each of these is
	// shown after it in bold, as a tagged line is.
	Plain string
	// EndMarks are StoryEndMarker's lines: a line that is one, case
	// aside, is never shown, and the story ends at its passage, unless a
	// link before it is taken.
	EndMarks []string
	// Joined is StorySettings' "choices: joined": only links joined by
	// "|" on one line, or <<choice>> links, are a choice; any other link
	// goes straight on, the first one taken winning.
	Joined bool
	// DefaultSpeaker is StorySettings' "default speaker: ID": a line in no
	// speaker's tag or <<d>> is that speaker's, unless it is wholly in
	// square brackets.
	DefaultSpeaker string
	// Player is StorySettings' "player speaker: ID": a line of that
	// speaker's, by tag, <<d>> or default speaker, is the reader's own,
	// posted as a chosen reply is; "" for none.
	Player string
	// NeverAsk is StorySettings' "never ask: $a, $b": the variables a
	// <<textinput>> is never asked for, like personal data; such a
	// <<textinput>> is left out, as if declined.
	NeverAsk map[string]bool
	// Kept is StorySettings' "kept: $a, $b": the variables the story
	// remembers across playthroughs, without their $, in order; a
	// chat keeps them through restarts and rewinds.
	Kept []string
	// Released is StorySettings' "released: DATE": when the story came
	// out, which orders the story list, oldest first; zero if it has
	// none, or its date can't be read, as BadReleased then says.
	Released time.Time
	// Category is StorySettings' "category: HEADING": the heading the
	// story is listed under, as written, its spaces made single; "" if
	// it has none.
	Category string
	// Timing is StorySettings' "pace: READ + TIME a character, …": its
	// author's own pace, how long a line takes to read, in place of the
	// engine's. Nil for DefaultTiming.
	Timing *Timing
	// BadPace is a "pace:" value ParseTiming can't read, and why, for
	// Check to report; "" if there is none.
	BadPace string
	// BadReleased is a "released:" value that isn't a date Released
	// takes, for Check to report; "" if there is none.
	BadReleased string
	// Formerly is StorySettings' "formerly: ID, ID": ids the story had
	// before, in lower case, whose saves it takes when no story has them.
	Formerly []string
	// Extras are the stories StoryExtras names that start at one of this
	// story's passages. Extra makes each a story.
	Extras   []ExtraStory
	Passages map[string]*Passage // by name
	Order    []string            // the passages' names in the file's order
	Twice    []string            // names defined more than once: the last definition is kept
	twiceAt  []*Passage          // for each of Twice, the later definition, where it is
	titleAt  *Passage            // the StoryTitle the title came from, if any
	// Skipped and Notes are what a story converted from another format
	// left out, as counts, without its text: Skipped what it couldn't
	// play, or a Twee file's header it read another way, which Check
	// reports, Notes what the engine ignores by design.
	Skipped []string
	Notes   []string
	// Derived is a line for each passage or setting made from the
	// story's game package, or not, and why, for storyengine check -v.
	Derived []string
	// Macros are the macros the story's app runs from its code, by
	// lowercase name: <<name n>> runs Macros[name] with the variables
	// and n, a whole number, where it is played. Set by the caller, from
	// the game package; nil for none.
	Macros map[string]Macro
	// Picture is the rule by which the story's app shows a picture in
	// place of a line, set by the caller, from the game package; nil for
	// none.
	Picture *Picture
	// Sound is how the story's app plays a sound clip, set by the caller,
	// from the game package; nil for none, when an <<audio>> is left out.
	Sound *Sound `json:"-"`
	// Videos is how the videos of an Engine's lines are read, set by the
	// caller; nil for none, when its lines are posted without them.
	Videos *Videos `json:"-"`
	// Engine plays the story, for a story interpreted while it is
	// played, set by the caller from the game package; nil for a story
	// of passages. Such a story has no Passages: its play, checks and
	// endings are the Engine's.
	Engine Engine `json:"-"`
	// EngineConf is what the caller learned to build Engine, which a
	// Snapshot keeps so a later load rebuilds it without learning again;
	// nil for none.
	EngineConf []byte `json:"-"`
	// Chat is the chat format's settings, for a story in it ("format:
	// chat"), whose Engine is a *ChatEngine; nil for any other.
	Chat     *ChatFormat `json:",omitempty"`
	chat     bool        // it is in the chat format (IsChat)
	brackets bool        // it decides in bracket lines, [if key] (ChatLogic)
	chatConf ChatFormat
	// Voices is how the story's app shows who says each line, with a
	// picture beside it, for a chat to show in its own way; nil for none,
	// when each line shows as the story has it.
	Voices *Voices
	// Map is the screen the story's app shows a map on, for the caller's
	// own use, set by the caller from the game package; nil for none.
	// Extra keeps it.
	Map any
	// cont is a passage split at a pause ([[delay 4m]] with no passage)
	// to the passage made of what follows it.
	cont map[string]string
}

// Later is a post StoryAfterEnd makes: Passage, made of its lines
// between two delays, is rendered as the story ends, and posted After the
// ending, the delays before it added up.
type Later struct {
	After   time.Duration
	Passage *Passage
}

// afterEnd reads StoryAfterEnd: a line that is only a delay link with no
// passage, "[[delay 2h]]", adds its length, and the lines between two
// such delays are a post. It is the posts, and why each of its lines that
// looks like a delay but isn't one, or has another link, is wrong.
func afterEnd(p *Passage) ([]Later, []string) {
	var out []Later
	var bad []string
	var total time.Duration
	var part []string
	flush := func() {
		if body := strings.Join(part, "\n"); strings.TrimSpace(body) != "" {
			out = append(out, Later{After: total, Passage: &Passage{Name: p.Name, Body: body, Line: p.Line, File: p.File}})
		}
		part = nil
	}
	for line := range strings.SplitSeq(p.Body, "\n") {
		t := strings.TrimSpace(line)
		if inner, ok := strings.CutPrefix(t, "[["); ok && strings.HasSuffix(inner, "]]") {
			inner = strings.TrimSuffix(inner, "]]")
			d, isDelay, err := delayLink(inner)
			if strings.ContainsAny(inner, "|^[]") || strings.Contains(inner, "->") || strings.Contains(inner, "<-") {
				d, isDelay, err = 0, false, nil
			}
			switch {
			case err != nil:
				bad = append(bad, err.Error())
				continue
			case isDelay:
				flush()
				total += d
				continue
			}
		}
		if len(scanLinks(line)) > 0 {
			bad = append(bad, "a link that isn't a delay, never followed")
		}
		part = append(part, line)
	}
	flush()
	return out, bad
}

// Macro is a macro the story's app runs from its code: it changes v as
// the app's code does with n; an error leaves v as it was.
type Macro func(v Vars, n int) error

// Picture is the rule by which the story's app shows a picture: a line
// with Marker in it shows the picture Choose chooses for the variables
// as its passage ends, with the line's text, Marker left out. Open reads
// a picture's file. Slow is set when Open takes long, as decoding a
// picture from a game's build does: a server then reads a picture ahead
// of its line, and not while it holds its lock. Only a line's own
// picture is read ahead, so a story with Slow set is to have no Voices,
// whose pictures would be posted without them. Files, if known,
// lists the results Choose can give.
type Picture struct {
	Marker string
	Choose func(v Vars) (string, error)
	Open   func(name string) ([]byte, error)
	Slow   bool
	Files  []string
}

// Sound reads the sound clips the story's <<audio NAME>> macros play:
// Open reads clip NAME's file from the game package.
type Sound struct {
	Open func(name string) ([]byte, error)
}

// Clip is what a line whose sound clip can be left out says of it.
type Clip struct {
	// Text is the line's text when the clip is posted, in place of its
	// own; "" keeps that.
	Text string `json:"t,omitempty"`
	// Along is set if the lines after it are read along with it, as its
	// subtitles: they don't wait for it.
	Along bool `json:"a,omitempty"`
}

// Videos reads the videos an Engine's lines play (Result's Videos): Open
// reads the video named, of at most most bytes, whole into memory. It is
// called anew each time, so a video put in place since is found. Its
// error is ErrNoVideo, ErrLargeVideo or another.
type Videos struct {
	Open func(name string, most int64) ([]byte, error)
	// Source is the package they are of, as the program that made the
	// Videos names it.
	Source string
}

// Errors of Videos.Open.
var (
	ErrNoVideo    = errors.New("no such video")
	ErrLargeVideo = errors.New("a video larger than asked for")
)

// Video is a video a line plays, where it can be shown.
type Video struct {
	File string `json:"f"` // as Story.Videos opens it
	// Text is the line's text when the video is posted, in place of its
	// own, whose picture is then left out.
	Text string `json:"t,omitempty"`
	// Heard is how many of the lines after it are what is said in it,
	// left out when it is posted.
	Heard int `json:"h,omitempty"`
	// Along is set if the lines after it are read along with it, as
	// subtitles in another language than its own: they don't wait for it.
	Along bool `json:"a,omitempty"`
}

// Origin is the passage the passage name was split from at a pause, or
// name itself if it is no such part.
func (s *Story) Origin(name string) string {
	for range len(s.cont) {
		from := ""
		for k, v := range s.cont {
			if v == name {
				from = k
				break
			}
		}
		if from == "" {
			return name
		}
		name = from
	}
	return name
}

// MacroUses is how many times the story's passages hold macro name,
// <<name …>>, its name in lowercase.
func (s *Story) MacroUses(name string) int {
	n := 0
	for _, p := range s.Passages {
		for _, pc := range splitShared(p.Body) {
			if m, _ := macroName(pc.text); pc.kind == "macro" && m == name {
				n++
			}
		}
	}
	return n
}

// HasPlayDelay reports whether the story has authored waits between passages.
func (s *Story) HasPlayDelay() bool {
	if s.Engine != nil {
		return true
	}
	for name, p := range s.Passages {
		if special[name] {
			continue
		}
		for _, link := range s.linksIn(s.upToMark(split(p.Body)), true) {
			if _, ok, _ := delayLink(link.Text); ok {
				return true
			}
		}
	}
	return false
}

// Imgs is the name of each picture the story's <<img>> macros show, once
// each, in order; for an engine story, every picture its Engine can show.
func (s *Story) Imgs() []string {
	pictures, _ := s.Media()
	return pictures
}

// Sounds is the name of each clip the story's <<audio>> macros play, once
// each, in order; for an engine story, every clip its Engine can play.
func (s *Story) Sounds() []string {
	_, sounds := s.Media()
	return sounds
}

// Media is Imgs and Sounds, the story read once for both.
func (s *Story) Media() (pictures, sounds []string) {
	if s.Engine != nil {
		pictures, sounds := s.Engine.Assets()
		return sortedOnce(pictures), sortedOnce(sounds)
	}
	for _, p := range s.Passages {
		for _, pc := range splitShared(p.Body) {
			if pc.kind != "macro" {
				continue
			}
			m, rest := macroName(pc.text)
			var to *[]string
			switch m {
			case "img":
				to = &pictures
			case "audio":
				to = &sounds
			default:
				continue
			}
			if name := imgName(rest); name != "" && !slices.Contains(*to, name) {
				*to = append(*to, name)
			}
		}
	}
	slices.Sort(pictures)
	slices.Sort(sounds)
	return pictures, sounds
}

// sortedOnce is names sorted, each once, in a new slice, with no empty
// name, as the Twee path has none.
func sortedOnce(names []string) []string {
	out := slices.DeleteFunc(slices.Clone(names), func(n string) bool { return n == "" })
	slices.Sort(out)
	return slices.Compact(out)
}

// AudioLines is how many of the story's lines hold an <<audio>>: a line
// with two is one.
func (s *Story) AudioLines() int {
	n := 0
	for _, p := range s.Passages {
		for line := range strings.SplitSeq(p.Body, "\n") { // a macro is on one line
			if slices.ContainsFunc(splitShared(line), func(pc piece) bool {
				m, _ := macroName(pc.text)
				return pc.kind == "macro" && m == "audio"
			}) {
				n++
			}
		}
	}
	return n
}

// MarkerLines is how many of the story's lines hold marker.
func (s *Story) MarkerLines(marker string) int {
	n := 0
	for _, p := range s.Passages {
		if !special[p.Name] {
			for line := range strings.SplitSeq(p.Body, "\n") {
				if strings.Contains(line, marker) {
					n++
				}
			}
		}
	}
	return n
}

// Value is text as a variable keeps it: a number if it is one, written
// plainly, else the text.
func Value(text string) any {
	if decimal.MatchString(text) {
		if f, err := strconv.ParseFloat(text, 64); err == nil {
			return f
		}
	}
	return text
}

// decimal is a number written plainly.
var decimal = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

// Continues reports whether passage to is what follows passage from's
// pause: from goes on in it.
func (s *Story) Continues(from, to string) bool { return from != "" && s.cont[from] == to }

// Passage is one passage: its name and its raw body.
type Passage struct {
	Name string
	Body string
	Line int    // the line its header is on, for messages
	File string // DerivedFile if it was made from a game package, else ""
}

// special are Twine's passages that are not part of the story's text.
var special = map[string]bool{
	"StoryTitle": true, "StoryAuthor": true, "StorySubtitle": true, "StoryIncludes": true,
	"StoryInit": true, "StoryMenu": true, "StorySettings": true, "StoryData": true,
	"StoryBusy": true, "StoryWaiting": true, "StoryCheckpoints": true, "StoryEndings": true,
	"StorySpeakers": true, "StoryEndMarker": true, "StoryBusyLong": true, "StoryExtras": true,
	"StoryStatus": true, "StoryAfterEnd": true,
}

// maxPassages and maxBody bound what a story may hold, so a bad file
// can't take all of memory.
const (
	maxPassages = 20000
	maxBody     = 64 << 10
)

// Parse reads a story from r. name is used as the title when the story has
// no StoryTitle passage.
func Parse(r io.Reader, name string) (*Story, error) {
	return ParseLayered(r, name, nil)
}

// ParseLayered is Parse with derived, if it isn't nil, the passages made
// from the story's game package (Derived), read over the story's own:
// they replace any of the same name.
func ParseLayered(r io.Reader, name string, derived io.Reader) (*Story, error) {
	return parseTwee(r, name, derived, false)
}

// ParseOwn is Parse for a story of an author's own, not a game's, which a
// line that opens a chat makes a chat story (IsChat).
func ParseOwn(r io.Reader, name string) (*Story, error) { return parseTwee(r, name, nil, true) }

func parseTwee(r io.Reader, name string, derived io.Reader, own bool) (*Story, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	src := string(b)
	s := &Story{Title: name, Passages: map[string]*Passage{}, chat: IsChat(src, own)}
	if own {
		s.Skipped = ownFaults(src)
	}
	if s.chat {
		with := ChatMacros(src)
		s.brackets = with != src
		src = with
	}
	s.chatConf.setReminders("")
	var title *Passage // the first StoryTitle, or the derived one
	if err := s.read(strings.NewReader(src), "", &title); err != nil {
		return nil, err
	}
	if derived != nil {
		if err := s.read(derived, DerivedFile, &title); err != nil {
			return nil, fmt.Errorf("derived: %v", err)
		}
	}
	s.titleAt = title
	if title != nil {
		for line := range strings.SplitSeq(title.Body, "\n") { // its first line with words
			if t := strings.TrimSpace(line); t != "" {
				s.Title = t
				break
			}
		}
	}
	s.Title, _ = Unstamped(s.Title)
	if err := s.splitPauses(); err != nil {
		return nil, err
	}
	s.Init = s.Passages["StoryInit"]
	s.Busy = s.Passages["StoryBusy"]
	s.BusyLong = s.Passages["StoryBusyLong"]
	s.Wait = s.Passages["StoryWaiting"]
	s.Status = s.Passages["StoryStatus"]
	if ae := s.Passages["StoryAfterEnd"]; ae != nil {
		s.AfterEnd, s.badAfterEnd = afterEnd(ae)
	}
	if s.Start = s.twineStart(); s.Start == "" && s.Passages["Start"] != nil {
		s.Start = "Start"
	} else if s.Start == "" {
		for _, name := range s.Order {
			if !special[name] {
				s.Start = name
				break
			}
		}
	}
	if s.Start == "" {
		return nil, fmt.Errorf("no passages")
	}
	s.Checkpoints = []Link{{Text: startLabel, Target: s.Start}}
	if cp := s.Passages["StoryCheckpoints"]; cp != nil {
		named := false // whether Start has been given a label
		labelled := labelledLinks(cp.Body)
		for _, l := range scanLinks(cp.Body) {
			if l.Target == s.Start {
				if text := strings.TrimSpace(l.Text); !named && text != "" && (text != l.Target || labelled[l.Target]) {
					s.Checkpoints[0].Text, named = text, true
				}
				continue
			}
			if s.Passages[l.Target] != nil && !slices.ContainsFunc(s.Checkpoints, func(c Link) bool { return c.Target == l.Target }) {
				s.Checkpoints = append(s.Checkpoints, Link{Text: strings.TrimSpace(l.Text), Target: l.Target})
			}
		}
	}
	if es := s.Passages["StoryEndings"]; es != nil {
		for _, l := range scanLinks(es.Body) {
			if s.Passages[l.Target] != nil && !slices.ContainsFunc(s.Ends, func(e Link) bool { return e.Target == l.Target }) {
				name := strings.TrimSpace(l.Text)
				if name == l.Target {
					name = "" // [[passage]]: no name
				}
				target := l.Target
				for s.cont[target] != "" { // split at a pause: it ends after the last part
					target = s.cont[target]
				}
				s.Ends = append(s.Ends, Link{Text: name, Target: target})
			}
		}
	}
	if xs := s.Passages["StoryExtras"]; xs != nil {
		for i, l := range scanLinks(xs.Body) {
			title := strings.TrimSpace(l.Text)
			if s.Passages[l.Target] == nil || special[l.Target] || title == "" ||
				slices.ContainsFunc(s.Extras, func(x ExtraStory) bool { return x.Target == l.Target }) {
				continue
			}
			s.Extras = append(s.Extras, ExtraStory{Link{Text: title, Target: l.Target, Reply: strings.TrimSpace(l.Reply)}, i + 1})
		}
	}
	if sp := s.Passages["StorySpeakers"]; sp != nil {
		for line := range strings.SplitSeq(sp.Body, "\n") {
			tag, name, ok := strings.Cut(line, ":")
			if ok && strings.TrimSpace(tag) == "" && strings.TrimSpace(name) != "" {
				s.Plain = strings.TrimSpace(name)
			}
			if ok && strings.TrimSpace(tag) != "" && strings.TrimSpace(name) != "" {
				if s.Speakers == nil {
					s.Speakers = map[string]string{}
				}
				s.Speakers[strings.ToLower(strings.TrimSpace(tag))] = strings.TrimSpace(name)
			}
		}
	}
	if em := s.Passages["StoryEndMarker"]; em != nil {
		for line := range strings.SplitSeq(em.Body, "\n") {
			if t := strings.TrimSpace(line); t != "" && !slices.Contains(s.EndMarks, t) {
				s.EndMarks = append(s.EndMarks, t)
			}
		}
	}
	if ss := s.Passages["StorySettings"]; ss != nil {
		for line := range strings.SplitSeq(ss.Body, "\n") {
			s.setting(line)
		}
	}
	if s.chat {
		return s.asChat(), nil
	}
	return s, nil
}

// setting reads a line of StorySettings, "key: value".
func (s *Story) setting(line string) {
	k, v, ok := strings.Cut(line, ":")
	k, v = strings.ToLower(strings.Join(strings.Fields(k), " ")), strings.TrimSpace(v)
	switch {
	case !ok:
	case k == "choices":
		s.Joined = strings.EqualFold(v, "joined")
	case k == "default speaker":
		s.DefaultSpeaker = strings.ToLower(v)
	case k == "player speaker":
		s.Player = strings.ToLower(v)
	case k == "never ask":
		for _, f := range strings.FieldsFunc(v, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(",", r) }) {
			if f = strings.TrimPrefix(f, "$"); f != "" {
				if s.NeverAsk == nil {
					s.NeverAsk = map[string]bool{}
				}
				s.NeverAsk[f] = true
			}
		}
	case k == "kept":
		for _, f := range strings.FieldsFunc(v, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(",", r) }) {
			if f = strings.TrimPrefix(f, "$"); f != "" && !slices.Contains(s.Kept, f) {
				s.Kept = append(s.Kept, f)
			}
		}
	case k == "formerly":
		s.Formerly = nil
		for _, f := range strings.FieldsFunc(v, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(",", r) }) {
			s.Formerly = append(s.Formerly, strings.ToLower(f))
		}
	case k == "busy":
		s.BusyAlways, s.BusyOwn, s.BadBusy = false, false, ""
		switch w := strings.ToLower(strings.Join(strings.Fields(v), " ")); w {
		case "every delay":
			s.BusyAlways = true
		case "own only":
			s.BusyOwn = true
		case "":
		default:
			s.BadBusy = v
		}
	case k == "pace":
		s.Timing, s.BadPace = nil, ""
		if t, err := ParseTiming(v); err == nil {
			s.Timing = &t
		} else {
			s.BadPace = strconv.Quote(clip(v)) + ": " + err.Error()
		}
	case k == "category":
		s.Category = strings.Join(strings.Fields(v), " ")
	case k == "released":
		s.Released, s.BadReleased = time.Time{}, ""
		if t, ok := ParseDate(v); ok {
			s.Released = t
		} else if v != "" {
			s.BadReleased = v
		}
	case k == "show countdown":
		s.chatConf.Countdown = settingOn(v)
	case k == "show time away":
		s.chatConf.TimeAway = settingOn(v)
	case k == "skip delays":
		s.chatConf.SkipDelays = settingOn(v)
	case k == "reminders":
		s.chatConf.setReminders(v)
	case k == "music":
		s.chatConf.Music = v
	case chatSkinKey.MatchString(k):
		s.chatConf.skin = append(s.chatConf.skin, [2]string{k, v})
	}
}

// settingOn reports whether a setting's value turns it on.
func settingOn(v string) bool { return strings.EqualFold(v, "on") }

// dateLayouts are the forms a "released:" date may take: ISO, the day
// before or after the month's name, in full or cut to three letters,
// and a year and month or a year alone, which stand for their first
// day.
var dateLayouts = []string{
	"2006-1-2", "2 January 2006", "2 Jan 2006", "January 2, 2006", "Jan 2, 2006",
	"January 2 2006", "Jan 2 2006", "2006-1", "January 2006", "Jan 2006", "2006",
}

// ParseDate reads a date as StorySettings' "released:" takes it, as in
// 2019-03-07, 7 March 2019, March 7, 2019, 2019-03 or 2019, case
// aside; a year before 1, or 0001-01-01, the zero time, isn't one.
func ParseDate(v string) (time.Time, bool) {
	v = strings.Join(strings.Fields(v), " ")
	for _, l := range dateLayouts {
		if t, err := time.Parse(l, v); err == nil && t.Year() >= 1 && !t.IsZero() { // the zero time is no date
			return t, true
		}
	}
	return time.Time{}, false
}

// labelledLinks is the targets of body's links written with their text
// apart, [[Start|Start]], unlike [[Start]], whose text is only its name.
func labelledLinks(body string) map[string]bool {
	out := map[string]bool{}
	for _, pc := range splitShared(body) {
		if pc.kind == "link" && (strings.Contains(pc.text, "|") || strings.Contains(pc.text, "->") || strings.Contains(pc.text, "<-")) {
			out[parseLink(pc.text).Target] = true
		}
	}
	return out
}

// appEndMark is the end marker the apps' own engine has, game over
// written as one word, with or without an underscore between, or as the
// one translation that writes it, Korean, with a space between or none.
var appEndMark = regexp.MustCompile(`(?i)^(game_?over|게임 ?오버)$`)

// endMark reports whether line, as rendered, is one of s's EndMarks, or
// the end marker the apps' own engine has (appEndMark): the whole line,
// case, bold and italics aside.
func (s *Story) endMark(line string) bool {
	t := strings.TrimSpace(strings.Trim(strings.TrimSpace(line), "*_"))
	if !s.chat && appEndMark.MatchString(strings.Join(strings.Fields(t), " ")) {
		return true
	}
	for _, m := range s.EndMarks {
		if strings.EqualFold(t, m) {
			return true
		}
	}
	return false
}

// DerivedFile is how the passages made from a game package are marked,
// for messages.
const DerivedFile = "derived"

// layer ranks the files a passage may come from.
var layer = map[string]int{"": 0, DerivedFile: 1}

// read adds the passages in r to s. In one file, a later passage of the
// same name replaces the earlier, as in Tweego, and is noted in Twice;
// a derived one replaces the story's own silently. title is the passage
// giving the title: the story's first StoryTitle, or a derived one.
func (s *Story) read(r io.Reader, file string, title **Passage) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	var cur *Passage
	var body strings.Builder
	mine := map[string]bool{}
	flush := func() {
		if cur != nil {
			cur.Body = strings.TrimRight(body.String(), "\n")
			body.Reset()
		}
	}
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if n == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		if strings.HasPrefix(line, "::") {
			flush()
			name, fixed := passageName(line[2:])
			where := fmt.Sprintf("line %d", n)
			if file != "" {
				where = file + " " + where
			}
			if name == "" {
				// As an app reading Twee has it: left out, with its text.
				s.Skipped = append(s.Skipped, where+": a passage with no name, left out with its text")
				cur = nil
				continue
			}
			if fixed {
				s.Skipped = append(s.Skipped, where+": a passage's name starts with \"[[\", read without it")
			}
			if len(s.Passages) >= maxPassages {
				return fmt.Errorf("line %d: more than %d passages", n, maxPassages)
			}
			cur = &Passage{Name: name, Line: n, File: file}
			if sheetTag.MatchString(line) {
				s.sheets = append(s.sheets, name)
			}
			if name == "StoryTitle" && (*title == nil || layer[file] > layer[(*title).File]) {
				*title = cur
			}
			switch {
			case mine[name]: // as Tweego does: the later one replaces it
				s.Twice = append(s.Twice, name)
				s.twiceAt = append(s.twiceAt, cur)
			case s.Passages[name] == nil:
				s.Order = append(s.Order, name)
			}
			mine[name] = true
			s.Passages[name] = cur
			continue
		}
		if cur == nil {
			continue // anything before the first passage is ignored
		}
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "//") {
			line = "" // a comment line, as apps reading Twee have it: shown as nothing
		}
		if strings.HasPrefix(line, `\::`) {
			line = line[1:] // Twine's export of a line that starts with "::"
		}
		if body.Len()+len(line) > maxBody {
			return fmt.Errorf("line %d: passage %q is over %d KB", n, clip(cur.Name), maxBody>>10)
		}
		body.WriteString(line)
		body.WriteByte('\n')
	}
	if err := sc.Err(); err != nil {
		return err
	}
	flush()
	return nil
}

// Ending is passage's entry in StoryEndings, if it is listed there; or a
// chat story's [ending] whose title only play shows, as it has a variable.
func (s *Story) Ending(passage string) (Link, bool) {
	i := slices.IndexFunc(s.Ends, func(e Link) bool { return e.Target == passage })
	if i < 0 {
		title, ok := strings.CutPrefix(passage, chatEnd)
		if _, chat := s.Engine.(*ChatEngine); chat && ok && title != "" {
			return Link{Text: title, Target: passage}, true
		}
		return Link{}, false
	}
	return s.Ends[i], true
}

// Checkpoint is the checkpoint named passage is, if it is one.
func (s *Story) Checkpoint(passage string) (Link, bool) {
	i := slices.IndexFunc(s.Checkpoints, func(c Link) bool { return c.Target == passage })
	if i < 0 {
		return Link{}, false
	}
	return s.Checkpoints[i], true
}

// ExtraStory is a story StoryExtras names, a link: its text the story's
// title, its target the passage it starts at, and its Reply, after a
// "^", the line the naming story's endings offer it with. Place is its
// link's place in StoryExtras, from 1, those left out counted, so a
// story's languages' extras keep their places if one leaves a link out.
type ExtraStory struct {
	Link
	Place int
}

// Extra is s's extra story i (Extras) as a story of its own: s's
// passages, started at its passage, after StoryInit, titled with its
// title, its checkpoints those of s it can reach, its start first. It
// has no extras of its own.
func (s *Story) Extra(i int) *Story {
	if t := s.tweeChat(); t != nil {
		x := t.s.Extra(i).asChat()
		if e, ok := s.Engine.(*ChatEngine); ok {
			x.Engine.(*ChatEngine).Lang = e.Lang
		}
		x.Picture, x.Sound, x.Videos = s.Picture, s.Sound, s.Videos
		return x
	}
	x := *s
	e := s.Extras[i]
	x.Title, x.Start, x.Extras = e.Text, e.Target, nil
	x.Checkpoints = []Link{{Text: startLabel, Target: e.Target}}
	reach, _ := x.reach()
	for _, cp := range s.Checkpoints {
		switch {
		case cp.Target == e.Target && cp.Text != "" && cp.Target != s.Start:
			x.Checkpoints[0].Text = cp.Text
		case cp.Target != e.Target && reach[cp.Target]:
			x.Checkpoints = append(x.Checkpoints, cp)
		}
	}
	return &x
}

// Reachable is the passages a link leads to from Start, whatever
// branches are taken, with Start and StoryInit, and those a reached
// passage shows with <<display>>. Links out of StoryInit, only
// run, and out of an ending StoryEndings lists are not followed.
func (s *Story) Reachable() map[string]bool {
	linked, shown := s.reach()
	for name := range shown {
		linked[name] = true
	}
	return linked
}

// reach is the passages a link leads to from Start, as Reachable, and
// those only shown in another with <<display>>.
func (s *Story) reach() (linked, shown map[string]bool) {
	w := s.walk()
	return w.linked, w.shown
}

// reached is what a walk from Start found: the passages reach finds, and
// whether each it followed the links of has any, so that Endings need
// not find them again.
type reached struct {
	linked, shown map[string]bool
	linkless      map[string]bool // each passage whose links were followed: whether it had none
}

// walk is reach, with whether each passage followed has links.
func (s *Story) walk() reached {
	linked, shown, linkless := map[string]bool{s.Start: true}, map[string]bool{}, map[string]bool{}
	todo := []string{s.Start}
	if s.Init != nil {
		linked[s.Init.Name] = true
	}
	for len(todo) > 0 {
		name := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		p := s.Passages[name]
		if _, end := s.Ending(name); p == nil || end {
			continue
		}
		for _, d := range s.displayed(p.Body, 0) {
			shown[d] = true
		}
		links := s.links(p.Body)
		linkless[name] = len(links) == 0
		for _, l := range links {
			if !linked[l.Target] {
				linked[l.Target] = true
				todo = append(todo, l.Target)
			}
		}
	}
	for name := range linked {
		delete(shown, name)
	}
	return reached{linked: linked, shown: shown, linkless: linkless}
}

// maxDisplay is how deep <<display>> nests: one deeper shows nothing,
// so a passage that shows itself can't loop.
const maxDisplay = 8

// displayMacro is <<display Name>>, the name quoted or not.
var displayMacro = regexp.MustCompile(`<<\s*display\s+([^>]*?)\s*>>`)

// displayName is the passage a <<display>> macro's argument names.
func displayName(arg string) string {
	arg = strings.TrimSpace(arg)
	if len(arg) >= 2 && strings.IndexByte(`"'`, arg[0]) >= 0 && arg[len(arg)-1] == arg[0] {
		arg = arg[1 : len(arg)-1]
	}
	return strings.TrimSpace(arg)
}

// expand is body with each <<display Name>> replaced by passage Name's
// body, itself expanded, as if written there; one naming no passage, or
// nested past maxDisplay, by nothing.
//
// No more than 1,000 are shown, and 1 MB: passages that show each other
// could grow without end.
func (s *Story) expand(body string, depth int) string {
	n, size := 0, 0
	return s.expandUpTo(body, depth, &n, &size)
}

func (s *Story) expandUpTo(body string, depth int, n, size *int) string {
	if !strings.Contains(body, "display") {
		return body
	}
	return displayMacro.ReplaceAllStringFunc(body, func(m string) string {
		p := s.Passages[displayName(displayMacro.FindStringSubmatch(m)[1])]
		if p == nil || depth >= maxDisplay {
			return ""
		}
		*n++
		if *n > 1000 {
			return ""
		}
		*size += len(p.Body)
		if *size > 1e6 {
			return ""
		}
		return s.expandUpTo(p.Body, depth+1, n, size)
	})
}

// displayed is the passages body shows with <<display>>, at any depth.
func (s *Story) displayed(body string, depth int) []string {
	var out []string
	for ; depth < maxDisplay && body != ""; depth++ {
		var next strings.Builder // what the passages first shown at this depth hold
		for _, m := range displayMacro.FindAllStringSubmatch(body, -1) {
			if p := s.Passages[displayName(m[1])]; p != nil && !slices.Contains(out, p.Name) {
				out = append(out, p.Name)
				next.WriteString(p.Body + "\n")
			}
		}
		body = next.String()
	}
	return out
}

// splitPauses splits each passage at its pauses, outside any <<if>>:
// a delay link with no passage, "[[delay 4m]]" or "[[delay 4m^Bob is
// away]]", becomes a link to a new passage, "Name ~1", holding what
// follows it, as an app reading Twee pauses there and goes on.
func (s *Story) splitPauses() error {
	origin := map[string]string{} // a passage made here → the one it came from
	count := map[string]int{}
	for i := 0; i < len(s.Order); i++ {
		name := s.Order[i]
		p := s.Passages[name]
		if special[name] || p == nil {
			continue
		}
		at, end, inside, ok := pauseAt(p.Body)
		if !ok {
			continue
		}
		if len(s.Passages) >= maxPassages {
			return fmt.Errorf("more than %d passages", maxPassages)
		}
		base := name
		if o := origin[name]; o != "" {
			base = o
		}
		next := ""
		for next == "" || s.Passages[next] != nil {
			count[base]++
			next = base + " ~" + strconv.Itoa(count[base])
		}
		rest := p.Body[end:]
		line := p.Line + 1 + strings.Count(p.Body[:end], "\n")
		if r, ok := strings.CutPrefix(rest, "\n"); ok {
			rest, line = r, line+1
		}
		p.Body = p.Body[:at] + "[[" + inside + "|" + next + "]]"
		s.Passages[next] = &Passage{Name: next, Body: rest, Line: line - 1, File: p.File} // as if its header were just before what follows
		s.Order = slices.Insert(s.Order, i+1, next)
		origin[next] = base
		if s.cont == nil {
			s.cont = map[string]string{}
		}
		s.cont[name] = next
	}
	return nil
}

// pauseAt finds body's first pause outside an <<if>> and <<silently>>:
// a link whose text is a delay, with no passage. at and end are where
// the link starts and ends, inside its inside.
//
// A pause's link text, trimmed and lower-cased, starts with "delay"
// (delayLink). Only ASCII letters lower-case to those letters, and
// lower-casing turns no other rune into a space, so a body with no
// "[[" followed by spaces and "delay", in any case, has no pause: it is
// skipped without the regex. The matches are walked one at a time,
// stopping at the first pause.
func pauseAt(body string) (at, end int, inside string, ok bool) {
	if !mayPause(body) {
		return 0, 0, "", false
	}
	depth, silent := 0, 0
	for pos := 0; pos < len(body); {
		m := macroOrLink.FindStringSubmatchIndex(body[pos:])
		if m == nil {
			break
		}
		for i := range m {
			if m[i] >= 0 {
				m[i] += pos
			}
		}
		pos = m[1] // every match is at least two bytes long
		switch {
		case m[2] >= 0:
			switch name, _ := macroName(body[m[2]:m[3]]); name {
			case "if":
				depth++
			case "endif":
				depth = max(depth-1, 0)
			case "silently":
				silent++
			case "endsilently":
				silent = max(silent-1, 0)
			}
		case m[4] >= 0 && depth == 0 && silent == 0:
			in := body[m[4]:m[5]]
			if strings.Contains(in, "[[") || strings.Contains(in, "|") || strings.Contains(in, "->") || strings.Contains(in, "<-") {
				continue
			}
			text, _, _ := strings.Cut(in, "^")
			if _, delay, _ := delayLink(text); delay {
				return m[0], m[1], in, true
			}
		}
	}
	return 0, 0, "", false
}

// mayPause reports whether body has a "[[" followed by spaces (as
// strings.TrimSpace reads them) and "delay" in any mix of ASCII case,
// which every pause has: at any "[[", not only one a link starts at.
func mayPause(body string) bool {
	for i := 0; ; {
		j := strings.Index(body[i:], "[[")
		if j < 0 {
			return false
		}
		i += j + 1 // "[[[" has a "[[" at the next byte too
		t := strings.TrimLeftFunc(body[i+1:], unicode.IsSpace)
		if len(t) >= 5 && t[0]|0x20 == 'd' && t[1]|0x20 == 'e' && t[2]|0x20 == 'l' && t[3]|0x20 == 'a' && t[4]|0x20 == 'y' {
			return true
		}
	}
}

// sheetTag is the tag of the passage Twine keeps its own style sheet in.
var sheetTag = regexp.MustCompile(`\[(?:[^\]]*\s)?stylesheet(?:\s[^\]]*)?\]`)

// passageName is a header's name: the text after "::", without the
// [tags] and {metadata} Twee allows after it. A name written as a link,
// "[[Name", a typo an app reading Twee reads past, is read without the
// "[[" (and a "]]" after it): fixed says so. A "\" keeps the character
// after it in the name, as Twine writes a name with brackets.
func passageName(h string) (name string, fixed bool) {
	h = strings.TrimSpace(h)
	if rest, ok := strings.CutPrefix(h, "[["); ok {
		h, fixed = strings.TrimSpace(rest), true
		if i := strings.Index(h, "]]"); i >= 0 {
			h = h[:i] + h[i+2:]
		}
	}
	var b strings.Builder
	keep := 0 // the length of b with what a "\" kept, blanks too
	for pos := 0; pos < len(h); pos++ {
		c := h[pos]
		if strings.IndexByte("[{", c) >= 0 {
			break
		}
		esc := strings.HasPrefix(h[pos:], `\`) && pos+1 < len(h) && strings.IndexByte(`[]{}\ `, h[pos+1]) >= 0
		if esc {
			pos++
		}
		if b.WriteByte(h[pos]); esc {
			keep = b.Len()
		}
	}
	h = b.String()
	return h[:keep] + strings.TrimRightFunc(h[keep:], unicode.IsSpace), fixed
}

// Endings is the passages that end the story that a player can reach:
// those StoryEndings lists, and those with no link, as written,
// whatever a branch would take, or none before an end marker
// (StoryEndMarker). Special passages are left out, and those only shown
// in another with <<display>>. A passage whose links are all in branches
// can end the story too, when none is taken, but only playing it shows
// whether it does; the play counts it once found. An engine story's are
// its Engine's.
func (s *Story) Endings() []string {
	if s.Engine != nil {
		return slices.Clone(s.Engine.Endings())
	}
	return s.endingsIn(s.walk())
}

// endingsIn is Endings, for a story that is no engine's, from a walk w
// of it.
func (s *Story) endingsIn(w reached) []string {
	var out []string
	for _, name := range s.Order {
		if special[name] || !w.linked[name] {
			continue
		}
		if _, end := s.Ending(name); end {
			out = append(out, name)
		} else if linkless, ok := w.linkless[name]; ok && linkless || !ok && s.ends(s.Passages[name].Body) {
			out = append(out, name)
		}
	}
	return out
}

// ends reports whether body, as written, has no link before an end
// marker, or none at all.
func (s *Story) ends(body string) bool {
	return len(s.links(body)) == 0
}

// MayEnd reports whether the story can end at the passage name: one
// Endings counts, or one whose links before an end marker are all in an
// <<if>>'s branches, which only playing shows. A play counts an ending
// it reached only while MayEnd holds, so one a newer story gave a link
// no longer counts. An engine story can end at its Engine's Endings.
func (s *Story) MayEnd(name string) bool {
	if s.Engine != nil {
		return slices.Contains(s.Engine.Endings(), name)
	}
	p := s.Passages[name]
	if p == nil || special[name] {
		return false
	}
	if _, end := s.Ending(name); end {
		return true
	}
	depth := 0
	for _, pc := range linksOut(s.played(p.Body)) {
		switch pc.kind {
		case "link":
			if depth == 0 {
				return false
			}
		case "macro":
			switch name, _ := macroName(pc.text); name {
			case "if":
				depth++
			case "endif":
				depth = max(depth-1, 0)
			case "choice", "textinput":
				if depth == 0 && len(s.linksIn([]piece{pc}, true)) > 0 {
					return false
				}
			}
		}
	}
	return true
}

// links is every link in body that play may take, whatever branch it is
// in: those before an end marker (StoryEndMarker), if it has one, and,
// with joined choices, those on its first line with a link outside any
// <<if>>; with those of the passages it shows with <<display>>.
func (s *Story) links(body string) []Link {
	return s.linksIn(s.played(body), true)
}

// played is body's pieces as played: with the passages it shows with
// <<display>>, up to its end marker, and, with joined choices, to the
// end of its first line with a link outside any <<if>>.
func (s *Story) played(body string) []piece {
	pcs := s.upToMark(split(s.expand(body, 0)))
	if s.Joined {
		pcs, _ = joinedCut(pcs)
	}
	return pcs
}

// linksIn is the links pcs hold: links, <<choice>>'s and <<textinput>>'s;
// asked, a <<textinput>> of a variable StorySettings says is never asked
// for is left out, as play leaves it.
func (s *Story) linksIn(pcs []piece, asked bool) []Link {
	var b strings.Builder
	for _, pc := range linksOut(pcs) {
		switch pc.kind {
		case "link":
			b.WriteString("[[" + pc.text + "]]")
		case "macro":
			switch name, rest := macroName(pc.text); name {
			case "choice":
				b.WriteString("<<" + pc.text + ">>")
			case "textinput":
				if in, ok := parseInput(rest); ok && (!asked || !s.NeverAsk[in.Var]) {
					b.WriteString("[[" + in.Text + "|" + in.Target + "]]")
				}
			}
		}
	}
	return scanLinks(b.String())
}

// linksOut is pcs without the <<textinput>>s in a <<silently>>, which
// play never asks.
func linksOut(pcs []piece) []piece {
	out := make([]piece, 0, len(pcs))
	silent := 0
	for _, pc := range pcs {
		if pc.kind == "macro" {
			switch name, _ := macroName(pc.text); name {
			case "silently":
				silent++
			case "endsilently":
				silent = max(silent-1, 0)
			case "textinput":
				if silent > 0 {
					continue
				}
			}
		}
		out = append(out, pc)
	}
	return out
}

// joinedCut is pcs as a story with joined choices plays them, as its
// apps do: up to and including the first line with a link outside any <<if>>,
// a pair of joined links being on one line; cut says whether anything
// after was cut.
func joinedCut(pcs []piece) (out []piece, cut bool) {
	depth, linked := 0, false
	for i, pc := range pcs {
		switch pc.kind {
		case "macro":
			switch name, _ := macroName(pc.text); name {
			case "if":
				depth++
			case "endif":
				depth = max(depth-1, 0)
			}
		case "link":
			linked = linked || depth == 0
		case "text", "verbatim":
			j := strings.IndexByte(pc.text, '\n')
			if !linked || j < 0 {
				continue
			}
			rest := false
			for _, after := range pcs[i+1:] {
				rest = rest || after.kind != "text" || strings.TrimSpace(after.text) != ""
			}
			if strings.TrimSpace(pc.text[j:]) != "" {
				rest = true
			}
			out = append(slices.Clip(pcs[:i]), piece{kind: pc.kind, text: pc.text[:j], stray: pc.stray})
			return out, rest
		}
	}
	return pcs, false
}

// upToMark is pcs up to the first end marker, a line that is one as
// written, tags aside; all of them if there is none.
func (s *Story) upToMark(pcs []piece) []piece {
	if len(s.EndMarks) == 0 {
		return pcs
	}
	for i, pc := range pcs {
		if pc.kind == "text" && slices.ContainsFunc(strings.Split(htmlTag.ReplaceAllString(pc.text, ""), "\n"), s.endMark) {
			return pcs[:i]
		}
	}
	return pcs
}

// Bracketed reports whether t is wholly in square brackets: the one it
// opens with closes at its end, with something between. A link, "[[…]]",
// is not, nor is "[Alice] and [Bob]".
func Bracketed(t string) bool {
	if len(t) <= 2 || t[0] != '[' || strings.HasPrefix(t, "[[") {
		return false
	}
	depth := 0
	for i := range len(t) {
		switch t[i] {
		case '[':
			depth++
		case ']':
			if depth--; depth == 0 {
				return i == len(t)-1
			}
		}
	}
	return false
}

// clip is s cut for a message.
func clip(s string) string {
	if r := []rune(s); len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return s
}
