package main

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/robdevops/storyengine/story"
)

// A Twee story read from a game package gets the special passages an
// add-on would give it, as far as the package's own files say them: its
// strings file, its code (appcode.go) and the story itself. They are a
// layer between the story and its add-on, whose passages replace them,
// and whose StorySettings lines replace theirs. A rule that finds
// nothing, or more than one answer, makes nothing. See docs/FORMAT.md.

// item is one passage or setting derive made, or didn't, and how.
type item struct {
	name, how string
	made      bool
}

// derive is what v's package says of its story st, read without it, and
// the items it made or didn't.
func derive(v variant, st *story.Story) (story.Derived, []item) {
	var d story.Derived
	var items []item
	add := func(name string, made bool, how string, args ...any) {
		items = append(items, item{name, fmt.Sprintf(how, args...), made})
	}
	strs := map[string]string{}
	if v.strs != "" {
		if f, err := v.open(v.strs); err == nil {
			strs, _ = story.ReadStrings(v.strs, f)
			f.Close()
		}
	}
	app := v.app.get()
	if app == nil {
		app = &appCode{}
	}
	if p := st.Passages["StoryTitle"]; p != nil {
		if raw, _, _ := strings.Cut(strings.TrimSpace(p.Body), "\n"); story.TitleCase(st.Title) != strings.TrimSpace(raw) {
			d.Title = story.TitleCase(st.Title)
			add("StoryTitle", true, "the story's own, without a build stamp, in title case")
		}
	}
	if app.joined {
		d.Joined, st.Joined = true, true
		add("choices", true, "the code's regular expression of links joined by |")
	}
	ids := st.SpeakerIDs()
	names := speakers(app, strs, ids, &d, add)
	if !slices.ContainsFunc(items, func(it item) bool { return it.name == "StorySpeakers" }) { // the code names none
		// The story in another language, whose speakers' names st's
		// follow; a no-language story is one of its own.
		var ref *story.Story
		if _, ok := langOf(v.id); ok && v.ref != nil && v.ref.v.id != v.id {
			ref = v.ref.get()
		}
		textSpeakers(app, st, ref, ids, &d, add)
	}
	var choices []varChoice // those of a variable the story sets equal to their number
	for _, c := range app.choices {
		if is, err := story.ParseCond(c.name + " is " + c.value); err == nil && st.SetsSo(c.name[1:], is) && !slices.Contains(choices, c) {
			choices = append(choices, c)
		}
	}
	d.Busy = said(strs, story.BusyKey, names, ids, choices, "StoryBusy", add)
	d.BusyLong = said(strs, story.BusyLongKey, names, ids, choices, "StoryBusyLong", add)
	d.Waiting = said(strs, story.WaitingKey, names, ids, choices, "StoryWaiting", add)
	checkpoints(app, strs, st, &d, add)
	reach := st.Reachable()
	var extra []string // the passages no path reaches the code names, but from another of them
	for _, c := range app.consts {
		if st.Passages[c] != nil && !reach[c] && !strings.HasPrefix(c, "Story") {
			extra = append(extra, c)
		}
	}
	played := maps.Clone(reach) // the passages a play reaches: from Start, or from a passage the code names
	from := map[string]map[string]bool{}
	for _, c := range extra {
		s := *st
		s.Start = c
		from[c] = s.Reachable()
		maps.Copy(played, from[c])
	}
	if d.Endings = slices.DeleteFunc(st.MarkedEndings(), func(n string) bool { return !played[n] }); len(d.Endings) > 0 {
		add("StoryEndings", true, "%d, each the passage before an end marker's that a play reaches", len(d.Endings))
	}
	extra = slices.DeleteFunc(extra, func(x string) bool { // one another reaches, but not it them
		return slices.ContainsFunc(extra, func(c string) bool { return c != x && from[c][x] && !from[x][c] })
	})
	title, offer := story.Keyed(strs, upsellButton), story.Keyed(strs, upsell)
	switch {
	case len(extra) == 1 && len(title) == 1 && len(offer) == 1 && strs[title[0]] != "":
		name, how := strs[title[0]], "titled and offered as "+filepath.Base(v.strs)+" says"
		if t := extraTitle(st, reach, from[extra[0]]); t != "" {
			name, how = t, "titled by the story's later StoryTitle, offered as "+filepath.Base(v.strs)+" says"
		}
		d.Extras = []story.Link{{Text: name, Target: extra[0], Reply: strs[offer[0]]}}
		add("StoryExtras", true, "the one passage no path reaches the code names, %s", how)
	case len(extra) > 1:
		add("StoryExtras", false, "the code names %d passages no path reaches", len(extra))
	}
	return d, items
}

