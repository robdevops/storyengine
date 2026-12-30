package story

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// chatLengthOf is d as a bracket line writes a length.
func chatLengthOf(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', -1, 64) + "s"
}

// almostLength is the end of a status that was perhaps to be a length:
// "20 min", "5min", "1h30".
var almostLength = regexp.MustCompile(`(?i)(?:^| )([0-9]+(?:\.[0-9]+)? ?(?:s|secs?|seconds?|m|mins?|minutes?|h|hrs?|hours?|d|days?)(?:[0-9][0-9a-z]*)?)$`)

// Check is Engine's: what the source has wrong, then its lines' faults.
func (e *ChatEngine) Check(each bool) []string {
	out := e.src.Check(each)
	report := func(l ChatLine, format string, args ...any) {
		out = append(out, l.Where+": "+fmt.Sprintf(format, args...))
	}
	lines := e.src.Lines()
	type unknown struct {
		at    ChatLine
		n     int
		media bool
	}
	others := map[string]*unknown{} // names before a colon that nobody has
	var order []string
	var offers []ChatLine // the pictures of the reader's own lines
	files := map[string]bool{}
	if m := e.conf.Music; m != "" && !chatMusic(m) {
		out = append(out, fmt.Sprintf("music: %q isn't an MP3 file's name, like rain.mp3: the story starts with no music", clip(m)))
	} else if m != "" && e.Media != nil {
		files["music "+m] = true
		if why := e.Media("music", m); why != "" {
			out = append(out, fmt.Sprintf("music: %s: %s", clip(m), why))
		}
	}
	for _, s := range e.conf.skin {
		if why := e.badSkin(s[0], s[1]); why != "" {
			out = append(out, s[0]+": "+why)
		}
	}
	if e.Media != nil {
		if why := e.Media("style", ChatSheet); why != "" {
			out = append(out, ChatSheet+": "+why)
		}
	}
	for _, l := range lines {
		ev := readChat(l.Text, e.speaks, e.chats...)
		switch ev.kind {
		case "picture", "voice", "video", "music", "sound", "profile":
			if ev.file == "" { // [music off], or a bio alone
				continue
			}
			if key := ev.kind + " " + ev.file; e.Media != nil && !files[key] && !strings.Contains(ev.file, Unknown) {
				files[key] = true
				if why := e.Media(ev.kind, ev.file); why != "" {
					report(l, "[%s %s]: %s", ev.kind, clip(ev.file), why)
				}
			}
		case "you":
			said := withReply(ev.text, "").Text
			if raw := chatTrim(l.Text); said == "" && !(strings.Contains(raw, Unknown) && strings.Contains(raw, "[picture ")) { // (one in a variable)
				report(l, "%s: the reader can send words, a picture (PNG or JPEG) or a location, so the line is left out", clip(shownLine(chatTrim(l.Text))))
			}
			if _, _, ok := pickOf(said); ok {
				offers = append(offers, ChatLine{Where: l.Where, Text: said})
			} else if Bracketed(ev.text) {
				if why := e.badKeyword(ev.text[1 : len(ev.text)-1]); why != "" {
					report(l, "%s: %s", clip(shownLine(ev.text)), why)
				}
			}
		case "wait", "skip":
			if rest := strings.TrimSpace(strings.TrimSuffix(l.Text, "]")[len(ev.kind)+1:]); !strings.Contains(rest, Unknown) {
				if _, ok := chatSpan(rest); !ok {
					report(l, "[%s %s]: %q isn't a length like 5s, 20m, 3h, 1h30m or 1d, up to 30d, so it has none", ev.kind, clip(rest), clip(rest))
				}
			}
		case "ask":
			if !e.src.HasVar(ev.name) {
				report(l, "[ask %s]: the story has no variable %s to keep the answer in: declare it, VAR %s = \"\"", ev.name, ev.name, ev.name)
			}
		case "ending":
			if strings.Contains(ev.name, Unknown) {
				report(l, "an [ending] whose title has a variable in it: it is not counted among the story's endings")
			}
		case "status":
			if why := e.badStatus(ev); why != "" {
				report(l, "[%s]: %s", clip(shownLine(ev.text)), why)
			}
		case "say":
			if ev.text == "" {
				report(l, "%s: nothing after the name, so the line is left out", clip(ev.who))
				continue
			}
			if Bracketed(ev.text) {
				if why := e.badKeyword(ev.text[1 : len(ev.text)-1]); why != "" {
					report(l, "%s: %s", clip(shownLine(ev.text)), why)
				}
				continue
			}
			m := chatSpeaker.FindStringSubmatch(ev.text)
			if ev.who != "" || m == nil || strings.Contains(m[1], Unknown) {
				continue
			}
			name := strings.TrimSpace(m[1])
			u := others[name]
			if u == nil {
				u = &unknown{at: l}
				others[name], order = u, append(order, name)
			}
			u.n++
			u.media = u.media || Bracketed(strings.TrimSpace(m[2]))
		}
	}
	out = append(out, e.strays()...)
	for _, l := range append(offers, e.src.Offers()...) {
		file, _, ok := pickOf(l.Text)
		if key := "picture " + file; ok && e.Media != nil && !files[key] && !strings.Contains(file, Unknown) {
			files[key] = true
			if why := e.Media("picture", file); why != "" {
				report(l, "a choice, picture %s: %s", clip(file), why)
			}
		}
	}
	for _, name := range order {
		u, like := others[name], ""
		for _, c := range e.cast {
			if like == "" && near(name, c) {
				like = c
			}
		}
		switch {
		case name == "Me" || strings.EqualFold(name, chatYou):
			report(u.at, "%q is no one who can speak (%s), so it is shown as text. What the reader says starts with \"You:\", as in You: Found it. It is one button, tapped to go on", clip(name), times(u.n))
		case like != "":
			report(u.at, "%q is no one who can speak (%s): shown as text. Did you mean %q?", clip(name), times(u.n), like)
		case u.n > 1 || u.media:
			report(u.at, "%q is no one who can speak (%s): no [chat], [group] or [… joined] line names them, so it is shown as text", clip(name), times(u.n))
		}
	}
	if e.conf.badReminders != "" {
		out = append(out, fmt.Sprintf("reminders: %q isn't off, or up to %d lengths like 20m or 1h30m, of a minute or more, a comma between two: the reminders come as with no such setting", clip(e.conf.badReminders), maxChatReminders))
	}
	if len(e.cast) == 0 {
		out = append(out, "no [chat …], [group …] or [… joined] line names anyone, so nobody can speak")
	}
	if len(e.ends) == 0 {
		out = append(out, "no [ending …] line: every end counts as one ending, with no title")
	}
	return out
}

