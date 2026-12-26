package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// play is a chat's playthrough of a story: where it is, its variables,
// the lines still to send and what follows them.
type pictureOffer struct {
	Resumes bool
	Notice  string
	Line    string
	Choices []story.Link
	Input   *story.Input
}

type pictureNotice struct {
	Number int
	Post   string
	Prompt string
}

const pictureOfferMark = "\x1e"
const pictureDecisionMark = "\x1c"
const pictureRequestMark = "\x1d"

type play struct {
	PictureOffer    *pictureOffer            `json:"pictureOffer,omitempty"`
	PictureDecision *story.PictureDecision   `json:"pictureDecision,omitempty"`
	PictureNotices  map[string]pictureNotice `json:"pictureNotices,omitempty"`
	PictureSerial   int                      `json:"pictureSerial,omitempty"`
	// Unnamed is set while Lines[0] is an accepted offer: it comes from a
	// notification, not from the plain speaker, so it has no name.
	Unnamed bool `json:"unnamed,omitempty"`

	// A parser game's play: its autosave's folder, in STORY_STATE_DIR's
	// ifSaves; the commands typed while its game was answering, or its
	// answer was still being posted, sent in order; and its status
	// window's text as last seen. IFCommands is the history of a play
	// saved before autosaves, replayed once (ifTurn).
	IFSave     string   `json:"ifSave,omitempty"`
	IFQueue    []string `json:"ifQueue,omitempty"`
	IFStatus   string   `json:"ifStatus,omitempty"`
	IFCommands []string `json:"glulxCommands,omitempty"`

	mapAt      *mapState     // the map state a playthrough starts with, from newPlayLocked: not kept
	Story      string        `json:"story"`
	Passage    string        `json:"passage"`
	Vars       story.Vars    `json:"vars"`
	Visits     story.Visits  `json:"visits,omitempty"`   // the times each passage has been entered
	Lines      []string      `json:"lines,omitempty"`    // still to send, in order
	Choices    []story.Link  `json:"choices,omitempty"`  // offered once the lines are sent
	Input      *story.Input  `json:"input,omitempty"`    // or a typed answer asked for, once the lines are sent
	Speaker    string        `json:"speaker,omitempty"`  // the speaker of the last line, by its tag: StoryBusy's and StoryWaiting's _speaker
	Open       bool          `json:"open,omitempty"`     // the choices are posted, waiting for a pick
	Ask        string        `json:"ask,omitempty"`      // the text that asked the open choice
	AskPost    string        `json:"askPost,omitempty"`  // the post op that asked it, with its buttons
	AskText    string        `json:"askText,omitempty"`  // that post's text, sent again when its buttons change
	Offer      string        `json:"offer,omitempty"`    // the answer the open typed question offers, as shown (offeredLocked)
	Said       []string      `json:"said,omitempty"`     // the last lines sent, for the model reading a typed answer
	Loud       bool          `json:"loud,omitempty"`     // a wait just ended: the next post notifies
	Delay      time.Duration `json:"delay,omitempty"`    // a wait after the lines, before Next
	OwnBusy    bool          `json:"ownBusy,omitempty"`  // the lines end with the delay's own busy line: no other is posted
	Waiting    bool          `json:"waiting,omitempty"`  // in that wait, until Due
	Next       string        `json:"next,omitempty"`     // the passage after the lines (and Delay)
	End        bool          `json:"end,omitempty"`      // the story ends after the lines
	Due        time.Time     `json:"due"`                // when the next line or step is due; zero while a choice is open or paused
	Typing     time.Time     `json:"typing,omitzero"`    // when "typing…" starts before that line, the line before read; zero: from the start
	ClipUntil  time.Time     `json:"clipUntil,omitzero"` // when the clip last posted has played: no passage's first line comes before it
	Paused     bool          `json:"paused,omitempty"`   // due past the posting window: waits for /story
	Step       int           `json:"step"`               // counts the choices offered, so a stale press is ignored
	Group      bool          `json:"group,omitempty"`    // a play saved before stories left groups: read only to stop it at start (newServer)
	Active     time.Time     `json:"active"`             // the chat's last /story, /pick or press: the posting window runs from it
	Buttons    bool          `json:"buttons,omitempty"`  // the chat shows buttons
	Keyboard   bool          `json:"keyboard,omitempty"` // the DM shows a reply keyboard
	Outgoing   string        `json:"outgoing,omitempty"` // a player line waiting to be sent
	KeyMax     int           `json:"keyMax,omitempty"`
	EditVideo  bool          `json:"editVideo,omitempty"`  // the chat can put another video in a post's place, as last given (noteReader)
	EditImages bool          `json:"editImages,omitempty"` // or another picture
	MaxButtons int           `json:"maxButtons,omitempty"` // the most buttons a post in the chat has, and rows of them, as last given (noteReader); 0 for an older bot's
	ButtonRows int           `json:"buttonRows,omitempty"`
	MaxImages  int           `json:"maxImages,omitempty"`  // the chat's limit of pictures per post, as last given (noteReader); 0 for an older bot's two
	UsedKeys   bool          `json:"usedKeys,omitempty"`   // this play has shown reply keys
	ChoiceKeys []string      `json:"choiceKeys,omitempty"` // a text menu's shortcuts saved when they were initials; new menus are a, b, c and set none
	SpeechKeys []speechKey   `json:"speechKeys,omitempty"`
	Keys       []string      `json:"keys,omitempty"` // the labels on the DM's reply keyboard now
	// KeysRun and KeysStep are the run and step Keys were last posted or
	// confirmed for: a key tapped from another story's keyboard, or an
	// earlier question's, picks nothing by its place (liveKeys).
	KeysRun  int    `json:"keysRun,omitempty"`
	KeysStep int    `json:"keysStep,omitempty"`
	Mark     *mark  `json:"mark,omitempty"`    // the last checkpoint reached
	Reached  []mark `json:"reached,omitempty"` // every checkpoint reached, in the order first reached; none saved before it was kept
	Watch    string `json:"watch,omitempty"`   // the ID of the watch that takes typed answers
	Run      int    `json:"run,omitempty"`     // the chat's count of plays, this one's
	// AskedAt is when the open question was last posted, and Reminded how
	// many reminders of it have been posted since: the reminders still to
	// come follow from them (remindAt).
	AskedAt  time.Time `json:"askedAt,omitzero"`
	Reminded int       `json:"reminded,omitempty"`
	// Previous is the passage played before this one, as previous()
	// reads it; a part made at a pause counts as its passage.
	Previous string `json:"previous,omitempty"`
	// Last is the line last posted, as a play keeps it, while its
	// passage goes on to the next by a link: the next passage's first
	// line waits for it to be read. "" after a pick or a delay.
	Last string `json:"last,omitempty"`
	// Status is the story's StoryStatus as last posted, "" for none yet.
	Status string `json:"status,omitempty"`
	// Call says a call is on, in a story with Voices: its lines heard
	// since the last wait, the start or a rewind. Shown is the speakers
	// whose picture has been posted.
	Call  bool     `json:"call,omitempty"`
	Shown []string `json:"shown,omitempty"`
	// Told is the commands said to be unlocked, by their first words
	// (keepTexts).
	Told []string `json:"told,omitempty"`

	// Edits is what the chat can do with a story's drafts, as the call
	// that started the play said (draftsIn); DraftPosts are the posts of
	// its messages still being edited, by their handles (story.Draft's
	// Message).
	Edits      *editCaps             `json:"edits,omitempty"`
	DraftPosts map[string]*draftPost `json:"draftPosts,omitempty"`

	// State is where an engine story's play is (story.Turn's State),
	// opaque bytes its Engine gave; nil for a story of passages.
	State []byte `json:"state,omitempty"`
	// Media is set while the open question is about videos of the
	// chapter to come, which aren't there (mediafetch.go), and NoMedia
	// once the reader chose to go on without them.
	Media   string `json:"media,omitempty"`
	NoMedia bool   `json:"noMedia,omitempty"`
	// Views is set while the choices are views to look round at
	// (story.Views), and View the one last shown, from 1, 0 for none yet;
	// Look is the one to show once its clip is read, and ViewClip whether
	// their post shows a clip (views.go).
	Views     *story.Views `json:"views,omitempty"`
	View      int          `json:"view,omitempty"`
	Look      int          `json:"look,omitempty"`
	ViewClip  bool         `json:"viewClip,omitempty"`
	lookSince time.Time    // when Look began to wait: not kept
	// mediaSeen is the chapter, from 1, whose videos were seen to need no
	// download.
	mediaSeen int
	// ch is the chat whose States table the play's marks keep their
	// states in, once known (stateChatLocked): not kept. loading is
	// whether "The story is loading." has been posted for the engine's
	// build under way, and loadWaited whether the play has waited for it
	// once (engineLoadingLocked): not kept.
	ch         *chat
	loading    bool
	loadWaited bool
	// rewoundUnsure is whether the play was rewound to a checkpoint
	// saved perhaps by another build of its story before its Engine was
	// built to say if it fits (againLocked, carryOnLocked): not kept.
	rewoundUnsure bool
	// reader are the reader's names as their chat network last gave
	// them, for an engine that takes them (readerVars): in memory only,
	// never kept.
	reader readerNames
}

// readerNames are a reader's names as their chat network gives them,
// with the add-on's names permission: their display name, cleaned as a
// typed answer is (answerText), and their username (handleText); both
// "" if it gives none.
type readerNames struct{ name, handle string }

// noteReader makes the names c gives p's reader's, if it gives any: a
// call with none, such as a timer's or the names permission off, leaves
// those last given. So with the most pictures and buttons a post in the
// chat takes.
func noteReader(c *addon.Context, p *play) {
	if c == nil || p == nil {
		return
	}
	p.MaxImages, p.EditVideo, p.EditImages = cmp.Or(c.MaxImages, p.MaxImages), c.EditVideo, c.EditImages
	p.MaxButtons, p.ButtonRows = cmp.Or(c.MaxButtons, p.MaxButtons), cmp.Or(c.ButtonRows, p.ButtonRows)
	if n := (readerNames{name: answerText(c.Name), handle: handleText(c.Handle)}); n != (readerNames{}) {
		p.reader = n
	}
}

// offeredLocked is the answer p's open typed question offers, where it
// asks a name the reader's chat network gives (story.NameTaker): for
// their name, the first word of their display name (story.FirstName),
// as their full name could say more than they want the story to; for
// the name the chat shows their lines by, their username, else that
// word. Each is cut as a typed answer is. It is "" if there is none.
// s.mu is held.
func (s *server) offeredLocked(p *play) string {
	if p.Input == nil || p.State == nil || p.reader == (readerNames{}) {
		return ""
	}
	st := s.stories[p.Story]
	if st == nil || st.Engine == nil {
		return ""
	}
	nt, ok := st.Engine.(story.NameTaker)
	if !ok || !nt.TakesNames() {
		return ""
	}
	var name string
	switch nt.NameAsked(p.State) {
	case story.AsksName:
		name = story.FirstName(p.reader.name)
	case story.AsksScreen:
		name = cmp.Or(p.reader.handle, story.FirstName(p.reader.name))
	}
	if p.Input.Max > 0 {
		name = cutUnits(name, p.Input.Max)
	}
	return strings.Trim(name, "_ ") // a cut username's ends, as handleText trims them
}

// mark is a checkpoint reached: the story, the passage and its label, and
// the variables and visits as they were on entering it.
type mark struct {
	Story   string       `json:"story"`
	Passage string       `json:"passage"`
	Label   string       `json:"label"`
	Vars    story.Vars   `json:"vars,omitempty"`
	Visits  story.Visits `json:"visits,omitempty"`
	Speaker string       `json:"speaker,omitempty"` // _speaker on reaching it
	// Previous is previous() on reaching it.
	Previous string `json:"previous,omitempty"`
	// State is, for an engine story, the key of the play's State on
	// reaching it in its chat's States (keepStateLocked); "" for a
	// story of passages.
	State string `json:"state,omitempty"`
}

// The engine's times. postWindow is how long after a chat's last use the
// bot lets an addon post there (24h), less a margin.
const (
	postWindow = 24*time.Hour - 5*time.Minute
	firstLine  = 2 * time.Second // after /story's answer, so it goes first
)

// pause is the time to read line, the one on screen, by the story's pace,
// t (story.Timing), and STORY_SPEED: the wait before the line after it,
// whatever that one's length, as the apps time it. A line's own pace
// (a <<slow>> one's, say) scales it.
func (s *server) pause(t story.Timing, line string) time.Duration {
	text, pace, _ := lineParts(line)
	text, _ = lineVoice(text)
	text, _ = linePlayer(text)
	text, _ = lineSystem(text)
	d := t.Read
	if t.Wide > 0 {
		n, wide := readLength(text)
		d += time.Duration(n)*t.PerChar + time.Duration(wide)*t.Wide
	} else {
		d += time.Duration(utf8.RuneCountInString(text)) * t.PerChar
	}
	if t.Most > 0 {
		d = min(d, t.Most)
	}
	return s.scale(time.Duration(float64(d) * pace).Round(time.Millisecond))
}

// timingOf is story id's pace: its own, or story.DefaultTiming.
func (s *server) timingOf(id string) story.Timing {
	if st := s.stories[id]; st != nil && st.Timing != nil {
		return *st.Timing
	}
	return story.DefaultTiming
}

// A line as a play keeps it may start with its pace, if it isn't 1,
// between two paceMarks, and the picture it shows, if any, between two
// pictureMarks: control characters no story's line has.
const (
	paceMark    = "\x0e"
	pictureMark = "\x0f"
)

// tickMark starts a line of a countdown (story.Result's Ticks): it comes
// a second after the line before it, with no "typing…".
const tickMark = "\x10"

// voiceMark brackets the id of a line's speaker, in a story with Voices
// (story.Result's Voices), just before its text, after any other mark.
const voiceMark = "\x12"

// playerMark starts the text of a line of the story's player speaker
// (story.Result's Player), the reader's own, after any other mark.
const playerMark = "\x13"

// thoughtMark identifies an inner dialogue line.
const thoughtMark = "\x15"

// unnamedMark starts a line of nobody the story names (story.Result's
// Unnamed), in thoughtMark's place: no line has both.
const unnamedMark = "\x1a"

// beatMark starts a line with a beat (story.Result's Beats), the least
// time it comes after the line before it, in milliseconds, between two
// beatMarks, before any other mark.
const beatMark = "\x11"

// audioMark brackets the clip a line plays (story.Result's Audio), just
// after its picture, if any (lineParts, lineAudio), and what more is said
// of it (story.Result's Clips), as JSON after a clipMark (lineClip).
const (
	audioMark = "\x16"
	clipMark  = "\x00"
)

// videoMark brackets the video a line plays (story.Result's Videos), as
// JSON, just after its clip, if any (lineVideo).
const videoMark = "\x1b"

// withoutMark brackets what a chat story's line says when its picture,
// clip or video isn't posted (story.Result's Without), just before its
// text's own marks (lineWithout).
const withoutMark = "\x08"

// playLines is r's lines as a play keeps them, each with its pace,
// picture, clip and video (lineParts, lineAudio, lineVideo).
func playLines(r story.Result) []string {
	if r.Pace == nil && r.Pictures == nil && r.Audio == nil && r.Videos == nil && r.PictureOffers == nil && r.PictureRequests == nil && r.Ticks == nil && r.Beats == nil && r.Voices == nil && r.Player == nil && r.Thoughts == nil && r.Unnamed == nil &&
		r.Waits == nil && r.System == nil && r.Drafts == nil && r.Without == nil {
		return r.Lines
	}
	out := slices.Clone(r.Lines)
	tick := map[int]bool{}
	for _, i := range r.Ticks {
		tick[i] = true
	}
	for i := range out {
		// A draft is the reader's own (playerLine) and speaks for itself,
		// and the app's own line has no speaker: neither takes a player's
		// or speaker's mark.
		d, draft := r.Drafts[i]
		switch {
		case draft:
			out[i] = draftLine(d)
		case r.System[i]:
			out[i] = systemMark + out[i]
		}
		if r.Player[i] && !draft {
			out[i] = playerMark + out[i]
		}
		if id, ok := r.Voices[i]; ok && !draft && !r.System[i] {
			out[i] = voiceMark + id + voiceMark + out[i]
		}
		if w := r.Without[i]; w != "" {
			out[i] = withoutMark + w + withoutMark + out[i]
		}
		if v, ok := r.Videos[i]; ok {
			if b, err := json.Marshal(v); err == nil { // its control characters are escaped
				out[i] = videoMark + string(b) + videoMark + out[i]
			}
		}
		if clip, ok := r.Audio[i]; ok {
			if c := r.Clips[i]; c != (story.Clip{}) {
				if b, err := json.Marshal(c); err == nil { // its control characters are escaped
					clip += clipMark + string(b)
				}
			}
			out[i] = audioMark + clip + audioMark + out[i]
		}
		if pic, ok := r.Pictures[i]; ok {
			out[i] = pictureMark + pic + pictureMark + out[i]
		}
		if i < len(r.Pace) && r.Pace[i] != 1 {
			out[i] = paceMark + strconv.FormatFloat(r.Pace[i], 'g', -1, 64) + paceMark + out[i]
		}
		if tick[i] { // outside the pace, as lineParts reads them
			out[i] = tickMark + out[i]
		}
		switch {
		case r.Thoughts[i]:
			out[i] = thoughtMark + out[i]
		case r.Unnamed[i]:
			out[i] = unnamedMark + out[i]
		}
		if i < len(r.Waits) && r.Waits[i] != nil {
			out[i] = waitMark + spansText(r.Waits[i]) + waitMark + out[i]
		}
		if i < len(r.Beats) && r.Beats[i] > 0 {
			out[i] = beatMark + strconv.FormatInt(r.Beats[i].Milliseconds(), 10) + beatMark + out[i]
		}
		if key := r.PictureRequests[i]; key != "" {
			out[i] = pictureRequestMark + key + pictureRequestMark + out[i]
		}
		if r.PictureOffers[i] {
			if r.Decision != nil && r.Decision.Line == i {
				out[i] = pictureDecisionMark + out[i]
			}
			out[i] = pictureOfferMark + out[i]
		}
	}
	// An opening backdrop followed directly by a composite over that
	// same backdrop is one reveal. Keep the composite's authored beat.
	visible := out[:0]
	for i, line := range out {
		if i+1 < len(out) && line == pictureMark+r.Pictures[i]+pictureMark &&
			!r.PictureOffers[i+1] && unityCompositeOver(r.Pictures[i+1], r.Pictures[i]) {
			continue
		}
		visible = append(visible, line)
	}
	return visible
}

// lineBeat is a line as a play keeps it without its beat, and its beat,
// 0 for none: at most maxBeat.
func lineBeat(line string) (string, time.Duration) {
	rest, ok := strings.CutPrefix(line, beatMark)
	if !ok {
		return line, 0
	}
	ms, after, ok := strings.Cut(rest, beatMark)
	if !ok {
		return line, 0
	}
	n, err := strconv.ParseInt(ms, 10, 64)
	if err != nil || n < 0 {
		return after, 0
	}
	return after, min(time.Duration(n)*time.Millisecond, maxBeat)
}

// maxBeat is the longest beat: an hour, as a <<beat>> may be.
const maxBeat = time.Hour

// lineParts is a line as a play keeps it (playLines): its text, its pace
// and its picture, "" for none. Its clip and video, if any, are not in
// its text: lineAudio and lineVideo read them.
func lineParts(line string) (text string, pace float64, picture string) {
	text, pace, picture, _, _ = lineSplit(line)
	return text, pace, picture
}

// lineAudio is the clip a line as a play keeps it plays (playLines),
// "" for none.
func lineAudio(line string) string {
	_, _, _, clip, _ := lineSplit(line)
	return clip
}

