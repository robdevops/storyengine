package story

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Link is a link out of a passage: what it says and where it goes.
type Link struct {
	Text   string
	Target string
	Choice bool // written as <<choice [[…]]>>
	// Reply is the text after a "^" in the link's text, which Text stops
	// before: a choice's reply as said once picked, its button showing
	// Text; or a delay's busy line, "[[delay 2h^Bob is away|Next]]".
	Reply string `json:"Reply,omitempty"`
}

// Said is what the reader says on picking l: its Reply, else its Text.
func (l Link) Said() string {
	if l.Reply != "" {
		return l.Reply
	}
	return l.Text
}

// Result is a passage rendered for a playthrough: its lines, in order, and
// what follows them. Exactly one of Choices, Input, Delay with Next, Next
// alone, or End describes what follows.
type Result struct {
	Lines   []string      // the messages to send, each one line
	Choices []Link        // the reader picks one
	Input   *Input        // the reader types an answer: <<textinput>>
	Delay   time.Duration // wait this long, then go to Next
	Next    string        // the passage that follows, at once or after Delay
	End     bool          // the story ends here
	// OwnBusy says the delay's link has its own busy line, shown in
	// square brackets as the last of Lines, so no other is posted.
	OwnBusy bool
	// Speaker is the speaker of the last of the passage's own lines, its
	// tag or <<d>> ID, lowercase: "" for none, or no line. StoryBusy and
	// StoryWaiting read it as _speaker.
	Speaker string
}

// Input is a question the reader answers by typing, as <<textinput $name
// "[[text|Target]]">> asks it: the answer is stored in the variable, and
// the story goes on to Target.
type Input struct {
	Var    string // the variable, without its $
	Text   string // the link's text
	Target string // where the story goes on
	// Ask is the text before the macro on its line, which asks; After is
	// the text after it there. They frame the answer as the reader's
	// reply: Ask, the answer, then After, or "." if there is none.
	Ask   string `json:",omitempty"`
	After string `json:",omitempty"`
}

// Said is the reader's reply that answer gives.
func (in Input) Said(answer string) string {
	after := in.After
	if after == "" {
		after = "."
	}
	if in.Ask == "" {
		return answer + after
	}
	return in.Ask + " " + answer + after
}

// parseInput reads <<textinput>>'s arguments: a variable, then a link,
// quoted or not.
func parseInput(rest string) (Input, bool) {
	v, rest, _ := strings.Cut(strings.TrimSpace(rest), " ")
	name, ok := strings.CutPrefix(v, "$")
	if !ok || name == "" || strings.IndexFunc(name, func(r rune) bool { return r >= 128 || !isWordByte(byte(r)) }) >= 0 {
		return Input{}, false
	}
	m := macroOrLink.FindStringSubmatch(rest)
	if m == nil || m[2] == "" {
		return Input{}, false
	}
	l := parseLink(m[2])
	if l.Target == "" {
		return Input{}, false
	}
	return Input{Var: name, Text: l.Text, Target: l.Target}, true
}

// piece is one part of a passage's body: text, a macro, a link, or
// verbatim text, which only a converted story has (see verbatimMarks).
type piece struct {
	kind  string // "text", "macro", "link", "verbatim"
	text  string // the text, the macro's inside, the link's inside, or the verbatim text
	stray bool   // text that began with a stray ">>" after a link, dropped
	fixed bool   // a link whose passage was written "[[Name", read without the "[["
}

// verbatimMarks mark text a converted story shows as written: it starts
// with the first and ends with the second, control characters no Twee
// file has, so a story written in Twee reads as before.
const verbatimMarks = "\x02\x03"

// macroOrLink finds the next <<macro>>, [[link]] or verbatim text.
var macroOrLink = regexp.MustCompile(`<<(.*?)>>|\[\[(.*?)\]\]|\x02([^\x03]*)\x03`)

