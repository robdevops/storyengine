package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/chatcode/chattest"
	"github.com/robdevops/storyengine/internal/fungus/fungustest"
)

// chatFiles is a Unity build of the invented chat game with its data
// folder at data, its scenes those given: its own scripts made as o
// says, and the runtime's and engine's assemblies of the garden game.
func chatFiles(data string, o chattest.Options, scenes ...*fungustest.Scene) map[string][]byte {
	files := map[string][]byte{}
	for name, b := range fungustest.Build(scenes...) {
		files[data+"/"+name] = b
	}
	for name, b := range fungustest.Assemblies() {
		if name != fungustest.Game {
			files[data+"/Managed/"+name+".dll"] = b
		}
	}
	files[data+"/Managed/"+chattest.Name+".dll"] = chattest.Scripts(o)
	return files
}

// TestUnityChat: a chat game whose story is its code is recognised by
// its code's shape, in a folder or a zip, wherever its platform puts its
// data folder, and reported as one storyengine can't play yet; opened as
// one, it gives its own assembly as it is, the shape found and its
// serialized files. A build of no Fungus game whose code lacks the
// shape is still no Fungus game, and a Fungus game still plays.
func TestUnityChat(t *testing.T) {
	for _, data := range []string{"Alice at the Gate.app/Contents/Resources/Data", "Alice at the Gate_Data", "Build/Files"} {
		root := t.TempDir()
		dir := filepath.Join(root, "chat")
		files := chatFiles(data, chattest.Options{Chapters: 2})
		writeTree(t, dir, files)
		writeTree(t, root, map[string][]byte{"zipped/game.zip": zipTree(t, "Chat", files, true)})
		zipped := filepath.Join(root, "zipped", "game.zip")
		for _, c := range []struct{ arg, data string }{
			{dir, filepath.Join(dir, filepath.FromSlash(data))},
			{zipped, zipped + "!Chat/" + data},
		} {
			var out bytes.Buffer
			if code := checkFiles([]string{"-v", c.arg}, &out); code != 1 || !strings.Contains(out.String(), c.data+": "+errUnityChat.Error()) {
				t.Errorf("%s: %d\n%s", c.arg, code, out.String())
			}
			ch, err := openUnityChat(c.data)
			if err != nil {
				t.Fatalf("%s: %v", c.data, err)
			}
			if !bytes.Equal(ch.Code, files[data+"/Managed/"+chattest.Name+".dll"]) || ch.Asm.Name != chattest.Name ||
				len(ch.Game.Chapters) != 2 || ch.Game.Writer == nil || ch.Build == nil || ch.Build.Unity() == "" {
				t.Errorf("%s: %d bytes of code, %+v", c.data, len(ch.Code), ch.Game)
			}
			if _, err := ch.Build.File("globalgamemanagers"); err != nil {
				t.Errorf("%s: %v", c.data, err)
			}
			ch.Close()
		}
	}
	root := t.TempDir()
	dir := filepath.Join(root, "other")
	writeTree(t, dir, chatFiles("Bob_Data", chattest.Options{NoReset: true}))
	var out bytes.Buffer
	if code := checkFiles([]string{"-v", dir}, &out); code != 1 || !strings.Contains(out.String(), "not a Fungus game") || strings.Contains(out.String(), errUnityChat.Error()) {
		t.Errorf("not of the shape: %d\n%s", code, out.String())
	}
	if _, err := openUnityChat(filepath.Join(dir, "Bob_Data")); err == nil {
		t.Error("opened as a chat game")
	}
	files := chatFiles("Bob_Data", chattest.Options{})
	delete(files, "Bob_Data/Managed/"+chattest.Name+".dll")
	writeTree(t, filepath.Join(root, "none"), files)
	if _, err := openUnityChat(filepath.Join(root, "none", "Bob_Data")); err == nil || !strings.Contains(err.Error(), chattest.Name+".dll") {
		t.Errorf("no scripts' assembly: %v", err)
	}
}
