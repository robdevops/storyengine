package main

import (
	"errors"
	"fmt"

	"github.com/robdevops/storyengine/internal/chatcode"
	"github.com/robdevops/storyengine/internal/chaticon"
	"github.com/robdevops/storyengine/internal/chatstory"
	"github.com/robdevops/storyengine/internal/chatvm"
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/ngui"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/story"
)

// A Unity build made with Mono can also hold a chat game whose story is
// the game's own C# code rather than data: chapters that type the
// player's replies and wait on the player's answer, recognised by the
// shape of that code (internal/chatcode), in the assembly of the game's
// own scripts in its data folder's Managed/, wherever the build's
// platform puts that folder (unity.go). Such a game is played by its
// own code (internal/chatvm), as a story of an Engine
// (internal/chatstory): its chapters, the partner's lines, the player's
// replies as drafts edited in place, and the notes it shows, the text
// of the notes its scenes hold read from them (internal/ngui).

// unityScripts is the name Unity gives the assembly of a game's own
// scripts, Managed/Assembly-CSharp.dll.
const unityScripts = "Assembly-CSharp"

// errUnityChat is the error a recognised chat game is read with when
// its code lacks a part its engine needs.
var errUnityChat = errors.New("a chat game whose story is its code, which storyengine can't play")

// chatConf is a chat game's EngineConf, which a cache keeps: its engine
// is built again from the package (lazyChat).
var chatConf = []byte(`{"chat":1}`)

// readUnityChat is the story of chat game c, whose serialized files
// are b: its engine, its first chapter's mark, and counts of what is
// left out.
func readUnityChat(v variant, c *unityChat, b *unity.Build) (*story.Story, error) {
	c.Build = b
	e, notes, err := chatEngine(c)
	if err != nil {
		return nil, err
	}
	st := &story.Story{
		Title: v.title, Start: story.EngineStart, Engine: e, EngineConf: chatConf,
		Passages: map[string]*story.Passage{}, Drafts: true, Kept: []string{chatstory.Kept},
		Checkpoints: []story.Link{{Target: story.EngineStart, Text: e.FirstLabel()}},
		Picture:     chatPicture(e),
		Plain:       e.Partner(),
	}
	if st.Plain == "" {
		st.Notes = append(st.Notes, "left out: the partner's name, which the game's code doesn't say")
	}
	st.Notes = append(st.Notes, fmt.Sprintf("chapters: %d, of %d chapter classes in its code", e.Chapters(), e.Classes()))
	st.Notes = append(st.Notes, notes...)
	if e.Titled() {
		st.Derived = append(st.Derived, "derived chapter titles: a year each, as the game's code gives them")
	}
	return st, nil
}

// chatEngine is the engine of chat game c, with the notes on what of
// its scenes' text it leaves out.
func chatEngine(c *unityChat) (*chatstory.Engine, []string, error) {
	g, err := chatvm.Find(c.Asm, c.Game)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errUnityChat, err)
	}
	o := chatstory.Options{Code: c.Code}
	var notes []string
	r := ngui.New(c.Build, c.Domain)
	if g.Remember != nil {
		text, err := sceneLabel(r, c.Domain, g.Remember)
		if err == nil {
			o.Remember = text
		} else {
			notes = append(notes, "left out: the note that a choice is remembered, whose text can't be read")
		}
	}
	if g.End != nil {
		f, err := ngui.OwnWidget(c.Domain, g.End)
		var lines []string
		if err == nil {
			lines, err = r.PrefabTexts(f)
		}
		if err == nil {
			o.Overlay = lines
		} else {
			notes = append(notes, "left out: the message an ending shows, which can't be read as text")
		}
	}
	o.Profile = g.Profile()
	if o.Profile.Name != "" || o.Profile.Screen != "" {
		n, err := r.InputLimit()
		if err != nil {
			notes = append(notes, "left out: the most a typed name keeps, which the game's input fields don't say: names of any length")
		}
		o.NameLength = n
	}
	if o.Profile.Icon != "" {
		icons, err := chatIcons(c, len(g.Story()))
		if err != nil {
			o.Profile.Icon = ""
			notes = append(notes, "left out: the icon picked before each chapter, whose pictures can't be read")
		}
		o.Icons = icons
	}
	e, err := chatstory.New(g, o)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errUnityChat, err)
	}
	return e, notes, nil
}

