package main

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"slices"
	"strings"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/resample"
	"github.com/robdevops/storyengine/story"
)

// /story profile as a swap post (swap.go): the faces of all the contacts
// in one picture, a button for each under it, and at a press that
// contact's own picture and profile.

// contactPress starts the data of a contact's button (pressData).
const contactPress = "contact"

// contactsHome is the label of the button back to all the contacts.
const contactsHome = "Contacts"

func contactData(id string, x story.Contact) string {
	return pressData(contactPress, id, cmp.Or(x.Ref, x.Name))
}

// contactsView is what swap post tag, in c's chat, of people, the
// contacts of story id, st, shows for a button's data and n: that
// contact, their profile's page n, or else them all. A contact without a
// picture has the one of them all. It has no picture if nobody has one,
// and no buttons if they don't fit.
func (s *server) contactsView(c *addon.Context, id string, st *story.Story, people []story.Contact, data string, tag, n int) addon.Op {
	most, maxRows := buttonLimits(c, cmp.Or(c.Network, s.srv.Network()))
	bs := make([]addon.Button, len(people))
	for i, x := range people {
		bs[i] = addon.Button{Label: fitLabel(x.Name), Data: contactData(id, x)}
	}
	var rows [][]addon.Button
	if len(bs)+3 <= most { // turnRow's three
		rows = buttonRows(bs, maxRows-1)
	}
	op := addon.Op{Text: bold(contactsHome)}
	i := slices.IndexFunc(people, func(x story.Contact) bool { return contactData(id, x) == data })
	var img addon.Image
	if i >= 0 {
		pages := captionPages(profileText(people[i]))
		n = min(n, len(pages)-1)
		op.Text = pages[n]
		rows = append(swapRows(rows, tag, data, n), turnRow(addon.Button{Label: contactsHome, Data: homeData(contactPress, id)}, data, tag, n, len(pages)))
		img, _ = s.pictureNow(id, st, people[i].Picture)
		img.Sticker, img.Pack = false, nil // no picture can take a sticker's place
	} else {
		rows = swapRows(rows, tag, "", 0)
	}
	if img.Data == "" {
		img = s.facesImage(id, st, people)
	}
	op.Buttons, op.Images = rows, withData(img)
	return op
}

// openContacts posts a new swap post of people in c's chat, at the
// contact of data, or at them all; false if the chat takes none, or there
// is no picture for it or no room for its buttons.
func (s *server) openContacts(c *addon.Context, id string, st *story.Story, people []story.Contact, data string) bool {
	if len(people) == 0 || !s.swaps(c.Buttons, c.EditImages) {
		return false
	}
	s.mu.Lock()
	ch := s.chats[c.Chat]
	if ch == nil {
		s.mu.Unlock()
		return false
	}
	tag := ch.newSwapLocked()
	s.mu.Unlock()
	op := s.contactsView(c, id, st, people, data, tag, 0)
	if len(op.Images) == 0 || len(op.Buttons) < 2 && data != "" || len(op.Buttons) == 0 {
		return false
	}
	op.Op, op.Chat, op.OnPress = "post", c.Chat, pressTool
	s.mu.Lock()
	post := s.queue(op)
	ch.keepSwapLocked(swapPost{Tag: tag, Post: post, swapShown: swapShown{What: data}})
	s.mu.Unlock()
	s.save()
	return post != ""
}

