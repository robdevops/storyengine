package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/state"
	"github.com/robdevops/storyengine/story"
)

// server is the story engine: the stories it can play, each chat's
// playthrough and the endings it has found. srv speaks to the bot, and
// holds the outbox it reads.
type server struct {
	reloading sync.Mutex // held while the stories are reloaded: scans never overlap

	cfg   config
	clock clock
	log   engineLogger
	doc   *state.Doc
	srv   *addon.Server
	// loaded is closed once the stories are read and the saves restored
	// (finish): until then a command says the stories are loading, and
	// other calls wait.
	loaded chan struct{}

	mu      sync.Mutex
	stories map[string]*story.Story // by id: the file's name without its extension
	// formerly is the ids of stories that take the saves of an id no
	// story has, by that id (moveSavesLocked): a folder's Twee stories,
	// by the id each would have as a file in the stories folder itself,
	// a language's, by the ids of its older copy in no language, a
	// story's, by each id its "formerly:" setting names, and each of
	// their extra stories', by the extra story's id under that one.
	formerly map[string][]string
	// named is each pair of an old id and a story's in formerly that
	// the story's "formerly:" names, or its story's for an extra story:
	// those take the saves when other stories could too.
	named map[[2]string]bool
	// extras is the ids of each story's extra stories (StoryExtras), in
	// its order, by its id; extraOf is each extra story's story, and
	// extraAt its place in that story's Extras, by its id.
	extras  map[string][]string
	extraOf map[string]string
	extraAt map[string]int
	// texts is what each story's text was read from, by id, for a
	// package's stories: a reload replaces one whose fixes have changed.
	texts map[string]textStamp
	// unplayed is the compiled-ink stories read afresh by loadStories,
	// their engines built as they learned, each with the lazy engine
	// that takes the place of its built one once the saved plays are
	// carried onto the stories read (unbuildLocked).
	unplayed []unbuilt
	// progress, if set, is told as loadStories reads each thing in the
	// stories folder: how many are read, of how many, and the next's
	// name; for a reload asked with a progress bar.
	progress func(done, total int, name string)
	// game is each story's game, by its id: the first id of its entry in
	// the list (its languages share it), or, for an extra story, its
	// story's. A game's stories share the endings that open rewinds,
	// past choices and fast mode (foundLocked).
	game         map[string]string
	chats        map[string]*chat       // by chat pseudonym
	timers       map[string]stopper     // each chat's next line, by chat
	flushers     map[string]stopper     // each chat's next held post, by chat
	stopped      bool                   // no more timers once the session ends
	asking       map[string]bool        // chats whose typed answer the model is reading
	asks         sync.WaitGroup         // the model's readings of typed answers under way, their saves included
	ifBusy       map[string]bool        // parser games' autosave folders whose game is answering a command
	ifTurns      sync.WaitGroup         // those commands under way, their saves included
	pictures     map[string]addon.Image // by story and file; empty Data records a failed read
	pictureOrder []string               // least recently used first
	pictureBytes int                    // total encoded attachment bytes
	// The pictures of stories whose pictures are slow to read
	// (story.Picture.Slow), read outside s.mu (picture.go): those being
	// read, by story and file, and when each chat's tick started waiting
	// for one. pictureTurn lets one be read at a time, and pictureReads
	// counts those under way.
	pictureLoads map[string]bool
	pictureWaits map[string]mapWait
	pictureTurn  chan struct{}
	pictureReads sync.WaitGroup
	loc          *time.Location // the bot's time zone, for the night (dayTime)
	// handoffs are the groups' /story gone on to the sender's DM, by
	// their DM post's ID, until its report comes (group.go).
	handoffs map[string]*handoff
	// The maps drawn for posts and /story map (mapserve.go): the latest,
	// those being drawn, by story and key, and when each chat's tick
	// started waiting for one. mapTurn lets one be drawn at a time, and
	// mapRenders counts those under way.
	mapImages  mapCache
	mapDrawing map[string]bool
	mapWaits   map[string]mapWait
	mapTurn    chan struct{}
	mapRenders sync.WaitGroup

	clips  clipCache     // the sound clips posted, read outside s.mu (audio.go)
	media  *mediaFetcher // downloads the videos packages lack (mediafetch.go); nil for none
	videos videoReads    // the videos posted, read outside s.mu (video.go)

	// namesHinted and handlesHinted are whether the log has said, once
	// each, that an add-on permission would give a story the reader's
	// names from their chat network: names their display name, offered
	// as the name, handles their username, the screen name
	// (namesHintLocked).
	namesHinted, handlesHinted bool

	saveMu sync.Mutex // one save at a time, so the last one written is the newest
}

// chat is a chat's playthrough, if one is on, and the endings it found.
type chat struct {
	Pending *startQuestion      `json:"pending,omitempty"` // asked before a story starts (question.go)
	Play    *play               `json:"play,omitempty"`
	Aside   *play               `json:"aside,omitempty"`   // a play whose story was missing at a start, until it is back (putBackLocked)
	Found   map[string][]string `json:"found,omitempty"`   // endings by story id
	Back    *mark               `json:"back,omitempty"`    // after an ending: the last checkpoint reached, for a rewind
	Reached []mark              `json:"reached,omitempty"` // after an ending: every checkpoint reached, as its buttons number them
	Run     int                 `json:"run,omitempty"`     // the plays started here, counted: the latest one's run

	// Filler is the post op of the message that holds the DM's reply
	// keyboard and says nothing else; once another holds it, it goes to
	// Spent (keysPostedLocked), to be deleted when out of sight.
	Filler string  `json:"filler,omitempty"`
	Spent  []spent `json:"spent,omitempty"`

	EndPost string `json:"endPost,omitempty"` // the post op of the latest run's ending, if it has buttons
	EndText string `json:"endText,omitempty"` // that post's text, sent again when its buttons change
	// EndButtons are that post's buttons, sent again when its pace button changes.
	EndButtons [][]addon.Button `json:"endButtons,omitempty"`

	Fast bool `json:"fast,omitempty"` // fast mode: on once the chat has reached an ending of the story played

	// Map is what the map of the story on, or that last ended, has
	// posted in its playthrough since it began or was last rewound; nil
	// for none.
	Map *mapState `json:"map,omitempty"`

	// Swaps are the latest swap posts, oldest first, and
	// SwapTag the number of the last one made (swap.go).
	Swaps   []swapPost `json:"swaps,omitempty"`
	SwapTag int        `json:"swapTag,omitempty"`

	// After is what the latest ending's story has still to post after
	// it (StoryAfterEnd), while no story is on; nil for none.
	After *afterEnd `json:"after,omitempty"`

	Asked []asked `json:"asked,omitempty"` // the questions asked, oldest first, for a press of a past choice

	// Bucket is the chat's posts as signalbot counts them, and Held the
	// posts waiting for its tokens, in order; Holds counts those held, for
	// their IDs until they are queued (rate.go).
	Bucket *bucket  `json:"bucket,omitempty"`
	Held   []heldOp `json:"held,omitempty"`
	Holds  int      `json:"holds,omitempty"`

	// Kept are the variables each story remembers across its
	// playthroughs (StorySettings' "kept:"), by story id, as its
	// latest playthrough here last set them.
	Kept map[string]story.Vars `json:"kept,omitempty"`

	Lang string `json:"lang,omitempty"` // the chat's language, for a story in several: its code
	// TimerAsked is whether the chat has said yes or no to turning on its
	// disappearing messages.
	TimerAsked bool `json:"timerAsked,omitempty"`

	ListPost string `json:"listPost,omitempty"` // the post op of the latest story list with a language flag
	Lists    int    `json:"lists,omitempty"`    // that list's number, in its flag's and languages' data

	// States are the states of engine stories' plays that its
	// checkpoints and questions name, by key (keepStateLocked): each
	// once, however many name it.
	States map[string][]byte `json:"states,omitempty"`
	// Marks are the checkpoints its questions of engine stories had
	// reached, as lists by key (keepMarksLocked): each list once.
	Marks map[string][]mark `json:"marks,omitempty"`
}

// plays are ch's play on and the one set aside, those there are.
func (ch *chat) plays() []*play {
	return slices.DeleteFunc([]*play{ch.Play, ch.Aside}, func(p *play) bool { return p == nil })
}