// lineClip is what more is said of the clip a line as a play keeps it
// plays (playLines): zero for a clip of which nothing is, or no clip.
func lineClip(line string) (c story.Clip) {
	if !strings.Contains(line, clipMark) {
		return c
	}
	_, _, _, clip, _ := lineFields(line)
	if _, j, ok := strings.Cut(clip, clipMark); !ok || json.Unmarshal([]byte(j), &c) != nil {
		return story.Clip{}
	}
	return c
}

// lineVideo is the video a line as a play keeps it plays (playLines),
// nil for none.
func lineVideo(line string) *story.Video {
	if !strings.Contains(line, videoMark) {
		return nil
	}
	_, _, _, _, video := lineSplit(line)
	return video
}

// lineSplit is a line as a play keeps it: its text, pace, picture,
// clip and video, as lineParts, lineAudio and lineVideo give them.
func lineSplit(line string) (text string, pace float64, picture, clip string, video *story.Video) {
	text, pace, picture, clip, video = lineFields(line)
	clip, _, _ = strings.Cut(clip, clipMark)
	return text, pace, picture, clip, video
}

// lineFields is lineSplit, the clip with what more is said of it.
func lineFields(line string) (text string, pace float64, picture, clip string, video *story.Video) {
	pace = 1
	line = strings.TrimPrefix(strings.TrimPrefix(line, pictureOfferMark), pictureDecisionMark)
	_, line = splitPictureRequest(line)
	line, _ = lineBeat(line)
	line, _, _ = lineWaits(line)
	line = strings.TrimPrefix(strings.TrimPrefix(line, thoughtMark), unnamedMark)
	line = strings.TrimPrefix(line, tickMark)
	if rest, ok := strings.CutPrefix(line, paceMark); ok {
		if p, after, ok := strings.Cut(rest, paceMark); ok {
			if f, err := strconv.ParseFloat(p, 64); err == nil && f > 0 && f <= 10 {
				pace = f
			}
			line = after
		}
	}
	if rest, ok := strings.CutPrefix(line, pictureMark); ok {
		if p, after, ok := strings.Cut(rest, pictureMark); ok {
			picture, line = p, after
		}
	}
	if rest, ok := strings.CutPrefix(line, audioMark); ok {
		if c, after, ok := strings.Cut(rest, audioMark); ok {
			clip, line = c, after
		}
	}
	if rest, ok := strings.CutPrefix(line, videoMark); ok {
		if j, after, ok := strings.Cut(rest, videoMark); ok {
			var v story.Video
			if json.Unmarshal([]byte(j), &v) == nil && v.File != "" {
				video = &v
			}
			line = after
		}
	}
	line, _ = splitWithout(line)
	return line, pace, picture, clip, video
}

// splitWithout is text without what stands in for its file, and that
// (withoutMark), "" for none.
func splitWithout(text string) (string, string) {
	if rest, ok := strings.CutPrefix(text, withoutMark); ok {
		if w, after, ok := strings.Cut(rest, withoutMark); ok {
			return after, w
		}
	}
	return text, ""
}

// lineWithout is what a line as a play keeps it says when its picture,
// clip or video isn't posted, "" for its text.
func lineWithout(line string) string {
	if _, rest, ok := strings.Cut(line, withoutMark); ok {
		w, _, _ := strings.Cut(rest, withoutMark)
		return w
	}
	return ""
}

// lineVoice is a line's text, as lineParts gives it, without its
// speaker's id, and that id; "" for none.
func lineVoice(text string) (string, string) {
	if rest, ok := strings.CutPrefix(text, voiceMark); ok {
		if id, after, ok := strings.Cut(rest, voiceMark); ok {
			return after, id
		}
	}
	return text, ""
}

// linePlayer is a line's text, as lineParts gives it, without its
// player's mark, and whether it is the reader's own (playerMark).
func linePlayer(text string) (string, bool) {
	return strings.CutPrefix(text, playerMark)
}

// playerLine is whether line, as a play keeps it, is the reader's own.
func playerLine(line string) bool {
	if _, _, _, draft := lineDraft(line); draft { // the reader's, as typed
		return true
	}
	text, _, _ := lineParts(line)
	_, ok := linePlayer(text)
	return ok
}

// readLength is line's length for reading, as the default pace counts
// it: n, a character each, a Korean syllable two; and wide, its Chinese
// characters and Japanese kana, which story.Timing's Wide times.
func readLength(line string) (n, wide int) {
	for _, r := range line {
		switch {
		case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana):
			wide++
		case unicode.Is(unicode.Hangul, r):
			n += 2
		default:
			n++
		}
	}
	return n, wide
}

// In fast mode, every line comes fastLine after the one before, and every
// delay lasts fastDelay (a shorter one as written), by STORY_SPEED.
const (
	fastLine  = 1500 * time.Millisecond
	fastDelay = 3 * time.Second
)

// linePause is the wait before line, in story id, and how long of its
// end shows "typing…": in fast mode, fastLine, all of it; else the time
// to read prev, the line on screen before it, as the apps time it:
// line's own length counts for nothing in the wait. Only the wait's last
// part shows "typing…", as long as line takes to type, timed as reading
// it would be (pause): after a long line, a short one's typing starts
// only near the wait's end, the time before it idle; a line as long or
// longer is typed the whole wait. With no line before it, "" (a
// passage's first line after the reader's pick or at the start), or
// after the reader's own line, it waits the pace's First (readWait),
// typed the same way; after a delay, afterDelay, none. A line's beat
// makes the wait at least as long, in fast mode at most fastDelay, as a
// delay is; its typing stays at the end. After a line that plays a
// clip, the wait lasts at least the clip (clipPauseLocked). The reader's
// own line waits as any other, with no "typing…".
func (s *server) linePause(id string, fast bool, prev, line string) (wait, typing time.Duration) {
	wait, typing = s.lineWait(id, fast, prev, line)
	return max(wait, s.clipPauseLocked(id, fast, prev)), typing
}

// lineWait is linePause's wait and typing, the clip of prev aside.
func (s *server) lineWait(id string, fast bool, prev, line string) (wait, typing time.Duration) {
	if st := s.stories[id]; st != nil && st.IFPath != "" {
		return s.scale(systemGap), 0
	}
	line = strings.TrimPrefix(strings.TrimPrefix(line, pictureOfferMark), pictureDecisionMark)
	_, line = splitPictureRequest(line)
	line, beat := lineBeat(line)
	if beat > 0 {
		if fast {
			beat = min(beat, fastDelay)
		}
		wait, typing = s.lineWait(id, fast, prev, line)
		return max(wait, s.scale(beat)), typing
	}
	if _, spans, ok := lineWaits(line); ok { // the story's own, in place of the pace's
		return s.authoredWait(fast, spans)
	}
	if _, _, pic := lineParts(line); systemLine(line) || pic == unlockPicture {
		return s.scale(systemGap), 0 // the app's own, typed by nobody
	}
	if strings.HasPrefix(line, tickMark) { // a countdown's: a second, as the app's counts
		return s.scale(time.Second), 0
	}
	mine := playerLine(line) // the reader's own: a line's wait, with no "typing…"
	if fast {
		if mine {
			return s.scale(fastLine), 0
		}
		return s.scale(fastLine), s.scale(fastLine)
	}
	if prev == afterDelay { // its "typing…" was the delay's end
		return 0, 0
	}
	t := s.timingOf(id)
	wait = s.readWait(t, prev)
	if mine {
		return wait, 0
	}
	return wait, min(wait, s.pause(t, line))
}

// readWait is the wait after prev, the line on screen, by pace t, before
// the next line or a delay: the time to read it, or with nothing of the
// story's to read ("", or the reader's own line), t's First.
func (s *server) readWait(t story.Timing, prev string) time.Duration {
	if prev == "" || playerLine(prev) {
		return s.scale(t.First)
	}
	return s.pause(t, prev)
}

// afterDelay, as linePause's prev, is a passage's first line after a
// delay: the official apps post it as the delay ends, with no gap, and
// show their spinner in the delay's last delayTyping, as tick does.
// A control character no story's line has.
const afterDelay = "\x14"

// delayTyping is how much of a delay's end shows "typing…".
const delayTyping = 15 * time.Second

// systemGap is the wait before a line that shows no "typing…": a system
// line, or the map's unlock line.
const systemGap = 2 * time.Second

// systemLine is whether line, as a play keeps it, is the app's own
// rather than anyone's message: text wholly in square brackets, as
// "[Bob is away]", in italics or not, with no picture, clip
// or video.
func systemLine(line string) bool {
	text, _, pic, clip, video := lineSplit(line)
	if pic != "" || clip != "" || video != nil {
		return false
	}
	text, _ = lineVoice(text)
	if _, ok := lineSystem(text); ok {
		return true
	}
	t := strings.TrimSpace(text)
	if len(t) > 2 && t[0] == chUnder && t[len(t)-1] == chUnder {
		t = strings.TrimSpace(t[1 : len(t)-1])
	}
	return story.Bracketed(t)
}

// fastLocked reports whether chat plays p in fast mode: it is on there,
// and the chat has reached an ending of p's story. s.mu is held.
func (s *server) fastLocked(chat string, p *play) bool {
	ch := s.chats[chat]
	return ch != nil && ch.Fast && s.foundLocked(ch, p.Story)
}

// scale is d by STORY_SPEED, at least a moment.
func (s *server) scale(d time.Duration) time.Duration {
	return max(time.Duration(float64(d)*s.cfg.Speed), 50*time.Millisecond)
}

// errNoPassage is a link to a passage the story doesn't have.
var errNoPassage = errors.New("a link to a passage that isn't there")

// errKind is what kind of error err is, for the log: never the story's
// text, so not a passage's name or a macro.
func errKind(err error) string {
	var e *story.Error
	switch {
	case errors.As(err, &e):
		return e.Kind
	case errors.Is(err, errNoPassage), errors.Is(err, errNoDrafts):
		return err.Error()
	case errors.As(err, new(*ifError)):
		return err.Error()
	}
	return "a mistake in the story"
}

// enterLocked moves p to passage name: it runs the passage, and its
// lines and what follows them become p's, with its map's lines, by what
// m, the chat's map state, read only, has posted (mapLinesLocked). s.mu
// is held.
func (s *server) enterLocked(p *play, name string, m *mapState) error {
	st := s.stories[p.Story]
	if st.Engine != nil {
		return s.engineEnterLocked(st, p, name, m)
	}
	ps := st.Passages[name]
	if ps == nil {
		return errNoPassage
	}
	prev := p.Previous // the passage before name: the one played now, unless name is what follows its pause
	if p.Passage != "" && !st.Continues(p.Passage, name) {
		prev = st.Origin(p.Passage)
	}
	if cp, ok := st.Checkpoint(name); ok {
		reachLocked(p, mark{Story: p.Story, Passage: name, Label: cp.Text, Vars: maps.Clone(p.Vars), Visits: maps.Clone(p.Visits), Speaker: p.Speaker, Previous: prev})
	}
	if p.Visits == nil {
		p.Visits = story.Visits{}
	}
	p.Visits[name]++
	var r story.Result
	var err error
	if st.IFPath != "" {
		r, err = s.ifStartLocked(st, p)
	} else {
		r, err = st.RenderInteractive(ps, p.Vars, p.Visits, prev)
	}
	if err != nil {
		return err
	}
	p.PictureOffer, p.PictureNotices = nil, nil
	p.Passage, p.Previous = name, prev
	s.applyRenderLocked(st, p, m, r)
	return nil
}

func (s *server) applyRenderLocked(st *story.Story, p *play, m *mapState, r story.Result) {
	p.PictureDecision, p.Unnamed = r.Decision, false
	p.SpeechKeys, p.ChoiceKeys = nil, nil
	p.Lines, p.Choices, p.Input, p.Open, p.Ask, p.AskPost, p.AskText, p.Offer = playLines(r), r.Choices, r.Input, false, "", "", "", ""
	p.setViews(r.Views)
	p.Lines = s.mapLinesLocked(st, p, m)
	if own := len(r.Lines); own > 1 || own == 1 && !r.OwnBusy { // the speaker of its last line, its own busy line aside
		p.Speaker = r.Speaker
	}
	p.Delay, p.OwnBusy, p.Waiting, p.Next, p.End = r.Delay, r.OwnBusy, false, r.Next, r.End
}

// keptInto sets in v the variables story st, of id, remembers across
// playthroughs, as ch last kept them: a playthrough starting, from the
// start, a checkpoint or a past choice, has them as they are now.
func keptInto(ch *chat, st *story.Story, id string, v story.Vars) {
	if ch == nil || st == nil {
		return
	}
	for _, name := range st.Kept {
		if x, ok := ch.Kept[id][name]; ok {
			v[name] = x
		}
	}
}

// keep makes ch's kept variables of p's story, st, p's: called after
// each passage p enters. One p has unset is no longer kept.
func keep(ch *chat, st *story.Story, p *play) {
	if ch == nil || st == nil || len(st.Kept) == 0 {
		return
	}
	k := ch.Kept[p.Story]
	for _, name := range st.Kept {
		if x, ok := p.Vars[name]; ok {
			if k == nil {
				k = story.Vars{}
			}
			k[name] = x
		} else {
			delete(k, name)
		}
	}
	if len(k) == 0 {
		delete(ch.Kept, p.Story)
		return
	}
	if ch.Kept == nil {
		ch.Kept = map[string]story.Vars{}
	}
	ch.Kept[p.Story] = k
}

// reachLocked makes m, a checkpoint p has just reached, its last one, and
// one of those it reached: in place of the one at the same passage, if p
// reached it before, with its variables as they are now; else after
// them. s.mu is held.
func reachLocked(p *play, m mark) {
	p.Reached = reachedOf(p.Reached, p.Mark)
	if i := slices.IndexFunc(p.Reached, func(r mark) bool { return r.Passage == m.Passage }); i >= 0 {
		p.Reached[i] = m // entered again: its variables as they are now
	} else {
		p.Reached = append(p.Reached, m)
	}
	p.Mark = &m
}

// reachedOf is the checkpoints reached, from list, or from last alone in
// a state saved before the list was kept.
func reachedOf(list []mark, last *mark) []mark {
	if len(list) == 0 && last != nil {
		return []mark{*last}
	}
	return list
}

// startLocked begins story id in chat c afresh, as the chat's next run:
// from its start, or from checkpoint at with its variables, with before
// as the checkpoints reached on the way there. The watch of a playthrough
// it replaces is ended; if it fails, that one is left as it was. Its map
// starts afresh, a rewind's too, as its speakers' pictures do. s.mu is
// held.
func (s *server) startLocked(c *addon.Context, ch *chat, id string, at *mark, before []mark) error {
	p, err := s.newPlayLocked(c, id, at, before)
	if err != nil {
		return err
	}
	s.installLocked(c, ch, p)
	return nil
}

// newPlayLocked is story id's playthrough as startLocked begins it, not
// yet c's chat's: making it changes nothing else. Its map starts
// afresh. s.mu is held.
func (s *server) newPlayLocked(c *addon.Context, id string, at *mark, before []mark) (*play, error) {
	var caps *editCaps
	if st := s.stories[id]; st != nil && st.Drafts {
		caps = s.draftsIn(c)
	}
	return s.playWithLocked(c, id, at, before, caps)
}

// playWithLocked is newPlayLocked with caps, what c's chat can do with
// the story's drafts: as the call said, or, for a play carried over,
// what its chat could do (carriedPlayLocked), as no call says so then.
// s.mu is held.
func (s *server) playWithLocked(c *addon.Context, id string, at *mark, before []mark, caps *editCaps) (*play, error) {
	st := s.stories[id]
	now := s.clock.Now()
	p := &play{Story: id, Vars: story.Vars{}, Buttons: c.Buttons, Keyboard: c.Keyboard, KeyMax: c.KeyboardMax,
		Watch: watchID + "." + strconv.FormatInt(now.UnixNano(), 36), ch: s.chats[c.Chat]}
	noteReader(c, p)
	if st.Drafts { // its drafts edit posts, struck through: only where the chat can
		if p.Edits = caps; p.Edits == nil {
			return nil, errNoDrafts
		}
	}
	start := st.Start
	if at != nil && at.Story == id && st.Has(at.Passage) {
		p.Vars, p.Visits, start, p.Reached, p.Speaker, p.Previous = maps.Clone(at.Vars), maps.Clone(at.Visits), at.Passage, slices.Clone(before), at.Speaker, at.Previous
		p.State = stateOfLocked(p.ch, at.State)
		if p.Vars == nil {
			p.Vars = story.Vars{}
		}
	} else if st.Init != nil {
		if _, err := st.Render(st.Init, p.Vars, p.Visits); err != nil {
			return nil, err
		}
	}
	keptInto(s.chats[c.Chat], st, id, p.Vars)
	p.mapAt = s.mapFromLocked(st, p, start)
	if err := s.enterLocked(p, start, p.mapAt); err != nil {
		return nil, err
	}
	return p, nil
}

// installLocked makes p, from newPlayLocked, c's chat's playthrough, as
// its next run, ending the one it replaces, with its map afresh. s.mu
// is held.
func (s *server) installLocked(c *addon.Context, ch *chat, p *play) {
	s.clearQuestionLocked(c.Chat, ch)
	keep(ch, s.stories[p.Story], p)
	ch.Map, p.mapAt = p.mapAt, nil
	if old := ch.Play; old != nil {
		p.Keys, p.KeysRun, p.KeysStep = old.Keys, old.KeysRun, old.KeysStep
		s.dropRunLocked(c.Chat, old.Run)
		s.unwatchLocked(c.Chat, old)
	}
	ch.Run++
	p.Run = ch.Run
	ch.Play, ch.Back, ch.Reached, ch.EndPost, ch.EndText, ch.EndButtons = p, nil, nil, "", "", nil
	ch.After = nil // playing again: no more posts after the last ending, as in the app
	if ch.Aside != nil && ch.Aside.Story == p.Story {
		ch.Aside = nil
	}
	s.sweepIFLocked()
}