// contactPressed is a press of the button data of a post of contacts, if
// the story on is theirs and the contact is met. A post too old to be
// known is posted anew. It changes nothing in the play.
func (s *server) contactPressed(c *addon.Context, data string) addon.Result {
	data, tag, n, ok := swapOf(data)
	s.mu.Lock()
	ch := s.chats[c.Chat]
	if !ok || ch == nil || ch.Play == nil {
		s.mu.Unlock()
		return addon.Text(outOfDate)
	}
	id, st := ch.Play.Story, s.stories[ch.Play.Story]
	s.mu.Unlock()
	var k story.Keeper
	if !doneIn(placeWait, func() { k = keeperOf(st) }) {
		return addon.Text(stillLoading)
	}
	if k == nil {
		return addon.Text(outOfDate)
	}
	s.mu.Lock()
	ch = s.chats[c.Chat]
	var people []story.Contact
	if ch != nil && ch.Play != nil && ch.Play.Story == id && ch.Play.State != nil {
		people = k.Contacts(ch.Play.State, ch.Play.linesLeft())
	}
	watch := s.watchLocked(c.Chat)
	home := data == homeData(contactPress, id)
	if len(people) == 0 || !home && !slices.ContainsFunc(people, func(x story.Contact) bool { return contactData(id, x) == data }) {
		s.mu.Unlock()
		return addon.Text(outOfDate)
	}
	if home {
		data = ""
	}
	if x := ch.swapLocked(tag); x != nil && s.swaps(c.Buttons, c.EditImages) {
		s.swapTo(c.Chat, x, data, n, func() addon.Op { return s.contactsView(c, id, st, people, data, tag, n) })
		return s.renew(watch, addon.Result{})
	}
	s.mu.Unlock()
	if !s.openContacts(c, id, st, people, data) {
		return addon.Text(outOfDate)
	}
	return s.renew(watch, addon.Result{})
}

// captionPages is text in pages that each fit a picture's caption, cut
// between lines; a line too long for one is cut too.
func captionPages(text string) []string {
	var pages []string
	page, size := "", 0
	for _, l := range strings.Split(text, "\n") {
		for r := []rune(l); ; {
			at := min(len(r), maxViewText/2)
			part := string(r[:at])
			if n := captionLen(part) + 1; size+n > maxViewText {
				pages, page, size = append(pages, strings.TrimSpace(page)), "", 0
			}
			page, size = page+part+"\n", size+captionLen(part)+1
			if r = r[at:]; len(r) == 0 {
				break
			}
		}
	}
	return append(pages, strings.TrimSpace(page))
}

// The sizes, in pixels, of facesSheet's squares and the gaps round them,
// and the colour behind.
const (
	faceSide = 240
	faceGap  = 12
)

var faceGround = color.RGBA{0xf2, 0xf2, 0xf2, 0xff}

// facesImage is facesSheet of the pictures of people, contacts of story
// id, st, which are in their buttons' order; it has no data if they have
// no pictures. It is kept as a map is.
func (s *server) facesImage(id string, st *story.Story, people []story.Contact) addon.Image {
	key := id + "\x00" + contactPress
	for _, x := range people {
		key += "\x00" + x.Picture
	}
	s.mu.Lock()
	img, ok := s.mapImages.get(key)
	s.mu.Unlock()
	if ok {
		return img
	}
	var faces []image.Image
	for _, x := range people {
		img, _ := s.pictureNow(id, st, x.Picture)
		b, _ := base64.StdEncoding.DecodeString(img.Data)
		if m, _, err := image.Decode(bytes.NewReader(b)); err == nil {
			faces = append(faces, m)
		}
	}
	if len(faces) > 0 {
		var b bytes.Buffer
		if jpeg.Encode(&b, facesSheet(faces), &jpeg.Options{Quality: 85}) == nil && b.Len() <= maxPicture {
			img = addon.Image{Data: base64.StdEncoding.EncodeToString(b.Bytes()), MimeType: "image/jpeg", Name: "contacts.jpg"}
		}
	}
	s.mu.Lock()
	s.mapImages.put(key, img)
	s.mu.Unlock()
	return img
}

// facesSheet is the middle square of each of faces, in rows.
func facesSheet(faces []image.Image) *image.RGBA {
	const step = faceSide + faceGap
	cols := int(math.Ceil(math.Sqrt(float64(len(faces)))))
	rows := (len(faces) + cols - 1) / cols
	out := image.NewRGBA(image.Rect(0, 0, cols*step+faceGap, rows*step+faceGap))
	draw.Draw(out, out.Rect, image.NewUniform(faceGround), image.Point{}, draw.Src)
	for i, m := range faces {
		src := resample.RGBA(m)
		b := src.Rect
		side := min(b.Dx(), b.Dy())
		at := b.Min.Add(image.Pt((b.Dx()-side)/2, (b.Dy()-side)/2))
		resample.Draw(out, src, image.Rectangle{Min: at, Max: at.Add(image.Pt(side, side))},
			float64(faceGap+i%cols*step), float64(faceGap+i/cols*step), faceSide, faceSide, out.Rect)
	}
	return out
}