// putBackLocked makes ch's play set aside its Play, if s has the story
// and ch has no Play, and reports whether it did. Its watch is a
// new one, as the bot was told to end the old. s.mu is held.
func (s *server) putBackLocked(ch *chat) bool {
	if ch.Play != nil || ch.Aside == nil || s.stories[ch.Aside.Story] == nil {
		return false
	}
	ch.Play, ch.Aside = ch.Aside, nil
	ch.Play.Watch = watchID + "." + strconv.FormatInt(s.clock.Now().UnixNano(), 36)
	// Clear what an ending of another play left.
	ch.Back, ch.Reached, ch.EndPost, ch.EndText, ch.EndButtons, ch.After = nil, nil, "", "", nil, nil
	return true
}

// saved is story.json.
type saved struct {
	Chats  map[string]*chat `json:"chats"`
	Outbox []addon.Held     `json:"outbox"`
}

// maxChats caps the chats kept.
const maxChats = 10000

// The tools: the commands, a press of a choice's buttons, the watch
// that takes typed answers, and the report of a post to a DM.
const (
	storyTool = "story"
	pickTool  = "pick"
	pressTool = "press"
	replyTool = "reply"
	dmTool    = "dm_sent"
)

// newServer loads the stories in cfg.StoryDir and the state saved in
// cfg.StateDir, and arms each playthrough's timer.
func newServer(cfg config, clk clock, logger *log.Logger) (*server, error) {
	s, st, err := openServer(cfg, clk, logger)
	if err != nil {
		return nil, err
	}
	s.finish(st)
	return s, nil
}

// openServer is the server before its stories are read: its saves are
// read, for finish to restore. The bot is answered from then on, so
// start-up stays within its wait however many packages there are.
func openServer(cfg config, clk clock, logger *log.Logger) (*server, saved, error) {
	s := &server{
		loaded: make(chan struct{}),
		cfg:    cfg, clock: clk,
		doc:     state.Open(cfg.StateDir, "story"),
		stories: map[string]*story.Story{}, asking: map[string]bool{}, ifBusy: map[string]bool{},
		chats:  map[string]*chat{},
		timers: map[string]stopper{}, flushers: map[string]stopper{},
		handoffs:   map[string]*handoff{},
		loc:        time.Local,
		mapDrawing: map[string]bool{}, mapWaits: map[string]mapWait{}, mapTurn: make(chan struct{}, 1),
		pictureLoads: map[string]bool{}, pictureWaits: map[string]mapWait{}, pictureTurn: make(chan struct{}, 1),
	}
	setAPKDir(filepath.Join(cfg.StateDir, "story-cache", "apk"))
	setMediaStore(filepath.Join(cfg.StateDir, mediaDir))
	setUnityLangDir(filepath.Join(cfg.StateDir, "story-cache", "unity-langs"))
	s.srv = addon.New(addon.Config{Name: "storyengine", Title: "Story engine", Tools: s.tools(), Now: clk.Now, Changed: s.saveLoaded, Reload: s.botReload})
	s.log = engineLogger{srv: s.srv, local: logger}
	var st saved
	if _, err := s.doc.Load(&st); err != nil {
		return nil, saved{}, err
	}
	return s, st, nil
}

// isLoaded reports whether finish is done.
func (s *server) isLoaded() bool {
	select {
	case <-s.loaded:
		return true
	default:
		return false
	}
}

// saveLoaded saves, once finish is done: before then there is nothing
// new, and the playthroughs aren't restored yet.
func (s *server) saveLoaded() {
	if s.isLoaded() {
		s.save()
	}
}

// finish reads the stories and restores the saves st, then lets the
// calls waiting on it through. The bot's log says when it starts and
// ends, and how long each folder and package took.
func (s *server) finish(st saved) {
	began := time.Now()
	s.log.Log("info", "reading the stories")
	s.loadStories()
	groups := map[string]bool{} // the chats of group playthroughs, saved before stories left groups
	oldMenus := map[string][]string{}
	for id, c := range st.Chats {
		if c != nil && validID(id, "c_") {
			s.chats[id] = c
			if c.Play != nil && c.Play.Group {
				groups[id] = true
			}
			if p := c.Play; p != nil {
				// signalbot holds editable posts in memory only: an
				// unfinished draft goes on in a new post, never an edit of
				// a post it forgot on its own restart.
				p.DraftPosts = nil
				mixed := p.Open && p.AskPost != "" && len(p.SpeechKeys) > 0
				if mixed {
					p.SpeechKeys = nil
				}
				if !mixed && !(p.hasLegacyMenuKeys() && !slices.Equal(s.wantKeys(p), p.Keys)) {
					continue
				}
				oldMenus[id] = p.Keys
				for i := range c.Held {
					stripLegacyMenuKeys(&c.Held[i].Op, oldMenus[id])
				}
			}
		}
	}
	// Their posts still in the outbox are not posted: Restore comes
	// before any op is queued, so they are left out of it.
	outbox := slices.DeleteFunc(st.Outbox, func(h addon.Held) bool {
		return groups[h.Op.Chat] && (h.Op.Op == "post" || h.Op.Op == "typing")
	})
	for i := range outbox {
		stripLegacyMenuKeys(&outbox[i].Op, oldMenus[outbox[i].Op.Chat])
	}
	s.srv.Restore(outbox)
	s.mu.Lock()
	s.moveSavesLocked()
	s.stopGroupsLocked()
	s.pruneAskedLocked()
	n := 0
	for id, c := range s.chats {
		s.putBackLocked(c)
		if p := c.Play; p != nil {
			p.UsedKeys = p.UsedKeys || len(p.Keys) > 0
			if len(p.Keys) > 0 && p.KeysRun == 0 {
				// Saved before keys were tied to a question, when the
				// saved keys were always the current ones. Every run
				// is at least 1, so no newer save has KeysRun 0.
				p.KeysRun, p.KeysStep = p.Run, p.Step
			}
			if s.stories[p.Story] == nil {
				s.log.Printf("a playthrough's story is missing; set aside")
				// As unwatchLocked does, but the bot hasn't said yet
				// whether it takes reply watches.
				s.queue(addon.Op{Op: "unwatch", Chat: id, Watch: p.watchName()})
				c.Play, c.Aside = nil, p
				continue
			}
			p = s.carryLocked(id, c, p) // an engine story's, onto the story read now
			n++
			if p.Open && p.AskPost != "" && len(p.SpeechKeys) == 0 {
				p.SpeechKeys = s.speechOptions(p)
			}
			refreshMenu := oldMenus[id] != nil || p.AskPost != "" && len(p.SpeechKeys) != 0 && !slices.Equal(s.wantKeys(p), p.Keys)
			if refreshMenu && !p.Paused && s.clock.Now().Before(p.Active.Add(postWindow)) {
				s.offerLocked(id, p, "")
			}
			s.armLocked(id, p)
		} else if a := c.After; a != nil {
			if s.stories[a.Story] == nil {
				c.After = nil
			} else {
				s.armAfterLocked(id, c)
			}
		}
		if len(c.Held) > 0 {
			s.armFlushLocked(id, c, s.clock.Now())
		}
	}
	s.unbuildLocked()
	for id, c := range s.chats { // parser game commands still waiting, sent now as no turn runs
		if c.Play != nil {
			s.ifNextLocked(id, c.Play)
		}
	}
	s.sweepIFLocked()
	s.mu.Unlock()
	s.log.Printf("started: %d stories, %d playthroughs, %d ops held", len(s.stories), n, len(outbox))
	s.log.Log("notice", fmt.Sprintf("ready: %d stories, %d playthroughs, in %s", len(s.stories), n, time.Since(began).Round(100*time.Millisecond)))
	close(s.loaded)
	s.save()
	s.mediaDaily()
}

