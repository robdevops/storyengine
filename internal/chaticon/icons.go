// Package chaticon reads the pictures a chat game made with Unity and
// NGUI lets the player pick for themself before each chapter: which
// icons each chapter offers, from the game's code (Scan), and each
// one's picture, cut from the game's NGUI atlas (internal/ngui). It is
// read from the owner's copy when the game is played; nothing of it is
// kept in the repo.
package chaticon

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/ngui"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// Icon is one of the offered pictures: ID is its enum value in the
// game's code, which a chapter's code tests, and PNG its picture.
type Icon struct {
	ID            int32
	PNG           []byte
	Width, Height int
}

// Set is a game's icons, by chapter.
type Set struct {
	chapters [][]Icon
	// Missing is how many icons of the lists have no picture: no sprite
	// name, or one no atlas has. They are left out of their chapter.
	Missing int
}

// Chapters is how many chapters have a list of icons.
func (s *Set) Chapters() int { return len(s.chapters) }

// Chapter is the icons chapter n, from 1, offers, in the game's order;
// nil if there is no such chapter.
func (s *Set) Chapter(n int) []Icon {
	if n < 1 || n > len(s.chapters) {
		return nil
	}
	return s.chapters[n-1]
}

// Icon is the icon with id, from any chapter; false if none has it.
func (s *Set) Icon(id int32) (Icon, bool) {
	for _, c := range s.chapters {
		for _, ic := range c {
			if ic.ID == id {
				return ic, true
			}
		}
	}
	return Icon{}, false
}

// Read reads the icons of the game in build b, whose code is d: the
// lists from the code (Scan) and the pictures from the build's atlases,
// each icon's from the first atlas with a sprite of its name. Each
// icon's picture is encoded once, though more chapters offer it.
func Read(b *unity.Build, d *clr.Domain) (*Set, error) {
	l, err := Scan(d)
	if err != nil {
		return nil, err
	}
	atlases, err := ngui.Atlases(b, layout.CLR(d))
	if err != nil {
		return nil, err
	}
	if len(atlases) == 0 {
		return nil, errors.New("chaticon: no atlas in the build")
	}
	return pictures(l, atlases)
}

// pictures is the set of the icons of lists l, cut from atlases.
func pictures(l *Lists, atlases []*ngui.Atlas) (*Set, error) {
	s := &Set{}
	done := map[int32]*Icon{}
	for _, ids := range l.Chapters {
		var c []Icon
		for _, id := range ids {
			if ic, ok := done[id]; ok {
				if ic != nil {
					c = append(c, *ic)
				} else {
					s.Missing++
				}
				continue
			}
			ic, err := picture(id, l.Names[id], atlases)
			if err != nil {
				return nil, err
			}
			done[id] = ic
			if ic == nil {
				s.Missing++
				continue
			}
			c = append(c, *ic)
		}
		s.chapters = append(s.chapters, c)
	}
	return s, nil
}

// picture is icon id's, whose sprite is called name; nil if no atlas
// has it.
func picture(id int32, name string, atlases []*ngui.Atlas) (*Icon, error) {
	if name == "" {
		return nil, nil
	}
	for _, a := range atlases {
		sp, ok := a.Sprite(name)
		if !ok {
			continue
		}
		m, err := a.Picture(sp)
		if err != nil {
			return nil, fmt.Errorf("chaticon: icon %d: %w", id, err)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, m); err != nil {
			return nil, err
		}
		return &Icon{ID: id, PNG: buf.Bytes(), Width: m.Rect.Dx(), Height: m.Rect.Dy()}, nil
	}
	return nil, nil
}
