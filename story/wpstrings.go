package story

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// This file reads a folder story's strings file, strings_XX.json: a flat
// JSON object of string ids and their text. The few ids the engine knows
// become special passages of the converted story. See docs/bots/formats/waypoints.md.

// The ids the engine takes from a strings file: those of StoryBusy,
// StoryBusyLong and StoryWaiting, the speaker's name key the middle.
var (
	BusyKey     = regexp.MustCompile(`^story_(.+)_is_busy$`)
	BusyLongKey = regexp.MustCompile(`^story_(.+)_is_busy_long$`)
	WaitingKey  = regexp.MustCompile(`^story_(.+)_is_waiting_for_you$`)
)

// rewindKey is the id of the label of rewind option i, from 1.
func rewindKey(i int) string { return "dialog_rewind_option_" + strconv.Itoa(i) }

// readStrings decodes a strings file: a flat JSON object of strings.
func readStrings(r io.Reader) (map[string]string, error) {
	b, err := io.ReadAll(noBOM(io.LimitReader(r, maxJSON)))
	if err != nil {
		return nil, fmt.Errorf("it can't be read")
	}
	var raw map[string]json.RawMessage
	err = json.Unmarshal(b, &raw)
	if err != nil {
		err = json.Unmarshal(NoLastCommas(b), &raw)
	}
	if err != nil || raw == nil {
		if json.Valid(b) {
			return nil, fmt.Errorf("it isn't a JSON object")
		}
		return nil, fmt.Errorf("it isn't valid JSON")
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		var s *string // null leaves a string "", but isn't one
		if json.Unmarshal(v, &s) != nil || s == nil {
			return nil, fmt.Errorf("it isn't a flat object of strings")
		}
		out[k] = *s
	}
	return out, nil
}

// NoLastCommas is JSON b without each comma before a closing brace or
// bracket, blank in its place: iPhone apps' files have them, which
// their reader takes.
func NoLastCommas(b []byte) []byte {
	const quote, escape, spaces = 0x22, 0x5c, " \t\r\n"
	out := bytes.Clone(b)
	comma, quoted := -1, false // comma: where the last one is, if only space follows it
	for i := 0; i < len(out); i++ {
		switch c := out[i]; {
		case quoted && c == escape:
			i++
		case c == quote:
			quoted, comma = !quoted, -1
		case quoted:
		case c == 0x2c:
			comma = i
		case strings.IndexByte("}]", c) >= 0:
			if comma >= 0 {
				out[comma] = spaces[0]
			}
			comma = -1
		case strings.IndexByte(spaces, c) < 0:
			comma = -1
		}
	}
	return out
}

// fromStrings is what a converted story takes from its strings file.
type fromStrings struct {
	busy, waiting string   // StoryBusy's and StoryWaiting's bodies, as Twee; "" for none
	busyLong      string   // StoryBusyLong's
	labels        []string // the checkpoints' labels, if they are made
	waypoints     []string // the checkpoints' waypoints, in order, if they are made
	keep          []int    // the indexes into waypoints of those written: none twice
	notes         []string // what it took, or why it didn't
}

// plan works out what c's story takes from strings file strs, given its
// waypoints wps.
func (c *conv) plan(strs map[string]string, wps map[string][]wpEntry, order []string) {
	f := &c.strs
	f.busy = c.singleKey(strs, BusyKey, "StoryBusy", "story_*_is_busy")
	f.busyLong = c.singleKey(strs, BusyLongKey, "StoryBusyLong", "story_*_is_busy_long")
	f.waiting = c.singleKey(strs, WaitingKey, "StoryWaiting", "story_*_is_waiting_for_you")
	// The app's own lookup first: an array of waypoint names, each the
	// id of a label in strs, labels them.
	var keyed [][]string
	for _, w := range order {
		for _, e := range wps[w] {
			if e.Type != "void" {
				continue
			}
			for _, st := range splitJS(e.js()) {
				arr, ok := waypointArray(st, wps)
				if ok && !slices.ContainsFunc(arr, func(w string) bool { return linkText(strs[w]) == "" }) &&
					!slices.ContainsFunc(keyed, func(m []string) bool { return slices.Equal(m, arr) }) {
					keyed = append(keyed, arr)
				}
			}
		}
	}
	if len(keyed) == 1 {
		var labels []string
		for _, w := range keyed[0] {
			labels = append(labels, linkText(strs[w]))
		}
		f.checkpoints(labels, keyed[0])
		f.notes = append(f.notes, "strings: the checkpoints' labels are those with their waypoints' names as ids")
		return
	}
	var labels []string
	for i := 1; ; i++ {
		v, ok := strs[rewindKey(i)]
		if !ok {
			break
		}
		labels = append(labels, linkText(v))
	}
	n := len(labels)
	if n == 0 {
		return
	}
	if slices.Contains(labels, "") {
		f.notes = append(f.notes, "strings: no StoryCheckpoints, as a dialog_rewind_option label is empty")
		return
	}
	// The arrays of waypoint names a void assigns: those of n names are
	// the candidates, the same list assigned twice one.
	var match [][]string
	other := 0
	for _, w := range order {
		for _, e := range wps[w] {
			if e.Type != "void" {
				continue
			}
			for _, st := range splitJS(e.js()) {
				arr, ok := waypointArray(st, wps)
				switch {
				case !ok:
				case len(arr) != n:
					other++
				case !slices.ContainsFunc(match, func(m []string) bool { return slices.Equal(m, arr) }):
					match = append(match, arr)
				}
			}
		}
	}
	switch len(match) {
	case 1:
		f.checkpoints(labels, match[0])
	case 0:
		why := fmt.Sprintf("strings: no StoryCheckpoints, as no array of %d waypoint names, one for each dialog_rewind_option, is assigned", n)
		if other > 0 {
			why += fmt.Sprintf(" (%d of another length)", other)
		}
		f.notes = append(f.notes, why)
	default:
		f.notes = append(f.notes, fmt.Sprintf("strings: no StoryCheckpoints, as %d arrays of %d waypoint names, one for each dialog_rewind_option, are assigned", len(match), n))
	}
}