// loadStories reads every .twee, .tw and .txt file in the story
// directory, then each folder story's variants, then those of each
// package file there (droppedIn), logging how many problems each story
// file has (folders and packages aren't checked: readVariants); a
// story that can't be parsed is left out, as is a second one with the
// same id, so a file beside a folder or package keeps its id. Each
// story's extra stories are stories too, those of a story's languages
// sharing a title.
func (s *server) loadStories() error {
	s.extras, s.extraOf, s.extraAt = map[string][]string{}, map[string]string{}, map[string]int{}
	s.texts = map[string]textStamp{}
	remote.newRun()
	entries, err := os.ReadDir(s.cfg.StoryDir)
	if err != nil {
		s.log.Printf("no stories: STORY_DIR can't be read (%v)", err)
		s.warnStoryAccess(err)
		return err
	}
	newStoryZips()
	defer oldStoryZips()
	files := map[string]string{} // the file each id was taken from
	scan := s.scanSteps(entries)
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if !e.IsDir() && isIF(ext) {
			scan.next(e.Name())
			id := cutID(cleanID(strings.TrimSuffix(e.Name(), ext)))
			s.loadOne(files, e.Name(), id, func() read {
				st, err := readIF(filepath.Join(s.cfg.StoryDir, e.Name()), id)
				return read{st: st, err: err}
			})
			continue
		}
		if e.IsDir() || ext != ".twee" && ext != ".txt" && ext != ".tw" {
			continue
		}
		scan.next(e.Name())
		id := strings.ToLower(strings.TrimSuffix(e.Name(), ext))
		path := filepath.Join(s.cfg.StoryDir, e.Name())
		s.loadOne(files, e.Name(), id, func() read { return checked(readStory(path, id)) })
	}
	s.loadInkAndTranslations(files, entries)
	top := maps.Clone(files) // the ids of story files here, read or not
	s.formerly, s.named = map[string][]string{}, map[[2]string]bool{}
	// packaged is the ids of stories read from a game's package, and appOf
	// the package id of the app of each that has one.
	packaged, appOf := map[string]bool{}, map[string]string{}
	load := func(label, in string, vs []variant, notes []string, began time.Time) { // in: the folder or package file a file's name is shown in
		for _, n := range notes {
			if strings.Contains(n, "can't be read as a package") || strings.Contains(n, "permission denied") || strings.HasSuffix(n, ": no story files in its assets/") || strings.HasSuffix(n, slimRemake) || isOnly32Note(n) {
				msg := strings.ReplaceAll(n, s.cfg.StoryDir+string(filepath.Separator), "")
				s.log.Log("warning", msg)
			}
			s.logIPhoneBeside(n)
		}
		if len(notes) > 0 {
			s.log.Printf("%s: %s; run storyengine check -v for details", label, plural(len(notes), "package note", "package notes"))
		}
		var ids []string
		var sts []*story.Story
		reads, hit := s.packageReads(vs, func() { s.reading(in) })
		for i, v := range vs {
			file := in + "/" + filepath.Base(v.file())
			if !s.loadOne(files, file, v.id, func() read { return reads[i] }) {
				continue
			}
			ids, sts = append(ids, v.id), append(sts, s.stories[v.id])
			packaged[v.id] = v.fromPackage()
			if v.app != nil {
				appOf[v.id] = v.app.id
			}
			for _, old := range append([]string{v.old}, v.older...) { // a file that remains keeps its saves, even if it can't be read
				if _, here := top[old]; old != "" && old != v.id && !here {
					s.formerly[old] = append(s.formerly[old], v.id)
				}
			}
		}
		shareTitle(ids, sts)
		s.readIn(in, len(vs), len(ids), began, hit)
	}
	apps := map[string]string{} // the game folder whose package each app is
	for _, e := range entries {
		if e.IsDir() {
			scan.next(e.Name())
			began := time.Now()
			vs, notes := scanFolder(filepath.Join(s.cfg.StoryDir, e.Name()), s.warnStoryAccess)
			load(fmt.Sprintf("story folder %q", e.Name()), e.Name(), vs, notes, began)
			if len(vs) > 0 && vs[0].app != nil && vs[0].app.id != "" {
				apps[vs[0].app.id] = e.Name()
			}
		}
	}
	ds, notes := droppedIn(s.cfg.StoryDir, apps, s.warnStoryAccess)
	scan.total = scan.done + 1 + len(ds) // those begun, and the packages
	for _, n := range notes {
		if strings.HasSuffix(n, slimRemake) || isOnly32Note(n) { // a slim copy of another version than its full package's, or a 32-bit iPhone app
			s.log.Log("warning", strings.ReplaceAll(n, s.cfg.StoryDir+string(filepath.Separator), ""))
		}
		s.logIPhoneBeside(n)
	}
	if len(notes) > 0 {
		s.log.Printf("story packages in the stories folder: %s; run storyengine check -v for details", plural(len(notes), "package note", "package notes"))
	}
	for _, d := range ds { // one at a time, so each package's files can go before the next is read
		name := filepath.Base(d.path)
		scan.next(name)
		if d.why != "" {
			s.log.Printf("story package %q: %s", name, d.why)
		}
		began := time.Now()
		vs, notes := scanPackage(d.path, d.id, s.warnStoryAccess)
		load(fmt.Sprintf("story package %q", name), name, vs, notes, began)
	}
	for _, id := range slices.Sorted(maps.Keys(s.stories)) { // StorySettings' "formerly:"
		for _, old := range s.stories[id].Formerly {
			if _, here := files[old]; !here && validStoryID(old) {
				s.formerly[old] = append(s.formerly[old], id)
				s.named[[2]string{old, id}] = true
			}
		}
	}
	addKnown(s.stories, knownGames, packaged, appOf)
	s.addExtras(files)
	for _, old := range slices.Sorted(maps.Keys(s.formerly)) { // an old id's extra stories' saves go to the new one's
		for _, id := range s.formerly[old] {
			for _, xid := range s.extras[id] {
				x := extraID(old, s.stories[id].Extras[s.extraAt[xid]].Place)
				if _, here := files[x]; !here && validStoryID(x) {
					s.formerly[x] = append(s.formerly[x], xid)
					if s.named[[2]string{old, id}] {
						s.named[[2]string{x, xid}] = true
					}
				}
			}
		}
	}
	if len(packaged) > 0 {
		s.log.Printf("stories from folders and packages aren't checked at start; run storyengine check for their problems")
	}
	scan.next("")
	s.shareExtraTitles()
	s.logReleased()
	s.gamesLocked()
	return nil
}

// logIPhoneBeside logs the note n if it says an iPhone package is left
// out for the Android one of its game.
func (s *server) logIPhoneBeside(n string) {
	if isIPhoneBesideNote(n) {
		s.log.Printf("%s", strings.ReplaceAll(n, s.cfg.StoryDir+string(filepath.Separator), ""))
	}
}

// loadInkAndTranslations adds the ink stories in the stories folder
// itself, whose entries are given, and the stories that translations
// beside the story files there make.
func (s *server) loadInkAndTranslations(files map[string]string, entries []os.DirEntry) {
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	vs, notes := looseVariants(s.cfg.StoryDir, names)
	for _, n := range notes {
		s.log.Printf("%s", strings.ReplaceAll(n, s.cfg.StoryDir+string(filepath.Separator), ""))
	}
	for _, v := range vs {
		if v.inkOwn != "" || v.fix != nil {
			file := v.file()
			if v.fix != nil {
				file = v.fix.path
			}
			s.loadOne(files, filepath.Base(file), v.id, func() read {
				r := checked(readOwn(v))
				r.text = textStamps([]variant{v}, "")[0]
				return r
			})
		}
	}
}

// scanSteps counts what loadStories reads of the stories folder's
// entries, for s.progress: each story file, folder and package, those
// packages counted by their entries until droppedIn finds them.
func (s *server) scanSteps(entries []os.DirEntry) *scanCount {
	c := &scanCount{progress: s.progress, done: -1}
	if c.progress == nil {
		return c
	}
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if e.IsDir() || isIF(ext) || ext == ".twee" || ext == ".txt" || ext == ".tw" || isPackage(e.Name()) {
			c.total++
		}
	}
	return c
}

// scanCount is how far loadStories is through the stories folder.
type scanCount struct {
	progress    func(done, total int, name string)
	done, total int
}

// next tells progress that the thing before is read and name is next;
// "" when all are read.
func (c *scanCount) next(name string) {
	c.done++
	if c.progress == nil {
		return
	}
	if name == "" {
		c.done = c.total
	}
	c.total = max(c.total, c.done)
	c.progress(c.done, c.total, name)
}

