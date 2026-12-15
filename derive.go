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
	if t, ok := story.Unstamped(st.Title); ok {
		d.Title = t
		add("StoryTitle", true, "the story's own, without its build stamp")
	}
	if app.joined {
		d.Joined, st.Joined = true, true
		add("choices", true, "the code's regular expression of links joined by |")
	}
	ids := st.SpeakerIDs()
	names := speakers(app, strs, ids, &d, add)
	d.Busy = said(strs, story.BusyKey, names, ids, "StoryBusy", add)
	d.BusyLong = said(strs, story.BusyLongKey, names, ids, "StoryBusyLong", add)
	d.Waiting = said(strs, story.WaitingKey, names, ids, "StoryWaiting", add)
	checkpoints(app, strs, st, &d, add)
	if d.Endings = st.MarkedEndings(); len(d.Endings) > 0 {
		add("StoryEndings", true, "%d, each the passage before an end marker's", len(d.Endings))
	}
	reach := st.Reachable()
	var extra []string // the passages no path reaches the code names, but from another of them
	for _, c := range app.consts {
		if st.Passages[c] != nil && !reach[c] && !strings.HasPrefix(c, "Story") {
			extra = append(extra, c)
		}
	}
	from := map[string]map[string]bool{}
	for _, c := range extra {
		s := *st
		s.Start = c
		from[c] = s.Reachable()
	}
	extra = slices.DeleteFunc(extra, func(x string) bool { // one another reaches, but not it them
		return slices.ContainsFunc(extra, func(c string) bool { return c != x && from[c][x] && !from[x][c] })
	})
	title, offer := story.Keyed(strs, upsellButton), story.Keyed(strs, upsell)
	switch {
	case len(extra) == 1 && len(title) == 1 && len(offer) == 1 && strs[title[0]] != "":
		d.Extras = []story.Link{{Text: strs[title[0]], Target: extra[0], Reply: strs[offer[0]]}}
		add("StoryExtras", true, "the one passage no path reaches the code names, offered as %s says", filepath.Base(v.strs))
	case len(extra) > 1:
		add("StoryExtras", false, "the code names %d passages no path reaches", len(extra))
	}
	return d, items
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

// said is StoryBusy's, StoryBusyLong's or StoryWaiting's lines, name, from
// the ids in strs that re matches: the one's text, or, if each id's middle
// is a speaker's name id, keys having them by tag, one for each speaker,
// that of the speaker the story tags most, by ids, for any.
func said(strs map[string]string, re *regexp.Regexp, keys map[string]string, tagged map[string]int, name string, add func(string, bool, string, ...any)) []story.Said {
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
			add(name, false, "%d ids match, not each a speaker's", len(ids))
			return nil
		}
		out = append(out, story.Said{Speaker: tag, Text: strs[id]})
	}
	most := slices.MaxFunc(out, func(a, b story.Said) int { return cmp.Compare(tagged[a.Speaker], tagged[b.Speaker]) })
	out = append(slices.DeleteFunc(out, func(s story.Said) bool { return s == most }), story.Said{Text: most.Text})
	add(name, true, "%d ids, one for each speaker", len(ids))
	return out
}

// checkpoints sets d's checkpoints, from the one method of the code that
// loads rewind labels' ids and either passes each with a passage's name,
// or fills one array of passages, labelled by its place, from the second.
// A label id loaded alone is Start's.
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
	switch {
	case len(found) == 1:
		d.Checkpoints = found[0]
		add("StoryCheckpoints", true, "%d, from the code, labelled by the strings file", len(found[0]))
	case len(found) > 1:
		add("StoryCheckpoints", false, "%d methods of the code list checkpoints", len(found))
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
// with the add-on, add, whose passages are played over them.
func deriveNotes(items []item, layer string, add []byte) (string, []string) {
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
		case story.SamePassage(kind, mine, theirs):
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
