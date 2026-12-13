package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/state"
	"github.com/robdevops/storyengine/story"
)

// server is the story engine: the stories it can play, each chat's
// playthrough and the endings it has found. srv speaks to the bot, and
// holds the outbox it reads.
type server struct {
	cfg   config
	clock clock
	log   *log.Logger
	doc   *state.Doc
	srv   *addon.Server

	mu      sync.Mutex
	stories map[string]*story.Story // by id: the file's name without its extension
	chats   map[string]*chat        // by chat pseudonym
	timers  map[string]stopper      // each chat's next line, by chat
	stopped bool                    // no more timers once the session ends

	saveMu sync.Mutex // one save at a time, so the last one written is the newest
}

// chat is a chat's playthrough, if one is on, and the endings it found.
type chat struct {
	Play  *play               `json:"play,omitempty"`
	Found map[string][]string `json:"found,omitempty"` // endings by story id
}

// saved is story.json.
type saved struct {
	Chats  map[string]*chat `json:"chats"`
	Outbox []addon.Held     `json:"outbox"`
}

// maxChats caps the chats kept.
const maxChats = 10000

// The tools: the commands, a press of the panel's buttons, and the watch
// that keeps the panel's buttons changeable.
const (
	storyTool = "story"
	pickTool  = "pick"
	pressTool = "press"
	replyTool = "reply"
)

// newServer loads the stories in cfg.StoryDir and the state saved in
// cfg.StateDir, and arms each playthrough's timer.
func newServer(cfg config, clk clock, logger *log.Logger) (*server, error) {
	s := &server{
		cfg: cfg, clock: clk, log: logger,
		doc:     state.Open(cfg.StateDir, "story"),
		stories: map[string]*story.Story{},
		chats:   map[string]*chat{},
		timers:  map[string]stopper{},
	}
	s.srv = addon.New(addon.Config{Name: "storyengine", Title: "Story engine", Version: "1", Tools: s.tools(), Now: clk.Now, Changed: s.save})
	s.loadStories()
	var st saved
	if _, err := s.doc.Load(&st); err != nil {
		return nil, err
	}
	for id, c := range st.Chats {
		if c != nil && validID(id, "c_") {
			s.chats[id] = c
		}
	}
	s.srv.Restore(st.Outbox)
	s.mu.Lock()
	n := 0
	for id, c := range s.chats {
		if p := c.Play; p != nil {
			if s.stories[p.Story] == nil {
				s.log.Printf("a playthrough's story is gone; dropped")
				c.Play = nil
				continue
			}
			n++
			s.armLocked(id, p)
		}
	}
	s.mu.Unlock()
	s.log.Printf("started: %d stories, %d playthroughs, %d ops held", len(s.stories), n, len(st.Outbox))
	s.save()
	return s, nil
}

// loadStories reads every .twee and .txt file in the story directory,
// logging each one's problems; a story that can't be parsed is left out.
func (s *server) loadStories() {
	entries, err := os.ReadDir(s.cfg.StoryDir)
	if err != nil {
		s.log.Printf("no stories: STORY_DIR can't be read (%v)", err)
		return
	}
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if e.IsDir() || ext != ".twee" && ext != ".txt" && ext != ".tw" {
			continue
		}
		id := strings.ToLower(strings.TrimSuffix(e.Name(), ext))
		if !validStoryID(id) {
			s.log.Printf("story file %q left out: its name must be letters, digits, - and _", e.Name())
			continue
		}
		st, err := readStory(filepath.Join(s.cfg.StoryDir, e.Name()), id)
		if err != nil {
			s.log.Printf("story %s left out: %v", id, err)
			continue
		}
		problems := story.Check(st)
		for _, p := range problems {
			s.log.Printf("story %s: %s", id, p)
		}
		s.stories[id] = st
	}
}

// readStory parses the story file at path.
func readStory(path, id string) (*story.Story, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return story.Parse(f, id)
}