// storyCommand is /story: with no story on, the list; else it resumes
// the one on. /story <id> starts a story, /story stop ends the one on,
// /story restart starts it again, /story reset <name> erases progress,
// that of the story on without a name,
// /story rewind goes back to the last
// checkpoint reached, and /story rewind <label> to the one so labelled;
// /story map shows the map of the story on, if it has one (mapCommand),
// /story map <place> a place on it (placeCommand),
// /story profile and /story evidence its contacts (profileCommand),
// and /story status a parser game's status line (ifStatusText). A
// story is named by its id or its title, a language code after the title
// starting it in that language, and setting the chat's; /story start
// <name> is /story <name>. In a group a story never plays: groupStory.
func (s *server) storyCommand(_ context.Context, c *addon.Context, raw json.RawMessage) (addon.Result, error) {
	arg, err := commandArgs(raw)
	if err != nil {
		return addon.Result{}, err
	}
	if !fromChat(c) {
		return addon.Text("/story works in a chat."), nil
	}
	if strings.EqualFold(strings.TrimSpace(arg), "continue") {
		arg = ""
	}
	s.mu.Lock()
	in := c.Chat // the chat a name is read for: in a group, the sender's DM, where it plays
	if c.Group {
		in = c.DM
	}
	at := s.chats[in]
	if at == nil || !validID(in, "c_") {
		at = &chat{} // no state made yet
	}
	if !c.Group {
		s.clearQuestionLocked(c.Chat, at)
	}
	resetName := s.resetNameLocked(at, arg)
	name := arg
	if resetName == "" {
		name = s.startAliasLocked(at, arg) // keeps its case for a title
	}
	s.mu.Unlock()
	arg = strings.ToLower(name)
	if c.Group {
		return s.groupStory(c, name, arg, resetName != ""), nil
	}
	if arg == "list" {
		return s.listResult(c, ""), nil
	}
	if arg == "rewind" || strings.HasPrefix(arg, "rewind ") {
		s.rewindWait(c.Chat)
	}
	s.mu.Lock()
	ch := s.chatLocked(c.Chat)
	if ch == nil {
		s.mu.Unlock()
		return addon.Text(statusLine("The story engine is full. Try again later.")), nil
	}
	s.usedLocked(c.Chat, ch)
	switch {
	case resetName != "":
		res := s.resetStoryLocked(c, ch, resetName)
		s.mu.Unlock()
		s.save()
		return res, nil
	case arg == "" && ch.Play == nil:
		s.mu.Unlock()
		return s.listResult(c, ""), nil
	case stopWords[arg]:
		p := ch.Play
		if p == nil && ch.After != nil { // what the last ending posts after it: no more
			ch.After = nil
			s.stopLocked(c.Chat)
			s.mu.Unlock()
			s.save()
			return addon.Text(statusLine("No story is on, and no more reminders to play again will come. /story lists the stories.")), nil
		}
		if p == nil {
			s.mu.Unlock()
			return addon.Text(statusLine(noStoryText)), nil
		}
		s.dropRunLocked(c.Chat, p.Run)
		ch.Play, ch.Back, ch.Reached = nil, nil, nil
		s.stopLocked(c.Chat)
		s.sweepIFLocked() // a parser game's autosave goes with it
		s.markLocked(c.Chat, p, "■ Stopped")
		s.unwatchLocked(c.Chat, p)
		message := statusLine("The story is stopped. /story lists them.")
		result := addon.Text(message)
		if c.Keyboard && len(p.Keys) > 0 {
			s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: message, NoKeyboard: true})
			s.keysPostedLocked(c.Chat, "")
			result = addon.Result{}
		}
		s.mu.Unlock()
		s.save()
		s.log.Printf("story stopped")
		return result, nil
	case arg == "restart" || arg == "rewind" || strings.HasPrefix(arg, "rewind "):
		var text, why string
		if arg != "restart" {
			why = s.rewindLocked(ch) // the story on carries on
		}
		switch label := strings.TrimSpace(strings.TrimPrefix(arg, "rewind")); {
		case why != "":
		case arg == "restart":
			text, _, why = s.againLocked(c, ch, againStart)
		case label != "":
			text, _, why = s.backLabelLocked(c, ch, label)
		default:
			text, _, why = s.againLocked(c, ch, againLatest)
		}
		if why != "" {
			s.mu.Unlock()
			s.save()
			return addon.Text(commandNotice(why)), nil
		}
		s.goLocked(c, ch.Play)
		watch := s.watchLocked(c.Chat)
		s.mu.Unlock()
		s.save()
		return s.renew(watch, addon.Text(text)), nil
	case arg == "fast" || arg == "normal" || arg == "slow":
		text := s.paceLocked(c.Chat, ch, arg == "fast")
		watch := s.watchLocked(c.Chat)
		s.mu.Unlock()
		s.save()
		return s.renew(watch, addon.Text(text)), nil
	case arg == "map":
		return s.mapCommand(c, ch), nil
	case s.placeAskedLocked(ch, name):
		return s.placeCommand(c, ch, name), nil
	case s.profileAskedLocked(ch, name):
		return s.profileCommand(c, ch, name), nil
	case s.statusAskedLocked(ch, name, arg): // a parser game's status line
		var text string
		switch {
		case ch.Play == nil:
			text = statusLine(noStoryText)
		case !s.parserOn(ch):
			text = ifOnlyStatus
		default:
			text = ifStatusText(ch.Play)
		}
		s.mu.Unlock()
		return addon.Text(text), nil
	case arg != "":
		id, code, why := s.resolveLocked(ch, name)
		if id == "" && why == "" {
			s.mu.Unlock()
			return s.listResult(c, "There's no story called "+clamp(unquote(name), 40)+". "), nil
		}
		if why != "" {
			s.mu.Unlock()
			return addon.Text(why), nil
		}
		if ch.Play == nil || ch.Play.Story != id {
			// Without buttons, a story in several languages named without
			// one asks which, unless the chat's language is one of them.
			if e, ok := langChoice(s.entriesLocked(), id); ok && !c.Buttons && code == "" &&
				s.stories[strings.ToLower(unquote(name))] == nil && !slices.Contains(e.codes, ch.Lang) {
				text := s.askLanguageLocked(c.Chat, ch, e)
				s.mu.Unlock()
				s.save()
				return s.watching(c.Chat, addon.Text(text)), nil
			}
			var text string
			if s.asksTimerLocked(c, ch, id) {
				text = s.askTimerLocked(c, ch, id, code).Text
			} else {
				text = s.beginLocked(c, ch, id, code)
			}
			s.mu.Unlock()
			s.save()
			return s.watching(c.Chat, addon.Text(text)), nil
		}
		if code != "" && code != ch.Lang {
			ch.Lang = code
			s.relistLocked(c, ch)
			s.log.Printf("chat language set")
		}
	}
	p := ch.Play
	s.goLocked(c, p)
	watch := s.watchLocked(c.Chat)
	title := s.stories[p.Story].Title
	s.mu.Unlock()
	s.save()
	return s.renew(watch, addon.Text(playNotice("Resuming", title))), nil
}

// resetWord is /story's word to erase a story's progress.
const resetWord = "reset"

// storyResetNames is each story name arg holds with reset before it,
// then after it.
func storyResetNames(arg string) []string {
	var names []string
	if i := strings.IndexFunc(arg, unicode.IsSpace); i > 0 && strings.EqualFold(arg[:i], resetWord) {
		names = append(names, strings.TrimSpace(arg[i:]))
	}
	if name, word := lastWord(arg); strings.EqualFold(word, resetWord) {
		names = append(names, name)
	}
	return names
}

// resetNameLocked is the story name /story arg asks to reset in ch, or
// "" if arg asks no reset: a title that starts or ends with the word
// names its own story, even one that can't start as asked, and a reset
// word before a title is read before one after it. The word alone names
// the story on, by its id, or is returned as it is with none on. s.mu is
// held.
func (s *server) resetNameLocked(ch *chat, arg string) string {
	names := storyResetNames(arg)
	if bare := strings.TrimSpace(arg); strings.EqualFold(bare, resetWord) {
		names = []string{resetWord}
		if ch.Play != nil {
			names[0] = ch.Play.Story
		}
	}
	if len(names) == 0 {
		return ""
	}
	// A title that matches but can't start as asked, as one two stories
	// share, gets its own answer, never another story's reset.
	if id, _, why := s.resolveLocked(ch, s.startAliasLocked(ch, arg)); id != "" || why != "" {
		return ""
	}
	for _, name := range names {
		if id, _, why := s.resolveLocked(ch, name); id != "" || why != "" {
			return name
		}
	}
	return names[0]
}

// resetStoryLocked erases the named game's progress in this DM. Languages
// and extras share the same game, including the unlocks from its endings.
// s.mu is held.
func (s *server) resetStoryLocked(c *addon.Context, ch *chat, name string) addon.Result {
	id, _, why := s.resolveLocked(ch, name)
	if id == "" && why == "" {
		// Accept an unclosed opening quote on a reset name.
		first, width := utf8.DecodeRuneInString(name)
		if strings.ContainsRune(quotes, first) && strings.LastIndexFunc(name, func(r rune) bool {
			return strings.ContainsRune(quotes, r)
		}) == 0 {
			name = strings.TrimSpace(name[width:])
			id, _, why = s.resolveLocked(ch, name)
		}
	}
	if why != "" {
		return addon.Text(commandNotice(why))
	}
	if id == "" && name == resetWord {
		return addon.Text(statusLine("No story is on. To reset one, name it: /story reset name."))
	}
	if id == "" {
		return addon.Text(statusLine("There's no story called " + clamp(unquote(name), 40) + "."))
	}
	game := cmp.Or(s.game[id], id)
	matches := func(other string) bool { return cmp.Or(s.game[other], other) == game }
	for storyID := range ch.Kept {
		if matches(storyID) {
			delete(ch.Kept, storyID)
		}
	}
	for storyID := range ch.Found {
		if matches(storyID) {
			delete(ch.Found, storyID)
		}
	}
	ch.Asked = slices.DeleteFunc(ch.Asked, func(a asked) bool { return matches(a.Story) })
	if ch.Aside != nil && matches(ch.Aside.Story) {
		ch.Aside = nil
	}

	message := statusLine("Progress erased for " + displayTitle(s.stories[game].Title) + ". Start it again from /story.")
	clearKeyboard := false
	if p := ch.Play; p != nil && matches(p.Story) {
		clearKeyboard = c.Keyboard && len(p.Keys) > 0
		ch.Play = nil
		s.stopLocked(c.Chat)
		s.dropRunLocked(c.Chat, p.Run)
		s.unwatchLocked(c.Chat, p)
		ch.Run++
		s.sweepIFLocked()
	}
	lastEnded := ch.Back != nil && matches(ch.Back.Story)
	if a := ch.After; a != nil && matches(a.Story) {
		ch.After = nil
		s.stopLocked(c.Chat)
		lastEnded = true
	}
	if lastEnded {
		ch.Back, ch.Reached = nil, nil
		ch.EndPost, ch.EndText, ch.EndButtons = "", "", nil
		s.dropRunLocked(c.Chat, ch.Run)
		ch.Run++
	}
	if ch.Map != nil && matches(ch.Map.Story) {
		ch.Map = nil
	}
	if clearKeyboard {
		s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: message, NoKeyboard: true})
		s.keysPostedLocked(c.Chat, "")
		return addon.Result{}
	}
	return addon.Text(message)
}

func playNotice(verb, title string) string {
	text := verb + " 📖 " + displayTitle(title)
	if verb == "Starting" {
		text += "\nSend /story stop to stop playing."
	}
	return text
}

// libraryPress is an ending's button that shows the story list again.
const libraryPress = "library"

// stopWords are /story's words that stop the story on.
var stopWords = map[string]bool{"stop": true, "cancel": true, "quit": true, "end": true}

// subcommand reports whether arg, /story's lower-cased, is one of its
// own commands rather than a story's name: list, stop and its other
// words, restart, rewind with or without a label, the paces, map, and
// profile and evidence.
// status is one too unless a story is called that: statusAskedLocked.
func subcommand(arg string) bool {
	switch {
	case arg == "list" || arg == "continue" || stopWords[arg] || arg == "restart" || arg == "rewind" || strings.HasPrefix(arg, "rewind "):
		return true
	case arg == "fast" || arg == "normal" || arg == "slow" || arg == "map":
		return true
	}
	word, rest := profileWord(arg)
	if word == "evidence" && rest != "" {
		_, err := strconv.Atoi(strings.TrimPrefix(rest, "#"))
		return err == nil || rest == "all"
	}
	return word != "" && rest == ""
}

// statusAskedLocked reports whether /story's text name, arg lower-cased,
// asks for a parser game's status line: arg is status, and a parser game
// is on in ch or no story is called status, which it then starts. s.mu
// is held.
func (s *server) statusAskedLocked(ch *chat, name, arg string) bool {
	if arg != ifStatusCommand {
		return false
	}
	if s.parserOn(ch) {
		return true
	}
	id, _, _ := s.resolveLocked(ch, name)
	return id == ""
}

// parserOn reports whether ch's story on is a parser game. s.mu is held.
func (s *server) parserOn(ch *chat) bool {
	if ch.Play == nil {
		return false
	}
	st := s.stories[ch.Play.Story]
	return st != nil && st.IFPath != ""
}

// startAliasLocked is arg without a leading "start " (any case), for
// /story start "name" [language], or "" for "start" alone, as /story,
// unless arg as a whole names a story for ch: a title that starts with
// "Start" keeps it, as does a story with the id start. s.mu is held.
func (s *server) startAliasLocked(ch *chat, arg string) string {
	const word = "start"
	if len(arg) < len(word) || !strings.EqualFold(arg[:len(word)], word) {
		return arg
	}
	rest := arg[len(word):]
	if r, _ := utf8.DecodeRuneInString(rest); rest != "" && !unicode.IsSpace(r) {
		return arg
	}
	if id, _, why := s.resolveLocked(ch, arg); id != "" || why != "" {
		return arg
	}
	return strings.TrimSpace(rest)
}

// cantPlay is the answer when a story can't start, and cantInterpret
// when a parser game's interpreter fails, its file perhaps sound.
const (
	cantPlay      = "That story can't be played: its file has a mistake."
	cantInterpret = "That game can't be played now: its interpreter isn't working."
)

// cantPlayFor is the answer when a story can't start for err.
func cantPlayFor(err error) string {
	if errors.As(err, new(*ifError)) {
		return cantInterpret
	}
	if errors.Is(err, errNoDrafts) {
		return cantDraft
	}
	return cantPlay
}

// openLocked starts story id in c's chat, unless it is the one on there,
// stopping any other once it has started. It is why it can't, or "". s.mu
// is held.
func (s *server) openLocked(c *addon.Context, ch *chat, id string) string {
	if ch.Play != nil && ch.Play.Story == id {
		return ""
	}
	old := ch.Play
	if err := s.startLocked(c, ch, id, nil, nil); err != nil {
		s.log.Printf("story %s can't start: %s", id, errKind(err))
		return cantPlayFor(err)
	}
	if old != nil {
		s.markLocked(c.Chat, old, "■ Stopped")
	}
	s.log.Printf("story %s started", id)
	return ""
}

// goLocked starts or resumes p for c: the posting window renewed, an open
// question asked again, as it may be far up, or the next step due, just
// after the command's answer if it is overdue. s.mu is held.
func (s *server) goLocked(c *addon.Context, p *play) {
	noteReader(c, p)
	now := s.clock.Now()
	p.Active, p.Paused, p.Buttons = now, false, c.Buttons
	p.Keyboard, p.KeyMax = c.Keyboard, c.KeyboardMax
	if p.Open {
		s.offerLocked(c.Chat, p, "")
		s.armLocked(c.Chat, p) // its reminders
		return
	}
	s.notBeforeLocked(p, now.Add(s.scale(firstLine)))
	s.armLocked(c.Chat, p)
}

// onCallLocked is whether p is on a call, or its next line starts one:
// nobody is typing then, so no "typing…" shows, though each line keeps
// its wait. s.mu is held.
func (s *server) onCallLocked(p *play) bool {
	if p.Call {
		return true
	}
	st := s.stories[p.Story]
	if st == nil || st.Voices == nil || len(p.Lines) == 0 {
		return false
	}
	text, _, _ := lineParts(p.Lines[0])
	_, id := lineVoice(text)
	return id != "" && id != st.Voices.Service
}

// notBeforeLocked puts p's next line or step off to first, if it is due
// before then; a line that shows no "typing…" still shows none. s.mu is
// held.
func (s *server) notBeforeLocked(p *play, first time.Time) {
	if !p.Due.Before(first) {
		return
	}
	p.Due = first
	if len(p.Lines) > 0 && s.typeless(p.Lines[0]) {
		p.Typing = first
	}
}

// typeless is whether line shows no "typing…" before it, as a
// countdown's tick or the map's unlock line.
func (s *server) typeless(line string) bool {
	_, typing := s.linePause("", false, "", line)
	return typing == 0
}

// What againLocked plays from: the start, the last checkpoint reached,
// or, from 0 up, one of the checkpoints reached, by its index.
const (
	againStart  = -2
	againLatest = -1
)

// playedLocked is c's chat's story to play again: the one on, or the one
// that last ended, with the last checkpoint it reached and all it
// reached; or why there is none. s.mu is held.
func playedLocked(ch *chat) (id string, last *mark, reached []mark, why string) {
	switch {
	case ch.Play != nil:
		return ch.Play.Story, ch.Play.Mark, reachedOf(ch.Play.Reached, ch.Play.Mark), ""
	case ch.Back != nil:
		return ch.Back.Story, ch.Back, reachedOf(ch.Reached, ch.Back), ""
	}
	return "", nil, nil, noStoryText
}

// noBackText is why a play of a chat story (story.Story's Chat) can't go
// back: such a one goes back only from an ending, to its checkpoints.
const noBackText = "Going back opens at this play's ending."

const noRewindText = "Rewind is unavailable for this story."

// rewindLocked is why c's chat can't rewind the story on to a checkpoint,
// or "": as in the apps, rewinding opens once the chat has reached an
// ending of the story, in any playthrough, and stays open. A story that
// has ended has. Starting it over, /story restart, is always open.
// s.mu is held.
func (s *server) rewindLocked(ch *chat) string {
	id, _, _, _ := playedLocked(ch)
	if st := s.stories[id]; st != nil && st.NoRewind {
		return noRewindText
	}
	if ch.Play != nil && chatStory(s.stories[id]) {
		return noBackText
	}
	if ch.Play != nil && !s.foundLocked(ch, ch.Play.Story) {
		return "Rewind opens once the story reaches an ending."
	}
	return ""
}

// againLocked plays c's chat's story again, from where says: its start,
// its last checkpoint, or a checkpoint it reached; the story on, or the
// one that last ended. It is the answer and whether it rewound to a
// checkpoint, or why it can't. The story on is left as it was if the new
// start fails. Either way its map starts afresh. s.mu is held.
func (s *server) againLocked(c *addon.Context, ch *chat, where int) (text string, rewound bool, why string) {
	id, at, reached, why := playedLocked(ch)
	if why != "" {
		return "", false, why
	}
	st := s.stories[id]
	if st == nil {
		return "", false, "That story is gone. /story lists them."
	}
	switch {
	case where == againStart:
		at = nil
	case where >= len(reached):
		return "", false, "That button is out of date."
	case where >= 0:
		at = &reached[where]
	}
	if at != nil && (at.Passage == st.Start || at.Passage == st.OpeningScene) {
		at = nil // run the story’s start logic afresh
	}
	gone := at != nil && !s.markFitsLocked(ch, st, at)
	if gone {
		at = nil
	}
	var before []mark // the checkpoints reached on the way to at, kept
	if at != nil {
		if k := slices.IndexFunc(reached, func(m mark) bool { return m.Passage == at.Passage }); k >= 0 {
			before = reached[:k]
		}
	}
	old := ch.Play
	if err := s.startLocked(c, ch, id, at, before); err != nil {
		s.log.Printf("story %s can't start: %s", id, errKind(err))
		return "", false, cantPlayFor(err)
	}
	if at != nil && at.State != "" && st.Engine != nil && !engineBuilt(st.Engine) {
		ch.Play.rewoundUnsure = true // markFitsLocked trusted it
	}
	if old != nil {
		label := "■ Restarted"
		if at != nil {
			label = "■ Rewound"
		}
		s.markLocked(c.Chat, old, label)
	}
	switch {
	case gone:
		s.log.Printf("story %s restarted: its checkpoint is gone", id)
		return "That checkpoint is gone; restarted from the start.", false, ""
	case at != nil:
		s.log.Printf("story %s rewound", id)
		return "⏪ " + at.Label, true, ""
	}
	s.log.Printf("story %s restarted", id)
	return "🔄 " + displayTitle(st.Title), false, ""
}

// backLabelLocked is /story rewind <label>: back to the checkpoint c's
// chat's story reached that label names, case aside, in full or by the
// start of it, if only one starts so; else why not, with the labels it
// could be. s.mu is held.
func (s *server) backLabelLocked(c *addon.Context, ch *chat, label string) (text string, rewound bool, why string) {
	id, _, reached, why := playedLocked(ch)
	if why != "" {
		return "", false, why
	}
	st := s.stories[id]
	if st == nil {
		return "", false, "That story is gone. /story lists them."
	}
	menu := backMenu(st, reached)
	label = strings.ToLower(label)
	found := slices.IndexFunc(menu, func(b backItem) bool { return strings.ToLower(b.label) == label })
	starts := 0
	if found < 0 {
		for i, b := range menu {
			if strings.HasPrefix(strings.ToLower(b.label), label) {
				found, starts = i, starts+1
			}
		}
	}
	if found < 0 || starts > 1 {
		names := make([]string, len(menu))
		for i, b := range menu {
			names[i] = b.label
		}
		why = "No checkpoint reached is called " + clamp(label, 40) + "."
		if starts > 1 {
			why = "Which checkpoint?"
		}
		return "", false, why + " Reached: " + strings.Join(names, ", ") + "."
	}
	return s.againLocked(c, ch, menu[found].at)
}

