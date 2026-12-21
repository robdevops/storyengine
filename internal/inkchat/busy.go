package inkchat

import (
	"sort"
	"strings"
	"unicode"
)

// Where the busy text came from, for Derived.
const (
	busyNone      = "none"      // no status words
	busyNoTable   = "no table"  // status words, but no strings table
	busyNoGroup   = "no group"  // no key group covers every status word
	busyAmbiguous = "ambiguous" // several key groups do
	busyLeadIn    = "lead-in"   // the group's lead-in and the lower-cased value
	busyValue     = "value"     // the value as it is
)

// busyTexts applies the lead-in rule of plan2 §3.4 to a strings table:
// find the key group with prefix P such that P + lower(S) exists for every
// status word S. If exactly one other key of the group has a value ending
// in whitespace or ":" (the lead-in), a status's text is the lead-in and
// the lower-cased value; otherwise it is the value. Texts holding a
// newline are dropped (""), and counted in dropped.
func busyTexts(strs map[string]string, status []string) (texts []string, source string, dropped int) {
	texts = make([]string, len(status))
	switch {
	case len(status) == 0:
		return texts, busyNone, 0
	case len(strs) == 0:
		return texts, busyNoTable, 0
	}
	first := strings.ToLower(status[0])
	var prefixes []string
	for k := range strs {
		p, ok := strings.CutSuffix(k, first)
		if !ok {
			continue
		}
		all := true
		for _, s := range status[1:] {
			if _, ok := strs[p+strings.ToLower(s)]; !ok {
				all = false
				break
			}
		}
		if all {
			prefixes = append(prefixes, p)
		}
	}
	switch len(prefixes) {
	case 0:
		return texts, busyNoGroup, 0
	case 1:
	default:
		return texts, busyAmbiguous, 0
	}
	p := prefixes[0]
	own := map[string]bool{}
	for _, s := range status {
		own[p+strings.ToLower(s)] = true
	}
	var leads []string
	for k, v := range strs {
		if !strings.HasPrefix(k, p) || own[k] || v == "" {
			continue
		}
		last := []rune(v)[len([]rune(v))-1]
		if unicode.IsSpace(last) || last == ':' {
			leads = append(leads, v)
		}
	}
	sort.Strings(leads)
	source = busyValue
	if len(leads) == 1 {
		source = busyLeadIn
	}
	for i, s := range status {
		v := strs[p+strings.ToLower(s)]
		if source == busyLeadIn {
			v = leads[0] + strings.ToLower(v)
		}
		if strings.ContainsAny(v, "\r\n") {
			dropped++
			continue
		}
		texts[i] = strings.TrimSpace(v)
	}
	return texts, source, dropped
}
