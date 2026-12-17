package story

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

// This file reads what a waypoints story takes from the rest of its app:
// the engine's script, engine.js, which says which typed answers are
// personal data; its styles file, styles.json, which says who the
// speakers are; and its header, StatusRule, which a caller derives from
// the app's code. See docs/FORMAT.md.

// WaypointsOptions is what a waypoints story's app has besides its
// waypoints and categories files; each may be missing.
type WaypointsOptions struct {
	Strings io.Reader // the strings file, strings_XX.json
	Engine  []byte    // the app's engine.js
	Styles  []byte    // the app's styles.json
	Status  *StatusRule
	// Faces is the pictures the app's list shows beside its lines, by
	// speaker: the story then has Voices. nil for none.
	Faces *Faces
}

// StatusRule is what the app shows in a header above its story, as its
// code shows it: a number, then a flag, each after its title. Keys are
// ids of the strings file; the texts are upper-cased, as the code shows
// them.
type StatusRule struct {
	NumberTitle string // its key
	// The number is the story variable Var, clamped to Lo..Hi, or, while
	// Dead is 1, DeadLevel; it shows as Below where it is under 0, else
	// times Mul plus Add.
	Var, Dead        string
	Lo, Hi           int
	DeadLevel, Below int
	Mul, Add         int
	// The flag is off till an entry of a type in Set is played, and off
	// again after one in Clear; it shows as the key On when the flag is
	// on, Off when it is off.
	FlagTitle, On, Off string
	Set, Clear         []string
}

// shows is the number shown for level n.
func (r *StatusRule) shows(n int) int {
	if n < 0 {
		return r.Below
	}
	return n*r.Mul + r.Add
}

// options takes what opt gives c.
func (c *conv) options(opt WaypointsOptions) {
	if f := opt.Faces; f != nil && f.Default != "" {
		c.faces = f
	}
	if opt.Engine != nil {
		c.engine = map[string]bool{}
		for _, m := range storyVar.FindAllStringSubmatch(string(opt.Engine), -1) {
			c.engine[m[1]] = true
		}
		c.engineSets = map[string]bool{}
		for _, v := range jsWrites(string(opt.Engine)) {
			c.engineSets[v] = true
		}
	}
	if opt.Styles != nil {
		var m map[string]json.RawMessage
		if json.Unmarshal(opt.Styles, &m) == nil {
			c.styles = map[string]bool{}
			for k := range m {
				c.styles[k] = true
			}
		}
	}
	c.status = opt.Status
}

// speaker is a dialog's speaker by its id as written: with a styles
// file, "system" whatever its case, as the app tests it, and "", the
// story's own voice, for one the file has no style of, as the app shows
// it in no speaker's colour; else id.
func (c *conv) speaker(id string) string {
	switch {
	case c.styles == nil:
		return id
	case strings.EqualFold(id, "system"):
		return "system"
	case c.styles[id]:
		return id
	}
	return ""
}

// inputVar is the story variable a text_input stores its answer in.
func inputVar(e wpEntry) string {
	for _, s := range []string{e.Target, e.JSSet} {
		if m := storyVar.FindStringSubmatch(s); m != nil {
			return m[1]
		}
	}
	return ""
}

// sysBit marks a speaker in spkSet as met in the app's system interface,
// between an interface entry and an endinterface one.
const sysBit = "\x01"

// ids is s without the interface marks: s itself if it has none, so it
// is only read.
func (s spkSet) ids() spkSet {
	marked := false
	for k := range s {
		if strings.HasSuffix(k, sysBit) {
			marked = true
			break
		}
	}
	if !marked {
		return s
	}
	out := spkSet{}
	for k := range s {
		out[strings.TrimSuffix(k, sysBit)] = true
	}
	return out
}

// with is s with speaker id, in the interface as s may be.
func (s spkSet) with(id string) spkSet {
	out := spkSet{}
	for k := range s {
		if strings.HasSuffix(k, sysBit) {
			out[id+sysBit] = true
		} else {
			out[id] = true
		}
	}
	if len(out) == 0 {
		out[id] = true
	}
	return out
}

// system reports whether s may be in the interface, and whether it may
// be out of it.
func (s spkSet) system() (in, out bool) {
	for k := range s {
		if strings.HasSuffix(k, sysBit) {
			in = true
		} else {
			out = true
		}
	}
	return in, out
}