// backItem is a checkpoint an ending offers: its label, and where
// againLocked plays from to go back to it.
type backItem struct {
	label string
	at    int
}

// backMenu is the checkpoints of st among reached, in story order: its
// start first, always, then each other one reached, by its index there;
// then, for an engine story, whose checkpoints are the marks its play
// passes, each mark reached, in the order reached.
func backMenu(st *story.Story, reached []mark) []backItem {
	out := []backItem{{label: "Start of Story", at: againStart}}
	if st.NoRewind {
		return out
	}
	for _, cp := range st.Checkpoints {
		if cp.Target == st.Start {
			if cp.Text != "" {
				out[0].label = cp.Text
			}
			continue
		}
		if k := slices.IndexFunc(reached, func(m mark) bool { return m.Passage == cp.Target }); k >= 0 {
			out = append(out, backItem{label: cp.Text, at: k})
		}
	}
	for k, m := range reached { // an engine story's, as it reached them
		if m.State != "" {
			out = append(out, backItem{label: m.Label, at: k})
		}
	}
	return out
}

// maxLabel is the most characters a button's label has, as the bot
// allows.
const maxLabel = 40

// fitLabel is s as a button's label: no space at either end, and at most
// maxLabel characters, a cut marked "…".
func fitLabel(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > maxLabel {
		s = string(r[:maxLabel-1]) + "…"
	}
	return s
}

// rewindButtonLabel abbreviates Part only on an ending's rewind button.
func rewindButtonLabel(label string) string {
	label = titleWord.ReplaceAllStringFunc(label, func(word string) string {
		if word == "Part" {
			return "Pt."
		}
		return word
	})
	return fitLabel("⏪ " + label)
}

// choiceLetter is the positional shortcut for choice i (from 0): a to z,
// then its number.
func choiceLetter(i int) string {
	if i < 26 {
		return string(rune('a' + i))
	}
	return strconv.Itoa(i + 1)
}

// menuOrder is the order a menu saved with keyed shortcuts (ChoiceKeys)
// listed its choices in: the letters in order, then numbered options in
// their story order.
func menuOrder(keys []string) []int {
	order := make([]int, len(keys))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(i, j int) int {
		a, b := keys[i], keys[j]
		if a[0] < 'a' && b[0] < 'a' {
			return cmp.Compare(i, j)
		}
		if a[0] < 'a' {
			return 1
		}
		if b[0] < 'a' {
			return -1
		}
		return strings.Compare(a, b)
	})
	return order
}

// choiceOf is the choice, from 1, that text names of n: its letter, in
// either case, or its number, counting the lines as listed; 0 if none.
// Menus are lettered a, b, c in story order; a play saved with other
// keys (ChoiceKeys, from a menu shown before) is resolved by those until
// its next menu.
func choiceOf(text string, n int, keys []string) int {
	t := strings.ToLower(strings.TrimSpace(text))
	keyed := len(keys) == n && n > 0
	if keyed {
		if i := slices.Index(keys, t); i >= 0 {
			return i + 1
		}
	} else {
		for i := range n {
			if t == choiceLetter(i) {
				return i + 1
			}
		}
	}
	if v, err := strconv.Atoi(t); err == nil && v >= 1 && v <= n {
		if keyed {
			return menuOrder(keys)[v-1] + 1
		}
		return v
	}
	return 0
}

// choiceLabels fits choice text to inline buttons. Distinguish labels
// that become identical after truncation.
func choiceLabels(cs []story.Link) []string {
	labels := make([]string, len(cs))
	counts := make(map[string]int, len(cs))
	for i, c := range cs {
		labels[i] = cmp.Or(fitLabel(c.Text), choiceLetter(i))
		counts[labels[i]]++
	}
	for i, label := range labels {
		if counts[label] > 1 {
			labels[i] = fitLabel(choiceLetter(i) + ". " + label)
		}
	}
	return labels
}

// wantKeys are the labels p's DM keyboard should show: the waiting
// choice's, or none until the question is actually open, or there are too many.
func (s *server) wantKeys(p *play) []string {
	if !s.cfg.Keyboard || !p.Keyboard {
		return nil
	}
	if p.Open && p.Outgoing != "" {
		return []string{p.Outgoing}
	}
	if !p.Open || len(p.Choices) == 0 || p.Input != nil || p.PictureOffer != nil || s.viewsLocked(p) {
		return nil
	}
	if s.hasOutgoingMenu(p) {
		if len(p.SpeechKeys) != 0 {
			keys := make([]string, 0, len(p.SpeechKeys))
			for _, key := range p.SpeechKeys {
				keys = append(keys, key.Text)
			}
			return keys
		}
		return nil
	}
	if s.cfg.KeyboardOutgoingOnly || len(p.Choices) > maxKeys {
		return nil
	}
	keys := make([]string, 0, len(p.Choices))
	for _, c := range p.Choices {
		key := strings.TrimSpace(c.Text)
		if !p.validReplyKey(key) || slices.Contains(keys, key) {
			return nil
		}
		keys = append(keys, key)
	}
	return keys
}

// liveKeys is p.Keys if they were made for p's run and step: nil for
// keys left on screen from another story, or from an earlier question
// while the DM showed none, whose places mean nothing now.
func (p *play) liveKeys() []string {
	if p.KeysRun != p.Run || p.KeysStep != p.Step {
		return nil
	}
	return p.Keys
}

func (s *server) hasOutgoingMenu(p *play) bool {
	st := s.stories[p.Story]
	return st != nil && st.Player != "" || slices.ContainsFunc(p.Choices, func(c story.Link) bool {
		return c.Reply != ""
	})
}

// hasLegacyMenuKeys recognizes a saved keyboard from versions that used
// bracketed category labels, including menus that mixed them with spoken keys.
func (p *play) hasLegacyMenuKeys() bool {
	if !p.Open || !p.Keyboard || p.Outgoing != "" || len(p.Keys) == 0 || len(p.Keys) != len(p.Choices) {
		return false
	}
	bracketed := false
	for i, choice := range p.Choices {
		key := p.Keys[i]
		if key == outgoingReplyText(choice) {
			continue
		}
		if key != "["+strings.TrimSpace(choice.Text)+"]" {
			return false
		}
		bracketed = true
	}
	return bracketed
}

// Keep the original post's content while retiring its legacy keyboard.
func stripLegacyMenuKeys(op *addon.Op, keys []string) {
	if len(keys) > 0 && slices.Equal(op.Keyboard, keys) {
		op.Keyboard = nil
	}
}

func outgoingReplyText(c story.Link) string {
	return strings.TrimSpace(cmp.Or(c.KeyboardReply, c.Reply))
}

func (p *play) validReplyKey(key string) bool {
	return key != "" && !strings.HasPrefix(key, "/") &&
		!strings.ContainsAny(key, "\r\n") && utf8.RuneCountInString(key) <= cmp.Or(p.KeyMax, maxLabel)
}

// maxKeys is the most keys a reply keyboard takes.
const maxKeys = 5

// offerLocked opens p's choices on the story's text or picture, using
// buttons or a reply keyboard when available. A lettered list is included
// when neither can carry the choices. An empty ask reuses p's previous
// text when the choices are shown again.
// s.mu is held.
func (s *server) offerLocked(chat string, p *play, ask string, images ...addon.Image) {
	p.ChoiceKeys = nil
	if p.Outgoing != "" {
		p.Open = true
		if !slices.Equal(s.wantKeys(p), []string{p.Outgoing}) {
			// The keyboard can't show it now: it goes as the bot's post.
			if ask != "" || len(images) > 0 {
				s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: ask, Images: images})
			}
			s.sendOutgoingLocked(chat, p, "")
			return
		}
		p.Due, p.Typing = time.Time{}, time.Time{}
		p.AskedAt, p.Reminded = s.clock.Now(), 0
		s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: cmp.Or(ask, dialogueFiller), Images: images})
		return
	}
	if p.PictureOffer != nil && p.PictureOffer.Notice != "" {
		if notice := p.PictureNotices[p.PictureOffer.Notice]; notice.Post != "" {
			if !p.Open {
				p.Step++
			}
			p.Open = true
			p.Due, p.Typing = time.Time{}, time.Time{}
			p.AskedAt, p.Reminded = s.clock.Now(), 0
			prompt := notice.Prompt
			if prompt == "" {
				prompt = statusLine(story.IncomingPicturePrompt)
			}
			p.Ask, p.AskText, p.AskPost = prompt, prompt, notice.Post
			return
		}
	}
	if !p.Open {
		s.statusLocked(chat, p)
	}
	if p.Input != nil {
		s.inputLocked(chat, p)
		return
	}
	if p.Open { // asked again: the earlier asking's buttons point here
		s.markDataLocked(chat, p, "↓ Asked again below", "again")
	}
	if !p.Open {
		p.Step++
		p.Open = true
	}
	p.Due, p.Typing = time.Time{}, time.Time{}
	p.AskedAt, p.Reminded = s.clock.Now(), 0 // its reminders count from now
	if ask != "" {
		p.Ask = ask
	}
	if s.viewsLocked(p) {
		if len(images) > 0 { // its post shows a clip
			s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: p.Ask, Images: images})
			p.Ask = ""
		}
		p.AskPost, p.AskText = "", ""
		s.lookLocked(chat, p, max(p.View, 1))
		return
	}
	p.SpeechKeys = s.speechOptions(p)
	keyboard := len(s.wantKeys(p)) > 0
	var rows [][]addon.Button
	if p.Buttons && !keyboard {
		rows = choiceButtons(p.Run, p.Step, p.Choices, 0)
	}
	buttons := len(rows) > 0
	var b strings.Builder
	b.WriteString(styled(p.Ask))
	if !buttons && !keyboard {
		separator := ""
		if b.Len() != 0 {
			separator = "\n\n"
		}
		for i, c := range p.Choices {
			fmt.Fprintf(&b, "%s%s. %s", separator, choiceLetter(i), asReply(c.Text))
			separator = "\n"
		}
	}
	op := addon.Op{Op: "post", Chat: chat, Text: b.String(), Images: images}
	if strings.TrimSpace(op.Text) == "" && len(images) == 0 {
		op.Text = choicesFiller // the bot requires content to send a post with buttons
	}
	p.AskText = op.Text
	if buttons {
		op.OnPress = pressTool
		op.Buttons = rows
	}
	post := s.postLocked(p, op)
	p.AskPost = ""
	if buttons {
		p.AskPost = post
	}
	if ch := s.chats[chat]; ch != nil && p.PictureOffer == nil && p.Media == "" {
		s.rememberLocked(ch, p, p.AskPost, p.AskText)
	}
}

// typeHint is how an open typed question says it wants a typed answer.
const typeHint = "_[Type your answer.]_"

// offerHint and offerLetterHint are how a typed question that offers an
// answer (offeredLocked) says how to take it: by its button, or, on a
// chat with no buttons, by its letter, as a text menu keys a choice.
const (
	offerHint       = "_[Tap it, or type your answer.]_"
	offerLetterHint = "_[Type a for it, or your answer.]_"
)

// inputLocked asks p's typed question, its Input: one message, the text
// that asks it and a hint to type the answer; the next message the chat
// sends is the answer. A question that offers an answer (offeredLocked)
// shows it as a button, or, with no buttons, as a text menu's one
// choice, lettered a. s.mu is held.
func (s *server) inputLocked(chat string, p *play) {
	if p.Open { // asked again: the earlier asking's button points here
		s.markDataLocked(chat, p, "↓ Asked again below", "again")
	}
	if !p.Open {
		p.Step++
		p.Open = true
	}
	p.Due, p.Typing = time.Time{}, time.Time{}
	p.AskedAt, p.Reminded = s.clock.Now(), 0 // its reminders count from now
	p.Ask, p.AskPost, p.AskText, p.Offer = p.Input.Ask, "", "", ""
	if s.ifNextLocked(chat, p); p.IFSave != "" && s.ifBusy[p.IFSave] { // a command typed meanwhile: sent now, unasked
		return
	}
	ask := ""
	if a := strings.TrimSpace(p.Input.Ask); a != "" {
		ask = styled(a) + " …\n"
	}
	offer := s.offeredLocked(p)
	p.Offer = offer // kept, as the reader's names are not: a press or a typed a after a restart takes it
	switch {
	case offer == "":
		s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: ask + typeHint})
	case p.Buttons:
		op := addon.Op{Op: "post", Chat: chat, Text: ask + offerHint, OnPress: pressTool,
			Buttons: choiceButtons(p.Run, p.Step, []story.Link{{Text: offer}}, 0)}
		p.AskText = op.Text
		p.AskPost = s.postLocked(p, op)
	default:
		s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: ask + "\n" + choiceLetter(0) + ". " + offer + "\n" + offerLetterHint})
	}
}

// maxAnswer is the longest typed answer kept, in characters.
const maxAnswer = 40

// answerText is a typed answer as the story keeps it: one line, its
// spaces single, without control characters or the marks a post or a
// passage reads as markup, at most maxAnswer characters.
func answerText(text string) string {
	return cleanText(text, "*_~`<>[]{}|^$\\#")
}

// handleText is a username as a story keeps it: cleaned as answerText
// cleans text, underscores kept, other than leading or trailing ones.
// Inside a word, Markdown as the chat networks read it leaves "_" as
// it is, but one around a whole username would turn it italic or bold
// where it is shown, after the bold name a reader's line is posted with
// (draftText); so "_bob_" is kept as "bob".
func handleText(text string) string {
	return strings.Trim(cleanText(text, "*~`<>[]{}|^$\\#"), "_")
}

// cleanText is text in one line, its spaces single, without control
// characters or any of marks, at most maxAnswer characters.
func cleanText(text, marks string) string {
	clean := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsControl(r) && !unicode.IsSpace(r):
			return -1
		case strings.ContainsRune(marks, r):
			return -1
		}
		return r
	}, text)
	r := []rune(strings.Join(strings.Fields(clean), " "))
	if len(r) > maxAnswer {
		r = r[:maxAnswer]
	}
	return strings.TrimSpace(string(r))
}

// cutUnits is s cut to at most n UTF-16 code units, as .NET counts a
// string's length, a character never split.
func cutUnits(s string, n int) string {
	units := 0
	for i, r := range s {
		units += utf16.RuneLen(r)
		if units > n {
			return s[:i]
		}
	}
	return s
}

// answerLocked takes text, typed by c's sender, as the answer to p's
// open typed question: kept in its variable and said as the reader's
// reply, as the app shows it, the story going on to its passage. An
// answer with nothing left in it is pointed back to the question. s.mu
// is held.
//
// On a chat with no buttons, the letter a takes the answer the question
// offers, if it offers one: the one shown (Offer), kept with the play,
// so that it still does after a restart.
func (s *server) answerLocked(c *addon.Context, p *play, text string) {
	in := *p.Input
	if p.Offer != "" && !p.Buttons && strings.EqualFold(strings.TrimSpace(text), choiceLetter(0)) {
		s.answerWithLocked(c, p, p.Offer)
		return
	}
	ans := answerText(text)
	if in.Max > 0 {
		ans = strings.TrimSpace(cutUnits(ans, in.Max))
	}
	if ans == "" {
		s.hintLocked(c.Chat, p)
		return
	}
	s.answerWithLocked(c, p, ans)
}

// answerWithLocked is answerLocked with ans, the answer as it is kept.
// s.mu is held.
// Its question's button, if it offers an answer by one, shows the answer
// given.
func (s *server) answerWithLocked(c *addon.Context, p *play, ans string) {
	in := *p.Input
	s.markLocked(c.Chat, p, chosenLabel([]story.Link{{Text: ans}}, 1))
	p.Offer = ""
	noteReader(c, p)
	now := s.clock.Now()
	p.Active = now
	if p.Vars == nil {
		p.Vars = story.Vars{}
	}
	p.Vars[in.Var] = ans
	reply := in.SaidWith(ans, p.Vars)
	s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: outboundLine(reply)})
	if err := s.enterLocked(p, in.Target, s.chats[c.Chat].mapOfChat(p.Story)); err != nil {
		s.log.Printf("story %s stopped: %s", p.Story, errKind(err))
		s.chats[c.Chat].Play = nil
		s.unwatchLocked(c.Chat, p)
		s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: statusLine("That story has a mistake in it, so it stopped.")})
		return
	}
	keep(s.chats[c.Chat], s.stories[p.Story], p)
	s.dueFirst(p, s.fastLocked(c.Chat, p), now, "")
	s.armLocked(c.Chat, p)
}

// chosenLocked marks choice n (from 1) of p's open question made: its
// buttons stay, each still working as a past choice, the one chosen
// showing "✓", highlighted. A question with no buttons for its choices
// is marked with that one alone. s.mu is held.
func (s *server) chosenLocked(chat string, p *play, n int) {
	if ch := s.chats[chat]; ch != nil {
		if i := ch.askedAt(p.Run, p.Step); i >= 0 {
			ch.Asked[i].Chose = n
		}
	}
	if len(p.Choices) > maxChoiceButtons || s.stories[p.Story].NoRewind || chatStory(s.stories[p.Story]) {
		s.markLocked(chat, p, chosenLabel(p.Choices, n))
		return
	}
	if !p.Open || p.AskPost == "" || !p.Buttons {
		return
	}
	s.queue(addon.Op{Op: "buttons", Chat: chat, Post: p.AskPost, Text: p.AskText, Buttons: choiceButtons(p.Run, p.Step, p.Choices, n)})
	p.AskPost, p.AskText = "", ""
}

// markLocked replaces the buttons of p's open question with one that
// shows what became of it, such as the play stopped. s.mu is held.
func (s *server) markLocked(chat string, p *play, label string) {
	s.markDataLocked(chat, p, label, "done")
}

// markDataLocked is markLocked with the button's data. s.mu is held.
func (s *server) markDataLocked(chat string, p *play, label, data string) {
	s.markButtonLocked(chat, p, addon.Button{Label: label, Data: data, Highlight: data == "done"})
}

func (s *server) markButtonLocked(chat string, p *play, button addon.Button) {
	if !p.Open || p.AskPost == "" || !p.Buttons {
		return
	}
	button.Label = fitLabel(button.Label)
	// With its text: signalbot keeps a post's text in memory only, so
	// after a restart it can edit the post only if the op brings it.
	s.queue(addon.Op{Op: "buttons", Chat: chat, Post: p.AskPost, Text: p.AskText, Buttons: [][]addon.Button{{button}}})
	p.AskPost, p.AskText = "", ""
}

// renewTyping is how often "typing…" is shown again in a long pause: the
// bot shows it for 10 seconds at most, until the addon's next post there.
const renewTyping = 9 * time.Second

// armLocked sets chat's timer for p's next line or step, if one is due,
// or, while a question is open, for its next reminder. Before a line,
// from p.Typing on, it shows "typing…", as if the line were being typed,
// and sets the timer to show it again if the line is more than
// renewTyping away; before p.Typing, it sets the timer for then. A line
// due past the posting window shows none. s.mu is held.
func (s *server) armLocked(chat string, p *play) {
	s.stopLocked(chat)
	due := p.Due
	if p.Open {
		due = s.remindAtLocked(p)
		if p.Look > 0 {
			due = p.Due
		}
		if p.Media == mediaWaits {
			due = s.clock.Now().Add(mediaPoll)
		}
	}
	if s.stopped || due.IsZero() || p.Paused {
		return
	}
	now := s.clock.Now()
	at := due
	// No typing for a line due past the posting window: it waits for
	// /story, and the bot would refuse it.
	// Picture requests and decisions are controls, not lines someone types.
	// In particular, opening a decision on an existing message sends no post
	// to clear a typing notification.
	typingLine := false
	if len(p.Lines) > 0 {
		line := lineUnpaced(p.Lines[0])
		typingLine = !strings.HasPrefix(line, pictureOfferMark) && !strings.HasPrefix(line, pictureRequestMark) &&
			!strings.HasPrefix(line, thoughtMark)
	}
	if !p.Open && (typingLine || p.Waiting && p.Next != "") && now.Before(due) && due.Before(p.Active.Add(postWindow)) && !s.onCallLocked(p) {
		switch {
		case now.Before(p.Typing): // the line before is still being read
			at = p.Typing
		default:
			s.queue(addon.Op{Op: "typing", Chat: chat})
			if due.Sub(now) > renewTyping {
				at = now.Add(renewTyping)
			}
		}
	}
	s.timers[chat] = s.clock.AfterFunc(max(at.Sub(now), 0), func() { s.tick(chat) })
}