// split cuts body into pieces. A <<choice [[…]]>> macro keeps its link
// inside it. A ">>" just after a plain link, a typo for the end of a
// <<choice>>, is dropped, and the text after it marked stray; so is a
// "<<choice" just before a link whose ">>" is missing. A link starts at
// the last "[[" before its "]]".
func split(body string) []piece {
	var out []piece
	text := func(t string, beforeLink bool) {
		var stray bool
		if n := len(out); n > 0 && out[n-1].kind == "link" {
			t, stray = strings.CutPrefix(t, ">>")
		}
		if open, ok := strings.CutSuffix(strings.TrimRight(t, " \t"), "<<choice"); beforeLink && ok {
			t = open
		}
		if t != "" || stray {
			out = append(out, piece{kind: "text", text: t, stray: stray})
		}
	}
	at := 0
	for _, m := range macroOrLink.FindAllStringSubmatchIndex(body, -1) {
		if m[0] > at {
			text(body[at:m[0]], m[4] >= 0)
		}
		switch {
		case m[2] >= 0:
			out = append(out, piece{kind: "macro", text: body[m[2]:m[3]]})
		case m[4] >= 0:
			// A "[[" in a link, "[[[[Go|A]]", is a broken link before it:
			// the link starts at the last one; but one just after the
			// link's "|" or "->", "[[Go|[[A]]", is a typo an app reading
			// Twee reads past: it is dropped.
			inside, fixed := body[m[4]:m[5]], false
			if i := strings.LastIndex(inside, "[["); i >= 0 {
				before := strings.TrimRight(inside[:i], " \t")
				if strings.HasSuffix(before, "|") || strings.HasSuffix(before, "->") {
					inside, fixed = before+inside[i+2:], true
				} else {
					out = append(out, piece{kind: "text", text: "[[" + inside[:i]})
					inside = inside[i+2:]
				}
			}
			out = append(out, piece{kind: "link", text: inside, fixed: fixed})
		default:
			out = append(out, piece{kind: "verbatim", text: body[m[6]:m[7]]})
		}
		at = m[1]
	}
	if at < len(body) {
		text(body[at:], false)
	}
	return out
}

// parseLink reads a link's inside: Target, Text|Target, Text->Target or
// Target<-Text. A "^" in a Text written apart from the Target ends it;
// what follows is the Reply.
func parseLink(s string) Link {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "|"); i >= 0 {
		return withReply(s[:i], s[i+1:])
	}
	if i := strings.LastIndex(s, "->"); i >= 0 {
		return withReply(s[:i], s[i+2:])
	}
	if i := strings.Index(s, "<-"); i >= 0 {
		return withReply(s[i+2:], s[:i])
	}
	return Link{Text: s, Target: s}
}

// eitherLink is a link to one of several passages, at random:
// [[either(Alice, Bob)]].
var eitherLink = regexp.MustCompile(`^either\((.+)\)$`)

// Targets is the passages l may go to: its Target, or each passage an
// either( … ) names.
func (l Link) Targets() []string {
	m := eitherLink.FindStringSubmatch(l.Target)
	if m == nil {
		return []string{l.Target}
	}
	var out []string
	for _, t := range strings.Split(m[1], ",") {
		if t = strings.Trim(strings.TrimSpace(t), `"'`); t != "" {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return []string{l.Target}
	}
	return out
}

// chosen is l going to one of its Targets, at random; its Text too, where
// it was the Target.
func chosen(l Link) Link {
	ts := l.Targets()
	t := ts[rand.IntN(len(ts))]
	if l.Text == l.Target {
		l.Text = t
	}
	l.Target = t
	return l
}

// withReply is the link to target with text, cut at its first "^".
func withReply(text, target string) Link {
	l := Link{Text: strings.TrimSpace(text), Target: strings.TrimSpace(target)}
	if t, r, ok := strings.Cut(l.Text, "^"); ok {
		l.Text, l.Reply = strings.TrimSpace(t), strings.TrimSpace(r)
	}
	return l
}

// printed is the expression a printing macro shows: <<print e>>, <<= e>>,
// or <<$v>>, as older story formats write it.
func printed(m string) (string, bool) {
	m = strings.TrimSpace(m)
	switch name, rest, _ := strings.Cut(m, " "); {
	case strings.HasPrefix(m, "$"):
		return m, true
	case strings.EqualFold(name, "print"):
		return rest, true
	case strings.HasPrefix(m, "="):
		return m[1:], true
	}
	return "", false
}

// macroName is a macro's name and the rest: "if $x is 1" is "if", "$x is
// 1". A closing <</if>> is "endif".
func macroName(m string) (string, string) {
	m = strings.TrimSpace(m)
	name, rest, _ := strings.Cut(m, " ")
	name = strings.ToLower(name)
	if strings.HasPrefix(name, "/") {
		name = "end" + name[1:]
	}
	if name == "else" && strings.HasPrefix(strings.TrimSpace(rest), "if ") {
		name, rest = "elseif", strings.TrimSpace(rest)[3:]
	}
	return name, strings.TrimSpace(rest)
}

// delayLink reads a link's text as a delay, "delay 2h30m": its length, and
// whether it is one. Text that starts with the word "delay" but isn't one,
// such as "Delay the launch", is an ordinary link; err says why, for the
// checker.
func delayLink(text string) (time.Duration, bool, error) {
	rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(text)), "delay")
	if !ok || rest != "" && rest[0] != ' ' {
		return 0, false, nil
	}
	d, err := ParseDelay(strings.TrimSpace(rest))
	if err != nil {
		return 0, false, err
	}
	return d, true, nil
}