// extraTitle is the title of the extra story whose passages are from,
// those of them reach doesn't have: st's later StoryTitle, without a
// build stamp, in title case, where the story defines StoryTitle again
// within those passages, in the file's order; "" if not.
func extraTitle(st *story.Story, reach, from map[string]bool) string {
	t := st.Passages["StoryTitle"] // the later definition
	if t == nil || !slices.Contains(st.Twice, "StoryTitle") {
		return ""
	}
	first, last := -1, -1
	for n := range from {
		if p := st.Passages[n]; p != nil && !reach[n] && p.File == t.File {
			if first < 0 || p.Line < first {
				first = p.Line
			}
			last = max(last, p.Line)
		}
	}
	raw, _, _ := strings.Cut(strings.TrimSpace(t.Body), "\n")
	if first < 0 || t.Line < first || t.Line > last || strings.TrimSpace(raw) == "" {
		return ""
	}
	u, _ := story.Unstamped(raw)
	return story.TitleCase(u)
}

// The ids of an extra story's button and the line offering it.
var upsellButton, upsell = regexp.MustCompile(`_upsell_button$`), regexp.MustCompile(`_upsell$`)

// speakers sets d's speakers, from app's code, and its default speaker:
// the method that compares two or more tags each before passing a
// speaker name's id on, of those the most of whose tags the story has,
// ids, but for one it doesn't tag. It is each speaker's name id, by tag.
func speakers(app *appCode, strs map[string]string, ids map[string]int, d *story.Derived, add func(string, bool, string, ...any)) map[string]string {
	var found [][][2]string
	best := 0 // the most tags the story has that a method names
	for _, named := range app.named {
		var sp [][2]string
		fits := 0
		for _, n := range named {
			tag, name := strings.ToLower(n[0]), strs[n[1]]
			if tagRE.MatchString(tag) && name != "" && !strings.Contains(name, "\n") && utf8.RuneCountInString(name) <= 40 &&
				!slices.ContainsFunc(sp, func(s [2]string) bool { return s[0] == tag }) {
				sp = append(sp, [2]string{tag, n[1]})
				if ids[tag] > 0 {
					fits++
				}
			}
		}
		switch {
		case len(sp) < 2 || fits == 0 || fits < best:
		case fits > best:
			found, best = [][][2]string{sp}, fits
		default:
			found = append(found, sp)
		}
	}
	if len(found) > 1 {
		add("StorySpeakers", false, "%d methods of the code name speakers", len(found))
	}
	if len(found) != 1 {
		return nil
	}
	var unused []string // who has no tag in the story, but a busy or waiting line
	for _, sp := range found[0] {
		if ids[sp[0]] == 0 && slices.ContainsFunc([]*regexp.Regexp{story.BusyKey, story.BusyLongKey, story.WaitingKey}, func(re *regexp.Regexp) bool {
			return slices.ContainsFunc(story.Keyed(strs, re), func(id string) bool { return re.FindStringSubmatch(id)[1] == sp[1] })
		}) {
			unused = append(unused, sp[0])
		}
	}
	if len(unused) == 1 { // the one who speaks untagged
		d.DefaultSpeaker = unused[0]
	}
	keys := map[string]string{}
	for _, sp := range found[0] { // those the story tags, and the default
		if ids[sp[0]] > 0 || sp[0] == d.DefaultSpeaker {
			d.Speakers = append(d.Speakers, [2]string{sp[0], strs[sp[1]]})
			keys[sp[0]] = sp[1]
		}
	}
	add("StorySpeakers", true, "%d, the tags the code names each speaker by that the story has", len(d.Speakers))
	if d.DefaultSpeaker != "" {
		add("default speaker", true, "the one speaker the code names who has no tag in the story, but a busy or waiting line")
	}
	return keys
}

