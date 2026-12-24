package story

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Voices is how a story's app shows who says each line: a picture beside
// it, by the line's speaker. A chat shows it in its own way: a speaker's
// line after a mark of theirs, in italics, their picture posted the first
// time they speak, and their lines heard as on a call (docs/FORMAT.md,
// "Speakers' pictures").
type Voices struct {
	// Default is the speaker a line with none is shown as: such a line
	// is shown plain.
	Default string
	// Service is the speaker the app's notifications are titled with,
	// the story's own service: never on a call; "" for none.
	Service string
	// Call is the picture posted as a call starts: the default speaker's
	// own, shown beside their lines in their style; "" for none.
	Call string
	// Speakers is how each speaker a <<d>> names is shown, by id.
	Speakers map[string]Voice
	// Open reads a picture's file.
	Open func(name string) ([]byte, error)
}

// Voice is how one speaker's lines are shown.
type Voice struct {
	// Mark comes before each of their lines: their name or initials in
	// bold, "**AB:**", or a built-in mark for their picture, like an
	// emoji.
	Mark string
	// Picture is their picture's file, posted the first time they speak
	// outside a call, with Caption; "" for none.
	Picture, Caption string
}

// Faces is the pictures an app's list shows beside its lines, as its code
// maps its styles to them: what Voices are made from.
type Faces struct {
	// Pictures is each style's picture's file, by the style's id; "" for
	// a style shown with none, as a line of the system's.
	Pictures map[string]string
	// Default is the style a line with none is shown in; Service the one
	// the app's notifications are titled with, "" if none is.
	Default, Service string
	// Open reads a picture's file.
	Open func(name string) ([]byte, error)
}

// unpictured reports whether style id is one Faces shows with no
// picture, as the system's lines.
func (f *Faces) unpictured(id string) bool {
	file, ok := f.Pictures[id]
	return ok && file == ""
}

// Initials are a picture's initials, upper-cased: its file's name, of two
// or three letters, after any "_talking" or "_typing"; "" if it has
// none such.
func Initials(file string) string {
	name := strings.TrimSuffix(path.Base(file), path.Ext(file))
	for _, suf := range []string{"_talking", "_typing"} {
		name = strings.TrimSuffix(name, suf)
	}
	if n := utf8.RuneCountInString(name); n < 2 || n > 3 {
		return ""
	}
	for _, r := range name {
		if !unicode.IsLetter(r) {
			return ""
		}
	}
	return strings.ToUpper(name)
}

// voiceMark is the mark before a speaker's line: name in bold, "**name:**",
// or, if it has no letter or digit, like an emoji, name as it is.
func voiceMark(name string) string {
	if !strings.ContainsFunc(name, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return name
	}
	return "**" + encode([]seg{{text: name}}, "") + ":**"
}

// capitalised is id with its first letter upper-cased.
func capitalised(id string) string {
	r, n := utf8.DecodeRuneInString(id)
	return string(unicode.ToUpper(r)) + id[n:]
}

// voices is the Voices c's story is shown with, from its app's faces: its
// default speaker named by the strings file, else by their id; another
// by the initials of their picture, else its built-in mark
// (pictureMarks), else their id. An app that names no service has the one
// speaker marked as one (serviceMark).
func (c *conv) voices() *Voices {
	f := c.faces
	v := &Voices{Default: strings.ToLower(f.Default), Service: strings.ToLower(f.Service), Call: f.Pictures[f.Default],
		Speakers: map[string]Voice{}, Open: f.Open}
	var robots []string
	for _, id := range c.speakers {
		if id == "" || id == "system" || f.unpictured(id) {
			continue
		}
		name := ""
		if id == f.Default {
			name = strings.TrimSpace(c.strMap[id])
		}
		pic := ""
		if id != f.Default {
			pic = f.Pictures[id]
		}
		ini := Initials(pic)
		switch {
		case name == "" && ini == "":
			if name = pictureMark(pic, f.Open); name == "" {
				name = capitalised(id)
			}
		case name == "":
			name = ini
		}
		vc := Voice{Mark: voiceMark(name), Picture: pic}
		if pic != "" {
			vc.Caption = name
		}
		v.Speakers[strings.ToLower(id)] = vc
		if vc.Mark == serviceMark {
			robots = append(robots, strings.ToLower(id))
		}
	}
	if v.Service == "" && len(robots) == 1 {
		v.Service = robots[0]
	}
	return v
}

// voiced is line l as Twee for speaker id, where the story has Voices:
// none plain; one shown with no picture, as the system's, in square
// brackets and italics; any other in a <<d>> naming them, for the chat
// to mark and put in italics, the line's own italics left out.
func (c *conv) voiced(id string, l []seg) string {
	switch {
	case id == "":
		return encode(l, "_")
	case id == "system" || c.faces.unpictured(id):
		var flat strings.Builder
		for _, sg := range l {
			if sg.v != "" {
				flat.WriteString("x")
			}
			flat.WriteString(sg.text)
		}
		t := encode(l, "")
		if Bracketed(strings.TrimSpace(italic.ReplaceAllString(flat.String(), ""))) {
			return t // the chat puts it in italics
		}
		return verbatimMarks[:1] + "_[" + verbatimMarks[1:] + t + verbatimMarks[:1] + "]_" + verbatimMarks[1:]
	}
	return "<<d " + id + ">>" + encode(l, "")
}