// strayPlays is how many times strays plays a story, and strayTurns how
// far at most each time.
const strayPlays, strayTurns = 40, 1000

// strays are the [Bob joined] and [Bob left] lines met outside a group,
// each with the chat it was in. Which chat is open where a line is shows
// only in playing, so the story is played, each time by the choices
// taken least.
func (e *ChatEngine) strays() (out []string) {
	where, moves := map[string][]string{}, false
	for _, l := range e.src.Lines() {
		if ev := readChat(l.Text, e.speaks, e.chats...); ev.kind == "joined" || ev.kind == "left" {
			moves = true
			where[ev.text] = append(where[ev.text], l.Where)
		}
	}
	if !moves {
		return nil
	}
	stray := func(text, chat string) {
		in := "before any chat is open"
		if chat != "" {
			in = "in the private chat with " + clip(chat)
		}
		w := fmt.Sprintf("[%s]: %s, where nobody joins or leaves, so it is left out: that is for groups", clip(text), in)
		if at := where[text]; len(at) == 1 {
			w = at[0] + ": " + w
		}
		if !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	taken := map[string]int{}
	for n := range strayPlays {
		st, err := e.start(uint64(n), nil)
		if err != nil {
			return out
		}
		st.unsaved, st.stray = true, stray
		target, vars := EngineStart, Vars(nil)
		for range strayTurns {
			t, _, err := e.play(st, target, vars)
			if err != nil || t.End {
				break
			}
			target, vars = EngineGo, Answered(t)
			if len(st.Open) > 0 {
				best := 0
				for i, o := range st.Open {
					if taken[o] < taken[st.Open[best]] {
						best = i
					}
				}
				taken[st.Open[best]]++
				target = EngineChoice(best)
			}
		}
	}
	return out
}

// The skins a story's settings can name, the shapes of its bubbles and
// pictures, and its colours, all as web/player.html has them (LOOKS,
// LOOK_VARS).
var (
	chatSkins = []string{"default", "bubblegum", "paper", "wildflower", "nightgarden", "neon", "terminal", "riot", "brick", "orbit", "walnut",
		"umessage", "whazzup", "bookface", "instasham", "wegossip", "crapchat", "telegrim", "xitter"}
	chatShapes  = []string{"round", "soft", "square"}
	chatColours = []string{"background", "panel", "text", "muted", "line", "button", "bubble", "bubble text", "mine", "mine text",
		"accent", "accent text", "active", "wait", "wait text"}
	chatColour = regexp.MustCompile(`(?i)^#?(?:[0-9a-f]{3}|[0-9a-f]{6})$`)
	chatFont   = regexp.MustCompile(`(?i).\.(?:woff2?|ttf|otf)$`)
)

// ChatSheet is the name of a story's style sheet, which it need not have.
const ChatSheet = "skin.css"

// badSkin is what is wrong with a setting of the story's look, "" if
// nothing is.
func (e *ChatEngine) badSkin(k, v string) string {
	file := func(kind, a string, ok bool) string {
		if !ok {
			return fmt.Sprintf("%q isn't %s's name", clip(v), a)
		}
		if e.Media == nil {
			return ""
		}
		if why := e.Media(kind, v); why != "" {
			return clip(v) + ": " + why
		}
		return ""
	}
	_, colour, _ := strings.Cut(k, " ")
	switch {
	case k == "skin":
		if !slices.Contains(chatSkins, strings.ToLower(v)) {
			return fmt.Sprintf("%q is no skin, so it is the default one; there are %s", clip(v), strings.Join(chatSkins, ", "))
		}
	case k == "lock skin":
		if !settingOn(v) && !strings.EqualFold(v, "off") {
			return fmt.Sprintf("%q is neither on nor off", clip(v))
		}
	case k == "mode":
		if !slices.Contains([]string{"light", "dark", "time"}, strings.ToLower(v)) {
			return fmt.Sprintf("%q isn't light, dark or time", clip(v))
		}
	case k == "skin name":
	case k == "layout":
		if strings.ToLower(v) != "log" {
			return fmt.Sprintf("%q isn't log, the only one there is", clip(v))
		}
	case k == "bubbles" || k == "pictures":
		if !slices.Contains(chatShapes, strings.ToLower(v)) {
			return fmt.Sprintf("%q isn't %s", clip(v), strings.Join(chatShapes, ", "))
		}
	case colour == "font":
		return file("font", "a font file", chatFont.MatchString(v))
	case colour == "sound":
		return file("sound", "an MP3 file", chatMusic(v))
	case !slices.ContainsFunc(chatColours, func(c string) bool { return strings.ReplaceAll(c, " ", "") == strings.ReplaceAll(colour, " ", "") }):
		return fmt.Sprintf("no colour is called %q; there are %s", clip(colour), strings.Join(chatColours, ", "))
	case !chatColour.MatchString(v):
		return fmt.Sprintf("%q isn't a colour like e6ecd9 (in ink, with no # before it)", clip(v))
	}
	return ""
}

// shownLine is text for a message, what only playing shows as "…".
func shownLine(text string) string { return strings.ReplaceAll(text, Unknown, "…") }

// badStatus is why a status was perhaps meant as something else, "" if
// it wasn't.
func (e *ChatEngine) badStatus(ev chatEvent) string {
	if ev.waits { // "[laetr 3h]", a colon after the word too; of more words it is a status like any other
		word := strings.TrimSuffix(ev.text, ":")
		if k := meantAs(word, []string{"wait", "skip"}); k != "" && !e.speaks(word) {
			return fmt.Sprintf("%q is no keyword, so it is shown as a status, with a wait. Did you mean [%s …]?", clip(shownLine(ev.text)), k)
		}
		return ""
	}
	if why := e.badKeyword(ev.text); why != "" {
		return why
	}
	if m := almostLength.FindStringSubmatch(ev.text); m != nil {
		return fmt.Sprintf("%q isn't a length like 5s, 20m, 3h, 1h30m or 1d, up to 30d, so the status is shown with no wait", m[1])
	}
	return ""
}

// chatUses is how each keyword is written that a line can have wrong.
var chatUses = map[string]string{
	"picture": "[picture gate.png]", "voice": "[voice steps.mp3]", "video": "[video fox.mp4]", "location": "[location North gate]",
	"chat": "[chat Alice]", "group": "[group Garden keepers: Alice, Bob]", "wait": "[wait 8s]", "day": "[day Day 2, evening]",
	"time": "[time 21:14]", "skip": "[skip 3h]", "ask": "[ask pet Name the hedgehog]",
	"checkpoint": "[checkpoint Day 2]", "music": "[music rain.mp3], [music rain.mp3 once] or [music off]", "ending": "[ending Still on: Nobody found out.]",
	"sound": "[sound door.mp3], with no name before it; a sound that someone sends is a [voice …]",
	"if":    "[if key] or [if trust > 2] (in ink, {key: …})", "set": "[set key], [set trust to 3] or [set trust + 1] (in ink, ~ key = true)",
	"else": "[else], between [if …] and [end if]", "end": "[end if], after an [if …]",
	"profile": "[profile Alice alice.png: Keeps the garden.], with the name of a group or of someone who can speak",
}

// badKeyword is why in, the inside of a bracket line read as no more than
// text, was perhaps meant as one with a keyword.
func (e *ChatEngine) badKeyword(in string) string {
	word, rest, _ := strings.Cut(strings.TrimSpace(in), " ")
	if name, _, _ := strings.Cut(rest, ":"); word == "profile" && strings.Contains(name, Unknown) { // only playing shows whose
		return ""
	}
	if chatUses[word] != "" {
		return "not written like " + chatUses[word] + ", so it is shown as text"
	}
	if k := meantAs(word, []string{"else"}); rest == "" && k != "" && !e.speaks(word) {
		return fmt.Sprintf("%q is no keyword, so it is shown as text. Did you mean [else]?", clip(shownLine(word)))
	}
	if rest == "" {
		return ""
	}
	if k := meantAs(word, chatKeywords); k != "" && !e.speaks(word) {
		return fmt.Sprintf("%q is no keyword, so it is shown as text. Did you mean [%s …]?", clip(shownLine(word)), k)
	}
	if last := in[strings.LastIndex(in, " ")+1:]; last != "left" && last != "joined" {
		if near(last, "joined") {
			return fmt.Sprintf("%q is no keyword, so it is shown as text. Did you mean [… joined]?", clip(shownLine(last)))
		}
	}
	return ""
}

// chatOther are words for a keyword that aren't it.
var chatOther = map[string]string{"delay": "wait", "pause": "wait", "later": "skip", "image": "picture", "img": "picture", "photo": "picture",
	"pic": "picture", "audio": "voice", "sfx": "sound", "effect": "sound", "end": "ending"}

// meantAs is the keyword of keys word was perhaps meant as, "" for none.
func meantAs(word string, keys []string) string {
	if k := chatOther[strings.ToLower(word)]; slices.Contains(keys, k) {
		return k
	}
	for _, k := range keys {
		if k == "sound" && strings.HasSuffix(strings.ToLower(word), "ound") { // "[found the key]", "[round two]"
			continue
		}
		if near(word, k) {
			return k
		}
	}
	return ""
}

// near reports whether a is b with a slip of the keys: case aside, one
// letter put in, left out, changed or swapped with the next, or two in a
// word of more than five letters.
func near(a, b string) bool {
	x, y := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	most := 1
	if len(y) > 5 {
		most = 2
	}
	if len(y) < 4 {
		most = 0
	}
	if len(x) > len(y)+most || len(y) > len(x)+most {
		return false
	}
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			d[i][j] = 1 + min(d[i-1][j], d[i][j-1])
			d[i][j] = min(d[i][j], d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(x)][len(y)] <= most
}

var chatYouIn = regexp.MustCompile(`(?m)^\s*\[(?:chat You\s*|You joined|group [^:\]]+:(?:[^\]]*,)?\s*You\s*(?:,[^\]]*)?)\]\s*$`)

// leadingMacros are those a line starts with, like an <<if>> around it.
var leadingMacros = regexp.MustCompile(`^(?:\s*<<.*?>>)+`)

// ChatYou reports whether line starts with "You:", the word for the reader, in
// English in every language. NamesYou: in src, a chat story, it is
// a character's name.
func ChatYou(line string) bool {
	m := chatNamed.FindStringSubmatch(strings.TrimSpace(leadingMacros.ReplaceAllString(line, "")))
	return m != nil && strings.TrimSpace(m[1]) == chatYou
}
func NamesYou(src []byte) bool { return chatYouIn.Match(src) }

// ChatCode is what of a chat story's line, or of a piece of one, a
// translation keeps: its keyword, file, variable and length. words is
// whether it says anything to translate.
func ChatCode(line string) (code string, words bool) {
	line = strings.TrimSpace(line)
	at := line
	if m := chatNamed.FindStringSubmatch(line); m != nil {
		at = strings.TrimSpace(m[2])
	}
	if strings.HasPrefix(at, "[[") || !strings.HasPrefix(at, "[") {
		if n := strings.Count(line, "]") - strings.Count(line, "["); n > 0 && strings.HasSuffix(line, "]") { // the end of a bracket line
			code = "]"
		}
		return code, hasLetters(line)
	}
	if !strings.HasSuffix(at, "]") { // the start of one
		code, at = "[", at+"…]"
	}
	ev := readChat(at, func(string) bool { return true })
	code += ev.kind
	switch ev.kind {
	case "picture", "voice", "video", "profile": // (a name can change, as a [chat]'s can)
		return code + " " + ev.file, hasLetters(ev.text)
	case "wait", "time", "skip", "music", "sound", "if", "set":
		return at, false
	case "ask":
		return code + " " + ev.name, hasLetters(ev.text)
	case "chat", "joined", "left":
		return code, false
	}
	return code + " " + ev.wait.String(), hasLetters(at)
}

// hasLetters reports whether s says something in letters.
func hasLetters(s string) bool { return strings.ContainsFunc(s, unicode.IsLetter) }