// chatIcons are the icons chat game c offers before each of its
// chapters, n of them: an error if it doesn't list icons for each.
func chatIcons(c *unityChat, n int) ([][]chatstory.Icon, error) {
	set, err := chaticon.Read(c.Build, c.Domain)
	if err != nil {
		return nil, err
	}
	if set.Chapters() != n {
		return nil, fmt.Errorf("icons for %d chapters of %d", set.Chapters(), n)
	}
	out := make([][]chatstory.Icon, n)
	for i := range out {
		for _, ic := range set.Chapter(i + 1) {
			out[i] = append(out[i], chatstory.Icon{ID: ic.ID, Picture: fmt.Sprintf("icon/%d.png", ic.ID), PNG: ic.PNG})
		}
	}
	return out, nil
}

// chatPicture reads the pictures of chat engine e: none if it has
// none.
func chatPicture(e *chatstory.Engine) *story.Picture {
	if pics, _ := e.Assets(); len(pics) == 0 {
		return nil
	}
	return &story.Picture{Open: e.Picture}
}

// lazyChatPicture reads the pictures of lazy chat engine l, once it is
// built.
func lazyChatPicture(l *lazyEngine) *story.Picture {
	return &story.Picture{Open: func(name string) ([]byte, error) {
		e, err := l.wait()
		if err != nil {
			return nil, err
		}
		ce, ok := e.(*chatstory.Engine)
		if !ok {
			return nil, fmt.Errorf("no picture %q", name)
		}
		return ce.Picture(name)
	}}
}

// sceneLabel is the text of the label method m shows.
func sceneLabel(r *ngui.Reader, d *clr.Domain, m *clr.Method) (string, error) {
	f, err := ngui.OwnWidget(d, m)
	if err != nil {
		return "", err
	}
	return r.SceneLabel(f)
}

// lazyChat is the lazy Engine of v, a chat game's variant, on a cache
// hit: built again from its package.
func lazyChat(v variant) *lazyEngine {
	data := v.unity
	return &lazyEngine{ready: make(chan struct{}), build: func() (story.Engine, error) {
		c, err := openUnityChat(data)
		if err != nil {
			return nil, err
		}
		defer c.Close()
		e, _, err := chatEngine(c)
		if err != nil {
			return nil, err
		}
		return e, nil
	}}
}

// unityChat is a Unity build of a chat game, opened: what an engine that
// plays it needs.
type unityChat struct {
	// Code is the game's own assembly, Managed/Assembly-CSharp.dll, as
	// it is in the build, and Asm is it read.
	Code []byte
	Asm  *clr.Assembly
	// Domain is the build's code: the game's own assembly and those it
	// refers to, as far as they are kept (unityCodeKept).
	Domain *clr.Domain
	// Game is the shape of the game's code.
	Game *chatcode.Game
	// Build is the build's serialized files, its scenes and assets.
	Build *unity.Build

	ub *unityBuild
}

// openUnityChat opens the Unity build whose data folder data names, as
// variant.unity has it, as a chat game; an error if it isn't one.
func openUnityChat(data string) (*unityChat, error) {
	ub, err := openUnity(data, true)
	if err != nil {
		return nil, err
	}
	c, err := unityChatOf(ub)
	if err != nil {
		ub.Close()
		return nil, err
	}
	if c.Build, err = unity.OpenBuild(ub.fs); err != nil {
		ub.Close()
		return nil, err
	}
	return c, nil
}

// unityChatOf is the chat game of the build ub, its serialized files
// not yet opened.
func unityChatOf(ub *unityBuild) (*unityChat, error) {
	d := &clr.Domain{}
	code := map[*clr.Assembly][]byte{}
	for _, b := range ub.dlls {
		a, err := clr.Read(b)
		if err != nil {
			continue
		}
		d.Add(a)
		code[a] = b
	}
	c, err := unityChatIn(d, code)
	if err != nil {
		return nil, err
	}
	c.ub = ub
	return c, nil
}

// unityChatIn is the chat game whose code is d, read from the bytes
// code holds of each of its assemblies, its serialized files not yet
// opened; an error if it isn't one.
func unityChatIn(d *clr.Domain, code map[*clr.Assembly][]byte) (*unityChat, error) {
	a, ok := d.Assembly(unityScripts)
	if !ok {
		return nil, fmt.Errorf("no %s.dll that can be read in its Managed/ folder", unityScripts)
	}
	g, ok := chatcode.Find(a, d)
	if !ok {
		return nil, errors.New("not a chat game whose story is its code")
	}
	return &unityChat{Code: code[a], Asm: a, Domain: d, Game: g}, nil
}

// Close closes the build's files.
func (c *unityChat) Close() {
	if c.Build != nil {
		c.Build.Close()
	}
	if c.ub != nil {
		c.ub.Close()
	}
}

// hasFlowchart reports whether a scene of g has a Fungus flowchart.
func hasFlowchart(g *fungus.Game) bool {
	for _, s := range g.Scenes {
		if len(s.Flowcharts) > 0 {
			return true
		}
	}
	return false
}