// stopLocked stops chat's timer. s.mu is held.
func (s *server) stopLocked(chat string) {
	if t := s.timers[chat]; t != nil {
		t.Stop()
		delete(s.timers, chat)
	}
}

// stopTimers stops every timer, as the session ends.
func (s *server) stopTimers() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	for chat := range s.timers {
		s.stopLocked(chat)
	}
	for chat, t := range s.flushers {
		t.Stop()
		delete(s.flushers, chat)
	}
}

// tick does chat's next step: a line, the choices, the start or end of a
// wait, the next passage, or the ending.
func (s *server) tick(chat string) {
	s.mu.Lock()
	ch := s.chats[chat]
	if ch == nil || ch.Play == nil || ch.Play.Paused {
		s.mu.Unlock()
		return
	}
	p := ch.Play
	now := s.clock.Now()
	if p.Open && p.Media == mediaWaits {
		changed := s.mediaTickLocked(chat, p, s.fastLocked(chat, p), now)
		s.armLocked(chat, p)
		s.mu.Unlock()
		if changed {
			s.save()
		}
		return
	}
	if p.Open && p.Look > 0 {
		s.showViewLocked(chat, p, now)
		s.armLocked(chat, p)
		s.mu.Unlock()
		s.save()
		return
	}
	if p.Open {
		s.remindLocked(chat, p, now)
		s.mu.Unlock()
		s.save()
		return
	}
	if now.Before(p.Due) { // re-armed meanwhile, or typing is due
		s.armLocked(chat, p)
		s.mu.Unlock()
		return
	}
	delete(s.timers, chat)
	if !now.Before(p.Active.Add(postWindow)) { // the bot would refuse a post now
		p.Paused, p.Due, p.Typing = true, time.Time{}, time.Time{}
		s.mu.Unlock()
		s.save()
		s.log.Printf("story %s paused: past the posting window", p.Story)
		return
	}
	if p.posts() && !p.editsNext(now) {
		// signalbot would drop a post now: the step waits for a token, its
		// line typed meanwhile, as long as it takes (rate.go).
		if wait := s.roomLocked(chat, now); wait > 0 {
			p.Due = now.Add(wait)
			s.armLocked(chat, p)
			s.mu.Unlock()
			s.save()
			return
		}
	}
	fast := s.fastLocked(chat, p)
	switch {
	case len(p.Lines) > 0 && isDraftLine(p.Lines[0]):
		line := p.Lines[0]
		p.Lines = p.Lines[1:]
		if !s.draftLocked(chat, p, line) { // its network can't edit: the story can't go on
			s.log.Printf("story %s stopped: %s", p.Story, errNoDrafts)
			s.queue(addon.Op{Op: "post", Chat: chat, Text: statusLine(cantDraft)})
			ch.Play = nil
			s.unwatchLocked(chat, p)
			s.mu.Unlock()
			s.save()
			return
		}
		p.Last = line
		s.dueAfterLocked(p, fast, line, now)
	case len(p.Lines) > 0:
		line := p.Lines[0]
		if picture, incoming := strings.CutPrefix(line, pictureOfferMark); incoming {
			p.Lines = p.Lines[1:]
			picture, resumes := strings.CutPrefix(picture, pictureDecisionMark)
			key, picture := splitPictureRequest(picture)
			picture, _ = lineBeat(picture)
			p.PictureOffer = &pictureOffer{Resumes: resumes, Notice: key, Line: picture, Choices: p.Choices, Input: p.Input}
			p.Choices, p.Input = []story.Link{{Text: "Accept"}, {Text: "Decline"}}, nil
			prompt := statusLine(story.IncomingPicturePrompt)
			if key != "" {
				prompt = statusLine("Accept or decline?")
			}
			s.offerLocked(chat, p, prompt)
			break
		}
		if key, prompt := splitPictureRequest(line); key != "" {
			prompt, _, _ = lineParts(prompt)
			s.pictureNoticeLocked(chat, p, key, prompt)
			p.Lines = p.Lines[1:]
			if p.hasQueuedPictureDecision() {
				p.Due, p.Typing = now, now
			} else {
				s.dueFirst(p, fast, now, "")
			}
			break
		}
		text, _, pic, clip, vid := lineSplit(line)
		s.readAheadLocked(p)
		s.readClipsAheadLocked(p)
		mapped, wait := s.mapLineLocked(chat, ch, p, text, pic, now)
		if wait { // its map's picture, still being drawn: no "typing…" meanwhile
			p.Due, p.Typing = now.Add(mapRetry), now.Add(mapRetry)
			break
		}
		if s.videoWaitLocked(chat, p, vid, now) { // its video, still being read
			p.Due, p.Typing = now.Add(pictureRetry), now.Add(pictureRetry)
			break
		}
		shown := vid != nil && s.videos.next[chat].video != nil
		if shown { // in place of its picture
			pic = ""
		}
		pics := []string{pic} // of its line, or of each of its gallery's
		if g := galleryOf(p.Lines); len(g) > 1 && !mapped {
			pics = s.fitLocked(p, g)
		}
		if !mapped && s.pictureWaitLocked(chat, p, now, pics...) { // its picture, still being read
			p.Due, p.Typing = now.Add(pictureRetry), now.Add(pictureRetry)
			break
		}
		if !mapped && s.clipWaitLocked(chat, p, clip, now) { // its clip, still being read
			p.Due, p.Typing = now.Add(pictureRetry), now.Add(pictureRetry)
			break
		}
		p.Lines = p.Lines[len(pics):]
		unnamed := p.Unnamed || strings.HasPrefix(lineUnpaced(line), unnamedMark)
		p.Unnamed = false
		video := s.takeVideoLocked(chat, p, vid)
		post := func(op addon.Op) { s.postLocked(p, op) }
		if video != nil {
			heard := p.Lines[:min(vid.Heard, len(p.Lines))]
			unread := s.unseenLocked(p, line, heard)
			post = func(op addon.Op) {
				unread.ID = s.postLocked(p, op)
				s.videos.unread = unread
			}
			p.Lines = p.Lines[len(heard):]
		}
		s.keepsUnlockedLocked(p, line)
		if !mapped {
			text, mine := linePlayer(text)
			text, sys := lineSystem(text)
			audio, heard := addon.Audio{}, false
			if clip != "" {
				audio, heard = s.clipLocked(p.Story, clip)
			}
			if video != nil {
				text = vid.Text
			} else if w := lineWithout(line); w != "" && !heard {
				if _, ok := s.pictureLocked(p.Story, pic); pic == "" || !ok {
					text = w
				}
			} else if heard {
				text = cmp.Or(lineClip(line).Text, text)
			}
			text = s.voicedLocked(chat, p, text)
			if text != "" && strings.HasPrefix(lineUnpaced(line), thoughtMark) {
				if inner, ok := strings.CutPrefix(text, "_"); ok && strings.HasSuffix(inner, "_") {
					text = strings.TrimSpace(strings.TrimSuffix(inner, "_"))
				}
				text = "_[" + text + "]_"
			} else if sys {
				text = italicLine(text)
			} else if !mine && !unnamed {
				text = s.namedLocked(p, text)
			}
			op := addon.Op{Op: "post", Chat: chat, Text: styled(text)}
			for _, pic := range pics {
				if pic == "" {
					continue
				}
				if img, ok := s.pictureLocked(p.Story, pic); ok {
					op.Images = append(op.Images, img)
				}
			}
			if video != nil {
				op.Video = video
				p.ClipUntil = now.Add(s.clipPauseLocked(p.Story, fast, line)) // as a clip's, below
			}
			if heard {
				op.Audio = &audio
				// Its pause is taken now, while the clip is cached: the
				// next passage's first line (dueFirst) waits for it even
				// if the cache drops it, or the server restarts, first.
				p.ClipUntil = now.Add(s.clipPauseLocked(p.Story, fast, line))
			}
			if mine && strings.TrimSpace(text) != "" {
				if pic == "" && clip == "" && video == nil && s.openOutgoingLocked(p, line, text, p.Lines) {
					s.offerLocked(chat, p, "")
					break
				}
				text = outboundLine(text)
				op.Text = text
			} else if mine && (op.Images != nil || op.Audio != nil || op.Video != nil) {
				// The reader's own picture, clip or video with no caption: theirs
				// all the same.
				op.Text = strings.TrimSpace(outboundLine(""))
			}
			if (op.Audio != nil || op.Video != nil) && !mine && (len(p.Lines) == 0 && len(p.Choices) > 0 || s.stageNextLocked(p)) {
				// A clip or video is posted on its own, never with the menu or the
				// keyboard: then the menu or the staged reply, as below.
				post(op)
				if text != "" {
					p.Said = append(p.Said, plain(text))[max(len(p.Said)+1-maxSaid, 0):]
				}
				s.offerLocked(chat, p, "")
				break
			}
			if len(p.Lines) == 0 && len(p.Choices) > 0 && !mine {
				s.offerLocked(chat, p, text, op.Images...)
				break
			}
			if !mine && (op.Text != "" || op.Images != nil) && len(p.Lines) > 0 && s.stageNextLocked(p) {
				if text != "" {
					p.Said = append(p.Said, plain(text))[max(len(p.Said)+1-maxSaid, 0):]
				}
				s.offerLocked(chat, p, op.Text, op.Images...)
				break
			}
			if op.Text != "" || op.Images != nil || op.Audio != nil || op.Video != nil {
				post(op)
			}
			if text != "" {
				p.Said = append(p.Said, plain(text))[max(len(p.Said)+1-maxSaid, 0):]
			}
		}
		p.Last = line
		s.dueAfterLocked(p, fast, line, now)
	case len(p.Choices) > 0 || p.Input != nil:
		s.offerLocked(chat, p, "")
	case p.Delay > 0 && !p.Waiting:
		p.Call = false // a real wait ends a call
		wait := s.scale(p.Delay)
		if fast {
			wait = s.scale(min(p.Delay, fastDelay))
		}
		p.Waiting, p.Due = true, now.Add(wait)
		// The apps show their spinner in a delay's end, and its line as it
		// ends; none in fast mode, whose line comes fastLine after, or in a
		// story with voices, whose next line may start a call.
		p.Typing = p.Due
		if !fast && s.stories[p.Story].Voices == nil {
			p.Typing = p.Due.Add(-min(wait, s.scale(delayTyping)))
		}
		if st := s.stories[p.Story]; (p.Delay >= minBusy || st.BusyAlways) && !p.OwnBusy && !st.BusyOwn { // the story's own delay, before STORY_SPEED
			s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: styled(s.storyBusyLocked(p))})
		} else if p.Keyboard && len(p.Keys) > 0 && p.Keys[0] != blankReplyKey {
			s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: keyboardFiller})
		}
		if !p.Due.Before(p.Active.Add(postWindow)) {
			s.queue(addon.Op{Op: "post", Chat: chat, Text: statusLine("The story goes on in " + humanDuration(wait) + ". If nobody here has used it since, send /story then to carry on.")})
		}
	case s.mediaHoldLocked(chat, p, fast): // its chapter's videos aren't there
	case p.Next != "":
		prev := p.Last // the line on screen, read before the next passage's first
		if p.Waiting { // back from a wait: the next post notifies, at once
			p.Loud, prev = true, afterDelay
		}
		if err := s.enterLocked(p, p.Next, ch.mapOfChat(p.Story)); err != nil {
			s.log.Printf("story %s stopped: %s", p.Story, errKind(err))
			ch.Play = nil
			s.unwatchLocked(chat, p)
			s.mu.Unlock()
			s.save()
			return
		}
		keep(ch, s.stories[p.Story], p)
		s.dueFirst(p, fast, now, prev)
	default: // the end
		s.endLocked(chat, ch, p)
		s.mu.Unlock()
		s.save()
		return
	}
	s.armLocked(chat, p)
	s.mu.Unlock()
	s.save()
}

// dueAfterLocked sets when p's next step is due, and its "typing…",
// after line was posted now. s.mu is held.
func (s *server) dueAfterLocked(p *play, fast bool, line string, now time.Time) {
	next, typing := time.Second, time.Second
	switch {
	case p.hasQueuedPictureDecision():
		next, typing = 0, 0
	case len(p.Lines) > 0:
		next, typing = s.linePause(p.Story, fast, line, p.Lines[0])
	case p.Delay > 0 && !fast && len(p.Choices) == 0 && p.Input == nil: // the wait starts once the line is read, as the apps time it
		next = max(s.readWait(s.timingOf(p.Story), line), s.clipPauseLocked(p.Story, fast, line))
	case p.Delay == 0 && p.Next != "" && len(p.Choices) == 0 && p.Input == nil: // the next passage's first line waits for this one to be read (dueFirst)
		next, typing = 0, 0
	default: // choices, a delay in fast mode, or the end: after the line's clip, if any
		next = max(next, s.clipPauseLocked(p.Story, fast, line))
	}
	p.Due, p.Typing = now.Add(next), now.Add(next-typing)
}

// isDraftLine is whether line, as a play keeps it, is a draft's.
func isDraftLine(line string) bool {
	_, _, _, ok := lineDraft(line)
	return ok
}

// openOutgoingLocked stages a keyboard reply and consumes its story lines.
// The caller posts the keyboard, either with dialogue or on its own.
func (s *server) openOutgoingLocked(p *play, line, text string, following []string) bool {
	key := strings.TrimSpace(text)
	if !s.cfg.Keyboard || !p.Keyboard || !p.validReplyKey(key) || p.hasQueuedPictureDecision() {
		return false
	}
	lines := []string{key}
	for _, next := range following {
		_, beat := lineBeat(next)
		body, _, attachment, clip, video := lineSplit(next)
		body, own := linePlayer(body)
		if !own || attachment != "" || clip != "" || video != nil || beat > 0 || strings.TrimSpace(body) == "" {
			break
		}
		lines = append(lines, strings.TrimSpace(body))
	}
	if joined := story.JoinSentences(lines); p.validReplyKey(joined) {
		key = joined
		following = following[len(lines)-1:]
	}
	p.Lines, p.Outgoing, p.Last = following, key, line
	p.Step++
	return true
}

// stageNextLocked puts p's next line on the reply keyboard, beside the
// line just posted (openOutgoingLocked), when the player says it and it
// has no beat, picture or clip. s.mu is held.
func (s *server) stageNextLocked(p *play) bool {
	if len(p.Lines) == 0 {
		return false
	}
	upcoming := p.Lines[0]
	_, beat := lineBeat(upcoming)
	body, _, attachment, clip, video := lineSplit(upcoming)
	body, own := linePlayer(body)
	return own && beat == 0 && attachment == "" && clip == "" && video == nil && s.openOutgoingLocked(p, upcoming, body, p.Lines[1:])
}

// sendOutgoingLocked sends p's staged player line and goes on: sent is
// the player's message that sent it, or "" for the bot to post it, as
// it posts a player line with no keyboard. s.mu is held.
func (s *server) sendOutgoingLocked(chat string, p *play, sent string) {
	line := sent
	if sent == "" {
		line = p.Outgoing
		s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: outboundLine(line)})
	}
	p.Outgoing, p.Open = "", false
	p.Said = append(p.Said, line)[max(len(p.Said)+1-maxSaid, 0):]
	s.dueFirst(p, s.fastLocked(chat, p), s.clock.Now(), p.Last)
	s.armLocked(chat, p)
}

// posts reports whether p's next step, as tick takes it, posts: all but
// going on to the next passage. A delay may post nothing, but waits for a
// token all the same.
func (p *play) posts() bool {
	return len(p.Lines) > 0 || len(p.Choices) > 0 || p.Input != nil || p.Delay > 0 && !p.Waiting || p.Next == ""
}

// A braille blank is an invisible key label and is ignored if tapped.
// Telegram rejects it as the entire message text.
const blankReplyKey = "\u2800"

// The texts of filler posts: Telegram needs a message to change the
// reply keyboard, or to show buttons under.
var (
	dialogueFiller = statusLine("Choose your dialogue")
	choicesFiller  = statusLine("Choices")
	keyboardFiller = statusLine("Reply keyboard updated.")
)

// deleteOp is the outbox's op that deletes a post sent before (its Post),
// for a bot that says it can (Server.Deletes).
const deleteOp = "delete"

// deletes reports whether the bot can delete a post.
func (s *server) deletes() bool { return s.srv != nil && s.srv.Deletes() }

// fills reports whether op is a filler, sent only for the keyboard.
func fills(op addon.Op) bool {
	return len(op.Buttons) == 0 && len(op.Images) == 0 && op.Audio == nil && op.Video == nil &&
		(op.Text == dialogueFiller || op.Text == choicesFiller || op.Text == keyboardFiller)
}

// keysPostedLocked deletes chat's last filler, now that a later post has
// set or taken away the reply keyboard, and remembers filler, that post's
// ID, if it is one itself ("" if not). Telegram's apps drop a keyboard
// with the message that set it, so the filler holding the keyboard on
// screen stays until then. s.mu is held.
func (s *server) keysPostedLocked(chat, filler string) {
	ch := s.chats[chat]
	if ch == nil || !s.deletes() {
		return
	}
	old := ch.Filler
	ch.Filler = filler
	if old != "" {
		s.queue(addon.Op{Op: deleteOp, Chat: chat, Post: old})
	}
}

// postLocked queues post op of p's: silent, unless a wait has just ended,
// when it notifies, once. More pictures than a post takes go as several
// (galleryLocked). It is the op's ID, the last's of several, which has
// its buttons. s.mu is held.
func (s *server) postLocked(p *play, op addon.Op) string {
	want := s.wantKeys(p)
	if len(want) == 0 && p.UsedKeys {
		// As many blank keys as the keyboard had, so it keeps its size.
		want = slices.Repeat([]string{blankReplyKey}, max(len(p.Keys), 1))
	}
	changed := p.Keyboard && !slices.Equal(p.Keys, want)
	if !changed && p.Keyboard && len(want) > 0 && len(op.Buttons) == 0 && s.deletes() {
		// The same keys again, so the filler holding them can go.
		ch := s.chats[op.Chat]
		changed = ch != nil && ch.Filler != "" || fills(op)
	}
	if changed {
		if len(op.Buttons) == 0 {
			op.Keyboard, op.NoKeyboard = want, len(want) == 0
		} else {
			// Telegram can't replace a reply keyboard and show inline
			// buttons in the same message.
			id := s.queue(addon.Op{Op: "post", Chat: op.Chat, Text: keyboardFiller, Keyboard: want, NoKeyboard: len(want) == 0})
			s.keysPostedLocked(op.Chat, id)
			if len(want) == 0 {
				s.keysPostedLocked(op.Chat, "") // it holds no keyboard
			}
		}
		p.Keys = want
		p.UsedKeys = p.UsedKeys || len(want) > 0
	}
	if p.Keyboard {
		p.KeysRun, p.KeysStep = p.Run, p.Step
	}
	op.Silent = op.Op == "post" && !p.Loud
	p.Loud = false
	id := s.galleryLocked(p.MaxImages, op)
	if op.Keyboard != nil || op.NoKeyboard {
		filler := ""
		if fills(op) {
			filler = id
		}
		s.keysPostedLocked(op.Chat, filler)
		if op.NoKeyboard {
			s.keysPostedLocked(op.Chat, "") // it holds no keyboard
		}
	}
	return id
}

// maxPicture is the most a picture posted may hold: the bot's cap.
const maxPicture = 2 << 20

// callCaption is the caption of the picture posted as a call starts.
const callCaption = "incoming call"

// callMark comes before each line heard on a call.
const callMark = "🔊 "