// checkpoints makes the checkpoints waypoints, labelled labels. A
// waypoint is one checkpoint however often it is listed: the labels
// after its first are left out. Start's label replaces "Start of Story".
func (f *fromStrings) checkpoints(labels, waypoints []string) {
	var seen []string
	for i, w := range waypoints {
		switch {
		case slices.Contains(seen, w):
			f.notes = append(f.notes, fmt.Sprintf("strings: label %d left out, as its waypoint is already a checkpoint", i+1))
		default:
			seen = append(seen, w)
			f.keep = append(f.keep, i)
		}
	}
	f.labels, f.waypoints = labels, waypoints
}

// singleKey is the body of special passage name made from the value of
// the one id in strs that re matches, written as pattern; "" if none or
// more than one does, noting it.
func (c *conv) singleKey(strs map[string]string, re *regexp.Regexp, name, pattern string) string {
	var vals []string
	for k, v := range strs {
		if re.MatchString(k) {
			vals = append(vals, v)
		}
	}
	switch {
	case len(vals) > 1:
		c.strs.notes = append(c.strs.notes, fmt.Sprintf("strings: no %s, as %d ids match %s", name, len(vals), pattern))
		return ""
	case len(vals) == 0:
		return ""
	}
	body := plainText(vals[0])
	if body == "" {
		c.strs.notes = append(c.strs.notes, fmt.Sprintf("strings: no %s, as its text is empty", name))
	}
	return body
}

// plainText is t as Twee shown as written, a line for each of its lines,
// whatever it holds: no link, macro or passage can come of it.
func plainText(t string) string {
	var out []string
	for line := range strings.SplitSeq(strings.ReplaceAll(t, "\r\n", "\n"), "\n") {
		if e := encode([]seg{{text: line}}, ""); strings.TrimSpace(e) != "" {
			out = append(out, e)
		}
	}
	return strings.Join(out, "\n")
}

// waypointArray is the list statement st assigns to a story variable,
// if it is an array of string literals each a waypoint's name.
func waypointArray(st string, wps map[string][]wpEntry) ([]string, bool) {
	m := assign.FindStringSubmatch(strings.TrimSpace(st))
	if m == nil || m[2] != "=" {
		return nil, false
	}
	arr, ok := jsArray(m[3])
	if !ok || len(arr) == 0 || slices.ContainsFunc(arr, func(w string) bool { _, ok := wps[w]; return !ok }) {
		return nil, false
	}
	return arr, true
}

// jsArray reads a JavaScript array of string literals, as all of js.
func jsArray(js string) ([]string, bool) {
	s := strings.TrimSpace(js)
	if !strings.HasPrefix(s, "[") {
		return nil, false
	}
	s = s[1:]
	var out []string
	for {
		s = strings.TrimLeft(s, " \t\r\n")
		if strings.HasPrefix(s, "]") {
			return out, strings.TrimSpace(s[1:]) == ""
		}
		v, rest, ok := jsString(s)
		if !ok {
			return nil, false
		}
		out = append(out, v)
		s = strings.TrimLeft(rest, " \t\r\n")
		switch {
		case strings.HasPrefix(s, ","):
			s = s[1:]
		case strings.HasPrefix(s, "]"):
		default:
			return nil, false
		}
	}
}

// usedArray reports whether statement st assigns the checkpoints' array.
func (c *conv) usedArray(st string) bool {
	if c.strs.waypoints == nil {
		return false
	}
	arr, ok := waypointArray(st, c.wps)
	return ok && slices.Equal(arr, c.strs.waypoints)
}

// writeStrings writes the special passages taken from the strings file
// to the Twee, and is the notes on them.
func (c *conv) writeStrings() []string {
	f := c.strs
	var notes []string
	made := func(name, what string) {
		notes = append(notes, "strings: made "+name+what)
	}
	if f.busy != "" {
		fmt.Fprintf(c.out, ":: StoryBusy\n%s\n\n", f.busy)
		made("StoryBusy", "")
	}
	if f.busyLong != "" {
		fmt.Fprintf(c.out, ":: StoryBusyLong\n%s\n\n", f.busyLong)
		made("StoryBusyLong", "")
	}
	if f.waiting != "" {
		fmt.Fprintf(c.out, ":: StoryWaiting\n%s\n\n", f.waiting)
		made("StoryWaiting", "")
	}
	if f.waypoints != nil {
		c.out.WriteString(":: StoryCheckpoints\n")
		for _, i := range f.keep {
			fmt.Fprintf(c.out, "[[%s|%s]]\n", f.labels[i], c.names[f.waypoints[i]])
		}
		c.out.WriteString("\n")
		made("StoryCheckpoints", fmt.Sprintf(", %d checkpoints", len(f.keep)))
	}
	if c.used > 0 {
		notes = append(notes, fmt.Sprintf("strings: used %d array assignments as the checkpoints' waypoints", c.used))
	}
	notes = append(notes, f.notes...)
	if len(notes) == 0 {
		notes = append(notes, "strings: none of its ids used")
	}
	return notes
}
