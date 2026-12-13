package story

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Link is a link out of a passage: what it says and where it goes.
type Link struct {
	Text   string
	Target string
	Choice bool // written as <<choice [[…]]>>
}

// Result is a passage rendered for a playthrough: its lines, in order, and
// what follows them. Exactly one of Choices, Delay with Next, Next alone,
// or End describes what follows.
type Result struct {
	Lines   []string      // the messages to send, each one line
	Choices []Link        // the reader picks one
	Delay   time.Duration // wait this long, then go to Next
	Next    string        // the passage that follows, at once or after Delay
	End     bool          // the story ends here
}

// piece is one part of a passage's body: text, a macro or a link.
type piece struct {
	kind  string // "text", "macro", "link"
	text  string // the text, the macro's inside, or the link's inside
	stray bool   // text that began with a stray ">>" after a link, dropped
}

// macroOrLink finds the next <<macro>> or [[link]].
var macroOrLink = regexp.MustCompile(`<<(.*?)>>|\[\[(.*?)\]\]`)

// split cuts body into pieces. A <<choice [[…]]>> macro keeps its link
// inside it. A ">>" just after a plain link, a typo for the end of a
// <<choice>>, is dropped, and the text after it marked stray.
func split(body string) []piece {
	var out []piece
	text := func(t string) {
		var stray bool
		if n := len(out); n > 0 && out[n-1].kind == "link" {
			t, stray = strings.CutPrefix(t, ">>")
		}
		if t != "" || stray {
			out = append(out, piece{kind: "text", text: t, stray: stray})
		}
	}
	at := 0
	for _, m := range macroOrLink.FindAllStringSubmatchIndex(body, -1) {
		if m[0] > at {
			text(body[at:m[0]])
		}
		if m[2] >= 0 {
			out = append(out, piece{kind: "macro", text: body[m[2]:m[3]]})
		} else {
			out = append(out, piece{kind: "link", text: body[m[4]:m[5]]})
		}
		at = m[1]
	}
	if at < len(body) {
		text(body[at:])
	}
	return out
}