// voicedLocked is text, a line of p's as lineParts gives it, as posted
// for its speaker, in a story with Voices: plain if it has none, else
// after their mark, in italics, and, on a call, after callMark. A
// speaker's line starts a call, unless the speaker is the story's
// service, and the call lasts till the next wait: as it starts, the
// call's picture is posted, captioned callCaption. Outside a call, a
// speaker's picture is posted the first time they speak. s.mu is held.
func (s *server) voicedLocked(chat string, p *play, text string) string {
	text, id := lineVoice(text)
	st := s.stories[p.Story]
	if id == "" || st == nil || st.Voices == nil {
		return text
	}
	vs := st.Voices
	v, ok := vs.Speakers[id]
	if !ok {
		v = story.Voice{Mark: "**" + strings.ToUpper(id[:1]) + id[1:] + ":**"}
	}
	show := func(file, caption string) {
		op := addon.Op{Op: "post", Chat: chat, Text: caption}
		if img, ok := s.pictureLocked(p.Story, file); ok {
			img.Sticker, img.Pack = false, nil // a face, or the call's own picture
			op.Images = []addon.Image{img}
		}
		s.postLocked(p, op)
	}
	mark := v.Mark + " "
	switch {
	case id != vs.Service:
		if !p.Call {
			p.Call = true
			if vs.Call != "" {
				show(vs.Call, callCaption)
			}
		}
		mark = callMark + mark
	case v.Picture != "" && !slices.Contains(p.Shown, id):
		p.Shown = append(p.Shown, id)
		show(v.Picture, v.Caption)
	}
	return mark + italicLine(text)
}

// italicLine is line in italics, each of its rows by itself, as not every
// network has them over a line break, or as it is where it is empty or
// has a "_" of its own, which the italics would break.
func italicLine(line string) string {
	t := strings.TrimSpace(line)
	if t == "" || strings.Contains(t, "_") {
		return line
	}
	rows := strings.Split(t, "\n")
	for i, r := range rows {
		if r = strings.TrimSpace(r); r != "" {
			rows[i] = "_" + r + "_"
		}
	}
	return strings.Join(rows, "\n")
}

// pictureLocked is the picture file of story id's package, as a post's
// image: kept in a bounded cache; false if it can't be read, or is over
// maxPicture, and logs why. A story's picture that is slow to read is
// read ahead, outside s.mu (loadPictureLocked): false if it is not read
// yet. s.mu is held.
func (s *server) pictureLocked(id, file string) (addon.Image, bool) {
	key := id + "\x00" + file
	if img, ok := s.pictures[key]; ok {
		i := slices.Index(s.pictureOrder, key)
		copy(s.pictureOrder[i:], s.pictureOrder[i+1:])
		s.pictureOrder[len(s.pictureOrder)-1] = key
		return img, img.Data != ""
	}
	if s.slowPicturesLocked(id) {
		s.log.Printf("story %s: a picture isn't read yet, or took too long to read: its line is posted without it", id)
		return addon.Image{}, false
	}
	st := s.stories[id]
	var open func(string) ([]byte, error)
	switch {
	case st == nil:
	case st.Picture != nil && st.Picture.Open != nil:
		open = st.Picture.Open
	case st.Voices != nil:
		open = st.Voices.Open
	}
	if open == nil {
		s.log.Printf("story %s: no picture reader: its line is posted without the picture", id)
		return s.keepPictureLocked(key, addon.Image{})
	}
	b, err := open(file)
	img := s.pictureOf(id, file, b, err)
	if chatStory(st) { // its author's picture, never a sticker
		img.Sticker, img.Pack = false, nil
	}
	return s.keepPictureLocked(key, img)
}

// pictureOf is the picture file of story id's package, read as b or
// not, with err, as a post's image; its Data is "" if it can't be read
// or is over maxPicture, and the log says why.
func (s *server) pictureOf(id, file string, b []byte, err error) addon.Image {
	switch {
	case err != nil:
		s.log.Printf("story %s: a picture can't be read: %v", id, err)
	case len(b) > maxPicture:
		s.log.Printf("story %s: a picture is over %d MB: its line is posted without it", id, maxPicture>>20)
	default:
		mime, name := pictureType(file, b)
		img := addon.Image{Data: base64.StdEncoding.EncodeToString(b), MimeType: mime, Name: name}
		if mime == "image/png" && seeThrough(b) {
			img.Sticker = true
			if hash, err := pictureHash(b); err == nil {
				img.Pack = knownPacks.sticker(hash)
			}
		}
		return img
	}
	return addon.Image{}
}

// keepPictureLocked keeps img, by key, in the bounded cache of pictures,
// and is it, and whether it has data. s.mu is held.
func (s *server) keepPictureLocked(key string, img addon.Image) (addon.Image, bool) {
	if s.pictures == nil {
		s.pictures = map[string]addon.Image{}
	}
	const maxCachedPictures = 128
	const maxCachedPictureBytes = 16 << 20
	if old, ok := s.pictures[key]; ok {
		s.pictureBytes -= len(old.Data)
		s.pictureOrder = slices.DeleteFunc(s.pictureOrder, func(k string) bool { return k == key })
	}
	s.pictures[key] = img
	s.pictureOrder = append(s.pictureOrder, key)
	s.pictureBytes += len(img.Data)
	evicted := 0
	for len(s.pictures) > maxCachedPictures || s.pictureBytes > maxCachedPictureBytes {
		oldest := s.pictureOrder[evicted]
		s.pictureBytes -= len(s.pictures[oldest].Data)
		delete(s.pictures, oldest)
		evicted++
	}
	s.pictureOrder = slices.Delete(s.pictureOrder, 0, evicted)
	return img, img.Data != ""
}

// jpegStart is how a JPEG's bytes start.
const jpegStart = "\xff\xd8\xff"

// pictureType is the MIME type and name of the picture file, read as b:
// by its name, but a JPEG if b is one, named so, as a Unity picture is
// whose name says PNG.
func pictureType(file string, b []byte) (string, string) {
	name := path.Base(file)
	if mime := imageType(file); mime == "image/jpeg" || !bytes.HasPrefix(b, []byte(jpegStart)) {
		return mime, name
	}
	return "image/jpeg", strings.TrimSuffix(name, path.Ext(name)) + ".jpg"
}

// imageType is a picture file's MIME type, by its name.
func imageType(file string) string {
	switch strings.ToLower(path.Ext(file)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	}
	return "image/png"
}

// dueFirst sets p.Due for a passage's first line, from now, in fast
// mode if fast, after prev, the line on screen ("" for none: after the
// reader's pick or at the start; afterDelay after a delay), as linePause times it,
// and p.Typing for the part of it that shows "typing…"; never before
// p.ClipUntil, the clip last posted played.
func (s *server) dueFirst(p *play, fast bool, now time.Time, prev string) {
	wait, typing := max(s.scale(time.Second), s.clipPauseLocked(p.Story, fast, prev)), time.Duration(0)
	if len(p.Lines) > 0 {
		wait, typing = s.linePause(p.Story, fast, prev, p.Lines[0])
	}
	wait = max(wait, p.ClipUntil.Sub(now)) // the clip last posted plays out first
	p.Due, p.Typing, p.Last = now.Add(wait), now.Add(wait-typing), ""
}

// Reminders of a question left unanswered, as the original app's "[… is
// waiting for you.]": remindFirst after it is posted, and again
// remindSecond after it. One that would fall past the posting window is
// dropped, never moved, and so is any after it.
const (
	remindFirst  = time.Hour
	remindSecond = 23 * time.Hour
)

// defaultWaiting is the reminder in a story with no StoryWaiting.
const defaultWaiting = "[Waiting for your answer.]"

// remindTimes is how long after p's question is asked each reminder of it
// comes: a chat story's own times, one of a day brought into the posting
// window.
func (s *server) remindTimes(p *play) []time.Duration {
	st := s.stories[p.Story]
	if !chatStory(st) {
		return []time.Duration{remindFirst, remindSecond}
	}
	times := slices.Clone(st.Chat.Reminders)
	for i, d := range times {
		if d >= postWindow && d <= 24*time.Hour {
			times[i] = remindSecond
		}
	}
	slices.Sort(times)
	return slices.Compact(times)
}

// remindAtLocked is when p's next reminder of its open question is due, or zero
// if none is to come: none once it is answered or the play is paused.
// s.mu is held.
func (s *server) remindAtLocked(p *play) time.Time {
	times := s.remindTimes(p)
	if !p.Open || p.Paused || p.AskedAt.IsZero() || p.Reminded >= len(times) {
		return time.Time{}
	}
	at := p.AskedAt.Add(times[p.Reminded])
	if !at.Before(p.Active.Add(postWindow)) {
		return time.Time{}
	}
	return at
}

// waitingLocked is the reminder of p's open question: its story's
// StoryWaiting, or, in a chat story, who waits, else defaultWaiting. s.mu
// is held.
func (s *server) waitingLocked(p *play) string {
	st := s.stories[p.Story]
	if e, ok := st.Engine.(*story.ChatEngine); ok {
		if w := e.Waiting(p.State); w != "" {
			return "[" + w + "]"
		}
	}
	return s.storyLineLocked(p, st.Wait, defaultWaiting)
}

// remindLocked posts p's next reminder of its open question, if it is
// due by now, notifying, and arms the timer for the one after; past the
// posting window, none is posted, nor any after it. s.mu is held.
func (s *server) remindLocked(chat string, p *play, now time.Time) {
	at := s.remindAtLocked(p)
	switch {
	case at.IsZero():
		return
	case now.Before(at): // re-armed meanwhile
		s.armLocked(chat, p)
		return
	}
	delete(s.timers, chat)
	if !now.Before(p.Active.Add(postWindow)) { // the bot would refuse a post now
		p.Reminded = len(s.remindTimes(p))
	} else {
		p.Reminded++
		// Any other that came due meanwhile, such as while the engine was
		// down, is skipped: one reminder, not two at once.
		for at := s.remindAtLocked(p); !at.IsZero() && !now.Before(at); at = s.remindAtLocked(p) {
			p.Reminded++
		}
		s.queueLoud(addon.Op{Op: "post", Chat: chat, Text: styled(s.waitingLocked(p))})
		s.log.Printf("story %s: a question is waiting, reminder %d", p.Story, p.Reminded)
	}
	s.armLocked(chat, p)
}

// maxBack is the most buttons an ending has: 5 rows of 5, its restart,
// its pace, its rewinds and its extra stories; maxExtras is the most of
// those it offers. extraPress starts an ending's button that starts an
// extra story: extraPress.<run>.<id>.
const (
	maxBack    = 25
	maxExtras  = 5
	extraPress = "x"
)

// endLocked posts the ending, counts it for the chat, and ends the
// playthrough. s.mu is held.
func (s *server) endLocked(chat string, ch *chat, p *play) {
	s.statusLocked(chat, p)
	st := s.stories[p.Story]
	if ch.Found == nil {
		ch.Found = map[string][]string{}
	}
	if !slices.Contains(ch.Found[p.Story], p.Passage) {
		ch.Found[p.Story] = append(ch.Found[p.Story], p.Passage)
	}
	all := endingsOf(st)
	// An ending only play reveals, like a passage whose links are all
	// in branches, counts once found, while the story can still end there.
	for _, e := range ch.Found[p.Story] {
		if !slices.Contains(all, e) && st.MayEnd(e) {
			all = append(all, e)
		}
	}
	found := 0
	for _, e := range ch.Found[p.Story] {
		if slices.Contains(all, e) {
			found++
		}
	}
	// The list again, or rewind to each checkpoint reached past the
	// start, as buttons where the chat shows them; else restart or
	// rewind, as commands.
	title := "— The End —"
	if e, ok := st.Ending(p.Passage); ok && e.Text != "" {
		title = "— The End: " + e.Text + " —"
	}
	text := fmt.Sprintf("%s\n%d of %d endings found.", title, found, len(all))
	reached := reachedOf(p.Reached, p.Mark)
	menu := backMenu(st, reached)
	extras := s.extras[p.Story]
	extras = extras[:min(len(extras), maxExtras)]
	hasDelay := st.HasPlayDelay()
	op := addon.Op{Op: "post", Chat: chat}
	switch {
	case st.AuthoredNewGame && p.Buttons:
		op.OnPress = pressTool
		op.Buttons = [][]addon.Button{{
			{Label: "New Game", Data: fmt.Sprintf("restart.%d", p.Run)},
			{Label: "Library", Data: libraryPress},
		}}
	case st.AuthoredNewGame:
		text += "\n/story restart to play again.\n/story list for the library."
	case p.Buttons:
		op.OnPress = pressTool
		var btns []addon.Button
		if st.NoRewind {
			btns = append(btns, addon.Button{Label: "New Game", Data: fmt.Sprintf("restart.%d", p.Run)})
		} else if chatStory(st) { // perhaps with no checkpoint
			btns = append(btns, addon.Button{Label: "🔄 Start again", Data: fmt.Sprintf("restart.%d", p.Run)})
		}
		if hasDelay {
			btns = append(btns, paceButton(p.Run, ch.Fast))
		}
		// Reserve the last slot for Library and use the remaining
		// space for the latest checkpoints, in story order.
		rewinds := menu[1:]
		room := maxBack - 1 - len(extras) - len(btns)
		rewinds = rewinds[max(0, len(rewinds)-room):]
		for _, b := range rewinds {
			btns = append(btns, addon.Button{Label: rewindButtonLabel(b.label), Data: fmt.Sprintf("back.%d.%d", p.Run, b.at)})
		}
		for _, xid := range extras {
			x := st.Extras[s.extraAt[xid]]
			if x.Reply != "" {
				text += "\n" + x.Reply
			}
			// With the run, so a press of an older ending's is refused,
			// not stopping a play since.
			btns = append(btns, addon.Button{Label: fitLabel("▶️ " + x.Text), Data: fmt.Sprintf("%s.%d.%s", extraPress, p.Run, xid)})
		}
		btns = append(btns, addon.Button{Label: "📚 Library", Data: libraryPress})
		for row := range slices.Chunk(btns, 5) {
			op.Buttons = append(op.Buttons, row)
		}
	case len(menu) > 1:
		cmds := []string{"/story restart"}
		for _, b := range menu[1:] {
			cmds = append(cmds, "/story rewind "+b.label)
		}
		text += "\n" + strings.Join(cmds, "\n")
	default:
		text += "\n/story restart to play again."
	}
	if !p.Buttons && hasDelay && !st.AuthoredNewGame {
		text += "\n" + paceHint(ch.Fast)
	}
	ch.Play = nil // so the commands below are resolved with no play on
	s.sweepIFLocked()
	if !p.Buttons && !st.AuthoredNewGame {
		for _, xid := range extras {
			x := st.Extras[s.extraAt[xid]]
			text += "\n" + cmp.Or(x.Reply, "▶️ "+x.Text) + "\n" + s.startCommandLocked(ch, xid)
		}
	}
	op.Text = text
	p.UsedKeys = false // clear the keyboard after the story ends
	if id := s.postLocked(p, op); op.Buttons != nil {
		ch.EndPost, ch.EndText, ch.EndButtons = id, op.Text, op.Buttons
	}
	ch.Back, ch.Reached = p.Mark, reached
	if ch.Back == nil && chatStory(st) { // it passed no checkpoint, but can start again
		ch.Back = &mark{Story: p.Story, Passage: st.Start}
	}
	s.unwatchLocked(chat, p)
	s.stopLocked(chat)
	s.afterEndLocked(chat, ch, p)
	s.log.Printf("story %s ended: %d of %d endings found", p.Story, found, len(all))
}

// startCommandLocked is the command that starts story id in ch: by its
// title, with its language code if the title alone starts another, else
// by its id. s.mu is held.
func (s *server) startCommandLocked(ch *chat, id string) string {
	title := displayTitle(s.stories[id].Title)
	cmds := []string{`/story "` + title + `"`}
	if code, ok := langOf(id); ok {
		cmds = append(cmds, cmds[0]+" "+code)
	}
	for _, c := range cmds {
		if got, _, why := s.resolveLocked(ch, strings.TrimPrefix(c, "/story ")); got == id && why == "" {
			return c
		}
	}
	return "/story " + id
}

// paceButton is an ending's button that turns fast mode on, or, if fast,
// off, for run.
func paceButton(run int, fast bool) addon.Button {
	if fast {
		return addon.Button{Label: "▶️ Normal pace", Data: fmt.Sprintf("normal.%d", run)}
	}
	return addon.Button{Label: "⏩ Fast mode", Data: fmt.Sprintf("fast.%d", run)}
}

// paceHint is an ending's line, where it has no buttons, saying how to
// turn fast mode on, or, if fast, off.
func paceHint(fast bool) string {
	if fast {
		return "/story normal for the normal pace."
	}
	return "/story fast for fast mode."
}

// paceLocked turns fast mode on in chat, or off, as /story fast and
// /story normal do, and as an ending's pace button does: once the chat
// has reached an ending of the story on, or the one that last ended, or,
// with neither, of any. A
// wait on is cut to fast mode's. The latest ending's pace button shows
// the change. It is the answer. s.mu is held.
func (s *server) paceLocked(chat string, ch *chat, fast bool) string {
	// The story on, or the one that last ended; with neither, any.
	id, _, _, _ := playedLocked(ch)
	if fast && (id != "" && !s.foundLocked(ch, id) || id == "" && len(ch.Found) == 0) {
		return "Fast mode opens once you've reached an ending."
	}
	ch.Fast = fast
	if p := ch.Play; fast && p != nil && p.Waiting && !p.Paused && !p.Open && !p.Due.IsZero() {
		if due := s.clock.Now().Add(s.scale(fastDelay)); due.Before(p.Due) {
			p.Due, p.Typing = due, due // fast mode's delay shows no "typing…"
			s.armLocked(chat, p)
		}
	}
	if ch.EndPost != "" && ch.EndButtons != nil {
		rows := make([][]addon.Button, len(ch.EndButtons))
		for i, row := range ch.EndButtons {
			rows[i] = slices.Clone(row)
			for j, b := range row {
				if kind, run, ok := strings.Cut(b.Data, "."); ok && (kind == "fast" || kind == "normal") {
					n, _ := strconv.Atoi(run)
					rows[i][j] = paceButton(n, fast)
				}
			}
		}
		ch.EndButtons = rows
		s.queue(addon.Op{Op: "buttons", Chat: chat, Post: ch.EndPost, Text: ch.EndText, Buttons: rows})
	}
	if fast {
		s.log.Printf("fast mode on")
		return "⏩ Fast mode: a line every moment, and each delay a few seconds. /story normal to go back."
	}
	s.log.Printf("fast mode off")
	return "▶️ Normal pace."
}

// watchID begins the name of the watch that takes a chat's typed answers; watchFor is
// how long it is asked for, which the bot cuts to its watch_max. Each
// command, press and typed answer renews it.
const (
	watchID  = "story"
	watchFor = 48 * time.Hour
)

// watchLocked is the ID of the watch of the story on in chat, or "" if
// none is on. s.mu is held.
func (s *server) watchLocked(chat string) string {
	if ch := s.chats[chat]; ch != nil && ch.Play != nil {
		return ch.Play.watchName()
	}
	return ""
}

// renew is res with watch id, from watchLocked as the action that answers
// with res left it, asked for, renewed, if a story is on and the bot
// takes reply watches.
func (s *server) renew(id string, res addon.Result) addon.Result {
	if id == "" || !s.srv.WatchReplies() {
		return res
	}
	if res.Meta == nil {
		res.Meta = &addon.ResultMeta{}
	}
	res.Meta.Watch = &addon.Watch{ID: id, Replies: true, Tool: replyTool,
		Until: s.clock.Now().Add(watchFor).Format(time.RFC3339)}
	return res
}

// unwatchLocked ends p's watch in chat, so its messages go to the model
// again. s.mu is held.
func (s *server) unwatchLocked(chat string, p *play) {
	delete(s.videos.next, chat) // read, but its line won't come
	if s.srv.WatchReplies() {
		s.queue(addon.Op{Op: "unwatch", Chat: chat, Watch: p.watchName()})
	}
}