// textSpeakers sets d's speakers where the code names none but compares
// two or more of the story's tags, ids, in one method, the most of them,
// st's speakers: each the text of st names (story.SpeakerNames); or, ref
// being the package's story in another language, the strings of st
// written where those of ref are (story.SameNames).
func textSpeakers(app *appCode, st, ref *story.Story, ids map[string]int, d *story.Derived, add func(string, bool, string, ...any)) {
	var found [][]string
	for _, tags := range app.tags {
		var have []string
		for _, t := range tags {
			if t = strings.ToLower(t); ids[t] > 0 && !slices.Contains(have, t) {
				have = append(have, t)
			}
		}
		slices.Sort(have)
		switch {
		case len(have) < 2 || len(found) > 0 && len(have) < len(found[0]):
		case len(found) > 0 && len(have) > len(found[0]):
			found = [][]string{have}
		case !slices.ContainsFunc(found, func(f []string) bool { return slices.Equal(f, have) }):
			found = append(found, have)
		}
	}
	if len(found) != 1 {
		if len(found) > 1 {
			add("StorySpeakers", false, "%d methods of the code compare as many of the story's tags", len(found))
		}
		return
	}
	names := cmp.Or(ref, st).SpeakerNames(found[0])
	how := "the story's text names"
	if ref != nil {
		without := make([]string, len(names)) // a name found after its tag's word: its lines without it
		for i, t := range found[0] {
			if !strings.HasPrefix(strings.ToLower(names[i]), t) {
				without[i] = t
			}
		}
		names, how = st.SameNames(ref, names, without), "written where the names its story in another language has are"
	}
	for i, t := range found[0] {
		if names[i] != "" {
			d.Speakers = append(d.Speakers, [2]string{t, names[i]})
		}
	}
	if len(d.Speakers) > 0 {
		add("StorySpeakers", true, "%d of the %d tags the code compares that the story has, named as %s", len(d.Speakers), len(found[0]), how)
	}
}

// said is StoryBusy's, StoryBusyLong's or StoryWaiting's lines, name, from
// the ids in strs that re matches: the one's text, or, if each id's middle
// is a speaker's name id, keys having them by tag, one for each speaker,
// that of the speaker the story tags most, by ids, for any; or, if the
// code chooses between two of them by a variable the story sets equal to
// the number it compares, one of choices, the line it chooses if equal,
// else the other.
func said(strs map[string]string, re *regexp.Regexp, keys map[string]string, tagged map[string]int, choices []varChoice, name string, add func(string, bool, string, ...any)) []story.Said {
	ids := story.Keyed(strs, re)
	if len(ids) == 1 && strings.TrimSpace(strs[ids[0]]) != "" {
		add(name, true, "its one id in the strings file")
		return []story.Said{{Text: strs[ids[0]]}}
	}
	if len(ids) < 2 {
		return nil
	}
	tagOf := map[string]string{}
	for _, tag := range slices.Sorted(maps.Keys(keys)) { // two tags of one name: the first
		if _, ok := tagOf[keys[tag]]; !ok {
			tagOf[keys[tag]] = tag
		}
	}
	var out []story.Said
	for _, id := range ids {
		tag, ok := tagOf[re.FindStringSubmatch(id)[1]]
		if !ok || strings.TrimSpace(strs[id]) == "" {
			return chosen(strs, ids, choices, name, add)
		}
		out = append(out, story.Said{Speaker: tag, Text: strs[id]})
	}
	most := slices.MaxFunc(out, func(a, b story.Said) int { return cmp.Compare(tagged[a.Speaker], tagged[b.Speaker]) })
	out = append(slices.DeleteFunc(out, func(s story.Said) bool { return s == most }), story.Said{Text: most.Text})
	add(name, true, "%d ids, one for each speaker", len(ids))
	return out
}