// ParseDelay reads a delay such as 30s, 15m, 2h, 1h30m or 1d, a number
// alone being seconds.
func ParseDelay(s string) (time.Duration, error) {
	s = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), " ", "")
	if s == "" {
		return 0, fmt.Errorf("a delay with no length")
	}
	if strings.Trim(s, "0123456789") == "" {
		s += "s"
	}
	var total time.Duration
	for s != "" {
		i := 0
		for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.') {
			i++
		}
		if i == 0 || i == len(s) {
			return 0, fmt.Errorf("a delay %q that isn't like 30s, 15m, 2h or 1d", s)
		}
		n, err := strconv.ParseFloat(s[:i], 64)
		if err != nil {
			return 0, fmt.Errorf("a bad delay %q", s)
		}
		unit := time.Second
		j := i + 1
		switch s[i] {
		case 's':
		case 'm':
			unit = time.Minute
		case 'h':
			unit = time.Hour
		case 'd':
			unit = 24 * time.Hour
		default:
			return 0, fmt.Errorf("a delay unit %q that isn't s, m, h or d", s[i:i+1])
		}
		total += time.Duration(n * float64(unit))
		s = s[j:]
	}
	if total < time.Second || total > 30*24*time.Hour {
		return 0, fmt.Errorf("a delay that isn't from 1s to 30d")
	}
	return total, nil
}

// varInText is $name in text, which is shown with its value.
var varInText = regexp.MustCompile(`\$([A-Za-z_][A-Za-z0-9_]*)`)

// frame is one <<if>> level while rendering.
type frame struct {
	outer bool // whether the text around the if is shown
	on    bool // whether this branch is taken
	taken bool // whether a branch of this if was taken already
}

// htmlTag is an HTML-like tag in a passage's text, such as <green> or
// </green>, which marks text shown another way, or <br>.
var htmlTag = regexp.MustCompile(`<(/?)([A-Za-z][A-Za-z0-9-]*)\s*/?>`)

// pairedTags is the tags body both opens and closes, by lowercase name.
func pairedTags(body string) map[string]bool {
	open, shut := map[string]bool{}, map[string]bool{}
	for _, m := range htmlTag.FindAllStringSubmatch(body, -1) {
		if name := strings.ToLower(m[2]); m[1] == "" {
			open[name] = true
		} else {
			shut[name] = true
		}
	}
	for name := range open {
		if !shut[name] {
			delete(open, name)
		}
	}
	return open
}

// tags shows the tags in text: <br> is a line break, <hr> nothing, <i>
// or <em> paired in the passage italics, "_", as an app's HTML text shows
// them, a speaker's tag, one in speakers, a mark for flush to find (see
// speakerMarks), any other tag paired in the passage bold, "**" (a
// colour's <red>…</red>, say), and any other is left as written:
// <Bob>.
func tags(text string, paired map[string]bool, speakers map[string]string) string {
	return htmlTag.ReplaceAllStringFunc(text, func(t string) string {
		m := htmlTag.FindStringSubmatch(t)
		switch name := strings.ToLower(m[2]); {
		case name == "br":
			return "\n"
		case name == "hr":
			return ""
		case speakers[name] != "" && m[1] == "":
			return speakerOpen + name + speakerEnd
		case speakers[name] != "":
			return speakerClose + name + speakerEnd
		case paired[name] && (name == "i" || name == "em"):
			return "_"
		case paired[name]:
			return "**"
		}
		return t
	})
}