// watchName is the ID of p's watch: each playthrough has its own, so an
// unwatch of an earlier one, which the bot keeps for a while if it had
// already ended, never ends a later one before it begins.
func (p *play) watchName() string {
	if p.Watch == "" {
		return watchID
	}
	return p.Watch
}

// reply is a typed answer: a message in a DM, while a story is on. At
// an open choice, a number or a choice's exact words pick it; anything
// else the model reads, and picks the choice it means, or the question
// is asked again. Otherwise it is told the story is going on.
func (s *server) reply(_ context.Context, c *addon.Context, raw json.RawMessage) (addon.Result, error) {
	var a struct {
		Text string `json:"text"`
	}
	if err := addon.DecodeArgs(raw, &a); err != nil {
		return addon.Result{}, err
	}
	if !fromChat(c) || c.Group { // a group's: only a watch from before stories left groups
		return addon.Result{}, nil
	}
	text := strings.TrimSpace(a.Text)
	if text == blankReplyKey {
		return addon.Result{}, nil
	}
	s.mu.Lock()
	ch := s.chats[c.Chat]
	if ch != nil && s.questionLocked(c, ch, text) {
		s.mu.Unlock()
		s.save()
		return s.watching(c.Chat, addon.Result{}), nil
	}
	if ch == nil || ch.Play == nil {
		s.mu.Unlock()
		return addon.Result{}, nil
	}
	p := ch.Play
	now := s.clock.Now()
	p.Active, p.Keyboard, p.KeyMax = now, c.Keyboard, c.KeyboardMax
	p.Buttons = p.Buttons || c.Buttons
	switch {
	case p.Paused: // carry on, as /story does
		p.Paused = false
		s.notBeforeLocked(p, now.Add(s.scale(firstLine)))
		s.armLocked(c.Chat, p)
	case s.stories[p.Story].IFPath != "": // a parser game's command: queued while its game answers
		s.ifTypedLocked(c.Chat, p, text)
	case !p.Open: // the other side is busy: it sits there unread
	case p.Outgoing != "":
		if slices.Equal(strings.Fields(text), strings.Fields(p.Outgoing)) {
			s.sendOutgoingLocked(c.Chat, p, text)
		} else if !slices.Equal(s.wantKeys(p), []string{p.Outgoing}) {
			s.sendOutgoingLocked(c.Chat, p, "") // its key is gone: nothing else could send it
		}
	case text == "":
		s.hintLocked(c.Chat, p)
	case p.Input != nil:
		s.answerLocked(c, p, text)
	default:
		keys := p.liveKeys()
		if i := slices.IndexFunc(p.SpeechKeys, func(k speechKey) bool { return k.Text == text }); i >= 0 && slices.Contains(keys, text) {
			s.takeSpeechKeyLocked(c, ch, p, p.SpeechKeys[i])
			break
		}
		n := slices.Index(keys, text) + 1
		if len(p.SpeechKeys) != 0 {
			n = 0
		}
		keyboardChoice := n > 0 && n <= len(p.Choices)
		sentReply, sentCombined := false, false
		if keyboardChoice {
			choice := p.Choices[n-1]
			sentCombined = text == strings.TrimSpace(choice.KeyboardReply)
			sentReply = sentCombined || text == strings.TrimSpace(choice.Reply)
		}
		if !keyboardChoice {
			n = 0
		}
		if n == 0 {
			n = plainPick(text, p.Choices, p.ChoiceKeys)
		}
		if n == 0 && s.viewsLocked(p) {
			n = p.viewWord(text)
		}
		if n > 0 {
			if keyboardChoice && !sentReply {
				if _, why := s.chooseLocked(c, p.Step, n, true); why != "" {
					s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: why})
				}
			} else {
				s.typedLocked(c, p.Step, n, text, sentCombined)
			}
		} else if s.srv.CanSample() && !s.asking[c.Chat] {
			s.asking[c.Chat] = true
			s.asks.Add(1)
			go s.ask(c, p.Run, p.Step, slices.Clone(p.Said), plain(p.Ask), slices.Clone(p.Choices), text)
		} else if !s.asking[c.Chat] {
			s.hintLocked(c.Chat, p) // no model to read it
		}
	}
	if ch.Play == p && p.Open { // its reminders, by the window renewed
		s.armLocked(c.Chat, p)
	}
	watch := s.watchLocked(c.Chat)
	s.mu.Unlock()
	s.save()
	return s.renew(watch, addon.Result{}), nil
}

// defaultBusy is posted at a delay in a story with no StoryBusy.
const defaultBusy = "[user is away]"

// minBusy is the shortest delay that posts the busy line, as in the
// original app: a shorter one waits silently, unless the story's
// BusyAlways says otherwise. minBusyLong is the shortest that posts
// StoryBusyLong in its place, if the story has one.
const (
	minBusy     = 30 * time.Second
	minBusyLong = time.Hour
)

// styled is text as posted: each line wholly in square brackets, such as
// "[Bob is away]", in italics. A link left as written, "[[…]]", is not,
// nor is "[Alice] and [Bob]", whose first bracket closes before its end.
func styled(text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if t := strings.TrimSpace(l); story.Bracketed(t) {
			lines[i] = "_" + t + "_"
		}
	}
	return strings.Join(lines, "\n")
}

// namedLocked is text, a line of the story's plain speaker, after its
// name in bold, as the reader's own are after "You:", where the story
// knows the name and the reader's lines are posted with them: not where
// they are sent from Telegram's reply keyboard, which keeps the two
// apart, unless the reader's lines are drafts, which the bot posts even
// then. A line in brackets, one already named, or a picture alone is as
// it is. s.mu is held.
func (s *server) namedLocked(p *play, text string) string {
	st := s.stories[p.Story]
	t := strings.TrimSpace(text)
	if st == nil || st.Plain == "" || t == "" || (s.cfg.Keyboard && p.Keyboard && !st.Drafts) ||
		strings.HasPrefix(t, "**") || systemLine(t) {
		return text
	}
	return "**" + st.Plain + ":** " + text
}

// outboundLine formats a line posted by the bot on behalf of the player.
func outboundLine(text string) string {
	return "**You**: " + text
}

// asReply is a listed choice's text in italics, to set it apart; plain
// where it is empty or has a mark of its own (_ or *), which the
// italics would break.
func asReply(text string) string {
	t := strings.TrimSpace(text)
	if t == "" || strings.ContainsAny(t, "_*") {
		return text
	}
	return "_" + t + "_"
}

// plain is a line without the bold the story's paired tags became, for
// the model reading a typed answer.
func plain(line string) string {
	return strings.ReplaceAll(line, "**", "")
}

// statusLocked posts p's story's StoryStatus, rendered with p's
// variables, in square brackets, if it isn't what was last posted: as
// the app's header changes when a question is asked. s.mu is held.
func (s *server) statusLocked(chat string, p *play) {
	st := s.stories[p.Story]
	if st == nil || st.Status == nil {
		return
	}
	text := strings.Join(strings.Fields(s.storyLineLocked(p, st.Status, "")), " ")
	if text == "" || text == p.Status {
		return
	}
	p.Status = text
	s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: styled("[" + text + "]")})
}

// storyBusyLocked is what is posted as a delay starts: p's story's
// StoryBusy, or StoryBusyLong for a long delay, rendered with p's
// variables; else defaultBusy. s.mu is held.
func (s *server) storyBusyLocked(p *play) string {
	st := s.stories[p.Story]
	if st.BusyLong != nil && p.Delay >= minBusyLong {
		return s.storyLineLocked(p, st.BusyLong, s.storyLineLocked(p, st.Busy, defaultBusy))
	}
	return s.storyLineLocked(p, st.Busy, defaultBusy)
}

// storyLineLocked is special passage ps of p's story, such as StoryBusy,
// rendered with p's variables, which it can't change, and _speaker, the
// speaker of the last line; else, if it is missing, empty or has a
// mistake, def. s.mu is held.
func (s *server) storyLineLocked(p *play, ps *story.Passage, def string) string {
	if ps == nil {
		return def
	}
	r, err := s.stories[p.Story].RenderWith(ps, maps.Clone(p.Vars), p.Visits, story.Vars{"speaker": p.Speaker})
	if text := strings.TrimSpace(strings.Join(r.Lines, "\n")); err == nil && text != "" {
		return text
	}
	return def
}

// typedAs is text without the space around it and the marks that say how
// an emoji is drawn, which keyboards differ in.
func typedAs(text string) string {
	return strings.TrimSpace(strings.NewReplacer("\uFE0E", "", "\uFE0F", "").Replace(text))
}

// plainPick is the choice text picks without the model, from 1: the one
// whose text it is exactly, a number or an emoji too; else its letter or
// number, or its words or its reply's, case and punctuation aside; else the
// one choice whose words start with or hold text's (of 4 letters or more);
// 0 if none, or several. A message that holds a choice's words and more is
// left to the model, as the rest of it may say no.
func plainPick(text string, cs []story.Link, keys []string) int {
	typed := typedAs(text)
	exact := func(c story.Link) bool { return typed != "" && typedAs(c.Text) == typed }
	if i := slices.IndexFunc(cs, exact); i >= 0 && !slices.ContainsFunc(cs[i+1:], exact) {
		return i + 1
	}
	if n := choiceOf(text, len(cs), keys); n > 0 {
		return n
	}
	t := fold(text)
	if t == "" {
		return 0
	}
	for i, c := range cs {
		if fold(c.Text) == t {
			return i + 1
		}
	}
	for i, c := range cs {
		if c.Reply != "" && fold(c.Reply) == t {
			return i + 1
		}
	}
	if len([]rune(t)) < 4 {
		return 0
	}
	found := 0
	for i, c := range cs {
		f := fold(c.Text)
		if f != "" && (strings.Contains(" "+f+" ", " "+t+" ") || strings.HasPrefix(f, t)) {
			if found != 0 {
				return 0 // more than one: the model decides
			}
			found = i + 1
		}
	}
	return found
}

// hintLocked answers a typed answer that picks no choice: a short
// pointer to the question above, not the question again, which would
// leave two sets of buttons. With signalbot's count near its limit there
// is none: held, a pile of them would hold the story back (rate.go). s.mu
// is held.
func (s *server) hintLocked(chat string, p *play) {
	if !s.spareLocked(chat) {
		return
	}
	text := "↑ Pick one of the choices above, or type its letter."
	switch {
	case s.viewsLocked(p):
		text = "↑ Pick a number above, or type it, or next, back or go on."
	case p.Input != nil:
		text = "↑ Type your answer to the question above."
	case !p.Buttons:
		text = "↑ Type a choice's letter, or what you'd do."
	}
	s.queue(addon.Op{Op: "post", Chat: chat, Text: text})
}

// maxSaid is how many of the last lines sent the model reading a typed
// answer sees.
const maxSaid = 6

// fold is s in lower case with only its letters, digits and single spaces.
func fold(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

// askTokens is the most the model may write reading a typed answer: the
// number is a token or two, but a model that thinks first spends more;
// the addon block's max_tokens caps it.
const askTokens = 300

// askTimeout is how long the model has to read a typed answer.
var askTimeout = 60 * time.Second

// askPrompt is the system prompt for the model reading a typed answer.
const askPrompt = "You read a reader's message to an interactive story that asked them a question with numbered options. " +
	"Decide which option the message picks: by its number, its words, part of its words, or its meaning. " +
	"Be generous with short forms and paraphrases: the reader often types a word or two of an option, a short form of it, or the same idea in their own words, like \"key\" or \"where's that key\" for \"Where is the key?\". " +
	"But read the whole message's meaning, not just the words it shares with an option. " +
	"A refusal or deferral of what an option does, like \"no\", \"nah\", \"not now\", \"later\", \"tomorrow\" or \"maybe another time\", picks the option that doesn't do it now, if exactly one option doesn't, even where the message repeats the other option's words. " +
	"For example, with the options \"1. " +
	"Call Bob now.\" and \"2. " +
	"Leave it for now.\", the message \"nah, Alice can call him tomorrow\" picks 2. " +
	"Answer 0 if the message could fairly mean more than one option, or none of them, like a greeting or a remark about something else. " +
	"A bare acknowledgement, like \"ok\", \"sure\", \"k\", \"lol\", \"alright\" or an emoji alone, picks no option, so answer 0, unless the options are yes and no, or go on and stop, where it picks the yes or go-on option, or unless one option is itself a plain acknowledgement, which it then picks. " +
	"A message that declines to engage, like \"not now\", \"can't talk\" or \"don't tell me\", answers 0, unless an option itself declines, waits or puts it off; then it picks that option, as above. " +
	"Tone or feeling alone doesn't pick an option: a scared, excited, angry or joking message picks one only by what it says to do or choose. " +
	"For example, with the options \"1. " +
	"Yes, open the door.\" and \"2. " +
	"No, leave it shut.\", the message \"ok\" picks 1; with \"1. " +
	"Follow Alice.\" and \"2. " +
	"Wait for Bob.\", the messages \"ok\" and \"👍\" answer 0, and so does \"can't talk now\"; with \"1. " +
	"Tell Bob everything.\" and \"2. " +
	"Say you'll explain later.\", \"can't talk now\" picks 2; with \"1. " +
	"Run to Alice!\" and \"2. " +
	"Hide behind the crates.\", \"omg I'm so scared\" answers 0, but \"hide!!\" picks 2. " +
	"Answer with JSON alone, {\"choice\": N}, where N is the option's number, or 0; no other words."

// reading is what the model's reply to a typed answer says, from 1 of n
// options: Choice, or 0 for none; Readable is false where it names no
// option readably, out of range included. Ints and JSON say how it was read,
// for the log, which never gets the reply's text.
type reading struct {
	Choice   int
	Readable bool
	Ints     int  // standalone integers in the reply
	JSON     bool // a {"choice": N} object parsed
}

// readReply reads the model's reply to a typed answer with n options: the
// last {"choice": N} object in it, code fences and spaces aside, one not
// inside another first; failing that, the last standalone integer from 0
// to n, but for the numbers of a list of options repeated, and none at all
// if the reply was cut off, where the last may be mid-thought. Out of
// range is no answer.
func readReply(reply string, n int, cut bool) reading {
	var r reading
	ints := standaloneInts(reply)
	r.Ints = len(ints)
	if raw, ok := lastChoice(reply); ok {
		r.JSON = true
		if c, ok := jsonInt(raw); ok && c >= 0 && c <= n {
			r.Choice, r.Readable = c, true
		}
		return r
	}
	if cut {
		return r
	}
	items := 0
	for _, v := range ints {
		if v.item {
			items++
		}
	}
	for i := len(ints) - 1; i >= 0; i-- {
		v := ints[i]
		if v.item && items > 1 {
			continue // "1. Call Bob now.\n2. …": the options, not an answer
		}
		if v.n >= 0 && v.n <= n {
			r.Choice, r.Readable = v.n, true
			break
		}
	}
	return r
}

// lastChoice is the "choice" value of the last JSON object in s that has
// one and isn't inside another object; failing that, of the last inside
// another. So {"choice": 2, "alt": {"choice": 1}} is 2.
func lastChoice(s string) (json.RawMessage, bool) {
	type span struct{ start, end int }
	var objs []span
	for i := 0; i < len(s); i++ {
		if !strings.HasPrefix(s[i:], "{") {
			continue
		}
		d := json.NewDecoder(strings.NewReader(s[i:]))
		var v json.RawMessage
		if d.Decode(&v) == nil {
			objs = append(objs, span{start: i, end: i + int(d.InputOffset())})
		}
	}
	inside := func(j int) bool {
		for _, o := range objs {
			if o.start < objs[j].start && objs[j].end <= o.end {
				return true
			}
		}
		return false
	}
	for _, nested := range []bool{false, true} {
		for j := len(objs) - 1; j >= 0; j-- {
			if inside(j) != nested {
				continue
			}
			var v struct {
				Choice json.RawMessage `json:"choice"`
			}
			if json.Unmarshal([]byte(s[objs[j].start:objs[j].end]), &v) == nil && v.Choice != nil {
				return v.Choice, true
			}
		}
	}
	return nil, false
}

// jsonInt is a JSON value as a whole number: 2, 2.0 or "2".
func jsonInt(raw json.RawMessage) (int, bool) {
	var str string
	if json.Unmarshal(raw, &str) == nil {
		raw = json.RawMessage(strings.TrimSpace(str))
	}
	var f float64
	if json.Unmarshal(raw, &f) != nil || f != math.Trunc(f) || math.Abs(f) > 1e9 {
		return 0, false
	}
	return int(f), true
}

// standaloneInt is an integer standing alone in a reply: n, and whether it
// numbers a list item, starting a line before ". " or ") ".
type standaloneInt struct {
	n    int
	item bool
}

// standaloneInts are the integers in s not part of a word or a decimal,
// like 2 in "option 2." but not in "2nd", "b2" or "2.5", with a minus
// sign before them that isn't a hyphen, as in "-1" but not "1-2"; those
// too long to hold are -1.
func standaloneInts(s string) []standaloneInt {
	var out []standaloneInt
	rs := []rune(s)
	at := func(k int) rune {
		if k < 0 || k >= len(rs) {
			return 0
		}
		return rs[k]
	}
	digit := func(k int) bool { return unicode.IsDigit(at(k)) }
	is := func(k int, set string) bool { return at(k) != 0 && strings.ContainsRune(set, at(k)) }
	joined := func(k, beyond int) bool { // rs[k] joins digits to the run, as in "2.5"
		return is(k, ".") && digit(beyond)
	}
	word := func(k int) bool { return unicode.IsLetter(at(k)) || is(k, "_") }
	lineStart := func(k int) bool { // only spaces between rs[k] and the line's start
		for k--; is(k, " \t"); k-- {
		}
		return k < 0 || is(k, "\n")
	}
	for i := 0; i < len(rs); {
		if !digit(i) {
			i++
			continue
		}
		j := i
		for digit(j) {
			j++
		}
		if !word(i-1) && !word(j) && !joined(i-1, i-2) && !joined(j, j+1) {
			v, err := strconv.Atoi(string(rs[i:j]))
			if err != nil {
				v = -1
			}
			start := i
			if is(i-1, "-−") && !word(i-2) && !digit(i-2) {
				v, start = -v, i-1
				if err != nil {
					v = -1
				}
			}
			item := lineStart(start) && is(j, ".)") && is(j+1, " \t")
			out = append(out, standaloneInt{v, item})
		}
		i = j
	}
	return out
}

// ask has the model read text, typed at choice step of run asked by
// question, and picks the choice it means. If the model means none, the
// reader is pointed to the question; if it can't say (an error, no answer
// in time, or none readable), it is asked again, up to askTries times, and
// then the reader is pointed to the question too.
func (s *server) ask(c *addon.Context, run, step int, said []string, question string, choices []story.Link, text string) {
	defer s.asks.Done()
	var b strings.Builder
	if len(said) > 0 {
		fmt.Fprintf(&b, "The story's last messages, before the question:\n%s\n\n", strings.Join(said, "\n"))
	}
	fmt.Fprintf(&b, "The question: %s\n\nThe options:\n", question)
	for i, ch := range choices {
		fmt.Fprintf(&b, "%d. %s\n", i+1, ch.Text)
	}
	fmt.Fprintf(&b, "\nThe reader's message: %s", clamp(text, 500))
	zero := 0.0
	req := addon.SampleRequest{
		SystemPrompt: askPrompt,
		Messages:     []addon.SampleMessage{{Role: "user", Content: addon.Content{Type: "text", Text: b.String()}}},
		MaxTokens:    askTokens,
		Temperature:  &zero,
		// No reasoning: as accurate for this short reading, faster and far
		// cheaper. A bot that can't turn it off ignores this.
		Meta: addon.SampleMeta{Reasoning: addon.ReasoningNone},
	}
	var rd reading
	for try := 1; try <= askTries && !rd.Readable; try++ {
		rd = s.askOnce(c.Chat, req, len(choices), try)
	}
	s.mu.Lock()
	delete(s.asking, c.Chat)
	ch := s.chats[c.Chat]
	if ch == nil || ch.Play == nil || !ch.Play.Open || ch.Play.Run != run || ch.Play.Step != step {
		s.mu.Unlock()
		return // chosen meanwhile, stopped, or another play
	}
	if n := rd.Choice; rd.Readable && n >= 1 && n <= len(choices) {
		s.typedLocked(c, step, n, text)
	} else {
		s.hintLocked(c.Chat, ch.Play)
	}
	s.mu.Unlock()
	s.save()
}

// askTries is how many times the model is asked to read a typed answer
// before the reader is pointed to the question: a reply it can't read, or
// none, is asked for again; an answer, 0 included, is not.
const askTries = 2

// askOnce sends req, the model's reading of a typed answer at a choice of
// n options, and reads its reply; try is which time it is asked. The log
// gets counts only, as the reply may quote the reader's message.
func (s *server) askOnce(chat string, req addon.SampleRequest, n, try int) reading {
	ctx, cancel := context.WithTimeout(context.Background(), askTimeout)
	res, err := s.srv.Sample(ctx, chat, req)
	cancel()
	if err != nil {
		s.log.Printf("the model couldn't read a typed answer: %v (signalbot's log says why: \"a model request\")", err)
		s.log.Printf("the model read a typed answer (try %d): no reply: unreadable", try)
		return reading{}
	}
	cut := res.StopReason == "maxTokens"
	rd := readReply(res.Content.Text, n, cut)
	outcome := "unreadable"
	switch {
	case rd.Readable && rd.Choice > 0:
		outcome = "picked"
	case rd.Readable:
		outcome = "none"
	}
	s.log.Printf("the model read a typed answer (try %d): characters %d, integers %d, JSON %v, cut off %v: %s",
		try, utf8.RuneCountInString(res.Content.Text), rd.Ints, rd.JSON, cut, outcome)
	return rd
}

// typedLocked picks choice n of step for text, a typed answer, or says
// why it can't be. Its reply is posted as a press posts it, unless text
// already says it (typedReply). s.mu is held.
func (s *server) typedLocked(c *addon.Context, step, n int, text string, sentKey ...bool) {
	if _, why := s.chooseHowLocked(c, step, n, false, &text, sentKey...); why != "" {
		s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: why})
	}
}