// inSystem is s in the interface, if in, else out of it.
func (s spkSet) inSystem(in bool) spkSet {
	out := spkSet{}
	for id := range s.ids() {
		if in {
			id += sysBit
		}
		out[id] = true
	}
	return out
}

// upper is a choice's text in capitals, as the app's interface shows it.
func upper(t string) string { return strings.ReplaceAll(strings.ToUpper(t), "ß", "SS") }

// choices writes category ct's choices, in speakers spk: in capitals
// where the interface is on, as it may be.
func (c *conv) choices(ct wpCategory, spk spkSet, b *strings.Builder) {
	write := func(caps bool) {
		for _, a := range ct.Actions {
			t := c.title(a.Title)
			if caps {
				t = upper(t)
			}
			fmt.Fprintf(b, "<<choice [[%s|%s]]>>\n", t, c.link(a.Identifier, spk))
		}
	}
	in, out := spk.system()
	switch {
	case in && out:
		fmt.Fprintf(b, "<<if $%s is 1>>\n", c.ifaceVar)
		write(true)
		b.WriteString("<<else>>\n")
		write(false)
		b.WriteString("<<endif>>\n")
	default:
		write(in)
	}
}

// input converts text_input e, in speakers spk: asked if what it stores
// isn't personal data, else played as declined.
func (c *conv) input(e wpEntry, spk spkSet, b *strings.Builder) {
	v := inputVar(e)
	if v == "" || c.personal[v] || e.Waypoint == "" {
		// It asks for personal data: never asked, played as declined.
		c.notes["requests for personal data, played as declined"]++
		if e.Waypoint == "" {
			b.WriteString(endMark + "\n")
		} else {
			fmt.Fprintf(b, "[[%s]]\n", c.link(e.Waypoint, spk))
		}
		return
	}
	c.asked++
	ask := ""
	if lines, ok := jsText(e.JSUnset); ok && len(lines) > 0 {
		for _, l := range lines[:len(lines)-1] {
			b.WriteString(c.styled("", l) + "\n")
		}
		ask = c.styled("", lines[len(lines)-1])
	}
	reply := ""
	if lines, ok := jsText(e.JSSet); ok && len(lines) == 1 {
		reply = replyText(lines[0])
	}
	if reply != "" {
		reply = ` "` + reply + `"`
	}
	fmt.Fprintf(b, "%s<<textinput $%s \"[[%s]]\"%s>>\n", ask, v, c.link(e.Waypoint, spk), reply)
}

// replyText is line l, of what a typed answer is shown as, as
// <<textinput>>'s reply: its text, $name for a variable; "" if it can't
// be one, as its text has a quote, "$" or ">>".
func replyText(l []seg) string {
	var b strings.Builder
	for _, sg := range l {
		if sg.v != "" {
			b.WriteString("$" + sg.v)
			continue
		}
		t := noTags(noControls(sg.text), false)
		if strings.ContainsAny(t, `"$`) || strings.Contains(t, ">>") || strings.Contains(t, "<<") {
			return ""
		}
		b.WriteString(t)
	}
	return strings.TrimSpace(b.String())
}

// urlLink converts a web link's js, "label | address": the label, then
// the address, with "http://" before it if it has no scheme, as the app
// opens it.
func (c *conv) urlLink(js string) string {
	label, addr, ok := strings.Cut(js, "|")
	if !ok {
		return encode([]seg{{text: js}}, "_")
	}
	label, addr = strings.TrimSpace(label), strings.TrimSpace(addr)
	if !strings.Contains(addr, "://") {
		addr = "http://" + addr
	}
	if label == "" {
		return encode([]seg{{text: addr}}, "")
	}
	return encode([]seg{{text: label + ": " + addr}}, "_")
}

// shownTypes are the entry types the engine shows, whether storyengine
// plays them or not: one after a jump cancels it.
var shownTypes = map[string]bool{"text": true, "choice": true, "delay": true, "game_over": true, "text_input": true,
	"waypoint": true, "music": true, "music_start": true, "music_end": true, "image": true, "sound": true,
	"placement": true, "urllink": true, "countdown": true, "interface": true, "endinterface": true}