// speakerOpen and speakerClose, then the tag's name and speakerEnd, mark
// where a speaker's tag opens and closes in a line being rendered:
// control characters no Twee text has (see verbatimMarks).
const (
	speakerOpen  = "\x04"
	speakerClose = "\x05"
	speakerEnd   = "\x06"
)

// speakerMark finds a speaker's mark.
var speakerMark = regexp.MustCompile("([\x04\x05])([^\x06]*)\x06")

// spoken is line as shown, its speaker's marks taken out, and its
// speaker: the first tag opened in it, else open, the one left open by
// the lines before it; and the speaker open after it.
func spoken(line, open string) (string, string, string) {
	who, carried, before := "", open, open
	line = speakerMark.ReplaceAllStringFunc(line, func(m string) string {
		name := m[1 : len(m)-1]
		if m[0] == speakerOpen[0] {
			if who == "" {
				who = name
			}
			open = name
		} else {
			if before == name {
				before = ""
			}
			if open == name { // back to the one open before the line, if still open
				open = before
			}
		}
		return ""
	})
	if who == "" {
		who = carried
	}
	return line, who, open
}

// named is line after the name of its speaker who, "**Alice:** line", if
// speakers names who; else as it is.
func named(line, who string, speakers map[string]string) string {
	if t := strings.TrimSpace(line); speakers[who] != "" && t != "" {
		return "**" + speakers[who] + ":** " + t
	}
	return line
}

// Error is a malformed passage met while rendering. Its text names the
// passage and quotes the macro; Kind says what is wrong without either,
// for a log.
type Error struct {
	Kind string
	msg  string
}

func (e *Error) Error() string { return e.msg }

// malformed is an *Error of kind, with the message format and args make.
func malformed(kind, format string, args ...any) error {
	return &Error{Kind: kind, msg: fmt.Sprintf(format, args...)}
}

// Render plays passage p with vars v, which its macros change, and seen,
// the visits so far, p's this one included; it returns what p shows and
// what follows. An error is a malformed passage, which the checker
// reports in full.
func (s *Story) Render(p *Passage, v Vars, seen Visits) (Result, error) {
	return s.RenderWith(p, v, seen, nil)
}

// RenderWith is Render with the passage's temporary variables starting
// as temp, like _speaker for StoryWaiting, which it may change.
func (s *Story) RenderWith(p *Passage, v Vars, seen Visits, temp Vars) (Result, error) {
	if temp == nil {
		temp = Vars{}
	}
	r, err := s.render(p, v, seen, temp)
	if err == nil {
		if _, ok := s.Ending(p.Name); ok { // listed in StoryEndings: its links are not followed
			r = Result{Lines: r.Lines, End: true}
		}
	}
	return r, err
}

