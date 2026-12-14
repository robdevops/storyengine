package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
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
	asking  map[string]bool         // chats whose typed answer the model is reading

	saveMu sync.Mutex // one save at a time, so the last one written is the newest
}

// chat is a chat's playthrough, if one is on, and the endings it found.
type chat struct {
	Play    *play               `json:"play,omitempty"`
	Found   map[string][]string `json:"found,omitempty"`   // endings by story id
	Back    *mark               `json:"back,omitempty"`    // after an ending: the last checkpoint reached, for a rewind
	Reached []mark              `json:"reached,omitempty"` // after an ending: every checkpoint reached, as its buttons number them
	Run     int                 `json:"run,omitempty"`     // the plays started here, counted: the latest one's run

	EndPost string `json:"endPost,omitempty"` // the post op of the latest run's ending, if it has buttons
	EndText string `json:"endText,omitempty"` // that post's text, sent again when its buttons change
	// EndButtons are that post's buttons, sent again when its pace button changes.
	EndButtons [][]addon.Button `json:"endButtons,omitempty"`

	Fast bool `json:"fast,omitempty"` // fast mode: on once the chat has reached an ending of the story played

	Asked []asked `json:"asked,omitempty"` // the questions asked, oldest first, for a press of a past choice

	Lang     string `json:"lang,omitempty"`     // the chat's language, for a story in several: its code
	ListPost string `json:"listPost,omitempty"` // the post op of the latest story list with a language flag
	Lists    int    `json:"lists,omitempty"`    // that list's number, in its flag's and languages' data
}

// saved is story.json.
type saved struct {
	Chats  map[string]*chat `json:"chats"`
	Outbox []addon.Held     `json:"outbox"`
}

// maxChats caps the chats kept.
const maxChats = 10000