// chosen is name's lines, from the one of choices between ids, two with
// text, in strs.
func chosen(strs map[string]string, ids []string, choices []varChoice, name string, add func(string, bool, string, ...any)) []story.Said {
	var found []varChoice
	for _, c := range choices {
		if len(ids) == 2 && slices.Contains(ids, c.equal) && slices.Contains(ids, c.other) && c.equal != c.other &&
			strings.TrimSpace(strs[c.equal]) != "" && strings.TrimSpace(strs[c.other]) != "" {
			found = append(found, c)
		}
	}
	switch len(found) {
	case 1:
		c := found[0]
		add(name, true, "2 ids, chosen by a variable the story sets, as the code compares it")
		return []story.Said{{If: c.name + " is " + c.value, Text: strs[c.equal]}, {Text: strs[c.other]}}
	case 0:
		add(name, false, "%d ids match, not each a speaker's, nor chosen by a variable the story sets", len(ids))
	default:
		add(name, false, "%d ids match, and the code chooses between them %d ways", len(ids), len(found))
	}
	return nil
}

// checkpoints sets d's checkpoints, from the one method of the code that
// loads rewind labels' ids and either passes each with a passage's name,
// or fills one array of passages, labelled by its place, from the second;
// a label id loaded alone is Start's. Or from the one rewind dialog's
// labels, in order, each with the passage the one method resetting to
// as many passed, in order, Start for none first: paired by order alone.
func checkpoints(app *appCode, strs map[string]string, st *story.Story, d *story.Derived, add func(string, bool, string, ...any)) {
	var found [][]story.Link
	for _, rw := range app.rewinds {
		var cps []story.Link
		start := ""
		ok := len(rw.pairs) > 0
		for _, p := range rw.pairs {
			ok = ok && strs[p[0]] != "" && st.Passages[p[1]] != nil
			cps = append(cps, story.Link{Text: strs[p[0]], Target: p[1]})
		}
		if alone := slices.DeleteFunc(slices.Clone(rw.keys), func(k string) bool {
			return strs[k] == "" || slices.ContainsFunc(rw.pairs, func(p [2]string) bool { return p[0] == k })
		}); len(alone) == 1 {
			start = alone[0]
		}
		if len(rw.pairs) == 0 {
			var arrs [][]string
			for _, a := range rw.arrays {
				if !slices.ContainsFunc(a, func(p string) bool { return st.Passages[p] == nil }) {
					arrs = append(arrs, a)
				}
			}
			ok, start = len(arrs) == 1, rewindPrefix+"1"
			for i := 0; ok && i < len(arrs[0]); i++ {
				key := fmt.Sprintf("%s%d", rewindPrefix, i+2)
				ok = strs[key] != ""
				cps = append(cps, story.Link{Text: strs[key], Target: arrs[0][i]})
			}
		}
		if ok {
			if strs[start] != "" {
				cps = slices.Insert(cps, 0, story.Link{Text: strs[start], Target: st.Start})
			}
			found = append(found, cps)
		}
	}
	var labels, targets [][]string // the rewind dialogs, and the resets to as many passages as the one's labels
	for _, l := range app.dialogs {
		if !slices.ContainsFunc(labels, func(x []string) bool { return slices.Equal(x, l) }) {
			labels = append(labels, l)
		}
	}
	blank := len(labels) == 1 && slices.ContainsFunc(labels[0], func(id string) bool { return strings.TrimSpace(strs[id]) == "" })
	for _, r := range app.resets {
		if len(labels) == 1 && !blank && len(r) == len(labels[0]) && !slices.ContainsFunc(targets, func(x []string) bool { return slices.Equal(x, r) }) &&
			!slices.ContainsFunc(r, func(p string) bool { return st.Passages[cmp.Or(p, st.Start)] == nil }) {
			targets = append(targets, r)
		}
	}
	var paired []story.Link // the one dialog's labels, with the passages reset to
	if len(targets) == 1 {
		for i, id := range labels[0] {
			paired = append(paired, story.Link{Text: strs[id], Target: cmp.Or(targets[0][i], st.Start)})
		}
		if !slices.ContainsFunc(found, func(x []story.Link) bool { return slices.Equal(x, paired) }) {
			found = append(found, paired)
		}
	}
	switch {
	case len(found) == 1 && slices.Equal(found[0], paired):
		d.Checkpoints = found[0]
		add("StoryCheckpoints", true, "%d, from the code's rewind dialog, labelled by the strings file, by order with the passages it resets to", len(found[0]))
	case len(found) == 1:
		d.Checkpoints = found[0]
		add("StoryCheckpoints", true, "%d, from the code, labelled by the strings file", len(found[0]))
	case len(found) > 1:
		add("StoryCheckpoints", false, "%d methods of the code list checkpoints", len(found))
	case len(labels) > 1:
		add("StoryCheckpoints", false, "the code has %d rewind dialogs", len(labels))
	case blank:
		add("StoryCheckpoints", false, "the rewind dialog's labels are not each in the strings file")
	case len(labels) == 1:
		add("StoryCheckpoints", false, "the rewind dialog's %d labels go with %d methods resetting to as many passages, not one", len(labels[0]), len(targets))
	case len(app.rewinds) > 0:
		add("StoryCheckpoints", false, "the code's rewind labels go with no list of passages")
	}
}