// The entry types storyengine leaves out by design: music, which chat
// can't play, and the app's own services.
var (
	musicTypes   = map[string]bool{"music": true, "music_start": true, "music_end": true}
	serviceTypes = map[string]bool{"placement": true, "netcheck": true}
)

// plays reports whether c plays entries of type t; shows whether the
// engine shows them, whether c plays them or not: one after a jump
// cancels it.
func (c *conv) plays(t string) bool { return playedTypes[t] || c.flag(t) != "" }

func (c *conv) shows(t string) bool { return shownTypes[t] || c.flag(t) != "" }

// played is the notes on what c played that a waypoints story has, by
// kind.
func (c *conv) played() []string {
	var out []string
	if c.asked > 0 {
		out = append(out, fmt.Sprintf("asks %d typed answers", c.asked))
	}
	if c.ticks > 0 {
		out = append(out, fmt.Sprintf("plays %d countdowns", c.ticks))
	}
	if c.links > 0 {
		out = append(out, fmt.Sprintf("shows %d web links", c.links))
	}
	return out
}

// flag is what an entry of type t does to the status flag: "1" sets it,
// "0" clears it, "" neither.
func (c *conv) flag(t string) string {
	switch {
	case c.status == nil:
	case slices.Contains(c.status.Set, t):
		return "1"
	case slices.Contains(c.status.Clear, t):
		return "0"
	}
	return ""
}

// writeStatus writes StoryStatus, made of the app's header and the
// strings file, unless an add-on has one; it is the notes on it.
func (c *conv) writeStatus(adds [][]byte) []string {
	r := c.status
	if r == nil {
		return nil
	}
	title := func(key string) (string, bool) {
		t, ok := c.strMap[key]
		return strings.TrimSpace(upper(t)), ok && strings.TrimSpace(t) != ""
	}
	numTitle, ok1 := title(r.NumberTitle)
	flagTitle, ok2 := title(r.FlagTitle)
	on, ok3 := title(r.On)
	off, ok4 := title(r.Off)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return []string{"status: no StoryStatus, as the strings file lacks a title or value of the app's header"}
	}
	var b strings.Builder
	b.WriteString(plainText(numTitle) + " ")
	if r.Dead != "" {
		fmt.Fprintf(&b, "<<if $%s is 1>>%d<<else", r.Dead, r.shows(r.DeadLevel))
	} else {
		b.WriteString("<<")
	}
	fmt.Fprintf(&b, "if $%s lt %d>>%d<<elseif $%s gt %d>>%d", r.Var, r.Lo, r.shows(r.Lo), r.Var, r.Hi, r.shows(r.Hi))
	if r.Lo < 0 {
		fmt.Fprintf(&b, "<<elseif $%s lt 0>>%d", r.Var, r.Below)
	}
	fmt.Fprintf(&b, "<<else>><<print $%s * %d + %d>><<endif>> · %s <<if $%s is 1>>%s<<else>>%s<<endif>>",
		r.Var, r.Mul, r.Add, plainText(flagTitle), c.flagVar, plainText(on), plainText(off))
	fmt.Fprintf(c.out, ":: StoryStatus\n%s\n\n", b.String())
	n := "status: made StoryStatus, of the app's header"
	if slices.ContainsFunc(adds, func(a []byte) bool { return AddOnPassage(a, "StoryStatus") != nil }) {
		n += ", replaced by the add-on's"
	}
	return []string{n}
}

// tag is an HTML tag, which the app's text shows as its style or not
// at all: one not in a "<<" or ">>".
var tag = regexp.MustCompile(`</?[A-Za-z][A-Za-z0-9]*\s*/?>`)

// noTags is t without its HTML tags, as tag finds them; with bold, its
// <b> tags are "**".
func noTags(t string, bold bool) string {
	ms := tag.FindAllStringIndex(t, -1)
	for _, m := range slices.Backward(ms) {
		if strings.HasSuffix(t[:m[0]], "<") || strings.HasPrefix(t[m[1]:], ">") {
			continue
		}
		with := ""
		if bold && strings.EqualFold(strings.Trim(t[m[0]:m[1]], "</>"), "b") {
			with = "**"
		}
		t = t[:m[0]] + with + t[m[1]:]
	}
	return t
}