// pickCommand is /pick N.
func (s *server) pickCommand(_ context.Context, c *addon.Context, raw json.RawMessage) (addon.Result, error) {
	arg, err := commandArgs(raw)
	if err != nil {
		return addon.Result{}, err
	}
	if !fromChat(c) {
		return addon.Text("/pick works in a chat."), nil
	}
	if c.Group { // stories play in DMs only
		return addon.Result{}, nil
	}
	s.mu.Lock()
	n := -1 // not a choice: chooseLocked says which there are
	if ch := s.chats[c.Chat]; ch != nil && ch.Play != nil {
		n = choiceOf(arg, len(ch.Play.Choices), ch.Play.ChoiceKeys)
		if n == 0 && s.viewsLocked(ch.Play) {
			n = ch.Play.viewWord(arg)
		}
	}
	if strings.TrimSpace(arg) == "" {
		s.mu.Unlock()
		return addon.Text("Send /pick with a choice's letter, e.g. /pick a."), nil
	}
	pick := ""
	_, why := s.chooseHowLocked(c, -1, n, false, &pick)
	watch := s.watchLocked(c.Chat)
	s.mu.Unlock()
	s.save()
	if why != "" {
		return addon.Text(commandNotice(why)), nil
	}
	return s.renew(watch, addon.Result{}), nil // the story going on is answer enough
}

// press is a press of a button: a story in the list or its language
// flag or menu, an ending's rewind or restart, a question's choice, open
// or past, a place under a map, or "done" on a question or ending marked.
// signalbot shows the presser the answer's text: why a press does nothing, or no
// text when it works.
func (s *server) press(_ context.Context, c *addon.Context, raw json.RawMessage) (addon.Result, error) {
	var a addon.Press
	if err := addon.DecodeArgs(raw, &a); err != nil {
		return addon.Result{}, err
	}
	if !fromChat(c) {
		return addon.Text("That button works in a chat."), nil
	}
	if c.Group {
		return s.pressInGroup(c, a.Press), nil
	}
	kind, runStr, hasRun := strings.Cut(a.Press, ".")
	switch {
	case kind == "picture":
		return s.pictureNoticePress(c, a.Press), nil
	case kind == placePress:
		return s.placePressed(c, a.Press), nil
	case kind == contactPress:
		return s.contactPressed(c, a.Press), nil
	case a.Press == "done":
		return addon.Text("Already chosen."), nil
	case a.Press == "again":
		return addon.Text("Answer the question asked below."), nil
	case strings.HasPrefix(a.Press, storyPress):
		return s.startPress(c, strings.TrimPrefix(a.Press, storyPress), false), nil
	case strings.HasPrefix(a.Press, groupPress):
		return s.startPress(c, strings.TrimPrefix(a.Press, groupPress), true), nil
	case kind == extraPress:
		// An ending's extra story: the latest ending's alone, so it
		// never stops a play started since.
		run, id, _ := strings.Cut(runStr, ".")
		n, err := strconv.Atoi(run)
		if err != nil || s.extraOf[id] == "" {
			return addon.Text("That button is out of date."), nil
		}
		return s.startPressAt(c, id, false, n), nil
	case a.Press == libraryPress:
		// An ending's button: the story list again.
		return s.listResult(c, ""), nil
	case kind == flagPress || kind == langPress:
		return s.langPress(c, kind, runStr), nil
	case kind == "rewind" || kind == "restart" || kind == "back":
		// An ending's button, with its run; one with none, from before
		// runs were counted, is taken as the latest's. back carries the
		// checkpoint's index too; rewind, from before there was one for
		// each, is the last.
		where := againLatest
		switch kind {
		case "restart":
			where = againStart
		case "back":
			r, i, ok := strings.Cut(runStr, ".")
			n, err := strconv.Atoi(i)
			if !ok || err != nil || n < 0 {
				return addon.Text("That button is out of date."), nil
			}
			runStr, where = r, n
		}
		if kind != "restart" {
			s.rewindWait(c.Chat)
		}
		s.mu.Lock()
		ch := s.chatLocked(c.Chat)
		var why, watch string
		if ch == nil {
			why = "The story engine is full. Try again later."
		} else if run, err := strconv.Atoi(runStr); hasRun && (err != nil || run != ch.Run) {
			why = "That button is out of date."
		} else {
			post, text := ch.EndPost, ch.EndText
			var rewound bool
			if kind != "restart" {
				why = s.rewindLocked(ch) // the story on carries on
			}
			if why == "" {
				_, rewound, why = s.againLocked(c, ch, where)
			}
			if why == "" {
				s.goLocked(c, ch.Play)
				label := "🔄 Restarted"
				if rewound {
					label = "⏪ Rewound"
				}
				if post != "" { // the ending's buttons show they were used
					s.queue(addon.Op{Op: "buttons", Chat: c.Chat, Post: post, Text: text, Buttons: [][]addon.Button{{{Label: label, Data: "done", Highlight: true}}}})
				}
			}
			watch = s.watchLocked(c.Chat)
		}
		s.mu.Unlock()
		s.save()
		if why != "" {
			return addon.Text(why), nil
		}
		return s.renew(watch, addon.Result{}), nil
	case kind == "fast" || kind == "normal":
		// An ending's pace button: the latest ending's alone.
		s.mu.Lock()
		ch := s.chats[c.Chat]
		var why, watch string
		if run, err := strconv.Atoi(runStr); ch == nil || !hasRun || err != nil || run != ch.Run || ch.EndPost == "" {
			why = "That button is out of date."
		} else if text := s.paceLocked(c.Chat, ch, kind == "fast"); kind == "fast" && !ch.Fast {
			why = text
		}
		s.usedLocked(c.Chat, ch)
		watch = s.watchLocked(c.Chat)
		s.mu.Unlock()
		s.save()
		if why != "" {
			return addon.Text(why), nil
		}
		return s.renew(watch, addon.Result{}), nil
	case kind == pastPress || kind == turnPress:
		// A question's choice: the open question's, or a past one's.
		var run, step, n int
		if k, err := fmt.Sscanf(a.Press, kind+".%d.%d.%d", &run, &step, &n); k != 3 || err != nil || a.Press != kind+strings.TrimPrefix(choiceData(run, step, n), pastPress) {
			return addon.Text("That button is out of date."), nil
		}
		s.mu.Lock()
		var why string
		switch ch := s.chats[c.Chat]; {
		case ch == nil:
			why = "That choice is too old to go back to."
		case ch.Play != nil && ch.Play.Open && ch.Play.Run == run && ch.Play.Step == step:
			_, why = s.chooseLocked(c, step, n, true)
		default:
			why = s.pastLocked(c, ch, run, step, n)
		}
		watch := s.watchLocked(c.Chat)
		s.mu.Unlock()
		s.save()
		if why != "" {
			return addon.Text(why), nil
		}
		return s.renew(watch, addon.Result{}), nil
	case strings.HasPrefix(a.Press, "p"):
		stepStr, nStr, ok := strings.Cut(a.Press[1:], ".")
		step, err1 := strconv.Atoi(stepStr)
		n, err2 := strconv.Atoi(nStr)
		if !ok || err1 != nil || err2 != nil {
			return addon.Text("That button is out of date."), nil
		}
		s.mu.Lock()
		_, why := s.chooseLocked(c, step, n, true)
		watch := s.watchLocked(c.Chat)
		s.mu.Unlock()
		s.save()
		if why != "" {
			return addon.Text(why), nil
		}
		return s.renew(watch, addon.Result{}), nil
	}
	return addon.Text("That button is out of date."), nil
}

// startPress is a press of a story in the list: story id, or, for a
// group, the variant of id's group in the chat's language.
func (s *server) startPress(c *addon.Context, id string, group bool) addon.Result {
	return s.startPressAt(c, id, group, -1)
}

// startPressAt is startPress, for an ending's button of run, if run isn't
// -1: refused unless that ending is the chat's latest, with no play on
// since.
func (s *server) startPressAt(c *addon.Context, id string, group bool, run int) addon.Result {
	s.mu.Lock()
	ch := s.chatLocked(c.Chat)
	if e, ok := groupOf(s.entriesLocked(), id); group && ok {
		id = variantOf(ch, e)
	}
	var why string
	switch {
	case ch == nil:
		why = "The story engine is full. Try again later."
	case run != -1 && (ch.Play != nil || ch.Run != run):
		why = "That button is out of date."
	case s.stories[id] == nil:
		why = "That story is gone. Send /story to see them."
	default:
		why = s.openLocked(c, ch, id)
	}
	if why != "" {
		s.mu.Unlock()
		return addon.Text(why)
	}
	s.goLocked(c, ch.Play)
	watch := s.watchLocked(c.Chat)
	s.mu.Unlock()
	s.save()
	return s.renew(watch, addon.Result{})
}

// langPress is a press of the latest list's language flag, lf.<list>.<id>,
// which opens its menu for id's group in place, or of a language in it,
// ll.<list>.<code>, which sets the chat's language and shows the list
// again.
func (s *server) langPress(c *addon.Context, kind, rest string) addon.Result {
	nStr, arg, _ := strings.Cut(rest, ".")
	n, err := strconv.Atoi(nStr)
	s.mu.Lock()
	ch := s.chats[c.Chat]
	if err != nil || ch == nil || ch.ListPost == "" || n != ch.Lists {
		s.mu.Unlock()
		return addon.Text("That button is out of date.")
	}
	es := s.entriesLocked()
	if kind == flagPress {
		e, ok := groupOf(es, arg)
		var rows [][]addon.Button
		if ok {
			rows = langMenu(ch, n, e)
		}
		if rows == nil {
			s.mu.Unlock()
			return addon.Text("That button is out of date.")
		}
		s.queue(addon.Op{Op: "buttons", Chat: c.Chat, Post: ch.ListPost, Text: fmt.Sprintf(menuText, e.title), Buttons: rows})
	} else {
		if !slices.Contains(codesOf(es), arg) {
			s.mu.Unlock()
			return addon.Text("That button is out of date.")
		}
		ch.Lang = arg
		s.relistLocked(c, ch)
		s.log.Printf("chat language set")
	}
	watch := s.watchLocked(c.Chat)
	s.mu.Unlock()
	s.save()
	return s.renew(watch, addon.Result{})
}

// chooseLocked picks choice n (from 1) for c's chat: from a press of step,
// or /pick (step -1). It is the choice's text, or why it can't be. s.mu
// is held.
func (s *server) chooseLocked(c *addon.Context, step, n int, pressed bool, sentKey ...bool) (string, string) {
	return s.chooseHowLocked(c, step, n, pressed, nil, sentKey...)
}

// typedReply is the line posted for choice c, picked by typing text: its
// reply, the reader's own line the story goes on from; "" if it has
// none, text already says it, or it was sent from its keyboard key. A
// press needs no post where the reply is the button's own label, which
// stays in the chat marked ✓, but a letter, the choice's listed words,
// /pick or an answer the model reads says only which choice, so the
// line is posted even then: no line of the story is missed.
func typedReply(c story.Link, text string, sentKey bool) string {
	if c.Reply == "" || sentKey || sameWords(c.Reply, text) {
		return ""
	}
	return c.Reply
}

// ownWords reports whether text, typed to pick one of n choices listed
// with keys, says what the reader means, rather than being only a
// choice's letter or number, or nothing (/pick).
func ownWords(text string, n int, keys []string) bool {
	t := fold(text)
	return t != "" && choiceOf(t, n, keys) == 0
}

// saysText reports whether c's reply is its text and no more, as
// sameWords has it.
func saysText(c story.Link) bool { return sameWords(c.Reply, c.Text) }

// sameWords reports whether a and b say the same, case and punctuation
// aside, or, with no words, are the same.
func sameWords(a, b string) bool {
	f := fold(a)
	return f == fold(b) && (f != "" || typedAs(a) == typedAs(b))
}

// chooseHowLocked is chooseLocked for a press, or, with typed, for a
// typed answer or /pick ("" for /pick), whose choice's reply is posted
// too (typedReply), except in a compiled-ink or a chat story when the reader's own
// words picked it (ownWords) and the reply is only the choice's text
// (saysText): their message stands for it. s.mu is held.
func (s *server) chooseHowLocked(c *addon.Context, step, n int, pressed bool, typed *string, sentKey ...bool) (string, string) {
	ch := s.chats[c.Chat]
	if ch == nil || ch.Play == nil {
		return "", noStoryPickText
	}
	p := ch.Play
	switch {
	case !p.Open:
		return "", "There's no choice to make right now."
	case p.Outgoing != "" && !slices.Equal(s.wantKeys(p), []string{p.Outgoing}):
		if step >= 0 && step != p.Step {
			return "", "That choice has passed."
		}
		s.sendOutgoingLocked(c.Chat, p, "") // its key is gone: the story goes on
		return "", ""
	case p.Outgoing != "":
		return "", "Send the outgoing message to continue."
	case p.Input != nil && n == 1 && (step < 0 || step == p.Step) && p.Offer != "":
		offer := p.Offer // as shown, kept with the play: the reader's names are not
		s.answerWithLocked(c, p, offer)
		return offer, ""
	case p.Input != nil:
		return "", "Type your answer to the question above."
	case step >= 0 && step != p.Step:
		return "", "That choice has passed."
	case n < 1 || n > len(p.Choices):
		return "", "Pick one of the choices shown above."
	}
	// A valid press supplies the chat's current keyboard capability, too.
	// Recover runs saved without it instead of staying on inline buttons.
	if c.Keyboard {
		p.Keyboard, p.KeyMax = true, c.KeyboardMax
	}
	noteReader(c, p)
	choice := p.Choices[n-1]
	now := s.clock.Now()
	p.Active = now
	if s.viewsLocked(p) {
		if n <= len(p.Views.Clips) && n-1 != p.Views.Counts { // its clip is all it shows
			s.lookLocked(c.Chat, p, n)
			return choice.Text, ""
		}
		p.Look, p.Due = 0, time.Time{}
	}
	if p.Views != nil && n <= len(p.Views.Clips) {
		p.View = n
	}
	// The question's buttons show the choice made.
	if offer := p.PictureOffer; offer != nil {
		s.markButtonLocked(c.Chat, p, addon.Button{Label: chosenLabel(p.Choices, n), Data: "done",
			Highlight: true, Style: pictureButtonStyle(n)})
		delete(p.PictureNotices, offer.Notice)
		p.PictureOffer = nil
		p.Choices, p.Input, p.Open = offer.Choices, offer.Input, false
		p.Ask, p.AskPost, p.AskText, p.Offer = "", "", "", ""
		if decision := p.PictureDecision; offer.Resumes && decision != nil {
			st := s.stories[p.Story]
			r, err := st.ResumePicture(st.Passages[p.Passage], p.Vars, p.Visits, p.Previous, decision, n == 1)
			if err != nil {
				s.log.Printf("story %s stopped: %s", p.Story, errKind(err))
				ch.Play = nil
				s.unwatchLocked(c.Chat, p)
				return "", "This request could not be resumed. Send /story to play again."
			}
			s.applyRenderLocked(st, p, ch.mapOfChat(p.Story), r)
			keep(ch, st, p)
		}

		if n == 1 {
			p.Lines, p.Unnamed = slices.Insert(p.Lines, 0, offer.Line), true
		}
		s.dueFirst(p, s.fastLocked(c.Chat, p), now, "")
		s.armLocked(c.Chat, p)
		return choice.Text, ""
	}
	if p.Media != "" {
		return s.mediaChoseLocked(c.Chat, p, n, now), ""
	}
	said := typed != nil && (compiledInk(s.stories[p.Story]) || chatStory(s.stories[p.Story])) && saysText(choice) && ownWords(*typed, len(p.Choices), p.ChoiceKeys)
	s.chosenLocked(c.Chat, p, n)
	if err := s.enterLocked(p, choice.Target, ch.mapOfChat(p.Story)); err != nil {
		s.log.Printf("story %s stopped: %s", p.Story, errKind(err))
		ch.Play = nil
		s.unwatchLocked(c.Chat, p)
		return "", "That story has a mistake in it, so it stopped."
	}
	if len(sentKey) > 0 && sentKey[0] && choice.KeyboardLines <= len(p.Lines) {
		p.Lines = p.Lines[choice.KeyboardLines:]
	}
	if pressed && choice.Reply != "" {
		if s.cfg.Keyboard && p.Keyboard && p.validReplyKey(strings.TrimSpace(choice.Reply)) {
			// The menu selected the action. Let the player send its dialogue next.
			p.Lines = slices.Insert(p.Lines, 0, playerMark+choice.Reply)
		} else if !saysText(choice) {
			s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: outboundLine(choice.Reply)})
		}
	} else if typed != nil && !said {
		if r := typedReply(choice, *typed, len(sentKey) > 0 && sentKey[0]); r != "" {
			s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: outboundLine(r)})
		}
	}
	keep(ch, s.stories[p.Story], p)
	s.dueFirst(p, s.fastLocked(c.Chat, p), now, "")
	s.armLocked(c.Chat, p)
	return choice.Said(), ""
}

// humanDuration is d in words: "45 seconds", "20 minutes", "3 hours", "2
// days".
func humanDuration(d time.Duration) string {
	unit := func(n int64, one string) string {
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %ss", n, one)
	}
	switch {
	case d < time.Minute:
		return unit(max(int64(d.Round(time.Second)/time.Second), 1), "second")
	case d < time.Hour:
		return unit(int64(d.Round(time.Minute)/time.Minute), "minute")
	case d < 48*time.Hour:
		return unit(int64(d.Round(time.Hour)/time.Hour), "hour")
	}
	return unit(int64(d.Round(24*time.Hour)/(24*time.Hour)), "day")
}

// clamp cuts s to n runes, marking a cut with "…".
func clamp(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