// The tools: the commands, a press of a choice's buttons, and the watch
// that takes typed answers.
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
		stories: map[string]*story.Story{}, asking: map[string]bool{},
		chats:  map[string]*chat{},
		timers: map[string]stopper{},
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
	s.pruneAskedLocked()
	n := 0
	for id, c := range s.chats {
		if p := c.Play; p != nil {
			if s.stories[p.Story] == nil {
				s.log.Printf("a playthrough's story is gone; dropped")
				// As unwatchLocked does, but the bot hasn't said yet
				// whether it takes reply watches.
				s.queue(addon.Op{Op: "unwatch", Chat: id, Watch: p.watchName()})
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

// loadStories reads every .twee, .tw and .txt file in the story
// directory, with its add-on file if it has one, logging how many
// problems each has; a story that can't be parsed is left out, as is a
// second file with the same id.
func (s *server) loadStories() {
	entries, err := os.ReadDir(s.cfg.StoryDir)
	if err != nil {
		s.log.Printf("no stories: STORY_DIR can't be read (%v)", err)
		return
	}
	files := map[string]string{} // the file each id was taken from
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if e.IsDir() || ext != ".twee" && ext != ".txt" && ext != ".tw" || isAddOn(e.Name()) {
			continue
		}
		id := strings.ToLower(strings.TrimSuffix(e.Name(), ext))
		if !validStoryID(id) {
			s.log.Printf("story file %q left out: its name must be letters, digits, -, _ and .", e.Name())
			continue
		}
		if first, ok := files[id]; ok {
			s.log.Printf("story file %q left out: %q has the same story id", e.Name(), first)
			continue
		}
		files[id] = e.Name()
		st, err := readStory(filepath.Join(s.cfg.StoryDir, e.Name()), id)
		if err != nil {
			s.log.Printf("story %s left out: it can't be read; run storyengine check", id)
			continue
		}
		if n := len(story.Check(st)); n > 0 {
			s.log.Printf("story %s: %d problems; run storyengine check", id, n)
		}
		s.stories[id] = st
	}
}

// addOnExt ends an add-on file's name: NAME.add.twee is merged into the
// story in NAME.twee, NAME.tw or NAME.txt.
const addOnExt = ".add.twee"

// isAddOn reports whether a file's name is an add-on's.
func isAddOn(name string) bool { return strings.HasSuffix(strings.ToLower(name), addOnExt) }

// addOnOf is the path of the add-on file for the story at path: one
// beside it named as isAddOn matches, whatever its case.
func addOnOf(path string) string {
	want := strings.TrimSuffix(path, filepath.Ext(path)) + addOnExt
	if _, err := os.Stat(want); err == nil {
		return want
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(e.Name(), filepath.Base(want)) {
			return filepath.Join(filepath.Dir(path), e.Name())
		}
	}
	return want
}

// baseOf is the story file an add-on at path belongs to, if there is one:
// beside it, its name the add-on's stem, whatever its case, as addOnOf
// finds it.
func baseOf(path string) (string, bool) {
	stem := path[:len(path)-len(addOnExt)]
	exts := []string{".twee", ".tw", ".txt"}
	for _, ext := range exts {
		if _, err := os.Stat(stem + ext); err == nil {
			return stem + ext, true
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	for _, ext := range exts {
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(e.Name(), filepath.Base(stem)+ext) {
				return filepath.Join(filepath.Dir(path), e.Name()), true
			}
		}
	}
	return "", false
}

// readStory parses the story file at path, with its add-on file if there
// is one.
func readStory(path, id string) (*story.Story, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	a, err := os.Open(addOnOf(path))
	if errors.Is(err, fs.ErrNotExist) {
		return story.Parse(f, id)
	}
	if err != nil {
		return nil, err
	}
	defer a.Close()
	return story.Parse(f, id, a)
}

// validStoryID reports whether id can name a story in a command: a . only
// inside it, never two together.
func validStoryID(id string) bool {
	if id == "" || len(id) > 40 || id[0] == '.' || id[len(id)-1] == '.' || strings.Contains(id, "..") {
		return false
	}
	for _, c := range id {
		if !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-' || c == '_' || c == '.') {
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

// storyPress starts a story button's data, before the story's id;
// groupPress a story in several languages', before its first variant's.
const (
	storyPress = "s:"
	groupPress = "g:"
)

// The data of a list's language flag, lf.<list>.<first id>, and of a
// language in its menu, ll.<list>.<code>.
const (
	flagPress = "lf"
	langPress = "ll"
)

// The texts of a list's post: the list, and its language menu.
const (
	listText = "📚 Pick a story:"
	menuText = "🌐 Pick a language:"
)

// entry is a line of the story list: a story, or a story in several
// languages, its variants.
type entry struct {
	title string   // the stories' title
	label string   // its button's label
	ids   []string // its stories in id order: one, or the variants
	codes []string // the variants' languages, as ids; nil for one story
}

// entriesLocked is the story list, by each entry's first id. Stories with
// one title, each with a language of its own, are one entry, when 2 or
// more are; another with that title is alone, labelled with its id.
// s.mu is held.
func (s *server) entriesLocked() []entry {
	ids := make([]string, 0, len(s.stories))
	byTitle := map[string][]string{}
	for id := range s.stories {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if t := s.stories[id].Title; t != "" {
			byTitle[t] = append(byTitle[t], id)
		}
	}
	groups := map[string]*entry{} // by title
	alone := map[string]bool{}    // a title shared, not in its group
	for t, same := range byTitle {
		if len(same) < 2 {
			continue
		}
		// A language's variant is its first id ending in its code, else
		// in an alias of it (tale_zh before tale_cn).
		taken := map[string]string{} // by code
		for _, id := range same {
			if code, ok := langOf(id); ok {
				if old, dup := taken[code]; !dup || !strings.HasSuffix(old, code) && strings.HasSuffix(id, code) {
					taken[code] = id
				}
			}
		}
		e := &entry{title: t, label: clamp(t, 31)}
		var rest []string
		for _, id := range same {
			if code, _ := langOf(id); taken[code] == id {
				e.ids, e.codes = append(e.ids, id), append(e.codes, code)
			} else {
				rest = append(rest, id)
			}
		}
		if len(e.ids) < 2 {
			rest = same
		} else {
			groups[t] = e
		}
		for _, id := range rest {
			alone[id] = true
		}
	}
	var out []entry
	for _, id := range ids {
		title := s.stories[id].Title
		if e := groups[title]; e != nil && slices.Contains(e.ids, id) {
			if e.ids[0] == id {
				out = append(out, *e)
			}
			continue
		}
		label := clamp(cmp.Or(title, id), 31)
		if alone[id] {
			label = labelWithID(title, id)
		}
		out = append(out, entry{title: title, label: label, ids: []string{id}})
	}
	return out
}

// labelWithID is a button's label for title with id after it, the title
// cut to keep the id seen.
func labelWithID(title, id string) string {
	tail := " (" + id + ")"
	room := 32 - len([]rune(tail))
	if room < 2 {
		return fitLabel(title + tail)
	}
	return clamp(title, room-1) + tail
}

// groupOf is the entry in es with id among its variants.
func groupOf(es []entry, id string) (entry, bool) {
	for _, e := range es {
		if e.codes != nil && slices.Contains(e.ids, id) {
			return e, true
		}
	}
	return entry{}, false
}

// variantOf is the story of e to start in ch: in the chat's language if e
// has it, else in English, else its first.
func variantOf(ch *chat, e entry) string {
	want := "en"
	if ch != nil && slices.Contains(e.codes, ch.Lang) {
		want = ch.Lang
	}
	if i := slices.Index(e.codes, want); i >= 0 {
		return e.ids[i]
	}
	return e.ids[0]
}

// codesOf is the languages of es's variants, sorted, each once.
func codesOf(es []entry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.codes...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// listRows is the list's buttons, one row for each entry of es: its
// title, which starts it, and for a story in several languages, the flag
// of the one it starts, which opens list n's language menu.
func listRows(ch *chat, n int, es []entry) [][]addon.Button {
	var rows [][]addon.Button
	for _, e := range es {
		if e.codes == nil {
			rows = append(rows, []addon.Button{{Label: e.label, Data: storyPress + e.ids[0]}})
			continue
		}
		code, _ := langOf(variantOf(ch, e))
		rows = append(rows, []addon.Button{
			{Label: e.label, Data: groupPress + e.ids[0]},
			{Label: langFlag(code), Data: fmt.Sprintf("%s.%d.%s", flagPress, n, e.ids[0])},
		})
	}
	return rows
}

// langMenu is list n's language menu for e: a button for each variant,
// the one ch would start highlighted.
func langMenu(ch *chat, n int, e entry) [][]addon.Button {
	now, _ := langOf(variantOf(ch, e))
	var rows [][]addon.Button
	for _, code := range e.codes {
		rows = append(rows, []addon.Button{{Label: langLabel(code), Data: fmt.Sprintf("%s.%d.%s", langPress, n, code), Highlight: code == now}})
	}
	if len(rows) > 5 && !packRows(&rows) {
		return nil
	}
	return rows
}

// listResult is the stories there are, after lead: where c's chat shows
// buttons, and there are at most 25, a button for each, by its title,
// that starts it; else each with its /story command. A list with a story
// in several languages is a post of its own, so its flag can open its
// language menu in place, and the answer is lead alone.
func (s *server) listResult(c *addon.Context, lead string) addon.Result {
	s.mu.Lock()
	es := s.entriesLocked()
	var ch *chat
	if len(codesOf(es)) > 0 {
		ch = s.chatLocked(c.Chat)
	}
	var rows [][]addon.Button
	if c.Buttons && len(es) > 0 && len(es) <= 25 {
		n := 0
		if ch != nil {
			n = ch.Lists + 1
		}
		rows = listRows(ch, n, es)
		if len(rows) > 5 && !packRows(&rows) {
			rows = nil
		}
	}
	if rows != nil && ch != nil {
		if id := s.queueLoud(addon.Op{Op: "post", Chat: c.Chat, Text: listText, Buttons: rows, OnPress: pressTool}); id != "" {
			ch.ListPost, ch.Lists = id, ch.Lists+1
			s.mu.Unlock()
			s.save()
			if lead = strings.TrimSpace(lead); lead == "" {
				return addon.Result{}
			}
			return addon.Text(lead)
		}
		rows = nil
	}
	s.mu.Unlock()
	if rows == nil {
		return addon.Text(lead + s.storyList(c.Chat))
	}
	r := addon.Text(lead + listText)
	r.Meta = &addon.ResultMeta{Buttons: rows, OnPress: pressTool}
	return r
}

// relistLocked sends chat's latest list post its list again, as ch's
// language now has it. s.mu is held.
func (s *server) relistLocked(chat string, ch *chat) {
	if ch.ListPost == "" {
		return
	}
	rows := listRows(ch, ch.Lists, s.entriesLocked())
	if len(rows) == 0 || len(rows) > 5 && !packRows(&rows) {
		return
	}
	s.queue(addon.Op{Op: "buttons", Chat: chat, Post: ch.ListPost, Text: listText, Buttons: rows})
}

// packRows puts more than 5 rows into at most 5 rows of at most 5
// buttons, in order; false if they don't fit.
func packRows(rows *[][]addon.Button) bool {
	in := *rows
	per := (len(in) + 4) / 5
	if per > 5 {
		return false
	}
	var out [][]addon.Button
	for i := 0; i < len(in); i += per {
		var row []addon.Button
		for _, r := range in[i:min(i+per, len(in))] {
			row = append(row, r...)
		}
		if len(row) > 5 {
			return false
		}
		out = append(out, row)
	}
	*rows = out
	return true
}

// storyList is /story's answer with no story on: the stories there are,
// and, if any is in several languages, chat's language and the others.
func (s *server) storyList(chat string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.stories) == 0 {
		return "There are no stories yet: the bot's owner adds them to its stories folder."
	}
	es := s.entriesLocked()
	var b strings.Builder
	b.WriteString("📚 Stories:")
	for _, e := range es {
		b.WriteString("\n")
		for _, id := range e.ids {
			fmt.Fprintf(&b, "/story %s · ", id)
		}
		b.WriteString(e.title)
	}
	if codesOf(es) != nil {
		fmt.Fprintf(&b, "\n%s", s.langLineLocked(chat, es))
	}
	return b.String()
}

// langLineLocked is the language chat's stories in es start in: its own
// if some story is in it, else English if one is, else the first's
// language; and the /story language command for es's languages. s.mu is
// held.
func (s *server) langLineLocked(chat string, es []entry) string {
	ch, codes := s.chats[chat], codesOf(es)
	code := "en"
	if ch != nil && slices.Contains(codes, ch.Lang) {
		code = ch.Lang
	} else if !slices.Contains(codes, code) {
		for _, e := range es {
			if e.codes != nil {
				code, _ = langOf(variantOf(ch, e))
				break
			}
		}
	}
	return fmt.Sprintf("Language: %s · /story language %s", langLabel(code), strings.Join(codes, ", "))
}

// tools are the engine's tools, all for the bot alone: none is offered to
// the model.
func (s *server) tools() []addon.Tool {
	bot := []string{"bot"}
	args := json.RawMessage(`{"type":"object","properties":{"args":{"type":"string"}}}`)
	return []addon.Tool{
		{Name: storyTool, Description: "/story: list the stories, or start, resume, stop or restart one.", Schema: args, Visibility: bot, Call: s.storyCommand},
		{Name: pickTool, Description: "/pick N: choose what happens next.", Schema: args, Visibility: bot, Call: s.pickCommand},
		{Name: pressTool, Description: "A press of a choice's buttons.", Schema: json.RawMessage(`{"type":"object","properties":{"press":{"type":"string"}},"required":["press"]}`), Visibility: bot, Call: s.press},
		{Name: replyTool, Description: "A typed answer to the story: the model decides which choice it picks.", Schema: json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"}}}`), Visibility: bot, Call: s.reply},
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
// queue adds op to the outbox, a post silent: the reader's phone buzzes
// only for the first post after a wait (queueLoud). It is the op's ID.
func (s *server) queue(op addon.Op) string {
	op.Silent = op.Op == "post"
	return s.queueLoud(op)
}

// queueLoud adds op to the outbox as it is.
func (s *server) queueLoud(op addon.Op) string {
	ids, err := s.srv.QueueIDs(op)
	if err != nil {
		s.log.Printf("an op was refused: %v", err)
		return ""
	}
	return ids[0]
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
		if isAddOn(path) { // checked with its story
			base, ok := baseOf(path)
			if !ok {
				fmt.Fprintf(out, "%s: an add-on with no story file beside it\n", path)
				code = 1
				continue
			}
			path = base
		}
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