// parseLink reads a link's inside: Target, Text|Target, Text->Target or
// Target<-Text.
func parseLink(s string) Link {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "|"); i >= 0 {
		return Link{Text: strings.TrimSpace(s[:i]), Target: strings.TrimSpace(s[i+1:])}
	}
	if i := strings.LastIndex(s, "->"); i >= 0 {
		return Link{Text: strings.TrimSpace(s[:i]), Target: strings.TrimSpace(s[i+2:])}
	}
	if i := strings.Index(s, "<-"); i >= 0 {
		return Link{Text: strings.TrimSpace(s[i+2:]), Target: strings.TrimSpace(s[:i])}
	}
	return Link{Text: s, Target: s}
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
// whether it is one.
func delayLink(text string) (time.Duration, bool, error) {
	rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(text)), "delay")
	if !ok || rest != "" && rest[0] != ' ' {
		return 0, false, nil
	}
	d, err := ParseDelay(strings.TrimSpace(rest))
	return d, true, err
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
		var n float64
		if _, err := fmt.Sscan(s[:i], &n); err != nil {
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
	if total <= 0 || total > 30*24*time.Hour {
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
// </green>, which marks text shown another way: it becomes italics.
var htmlTag = regexp.MustCompile(`</?[A-Za-z][A-Za-z0-9-]*>`)

// Render plays passage p with vars v, which its macros change, and returns
// what it shows and what follows. An error is a malformed passage, which
// the checker reports in full.
func (s *Story) Render(p *Passage, v Vars) (Result, error) {
	r, err := s.render(p, v)
	if err == nil {
		if _, ok := s.Ending(p.Name); ok { // listed in StoryEndings: its links are not followed
			r = Result{Lines: r.Lines, End: true}
		}
	}
	return r, err
}

func (s *Story) render(p *Passage, v Vars) (Result, error) {
	var r Result
	var line strings.Builder
	var links []Link
	stack := []frame{{outer: true, on: true}}
	silent := 0
	active := func() bool { return stack[len(stack)-1].on }
	flush := func() {
		if t := strings.TrimSpace(line.String()); strings.Trim(t, "| \t") != "" { // a "|" between choices is no line
			r.Lines = append(r.Lines, t)
		}
		line.Reset()
	}
	for _, pc := range split(p.Body) {
		switch pc.kind {
		case "text":
			if !active() || silent > 0 {
				continue
			}
			text := htmlTag.ReplaceAllString(pc.text, "_") // <green>…</green>: italics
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
		case "link":
			if active() {
				links = append(links, parseLink(pc.text))
			}
		case "macro":
			name, rest := macroName(pc.text)
			if e, ok := printed(pc.text); ok {
				if !active() || silent > 0 {
					continue
				}
				c, err := ParseCond(e)
				if err != nil {
					return r, fmt.Errorf("passage %q: <<%s>>: %v", clip(p.Name), clip(strings.TrimSpace(pc.text)), err)
				}
				line.WriteString(c.Text(v))
				continue
			}
			switch name {
			case "if":
				c, err := ParseCond(rest)
				if err != nil {
					return r, fmt.Errorf("passage %q: <<if %s>>: %v", clip(p.Name), clip(rest), err)
				}
				on := active() && c.True(v)
				stack = append(stack, frame{outer: active(), on: on, taken: on})
			case "elseif":
				if len(stack) == 1 {
					return r, fmt.Errorf("passage %q: <<elseif>> with no <<if>>", clip(p.Name))
				}
				f := &stack[len(stack)-1]
				c, err := ParseCond(rest)
				if err != nil {
					return r, fmt.Errorf("passage %q: <<elseif %s>>: %v", clip(p.Name), clip(rest), err)
				}
				f.on = f.outer && !f.taken && c.True(v)
				f.taken = f.taken || f.on
			case "else":
				if len(stack) == 1 {
					return r, fmt.Errorf("passage %q: <<else>> with no <<if>>", clip(p.Name))
				}
				f := &stack[len(stack)-1]
				f.on = f.outer && !f.taken
				f.taken = true
			case "endif":
				if len(stack) == 1 {
					return r, fmt.Errorf("passage %q: <<endif>> with no <<if>>", clip(p.Name))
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
					return r, fmt.Errorf("passage %q: <<set %s>>: %v", clip(p.Name), clip(rest), err)
				}
				for _, a := range sets {
					a.Apply(v)
				}
			case "choice":
				if !active() {
					continue
				}
				for _, m := range macroOrLink.FindAllStringSubmatch(rest, -1) {
					if m[2] != "" {
						l := parseLink(m[2])
						l.Choice = true
						links = append(links, l)
					}
				}
			}
			// Other macros are left out: they show nothing here.
		}
	}
	flush()
	if len(stack) != 1 {
		return r, fmt.Errorf("passage %q: an <<if>> with no <<endif>>", clip(p.Name))
	}
	var choices, plain []Link
	for _, l := range links {
		if l.Choice {
			choices = append(choices, l)
		} else {
			plain = append(plain, l)
		}
	}
	if len(choices) > 0 {
		r.Choices = choices
		return r, nil
	}
	for _, l := range plain {
		d, ok, err := delayLink(l.Text)
		if err != nil {
			return r, fmt.Errorf("passage %q: %v", clip(p.Name), err)
		}
		if ok {
			r.Delay, r.Next = d, l.Target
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
// checker and for finding the endings.
func scanLinks(body string) []Link {
	var out []Link
	for _, pc := range split(body) {
		switch pc.kind {
		case "link":
			out = append(out, parseLink(pc.text))
		case "macro":
			if name, rest := macroName(pc.text); name == "choice" {
				for _, m := range macroOrLink.FindAllStringSubmatch(rest, -1) {
					if m[2] != "" {
						out = append(out, parseLink(m[2]))
					}
				}
			}
		}
	}
	return out
}