// gamesLocked works out s.game, from the list's entries and the extra
// stories. s.mu is held.
func (s *server) gamesLocked() {
	s.game = map[string]string{}
	for _, e := range s.entriesLocked() {
		for _, id := range e.ids {
			if _, extra := s.extraOf[id]; !extra {
				s.game[id] = e.ids[0]
			}
		}
	}
	for xid, id := range s.extraOf {
		s.game[xid] = cmp.Or(s.game[id], id)
	}
}

// foundLocked reports whether ch has reached an ending of story id's
// game: of the story, another language of it, its story if it is an
// extra story, or another of its extra stories, as an app's one flag
// counts an ending of any of them. s.mu is held.
func (s *server) foundLocked(ch *chat, id string) bool {
	if ch == nil {
		return false
	}
	if len(ch.Found[id]) > 0 {
		return true
	}
	g, ok := s.game[id]
	if !ok {
		return false
	}
	for other, ends := range ch.Found {
		if len(ends) > 0 && s.game[other] == g {
			return true
		}
	}
	return false
}

// warnStoryAccess reports filesystem permission failures to signalbot.
// Use the path error, not a parser's error message, which may quote story text.
func (s *server) warnStoryAccess(err error) {
	if !errors.Is(err, fs.ErrPermission) {
		return
	}
	line := "permission denied reading story files"
	var path *fs.PathError
	if errors.As(err, &path) {
		line += fmt.Sprintf(" (%s %q)", path.Op, path.Path)
	}
	line += "; check STORY_DIR, file permissions and directory traversal permissions for the bot's user"
	s.log.Log("warning", line)
}

// loadOne adds story id, from file, as read reads it, to s.stories,
// unless its id is bad or files has it; it is true if it was added.
func (s *server) loadOne(files map[string]string, file, id string, readIt func() read) bool {
	if !validStoryID(id) {
		s.log.Printf("story file %q left out: its name must be letters, digits, -, _ and .", file)
		return false
	}
	if first, ok := files[id]; ok {
		s.log.Printf("story file %q left out: %q has the same story id", file, first)
		return false
	}
	files[id] = file
	r := readIt()
	if r.err != nil {
		s.log.Printf("story %s left out: it can't be read; run storyengine check", id)
		s.warnStoryAccess(r.err)
		return false
	}
	if r.problems > 0 {
		s.log.Printf("story %s: %d problems; run storyengine check", id, r.problems)
	}
	s.stories[id] = r.st
	s.texts[id] = r.text
	return true
}

// read is a story file read and checked: the story, its number of
// problems, or the error reading it; a package's story has a stamp of
// its text's sources too.
type read struct {
	st       *story.Story
	problems int
	err      error
	text     textStamp
}

// checked is st read and checked.
func checked(st *story.Story, err error) read {
	if err != nil {
		return read{err: err}
	}
	return read{st: st, problems: len(story.Check(st))}
}

// readVariants reads each of a folder's or package's variants, as many
// at once as there are CPUs: each language is read on its own, and
// reading them one by one can outlast the bot's wait for the engine to
// start. They are not checked: story.Check over a game's every language
// costs more than reading it, so storyengine check reports their problems.
func readVariants(vs []variant) []read {
	reads := make([]read, len(vs))
	sem := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, v := range vs {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			st, err := readVariant(v)
			reads[i] = read{st: st, err: err}
		})
	}
	wg.Wait()
	return reads
}

// addExtras adds each story's extra stories to s.stories, after every
// story is read, so a story file or folder keeps its id from an extra
// story that would have it; files is the file each id was taken from.
func (s *server) addExtras(files map[string]string) {
	for _, id := range slices.Sorted(maps.Keys(s.stories)) {
		st := s.stories[id]
		for i, x := range st.Extras {
			xid := extraID(id, x.Place)
			switch first, taken := files[xid]; {
			case !validStoryID(xid):
				s.log.Printf("story %s: its extra story %d left out: the story's id is too long for it", id, x.Place)
			case taken:
				s.log.Printf("story %s: its extra story %d left out: %q has its id, %s", id, x.Place, first, xid)
			default:
				files[xid] = files[id]
				s.stories[xid] = st.Extra(i)
				s.extras[id] = append(s.extras[id], xid)
				s.extraOf[xid] = id
				s.extraAt[xid] = i
			}
		}
	}
}

// extraID is the id of story id's extra story n (from 1): id with
// ".extra" and n before its language code, if it ends in one, as
// mygame.extra1_en for mygame_en, else after it, relay.extra1.
func extraID(id string, n int) string {
	tail := ".extra" + strconv.Itoa(n)
	if _, ok := langOf(id); ok {
		i := strings.LastIndexAny(id, "_.")
		return id[:i] + tail + id[i:]
	}
	return id + tail
}

// shareExtraTitles gives the extra stories of a story's languages, those
// with one title and in one place in their StoryExtras, one title, as
// shareTitle does, so they are listed as one, as their stories are; it
// logs an extra story titled like another story.
func (s *server) shareExtraTitles() {
	same := map[string][]string{} // by the story's title and the place
	for _, xid := range slices.Sorted(maps.Keys(s.extraOf)) {
		id := s.extraOf[xid]
		k := s.stories[id].Title + "\x00" + strconv.Itoa(s.stories[id].Extras[s.extraAt[xid]].Place)
		same[k] = append(same[k], xid)
	}
	for _, ids := range same {
		sts := make([]*story.Story, len(ids))
		for i, id := range ids {
			sts[i] = s.stories[id]
		}
		shareTitle(ids, sts)
	}
	// An extra story titled like a story not of its own languages makes
	// both hard to start by title: say so.
	for _, xid := range slices.Sorted(maps.Keys(s.extraOf)) {
		for _, id := range slices.Sorted(maps.Keys(s.stories)) {
			if st := s.stories[id]; st.Title == s.stories[xid].Title && s.extraOf[id] != s.extraOf[xid] &&
				(s.extraOf[id] == "" || s.stories[s.extraOf[id]].Title != s.stories[s.extraOf[xid]].Title) {
				s.log.Printf("story %s: its title, %q, is story %s's too: /story with it asks which", xid, s.stories[xid].Title, id)
				break
			}
		}
	}
}

// readStory parses the story file at path.
func readStory(path, id string) (*story.Story, error) {
	return readOwn(variant{id: id, title: id, twee: path})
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
	outbox := s.srv.Outbox()
	for i := range outbox {
		if op := &outbox[i].Op; op.Video != nil {
			s.withoutVideoLocked(op)
		}
	}
	data, err := json.Marshal(saved{Chats: s.chats, Outbox: outbox})
	if err != nil {
		s.log.Printf("saving failed: %v", err)
		data, err = s.savableLocked(outbox)
	}
	s.mu.Unlock()
	if err == nil {
		err = s.doc.Save(json.RawMessage(data))
	}
	if err != nil {
		s.log.Printf("saving failed: %v", err)
	}
}

