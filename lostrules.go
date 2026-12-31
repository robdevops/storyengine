package main

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"

	"github.com/robdevops/storyengine/story"
)

// The compiled code of an iPhone app from the App Store is encrypted, so
// the rules an Android app's code gives (appcode.go) can't be read from
// it. For the apps of lostRules they are kept here instead, each name by
// its print alone, and matched with the names the package's story and
// strings file use. The web player has the same list (LOST).

// lostRule is the rules of one app's code: that a choice is only of
// links joined by "|"; the two strings a line of the header is chosen
// from; and the checkpoints. Every text is a namePrint's.
type lostRule struct {
	App         string      `json:"app"`         // the app's id
	Name        string      `json:"name"`        // the story variable the header's lines are chosen by
	Value       string      `json:"value"`       // and what it is compared with
	Busy        [2]string   `json:"busy"`        // the busy line's ids: if it is so, and if not
	Waiting     [2]string   `json:"waiting"`     // the reminder's
	Checkpoints [][2]string `json:"checkpoints"` // each label's id with its passage, "" for the start
}

var lostRules = []lostRule{{
	App:     "cf62aa4c4783956f",
	Name:    "210741c1f91cadf4",
	Value:   "b5bea41b6c623f7c",
	Busy:    [2]string{"95b8cd6ff090526b", "4f5db6245819c325"},
	Waiting: [2]string{"b2f3ca04e1f02098", "ec02a52a72db518f"},
	Checkpoints: [][2]string{
		{"d51b14bf2b306c59", ""},
		{"63f8c197ac3ceb59", "d443849c2eae5811"},
		{"f773c687c735b8a3", "3f07717a8cb7effe"},
		{"b7067b07bf8d4125", "17223c3366de3cf8"},
	},
}}

// namePrint stands for a name: the first 16 hex digits of its SHA-256.
func namePrint(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}

// setWordRE is a <<set>> of a story variable to one word.
var setWordRE = regexp.MustCompile(`<<\s*set\s+(\$[A-Za-z_]\w*)\s*(?:=|to\s)\s*["']?(\w+)["']?\s*>>`)

// unread is whether none of c's rules of the story was found.
func (c *appCode) unread() bool {
	return !c.joined && len(c.choices)+len(c.rewinds)+len(c.named) == 0
}

// withLost is app, the code of the iPhone app id, or, if nothing was
// found in it and lostRules has the app, a copy with its rules; only if
// every name of them is one of st's or of strs'.
func withLost(app *appCode, id string, st *story.Story, strs map[string]string) *appCode {
	if !app.unread() {
		return app
	}
	for _, r := range lostRules {
		if r.App != namePrint(strings.ToLower(id)) {
			continue
		}
		names := map[string]string{}
		for n := range st.Passages {
			names[namePrint(n)] = n
		}
		for n := range strs {
			names[namePrint(n)] = n
		}
		for _, p := range st.Passages {
			for _, m := range setWordRE.FindAllStringSubmatch(p.Body, -1) {
				if namePrint(m[1]) == r.Name && namePrint(m[2]) == r.Value {
					names[r.Name], names[r.Value] = m[1], m[2]
				}
			}
		}
		all := true
		name := func(print string) string {
			all = all && names[print] != ""
			return names[print]
		}
		out := *app
		out.joined = true
		for _, ids := range [][2]string{r.Busy, r.Waiting} {
			out.choices = append(out.choices, varChoice{name(r.Name), name(r.Value), name(ids[0]), name(ids[1])})
		}
		var rw rewindCode
		for _, c := range r.Checkpoints {
			label := name(c[0])
			rw.keys = append(rw.keys, label)
			if c[1] != "" {
				rw.pairs = append(rw.pairs, [2]string{label, name(c[1])})
			}
		}
		out.rewinds = []rewindCode{rw}
		if all {
			return &out
		}
	}
	return app
}