// settingKey is a StorySettings line's setting, as Parse reads it.
func settingKey(line string) string {
	k, _, _ := strings.Cut(line, ":")
	return strings.ToLower(strings.Join(strings.Fields(k), " "))
}

// mergeSettings is an add-on's StorySettings, body, with each of the
// derived lines whose setting it hasn't, as a passage.
func mergeSettings(body string, derived []string) string {
	var have []string
	for line := range strings.SplitSeq(body, "\n") {
		have = append(have, settingKey(line))
	}
	for _, l := range derived {
		if !slices.Contains(have, settingKey(l)) {
			body += "\n" + l
		}
	}
	return ":: StorySettings\n" + body + "\n"
}

// deriveNotes is the note check prints of what derive made, items, as
// layer, and a line for each item, for check -v, with how it compares
// with the add-on, add, whose passages are played over them, in st, the
// story as played.
func deriveNotes(items []item, layer string, add []byte, st *story.Story) (string, []string) {
	var made, settings, replaced, detail []string
	for _, it := range items {
		if !it.made {
			detail = append(detail, fmt.Sprintf("derived %s: not made, as %s", it.name, it.how))
			continue
		}
		if strings.HasPrefix(it.name, "Story") {
			made = append(made, it.name)
		} else {
			settings = append(settings, it.name)
		}
		kind := it.name // a passage, or a setting's line
		if !strings.HasPrefix(kind, "Story") {
			kind = "StorySettings"
		}
		mine, _ := passageOrSetting([]byte(layer), it.name)
		theirs, ok := passageOrSetting(add, it.name)
		switch {
		case !ok:
			detail = append(detail, fmt.Sprintf("derived %s: %s; the add-on has none", it.name, it.how))
			continue
		case kind == "StoryEndings" && st.SameEndings(mine, theirs), kind != "StoryEndings" && story.SamePassage(kind, mine, theirs):
			detail = append(detail, fmt.Sprintf("derived %s: %s; the add-on's, played, is the same", it.name, it.how))
		default:
			detail = append(detail, fmt.Sprintf("derived %s: %s; the add-on's, played, differs", it.name, it.how))
		}
		replaced = append(replaced, it.name)
	}
	if len(settings) > 0 {
		made = append(made, "StorySettings ("+strings.Join(settings, ", ")+")")
	}
	if len(made) == 0 {
		return "", detail
	}
	note := "derived from its package: " + strings.Join(made, ", ")
	if len(replaced) > 0 {
		note += "; the add-on's " + strings.Join(replaced, ", ") + " played instead"
	}
	return note + " (storyengine check -v says how)", detail
}

// passageOrSetting is special passage name's body in Twee b, or, for a
// setting, its StorySettings line; false if b has none.
func passageOrSetting(b []byte, name string) (string, bool) {
	if p := story.AddOnPassage(b, name); p != nil {
		return p.Body, true
	}
	if p := story.AddOnPassage(b, "StorySettings"); p != nil && !strings.HasPrefix(name, "Story") {
		l := settingLine(p.Body, name)
		return l, l != ""
	}
	return "", false
}

// settingLine is the line of StorySettings body setting key, "" if none.
func settingLine(body, key string) string {
	key = settingKey(key)
	for line := range strings.SplitSeq(body, "\n") {
		if settingKey(line) == key && strings.Contains(line, ":") {
			return strings.TrimSpace(line)
		}
	}
	return ""
}