// savableLocked is story.json where a chat can't be written: that one as
// last saved, the others as they are. s.mu is held.
func (s *server) savableLocked(outbox []addon.Held) ([]byte, error) {
	var old, now struct {
		Chats  map[string]json.RawMessage `json:"chats"`
		Outbox []addon.Held               `json:"outbox"`
	}
	if _, err := s.doc.Load(&old); err != nil {
		return nil, err
	}
	now.Chats, now.Outbox = map[string]json.RawMessage{}, outbox
	for id, ch := range s.chats {
		if b, err := json.Marshal(ch); err == nil {
			now.Chats[id] = b
		} else if b, ok := old.Chats[id]; ok {
			now.Chats[id] = b
		}
	}
	return json.Marshal(now)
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

// The texts of a list's post: the list, and the language menu of the
// story whose title it is given.
const (
	listText = "📚 Pick a story:"
	menuText = "🌐 Pick a language for %s:"
)

// entry is a line of the story list: a story, or a story in several
// languages, its variants.
type entry struct {
	title string   // the stories' title
	label string   // its button's label
	ids   []string // its stories in id order: one, or the variants
	codes []string // the variants' languages, as ids; nil for one story
	alone bool     // one story whose title another has, labelled with its id
	cat   string   // the heading it is listed under; "" for all when no story has a category
}

// otherHeading is the heading of the stories with no category, always
// the last; a category written so, case aside, is none.
const otherHeading = "Other"

// heading is category c as a heading: otherHeading for none.
func heading(c string) string {
	if c == "" || strings.EqualFold(c, otherHeading) {
		return otherHeading
	}
	return c
}

// categoryOf is the heading stories ids, a story's languages, are listed
// under, the one most of them have, on a tie the English one's, else the
// first one's, and all of theirs, sorted, each once.
func categoryOf(stories map[string]*story.Story, ids []string) (string, []string) {
	n := map[string]int{}
	var hs []string // the stories' headings, as ids has them
	best := ""
	for _, id := range ids {
		st := stories[id]
		if st == nil {
			continue
		}
		h := heading(st.Category)
		n[h]++
		hs = append(hs, h)
		if code, _ := langOf(id); best == "" || code == "en" {
			best = h
		}
	}
	for _, h := range hs {
		if n[h] > n[best] {
			best = h
		}
	}
	return best, slices.Sorted(maps.Keys(n))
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
	// By id, but each extra story just after its story.
	key := func(id string) string {
		if of, ok := s.extraOf[id]; ok {
			return of + "\x00" + id
		}
		return id
	}
	sort.Slice(ids, func(i, j int) bool { return key(ids[i]) < key(ids[j]) })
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
		title := displayTitle(t)
		e := &entry{title: title, label: clamp(title, 31)}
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
		title = displayTitle(title)
		label := clamp(cmp.Or(title, id), 31)
		if alone[id] {
			label = labelWithID(title, id)
		}
		e := entry{title: title, label: label, ids: []string{id}, alone: alone[id]}
		if code, ok := langOf(id); ok && !e.alone { // a group of one: its flag's menu has its language
			e.codes = []string{code}
		}
		out = append(out, e)
	}
	return s.byReleaseLocked(out)
}

// block is a story's entry in the list, with its extra stories', and its
// release date.
type block struct {
	es   []entry
	date time.Time
}

// byReleaseLocked is es ordered by release date, oldest first, each
// story with its extra stories just after it; stories with no date come
// after those with one, in es's order. An entry's date is its earliest
// variant's (releasedLocked). Then, if stories have categories, they are
// grouped under their headings (byCategoryLocked). s.mu is held.
func (s *server) byReleaseLocked(es []entry) []entry {
	var blocks []*block
	of := map[string]*block{} // by story id, for its extra stories to join
	var extras []entry
	for _, e := range es {
		if _, ok := s.extraOf[e.ids[0]]; ok {
			extras = append(extras, e)
			continue
		}
		b := &block{es: []entry{e}, date: s.releasedLocked(e)}
		blocks = append(blocks, b)
		for _, id := range e.ids {
			of[id] = b
		}
	}
	for _, e := range extras { // an extra story with its story, else on its own, undated
		if b := of[s.extraOf[e.ids[0]]]; b != nil {
			b.es = append(b.es, e)
		} else {
			blocks = append(blocks, &block{es: []entry{e}})
		}
	}
	slices.SortStableFunc(blocks, func(a, b *block) int {
		if a.date.IsZero() || b.date.IsZero() {
			return cmp.Compare(boolInt(a.date.IsZero()), boolInt(b.date.IsZero()))
		}
		return a.date.Compare(b.date)
	})
	s.byCategoryLocked(blocks)
	out := make([]entry, 0, len(es))
	for _, b := range blocks {
		out = append(out, b.es...)
	}
	return out
}

// byCategoryLocked groups blocks, each a story and its extra stories in
// order of release, by their story's heading (categoryOf), each entry's
// cat set to it: the headings by their first story, otherHeading last,
// each one's stories in blocks' order, but otherHeading's by title. If no story has a category, it
// leaves them as they are. s.mu is held.
func (s *server) byCategoryLocked(blocks []*block) {
	if !slices.ContainsFunc(slices.Collect(maps.Values(s.stories)), func(st *story.Story) bool { return heading(st.Category) != otherHeading }) {
		return
	}
	rank := map[string]int{otherHeading: len(blocks)}
	for _, b := range blocks {
		h, _ := categoryOf(s.stories, b.es[0].ids)
		if _, ok := rank[h]; !ok {
			rank[h] = len(rank) - 1
		}
		for i := range b.es {
			b.es[i].cat = h
		}
	}
	slices.SortStableFunc(blocks, func(a, b *block) int {
		if c := cmp.Compare(rank[a.es[0].cat], rank[b.es[0].cat]); c != 0 || a.es[0].cat != otherHeading {
			return c
		}
		return cmp.Compare(strings.ToLower(cmp.Or(a.es[0].title, a.es[0].ids[0])), strings.ToLower(cmp.Or(b.es[0].title, b.es[0].ids[0])))
	})
}

// releasedLocked is e's release date: its earliest variant's that has
// one, zero if none has. s.mu is held.
func (s *server) releasedLocked(e entry) time.Time {
	var t time.Time
	for _, id := range e.ids {
		if r := s.stories[id].Released; !r.IsZero() && (t.IsZero() || r.Before(t)) {
			t = r
		}
	}
	return t
}

// boolInt is 1 for true, 0 for false.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// logReleased logs each entry of the story list whose stories, a
// story's languages, have release dates that differ, as it is listed by
// the earliest, or categories that differ, as it is listed under the one
// most have (categoryOf). An extra story, which has its story's dates, isn't
// logged again.
func (s *server) logReleased() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.entriesLocked() {
		if _, extra := s.extraOf[e.ids[0]]; extra {
			continue
		}
		if d := releaseDates(s.stories, e.ids); len(d) > 1 {
			s.log.Printf("story %s: its languages' release dates differ (%s): listed by the earliest", e.ids[0], strings.Join(d, ", "))
		}
		if h, all := categoryOf(s.stories, e.ids); len(all) > 1 {
			s.log.Printf("story %s: its languages' categories differ (%s): listed under %q", e.ids[0], quoteAll(all), h)
		}
	}
}

// quoteAll is ss quoted, a comma between two.
func quoteAll(ss []string) string {
	q := make([]string, len(ss))
	for i, v := range ss {
		q[i] = strconv.Quote(v)
	}
	return strings.Join(q, ", ")
}