// validStoryID reports whether id can name a story in a command.
func validStoryID(id string) bool {
	if id == "" || len(id) > 40 {
		return false
	}
	for _, c := range id {
		if !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// save writes story.json, logging a failure; the state stays in memory,
// and the next change tries again.
func (s *server) save() {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.mu.Lock()
	data, err := json.Marshal(saved{Chats: s.chats, Outbox: s.srv.Outbox()})
	s.mu.Unlock()
	if err == nil {
		err = s.doc.Save(json.RawMessage(data))
	}
	if err != nil {
		s.log.Printf("saving failed: %v", err)
	}
}

// chatLocked is the chat with id, made if it has none, or nil past
// maxChats. s.mu is held.
func (s *server) chatLocked(id string) *chat {
	c := s.chats[id]
	if c == nil {
		if len(s.chats) >= maxChats {
			return nil
		}
		c = &chat{}
		s.chats[id] = c
	}
	return c
}

// storyList is /story's answer with no story on: the stories there are.
func (s *server) storyList() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.stories) == 0 {
		return "There are no stories yet: the bot's owner adds them to its stories folder."
	}
	ids := make([]string, 0, len(s.stories))
	for id := range s.stories {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b strings.Builder
	b.WriteString("📚 Stories:")
	for _, id := range ids {
		fmt.Fprintf(&b, "\n/story %s · %s", id, s.stories[id].Title)
	}
	return b.String()
}

// tools are the engine's tools, all for the bot alone: none is offered to
// the model.
func (s *server) tools() []addon.Tool {
	bot := []string{"bot"}
	args := json.RawMessage(`{"type":"object","properties":{"args":{"type":"string"}}}`)
	return []addon.Tool{
		{Name: storyTool, Description: "/story: list the stories, or start, resume, stop or restart one.", Schema: args, Visibility: bot, Call: s.storyCommand},
		{Name: pickTool, Description: "/pick N: choose what happens next.", Schema: args, Visibility: bot, Call: s.pickCommand},
		{Name: pressTool, Description: "A press of the story panel's buttons.", Schema: json.RawMessage(`{"type":"object","properties":{"press":{"type":"string"}},"required":["press"]}`), Visibility: bot, Call: s.press},
		{Name: replyTool, Description: "A reply to the story's messages, which is ignored.", Schema: json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"}}}`), Visibility: bot, Call: s.reply},
	}
}

// commandArgs is a direct command's text after the command.
func commandArgs(raw json.RawMessage) (string, error) {
	var a struct {
		Args string `json:"args"`
	}
	if err := addon.DecodeArgs(raw, &a); err != nil {
		return "", err
	}
	return strings.TrimSpace(a.Args), nil
}

// reply is a reply to the story's messages: the panel's watch takes them,
// so the buttons can change, and they are left unanswered.
func (s *server) reply(context.Context, *addon.Context, json.RawMessage) (addon.Result, error) {
	return addon.Result{}, nil
}

// validID reports whether id is one of signalbot's pseudonyms with prefix
// (c_ or u_).
func validID(id, prefix string) bool {
	rest, ok := strings.CutPrefix(id, prefix)
	if !ok || rest == "" || len(rest) > 100 {
		return false
	}
	for _, c := range rest {
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// fromChat reports whether c names a chat and a sender.
func fromChat(c *addon.Context) bool {
	return c != nil && validID(c.Chat, "c_") && validID(c.Sender, "u_")
}

// queue adds op to the outbox, logging a refusal.
func (s *server) queue(op addon.Op) {
	if err := s.srv.Queue(op); err != nil {
		s.log.Printf("an op was refused: %v", err)
	}
}

// checkFiles is "storyengine check FILE…": each file's problems, to out.
// It exits 1 if any file has one.
func checkFiles(paths []string, out io.Writer) int {
	if len(paths) == 0 {
		fmt.Fprintln(out, "usage: storyengine check FILE…")
		return 2
	}
	code := 0
	for _, path := range paths {
		id := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		st, err := readStory(path, id)
		if err != nil {
			fmt.Fprintf(out, "%s: %v\n", path, err)
			code = 1
			continue
		}
		problems := story.Check(st)
		if len(problems) == 0 {
			fmt.Fprintf(out, "%s: ok, %d passages, %d endings\n", path, len(st.Order), len(st.Endings()))
			continue
		}
		code = 1
		for _, p := range problems {
			fmt.Fprintf(out, "%s: %s\n", path, p)
		}
	}
	return code
}

// endingsOf is the endings of st, for the count shown at an ending.
func endingsOf(st *story.Story) []string { return slices.Clip(st.Endings()) }
