package main

import (
	"errors"
	"fmt"

	"github.com/robdevops/storyengine/internal/chatcode"
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/unity"
)

// A Unity build made with Mono can also hold a chat game whose story is
// the game's own C# code rather than data: chapters that type the
// player's replies and wait on the player's answer, recognised by the
// shape of that code (internal/chatcode), in the assembly of the game's
// own scripts in its data folder's Managed/, wherever the build's
// platform puts that folder (unity.go). Such a game is recognised, and
// reported as one storyengine can't play yet.

// unityScripts is the name Unity gives the assembly of a game's own
// scripts, Managed/Assembly-CSharp.dll.
const unityScripts = "Assembly-CSharp"

// errUnityChat is the error a recognised chat game is read with, until
// storyengine can play it.
var errUnityChat = errors.New("a chat game whose story is its code, which storyengine recognises but can't play yet")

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
	c := &unityChat{Domain: &clr.Domain{}, ub: ub}
	for _, b := range ub.dlls {
		a, err := clr.Read(b)
		if err != nil {
			continue
		}
		c.Domain.Add(a)
		if c.Asm == nil && a.Name == unityScripts {
			c.Code, c.Asm = b, a
		}
	}
	if c.Asm == nil {
		return nil, fmt.Errorf("no %s.dll that can be read in its Managed/ folder", unityScripts)
	}
	g, ok := chatcode.Find(c.Asm, c.Domain)
	if !ok {
		return nil, errors.New("not a chat game whose story is its code")
	}
	c.Game = g
	return c, nil
}

// Close closes the build's files.
func (c *unityChat) Close() {
	if c.Build != nil {
		c.Build.Close()
	}
	c.ub.Close()
}

// unityChatShape reports whether the code d of a build is a chat
// game's, its own scripts' assembly of the shape chatcode finds.
func unityChatShape(d *clr.Domain) bool {
	a, ok := d.Assembly(unityScripts)
	if !ok {
		return false
	}
	_, ok = chatcode.Find(a, d)
	return ok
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