func (s *Story) render(p *Passage, v Vars, seen Visits, temp Vars) (Result, error) {
	var r Result
	var line strings.Builder
	var links []Link
	e := env{vars: v, temp: temp, seen: seen, here: p.Name} // temporary variables start afresh in each passage
	body := s.expand(p.Body, 0)                             // with the passages it shows with <<display>>
	paired := pairedTags(body)
	stack := []frame{{outer: true, on: true}}
	silent := 0
	active := func() bool { return stack[len(stack)-1].on }
	open := ""           // the speaker whose tag is open, from a line before
	marked := -1         // the links taken before an end marker, once one is met
	cut := false         // after a "[[" with no "]]": the line's text is dropped till it ends
	var groups []int     // each link's group: links joined by "|" on one line share one
	var between []string // the text since the last link taken
	said := ""           // the speaker <<d>> names for the line being rendered
	var input *Input     // a <<textinput>> met
	asking := false      // the line's text after a <<textinput>> is its After
	// shown is l with its text and reply as shown: tags too, a speaker's
	// dropped, as a passage's lines show them. A link with no text shows
	// its passage's name, "_" as spaces.
	shown := func(l Link) Link {
		show := func(t string) string {
			t = speakerMark.ReplaceAllString(tags(t, paired, s.Speakers), "")
			return strings.TrimSpace(strings.ReplaceAll(t, "\n", " ")) // a <br> too
		}
		l.Text, l.Reply = show(l.Text), show(l.Reply)
		if l.Text == "" {
			l.Text = strings.TrimSpace(strings.ReplaceAll(l.Target, "_", " "))
		}
		return l
	}
	flush := func() {
		raw := line.String()
		line.Reset()
		bare := speakerMark.ReplaceAllString(raw, "") // an end marker is one before a speaker's name is added
		t, who, after := spoken(raw, open)
		open = after
		if said != "" { // <<d id>>: the whole line is id's
			t, who = bare, said
		}
		said = ""
		if asking {
			input.After, asking = strings.TrimSpace(bare), false
			return
		}
		if who == "" && s.DefaultSpeaker != "" && !Bracketed(strings.TrimSpace(t)) {
			who = s.DefaultSpeaker
		}
		if t = strings.TrimRight(strings.TrimSpace(t), "| \t"); t != "" { // a "|" between or after choices is no text
			if s.endMark(bare) {
				if marked < 0 {
					marked = len(links)
				}
			} else {
				r.Lines = append(r.Lines, named(t, who, s.Speakers))
				r.Speaker = who
			}
		}
	}
	pcs := split(body)
	if s.Joined { // as its apps play it: up to and including its first line with a link outside any <<if>>
		pcs, _ = joinedCut(pcs)
	}
	for _, pc := range pcs {
		if (pc.kind == "text" || pc.kind == "verbatim") && active() {
			between = append(between, pc.text)
		}
		switch pc.kind {
		case "text":
			// A "[[" with no "]]" on its line, a link broken by a typo,
			// is left out with the rest of its line.
			text := pc.text
			if cut {
				i := strings.IndexByte(text, '\n')
				if i < 0 {
					continue
				}
				text, cut = text[i:], false
			}
			for {
				i := strings.Index(text, "[[")
				if i < 0 {
					break
				}
				j := strings.IndexByte(text[i:], '\n')
				if j < 0 {
					text, cut = text[:i], true
					break
				}
				text = text[:i] + text[i+j:]
			}
			if !active() || silent > 0 {
				continue
			}
			text = tags(text, paired, s.Speakers)
			text = varInText.ReplaceAllStringFunc(text, func(m string) string {
				if x, ok := v[m[1:]]; ok {
					return Format(x)
				}
				return m
			})
			for i, part := range strings.Split(text, "\n") {
				if i > 0 {
					flush()
				}
				line.WriteString(part)
			}
		case "verbatim":
			if active() && silent == 0 {
				line.WriteString(pc.text)
			}
		case "link":
			if active() {
				g := len(links)
				if t := strings.Join(between, ""); g > 0 && strings.Contains(t, "|") && strings.Trim(t, " \t|") == "" {
					g = groups[g-1] // joined to the link before
				}
				links = append(links, shown(chosen(parseLink(pc.text))))
				groups = append(groups, g)
				between = between[:0]
			}
		case "macro":
			name, rest := macroName(pc.text)
			if x, ok := printed(pc.text); ok {
				if !active() || silent > 0 {
					continue
				}
				c, err := ParseCond(x)
				if err != nil {
					return r, malformed("a bad expression", "passage %q: <<%s>>: %v", clip(p.Name), clip(strings.TrimSpace(pc.text)), err)
				}
				if ref, ok := c.n.(varRef); ok && !ref.set(e) {
					continue // a variable never set prints as nothing, as an app has it
				}
				line.WriteString(Format(c.n.eval(e)))
				continue
			}
			switch name {
			case "if":
				c, err := ParseCond(rest)
				if err != nil {
					return r, malformed("a bad expression", "passage %q: <<if %s>>: %v", clip(p.Name), clip(rest), err)
				}
				on := active() && truthy(c.n.eval(e))
				stack = append(stack, frame{outer: active(), on: on, taken: on})
			case "elseif":
				if len(stack) == 1 {
					return r, malformed("an unbalanced <<if>>", "passage %q: <<elseif>> with no <<if>>", clip(p.Name))
				}
				f := &stack[len(stack)-1]
				c, err := ParseCond(rest)
				if err != nil {
					return r, malformed("a bad expression", "passage %q: <<elseif %s>>: %v", clip(p.Name), clip(rest), err)
				}
				f.on = f.outer && !f.taken && truthy(c.n.eval(e))
				f.taken = f.taken || f.on
			case "else":
				if len(stack) == 1 {
					return r, malformed("an unbalanced <<if>>", "passage %q: <<else>> with no <<if>>", clip(p.Name))
				}
				f := &stack[len(stack)-1]
				f.on = f.outer && !f.taken
				f.taken = true
			case "endif":
				if len(stack) == 1 {
					return r, malformed("an unbalanced <<if>>", "passage %q: <<endif>> with no <<if>>", clip(p.Name))
				}
				stack = stack[:len(stack)-1]
			case "silently":
				silent++
			case "endsilently":
				if silent > 0 {
					silent--
				}
			case "set":
				if !active() {
					continue
				}
				sets, err := ParseSet(rest)
				if err != nil {
					return r, malformed("a bad expression", "passage %q: <<set %s>>: %v", clip(p.Name), clip(rest), err)
				}
				for _, a := range sets {
					a.apply(e)
				}
			case "choice":
				if !active() {
					continue
				}
				for _, m := range macroOrLink.FindAllStringSubmatch(rest, -1) {
					if m[2] != "" {
						l := shown(chosen(parseLink(m[2])))
						l.Choice = true
						links = append(links, l)
						groups = append(groups, len(groups))
					}
				}
			case "d": // <<d id>>…<<endd>>: the line is id's
				if active() && silent == 0 {
					said = strings.ToLower(strings.TrimSpace(rest))
				}
			case "textinput":
				in, ok := parseInput(rest)
				if !active() || silent > 0 || input != nil || !ok || s.NeverAsk[in.Var] {
					continue // one never asked for, or in <<silently>>, is left out, as if declined
				}
				// The line's text so far asks; the rest of it frames the answer.
				ask, _, _ := spoken(line.String(), open)
				line.Reset()
				in.Ask = strings.TrimSpace(ask)
				in.Text = shown(Link{Text: in.Text, Target: in.Target}).Text
				input, asking = &in, true
			}
			// Other macros are left out: they show nothing here.
		}
	}
	flush()          // an <<if>> with no <<endif>> ends with the passage, as an app reads it; the checker reports it
	if marked >= 0 { // an end marker: the links after it aren't taken
		links, groups = links[:marked], groups[:marked]
	}
	if input != nil { // a typed answer is asked, whatever links the passage has
		r.Input = input
		return r, nil
	}
	var choices, plain []Link
	for _, l := range links {
		if l.Choice {
			choices = append(choices, l)
		} else {
			plain = append(plain, l)
		}
	}
	if s.Joined && len(choices) == 0 && len(links) > 0 {
		// Only links joined on one line are a choice: the first link
		// taken, or the first joined ones, win.
		n := 1
		for n < len(links) && groups[n] == groups[0] {
			n++
		}
		if plain = links[:1]; n > 1 {
			choices = links[:n]
		}
	}
	if len(choices) > 0 {
		r.Choices = choices
		return r, nil
	}
	for _, l := range plain {
		if d, ok, _ := delayLink(l.Text); ok {
			r.Delay, r.Next = d, l.Target
			if l.Reply != "" { // the busy line it shows, in brackets like any
				r.Lines = append(r.Lines, "["+l.Reply+"]")
				r.OwnBusy = true
			}
			return r, nil
		}
	}
	switch len(plain) {
	case 0:
		r.End = true
	case 1:
		r.Next = plain[0].Target
	default:
		r.Choices = plain
	}
	return r, nil
}

// scanLinks is every link in body, whatever branch it is in: for the
// checker and for finding the endings. A <<choice>>'s links are marked;
// an either( … ) link is one link to each of its passages.
func scanLinks(body string) []Link {
	var out []Link
	add := func(l Link) {
		for _, t := range l.Targets() {
			c := l
			c.Target = t
			out = append(out, c)
		}
	}
	for _, pc := range split(body) {
		switch pc.kind {
		case "link":
			add(parseLink(pc.text))
		case "macro":
			switch name, rest := macroName(pc.text); name {
			case "choice":
				for _, m := range macroOrLink.FindAllStringSubmatch(rest, -1) {
					if m[2] != "" {
						l := parseLink(m[2])
						l.Choice = true
						add(l)
					}
				}
			case "textinput":
				if in, ok := parseInput(rest); ok {
					add(Link{Text: in.Text, Target: in.Target})
				}
			}
		}
	}
	return out
}