// releaseDates is the release dates of stories ids, as 2006-01-02,
// sorted, each once.
func releaseDates(stories map[string]*story.Story, ids []string) []string {
	var out []string
	for _, id := range ids {
		if st := stories[id]; st != nil && !st.Released.IsZero() {
			out = append(out, st.Released.Format(time.DateOnly))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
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

// langChoice is the entry of es that id is a language of, when that
// entry has more than one language; ok is false otherwise.
func langChoice(es []entry, id string) (entry, bool) {
	for _, e := range es {
		if len(e.codes) > 1 && slices.Contains(e.ids, id) {
			return e, true
		}
	}
	return entry{}, false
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

// quotes are the marks a story's name may be typed between, a phone's
// curly ones and guillemets among them.
const quotes = "\"“”„«»‘’"

// unquote is s without a pair of quotes around it.
func unquote(s string) string {
	r := []rune(s)
	if len(r) >= 2 && strings.ContainsRune(quotes, r[0]) && strings.ContainsRune(quotes, r[len(r)-1]) {
		return strings.TrimSpace(string(r[1 : len(r)-1]))
	}
	return s
}

// splitQuoted is arg as a quoted name and the word after it, if it is
// one; else "" and "".
func splitQuoted(arg string) (name, word string) {
	first, n := utf8.DecodeRuneInString(arg)
	j := strings.LastIndexFunc(arg, func(r rune) bool { return strings.ContainsRune(quotes, r) })
	if !strings.ContainsRune(quotes, first) || j < n {
		return "", ""
	}
	_, m := utf8.DecodeRuneInString(arg[j:])
	if word = strings.TrimSpace(arg[j+m:]); strings.ContainsFunc(word, unicode.IsSpace) {
		return "", ""
	}
	return strings.TrimSpace(arg[n:j]), word
}

// lastWord is arg split before its last word; "" and "" if it is one.
func lastWord(arg string) (rest, word string) {
	i := strings.LastIndexFunc(arg, unicode.IsSpace)
	if i <= 0 {
		return "", ""
	}
	_, n := utf8.DecodeRuneInString(arg[i:])
	return strings.TrimSpace(arg[:i]), arg[i+n:]
}

// resolveLocked is the story /story arg names, for ch: one by its id; or
// by its title, in any case and spacing, perhaps quoted, with a language
// code after it, outside the quotes, else the one on or in ch's
// language; or by its list name "Title (id)". code is the language
// named, and why is why arg names none it can start; id and why are both
// "" if arg names no story. s.mu is held.
func (s *server) resolveLocked(ch *chat, arg string) (id, code, why string) {
	name := unquote(arg)
	if id := strings.ToLower(name); s.stories[id] != nil {
		return id, "", ""
	}
	es := s.entriesLocked()
	var found []entry
	if title, word := splitQuoted(arg); word != "" {
		if l, ok := findLang(word); ok {
			found, code = titled(es, title), l.code
		}
		if len(found) == 0 {
			found, code = titled(es, name), ""
		}
	} else if found = titled(es, name); len(found) == 0 {
		if title, word := lastWord(arg); word != "" {
			if l, ok := findLang(word); ok {
				found, code = titled(es, unquote(title)), l.code
			}
		}
	}
	if len(found) == 0 {
		for _, e := range es {
			tail := " (" + e.ids[0] + ")"
			if n := len(name) - len(tail); e.alone && n > 0 && strings.EqualFold(name[n:], tail) && fold(name[:n]) == fold(e.title) {
				return e.ids[0], "", ""
			}
		}
		return "", "", ""
	}
	g := slices.IndexFunc(found, func(e entry) bool { return e.codes != nil })
	switch {
	case g >= 0 && code == "":
		if ch.Play != nil && slices.Contains(found[g].ids, ch.Play.Story) {
			return ch.Play.Story, "", ""
		}
		return variantOf(ch, found[g]), "", ""
	case g >= 0:
		e := found[g]
		if i := slices.Index(e.codes, code); i >= 0 {
			return e.ids[i], code, ""
		}
		return "", "", e.title + " is in: " + strings.Join(slices.Sorted(slices.Values(e.codes)), ", ") + "."
	case len(found) > 1:
		var ids []string
		for _, e := range found {
			ids = append(ids, "/story "+e.ids[0])
		}
		return "", "", fmt.Sprintf("%d stories have that title: %s", len(found), strings.Join(ids, " · "))
	}
	if c, _ := langOf(found[0].ids[0]); code != "" && c != code {
		return "", "", found[0].title + " is in one language only."
	}
	return found[0].ids[0], "", ""
}

// titled is the entries of es with title name, in any case and spacing;
// if none has it, those of built-in games whose app names them name
// (shortTitle), as their title was before they took their full one.
func titled(es []entry, name string) []entry {
	f := fold(name)
	if f == "" {
		return nil
	}
	var out []entry
	for _, e := range es {
		if fold(e.title) == f {
			out = append(out, e)
		}
	}
	if len(out) > 0 {
		return out
	}
	for _, e := range es {
		if short := shortTitle(knownGames, e.title); short != "" && fold(short) == f {
			out = append(out, e)
		}
	}
	return out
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
	if len(rows) > 5 && !packRows(&rows, 5) {
		return nil
	}
	return rows
}

// listResult is the stories there are, after lead: where c's chat shows
// buttons, and they fit in a message, a button for each, by its title,
// that starts it; else storyListLocked. A list with a story in several
// languages is a post of its own, so its flag can open its language menu
// in place, and the answer is lead alone.
func (s *server) listResult(c *addon.Context, lead string) addon.Result {
	s.mu.Lock()
	var ch *chat
	if len(codesOf(s.entriesLocked())) > 0 {
		ch = s.chatLocked(c.Chat)
	}
	op, flags := s.listOpLocked(c, ch, "")
	if flags {
		op.Chat = c.Chat
		id := s.queueLoud(op)
		if id != "" {
			ch.ListPost, ch.Lists = id, ch.Lists+1
		}
		text := s.storyListLocked()
		s.mu.Unlock()
		if id == "" {
			return addon.Text(lead + text)
		}
		s.save()
		if lead = strings.TrimSpace(lead); lead == "" {
			return addon.Result{}
		}
		return addon.Text(lead)
	}
	s.mu.Unlock()
	r := addon.Text(lead + op.Text)
	if op.Buttons != nil {
		r.Meta = &addon.ResultMeta{Buttons: op.Buttons, OnPress: pressTool}
	}
	return r
}

// listOpLocked is the list as a post op for c's chat, after lead: with a
// button for each story, as listResult has them, where the chat shows
// buttons and they fit (OnPress press), else storyListLocked's text. flags is
// whether its buttons have a language flag, for list ch.Lists+1: the
// post's ID then goes in ch's ListPost, and ch.Lists counts it, once it
// is queued. ch may be nil where no story is in several languages. s.mu
// is held.
func (s *server) listOpLocked(c *addon.Context, ch *chat, lead string) (op addon.Op, flags bool) {
	es := s.entriesLocked()
	var rows [][]addon.Button
	if c.Buttons && len(es) > 0 {
		n := 0
		if ch != nil {
			n = ch.Lists + 1
		}
		rows = pickerRows(c, cmp.Or(c.Network, s.srv.Network()), ch, n, es)
	}
	if rows == nil {
		return addon.Op{Op: "post", Chat: c.Chat, Text: lead + s.storyListLocked()}, false
	}
	return addon.Op{Op: "post", Chat: c.Chat, Text: lead + listTextOf(es), Buttons: rows, OnPress: pressTool}, ch != nil && len(codesOf(es)) > 0
}

// listTextOf is the text of a list post of es's buttons: listText, then,
// if the stories have categories, a line for each heading, in bold, with
// the labels of the buttons under it.
func listTextOf(es []entry) string {
	var b strings.Builder
	b.WriteString(listText)
	for i, e := range es {
		switch {
		case e.cat == "":
			return listText
		case i == 0 || es[i-1].cat != e.cat:
			fmt.Fprintf(&b, "\n%s %s", bold(e.cat+":"), e.label)
		default:
			fmt.Fprintf(&b, " · %s", e.label)
		}
	}
	return b.String()
}

// bold is h in bold, or as it is if it has a mark a post reads as
// markup, which would undo the bold.
func bold(h string) string {
	if strings.ContainsAny(h, "*_~`|") {
		return h
	}
	return "**" + h + "**"
}

// relistLocked sends chat's latest list post its list again, as ch's
// language now has it. s.mu is held.
func (s *server) relistLocked(c *addon.Context, ch *chat) {
	if ch.ListPost == "" {
		return
	}
	es := s.entriesLocked()
	rows := pickerRows(c, cmp.Or(c.Network, s.srv.Network()), ch, ch.Lists, es)
	if len(rows) == 0 {
		return
	}
	s.queue(addon.Op{Op: "buttons", Chat: c.Chat, Post: ch.ListPost, Text: listTextOf(es), Buttons: rows})
}

// pickerRows is the buttons of list n of es for c's chat, on
// network: a row for each story, its title beside its own flag, or where
// the chat takes fewer rows, packed into those (packList); nil if they
// don't fit.
func pickerRows(c *addon.Context, network string, ch *chat, n int, es []entry) [][]addon.Button {
	most, maxRows := buttonLimits(c, network)
	rows := listRows(ch, n, es)
	total := 0
	for _, row := range rows {
		total += len(row)
	}
	if total > most || len(rows) > maxRows && !packList(&rows, es, maxRows) {
		return nil
	}
	return rows
}

// buttonLimits is the most buttons a message in c's chat, on network, can
// hold, and the most rows of them: those the context gives, else those of
// an older bot, whose context has none.
func buttonLimits(c *addon.Context, network string) (total, rows int) {
	rows = 5
	if network == "telegram" {
		rows = 25
	}
	return cmp.Or(c.MaxButtons, 25), cmp.Or(c.ButtonRows, rows)
}

// packList is packRows for the list's rows, one for each entry of es:
// if the stories have categories, a row holds only entries of one
// heading, at most per of them and 5 buttons, the fewest per for which
// they fit in most rows, else as packRows has them.
func packList(rows *[][]addon.Button, es []entry, most int) bool {
	if len(es) == 0 || es[0].cat == "" {
		return packRows(rows, most)
	}
	in := *rows
	for per := 1; per <= 5; per++ {
		var out [][]addon.Button
		fits := true
		for i := 0; i < len(in) && fits; {
			row := in[i]
			j := i + 1
			for ; j < len(in) && j-i < per && es[j].cat == es[i].cat && len(row)+len(in[j]) <= 5; j++ {
				row = append(slices.Clip(row), in[j]...)
			}
			out, i = append(out, row), j
			fits = len(row) <= 5 && len(out) <= most
		}
		if fits {
			*rows = out
			return true
		}
	}
	return packRows(rows, most)
}

// packRows puts more than most rows into at most most rows of at most 5
// buttons, in order; false if they don't fit.
func packRows(rows *[][]addon.Button, most int) bool {
	in := *rows
	per := (len(in) + most - 1) / most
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

// storyListLocked is /story's answer with no story on: a line for each story,
// a story in several languages with its codes, under its heading, in
// bold, if the stories have categories, and how to start one. s.mu is
// held.
func (s *server) storyListLocked() string {
	if len(s.stories) == 0 {
		return statusLine("There are no stories yet: the bot's owner adds them to its stories folder.")
	}
	es := s.entriesLocked()
	var b strings.Builder
	b.WriteString("📚 Stories:")
	for i, e := range es {
		if e.cat != "" && (i == 0 || es[i-1].cat != e.cat) {
			fmt.Fprintf(&b, "\n\n%s", bold(e.cat))
		}
		fmt.Fprintf(&b, "\n%s", listName(e))
	}
	b.WriteString("\n\nTo start, type:\n/story name")
	return b.String()
}

// listName is e's name in the list without buttons: its title, or its
// id if it has none; one alone with a shared title, "Title (id)".
func listName(e entry) string {
	if e.alone {
		return e.title + " (" + e.ids[0] + ")"
	}
	return cmp.Or(e.title, e.ids[0])
}

// tools are the engine's tools, all for the bot alone: none is offered to
// the model.
func (s *server) tools() []addon.Tool {
	ts := s.toolList()
	for i, t := range ts {
		call := t.Call
		ts[i].Call = func(ctx context.Context, c *addon.Context, args json.RawMessage) (addon.Result, error) {
			if t.Name == storyTool || t.Name == pickTool {
				if !s.isLoaded() {
					return addon.Text(statusLine(loadingText)), nil
				}
			}
			select {
			case <-s.loaded:
				return call(ctx, c, args)
			case <-ctx.Done():
				return addon.Result{}, ctx.Err()
			}
		}
	}
	return ts
}

// statusLine gives engine notices the same styling as system lines in stories.
func statusLine(text string) string {
	return styled("[" + text + "]")
}

// Shared command and button handlers return plain text for button popups.
// Style the inactive-story notices only when sending a chat reply.
func commandNotice(text string) string {
	switch text {
	case noStoryText, noStoryPickText:
		return statusLine(text)
	}
	return text
}

const (
	noStoryText     = "No story is on. /story lists them."
	noStoryPickText = "No story is on. Send /story to see them."
)

// loadingText answers a command before the stories are read.
const loadingText = "The stories are still loading; try again in a minute."

// toolList is the engine's tools as they run once the stories are read.
func (s *server) toolList() []addon.Tool {
	bot := []string{"bot"}
	args := json.RawMessage(`{"type":"object","properties":{"args":{"type":"string"}}}`)
	return []addon.Tool{
		{Name: storyTool, Description: "/story: list the stories, or start, resume, stop, restart or reset one, show its map, contacts or evidence, or show a parser game's status line.", Schema: args, Visibility: bot, Call: s.storyCommand},
		{Name: pickTool, Description: "/pick a: choose what happens next.", Schema: args, Visibility: bot, Call: s.pickCommand},
		{Name: pressTool, Description: "A press of a choice's buttons.", Schema: json.RawMessage(`{"type":"object","properties":{"press":{"type":"string"}},"required":["press"]}`), Visibility: bot, Call: s.press},
		{Name: replyTool, Description: "A typed answer to the story: the model decides which choice it picks.", Schema: json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"}}}`), Visibility: bot, Call: s.reply},
		{Name: dmTool, Description: "A report of a post to a DM: whether it went.", Schema: json.RawMessage(`{"type":"object","properties":{"op":{"type":"string"},"chat":{"type":"string"},"sent":{"type":"boolean"},"reason":{"type":"string"}},"required":["op","sent"]}`), Visibility: bot, Call: s.dmReport},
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

// queue adds op to the outbox, a post silent: the reader's phone buzzes
// only for the first post after a wait (queueLoud). It is the op's ID.
func (s *server) queue(op addon.Op) string {
	op.Silent = op.Op == "post"
	return s.queueLoud(op)
}

// queueLoud adds op to the outbox as it is, once the chat may post it
// (gateLocked). s.mu is held.
func (s *server) queueLoud(op addon.Op) string {
	id := s.gateLocked(op)
	if op.Op == "post" {
		s.scrolledLocked(op.Chat)
	}
	return id
}

// send adds op to the outbox now.
func (s *server) send(op addon.Op) string {
	ids, err := s.srv.QueueIDs(op)
	if err != nil {
		s.log.Printf("an op was refused: %v", err)
		return ""
	}
	return ids[0]
}

// checkFiles is "storyengine check [-v|-vv] [FILE…]": each file's
// problems, to out. The stories folder itself is checked as the bot reads
// it, each story, folder and package in it on its own. A folder story, or
// a file of one, is checked in each language, or that file's. With no
// flag, only what can't be played is shown, with a line for each story:
// its title, languages and how many notes -v would show; -v (or
// --verbose) shows every note, passages no path reaches a block at a
// time; -vv each of those on a line of its own, with what was derived
// from a package and each story's pace. A flag may come anywhere among
// the files ("./-v" names a file of that name). It exits 1 if a story
// can't be played; notes alone don't fail it.
func checkFiles(args []string, out io.Writer) int {
	level, quiet := 0, false
	paths := slices.DeleteFunc(slices.Clone(args), func(a string) bool {
		switch a {
		case "-v", "--verbose":
			level = max(level, 1)
		case "-vv":
			level = 2
		case progressQuiet:
			quiet = true
		default:
			return false
		}
		return true
	})
	bar := newProgress("check", quiet)
	log := &checkLog{out: bar.Wrap(out), level: level, bar: bar}
	code := checkPaths(paths, level == 2, log)
	bar.End()
	if code == 2 {
		return code
	}
	if level == 0 {
		log.summary()
	}
	if log.crit > 0 {
		return 1
	}
	return 0
}

// checkPaths is checkFiles's work, each passage no path reaches on a
// line of its own if each is set.
func checkPaths(paths []string, each bool, out io.Writer) int {
	if len(paths) == 0 {
		paths = []string{"."}
	}
	var expanded []string
	dropped := map[string]bool{} // a package in a folder of them, read as if in the stories folder
	for _, p := range paths {
		ps := inStoriesFolder(p)
		if len(ps) > 1 || len(ps) == 1 && ps[0] != p {
			if entries, err := os.ReadDir(p); err == nil && !isStoriesFolder(p) && packagesOnly(entries) {
				for _, q := range ps {
					dropped[q] = true
				}
			}
		}
		expanded = append(expanded, ps...)
	}
	paths = expanded
	if len(paths) == 0 {
		fmt.Fprintln(out, "usage: storyengine check [-v|-vv] [-q] [FILE…]")
		return 2
	}
	code := 0
	l, _ := out.(*checkLog)
	l.weigh(paths)
	for i, path := range paths {
		l.begin()
		l.checking(i, path)
		code = max(code, checkPath(path, dropped[path], each, out))
		l.end(path)
	}
	return code
}

// checkPath is checkPaths's work on one path: a story, a folder story or
// a package; a dropped one is in a folder of packages, and read as one
// in the stories folder is.
func checkPath(path string, dropped, each bool, out io.Writer) int {
	if st, err := os.Stat(path); err == nil && (st.IsDir() || isPackage(path)) {
		vs, notes := packageVariants(path)
		if dropped && !st.IsDir() {
			vs, notes = droppedVariants(filepath.Dir(path), path)
		}
		return checkVariants(path, vs, notes, each, out)
	}
	if wrong := wrongExports(filepath.Dir(path), []string{filepath.Base(path)}, nil); len(wrong) > 0 {
		critical(out, "%s\n", wrong[0])
		return 1
	}
	id := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if dir := filepath.Dir(path); !isStoriesFolder(dir) { // a folder's file may be left out of its story: an older copy, or one beside a game
		_, notes := scanFolder(dir)
		for _, n := range notes {
			if strings.HasPrefix(n, filepath.Join(dir, filepath.Base(path))+": ") {
				fmt.Fprintln(out, n)
			}
		}
	}
	vs, notes := fileVariants(path)
	for _, n := range notes {
		fmt.Fprintln(out, n)
	}
	code := 0
	for _, v := range vs {
		v.title = id
		st, err := readOwn(v)
		code = max(code, report(v.label(), st, err, each, out))
	}
	return code
}

// checkLog is check's output, out, at a level: 0 shows only critical
// lines, counting the rest; 1 and 2 show all.
type checkLog struct {
	out                  io.Writer
	level                int
	stories, crit, notes int
	partial              bool // the last line written had no newline yet
	games                int  // paths checked
	failed               int  // paths with a story that can't be played
	// the path being checked: its title and its counts when it began
	title                            string
	startStories, startCrit, startNt int
	// bar is the progress bar, nil if none is drawn: each path has a
	// share of it by its size (weights), and each of its stories an
	// equal part of that; lo and hi are the share of the path being
	// checked, named name.
	bar      *progress
	weights  []float64
	lo, hi   float64
	pathName string
}

// weigh gives each of paths its share of the bar, by its size.
func (l *checkLog) weigh(paths []string) {
	if l == nil || l.bar == nil {
		return
	}
	total := 0.0
	for _, p := range paths {
		size := int64(0)
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			size, _ = treeSize(p)
		} else if err == nil {
			size = info.Size()
		}
		l.weights = append(l.weights, float64(max(size, 1)))
		total += float64(max(size, 1))
	}
	for i := range l.weights {
		l.weights[i] /= total
	}
}

// checking moves the bar to the path at i of those weighed.
func (l *checkLog) checking(i int, path string) {
	if l == nil || l.bar == nil || i >= len(l.weights) {
		return
	}
	l.lo = l.hi
	l.hi = l.lo + l.weights[i]
	l.pathName = filepath.Base(path)
	l.bar.Stage(l.pathName+": reading", l.lo, l.lo)
}

// story moves the bar to the story at of the path's of: being checked.
func (l *checkLog) story(at, of int) {
	if l == nil || l.bar == nil || of == 0 {
		return
	}
	part := (l.hi - l.lo) / float64(of)
	l.bar.Stage(fmt.Sprintf("%s: checking %d of %d", l.pathName, min(at+1, of), of), l.lo+part*float64(at), l.lo+part*float64(at+1))
}

// begin starts a path's line at level 0.
func (l *checkLog) begin() {
	if l == nil {
		return
	}
	l.title = ""
	l.startStories, l.startCrit, l.startNt = l.stories, l.crit, l.notes
}

// setTitle names the path being checked, if a story in it has a title
// and it has none yet.
func (l *checkLog) setTitle(title string) {
	if l != nil && l.title == "" {
		l.title = title
	}
}

// end writes, at level 0, the line for path: its title, how many
// languages it has, whether each can be played, and its notes.
func (l *checkLog) end(path string) {
	if l == nil || l.level > 0 {
		return
	}
	langs, crit, notes := l.stories-l.startStories, l.crit-l.startCrit, l.notes-l.startNt
	if langs == 0 && crit == 0 {
		return // nothing in it to play, and nothing wrong
	}
	l.games++
	title := l.title
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	var parts []string
	if langs > 0 {
		parts = append(parts, plural(langs, "language", "languages"))
	}
	if crit > 0 {
		l.failed++
		parts = append(parts, plural(crit, "error", "errors")+" above")
	}
	if notes > 0 {
		parts = append(parts, plural(notes, "note", "notes"))
	}
	fmt.Fprintf(l.out, "%s — %s\n", title, strings.Join(parts, ", "))
}

// plural is n and one, or n and many.
func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Write is a note: shown at level 1 or more, else counted, a line at a
// time, but for a story's "ok" line.
func (l *checkLog) Write(p []byte) (int, error) {
	if l.level > 0 {
		return l.out.Write(p)
	}
	for _, line := range strings.SplitAfter(string(p), "\n") {
		if line == "" {
			continue
		}
		if !l.partial && !strings.Contains(line, ": ok, ") {
			l.notes++
		}
		l.partial = !strings.HasSuffix(line, "\n")
	}
	return len(p), nil
}

// critical writes a line that is shown at every level: something that
// can't be played.
func critical(out io.Writer, format string, a ...any) {
	if l, ok := out.(*checkLog); ok {
		l.crit++
		fmt.Fprintf(l.out, format, a...)
		return
	}
	fmt.Fprintf(out, format, a...)
}

// shown writes a line that is shown at every level, and counted as
// no note: one to act on, though the story plays.
func shown(out io.Writer, format string, a ...any) {
	if l, ok := out.(*checkLog); ok {
		fmt.Fprintf(l.out, format, a...)
		return
	}
	fmt.Fprintf(out, format, a...)
}

// summary is the last line at level 0.
func (l *checkLog) summary() {
	line := plural(l.games, "story", "stories") + " checked"
	switch {
	case l.failed > 0:
		line += fmt.Sprintf("; %d with errors", l.failed)
	case l.games > 0:
		line += "; all can be played"
	}
	if l.notes > 0 {
		line += ". storyengine check -v shows the notes"
	}
	fmt.Fprintln(l.out, line+".")
}

// endingsOf is the endings of st, for the count shown at an ending.
func endingsOf(st *story.Story) []string { return slices.Clip(st.Endings()) }

// packagesOnly reports whether a folder of entries holds more than one
// package: a folder of games, not a game folder, whatever else is in it.
func packagesOnly(entries []os.DirEntry) bool {
	pkgs := 0
	for _, e := range entries {
		if !e.IsDir() && isPackage(e.Name()) {
			pkgs++
		}
	}
	return pkgs > 1
}

// inStoriesFolder is path, or, when path is the stories folder itself
// or a folder of more than one package, each story file, game
// folder and package in it, as the bot reads each on its own.
func inStoriesFolder(path string) []string {
	st, err := os.Stat(path)
	if err != nil || !st.IsDir() {
		return []string{path}
	}
	entries, err := os.ReadDir(path)
	if err != nil || !isStoriesFolder(path) && !packagesOnly(entries) {
		return []string{path}
	}
	stories := isStoriesFolder(path)
	var paths []string
	for _, e := range entries {
		p := filepath.Join(path, e.Name())
		switch {
		case !stories && (strings.HasPrefix(e.Name(), ".") || e.IsDir() && !holdsGame(p)):
			// another folder's things: only its games are checked
		case e.IsDir() || isPackage(e.Name()) || isOwnStory(p):
			paths = append(paths, p)
		}
	}
	return paths
}

// holdsGame reports whether dir has a package or a .twee or .tw file in
// it, not only text files that may be no story.
func holdsGame(dir string) bool {
	entries, _ := os.ReadDir(dir)
	return slices.ContainsFunc(entries, func(e os.DirEntry) bool {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		return isPackage(e.Name()) || ext == ".twee" || ext == ".tw"
	})
}

// reading logs, for the bot, that reading a folder or package has begun,
// the story cache having no copy, so that a slow one can be told. How
// many stories it has is unknown until then.
func (s *server) reading(name string) {
	s.log.Log("info", name+": reading…")
}

// readIn logs, for the bot, the time spent on a folder or package with n
// story variants, and the number loaded.
func (s *server) readIn(name string, n, loaded int, began time.Time, hit bool) {
	what := "(" + plural(loaded, "story", "stories") + ")"
	if n > 0 && loaded == 0 {
		what = "no story storyengine can read;"
	}
	line := fmt.Sprintf("%s: %s %s", name, what, time.Since(began).Round(100*time.Millisecond))
	if hit {
		line += " (cached)"
	}
	s.log.Log("info", line)
}
