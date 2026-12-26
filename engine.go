package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// engineRetry is how long a play of an engine story whose Engine is still
// being built waits, all told, before it first says so, and then each
// time before it asks again (engineLoadingLocked); engineFirstRetry is
// how long it waits the first time, saying nothing, as a build is often
// done by then.
const (
	engineRetry      = 2 * time.Second
	engineFirstRetry = 300 * time.Millisecond
)

// engineLoading is the line a play posts, once, while its Engine is being
// built.
const engineLoading = "[The story is loading.]"

// checkpointGone is the line a play rewound to a checkpoint while its
// Engine was being built starts again with, from the start, once the
// Engine finds the checkpoint gone (carryOnLocked).
const checkpointGone = "[That checkpoint is gone; restarted from the start.]"

// readier is an Engine built in the background, when it is first used:
// Ready reports whether it is built, starting its build if it hasn't
// started. An Engine without it is always ready.
type readier interface{ Ready() bool }

// peeker is a readier whose Built reports whether it is built without
// starting its build.
type peeker interface{ Built() bool }

// engineReady reports whether e can play now, starting its build if it
// is built when first used and hasn't started.
func engineReady(e story.Engine) bool {
	r, ok := e.(readier)
	return !ok || r.Ready()
}

// waiter is a readier whose build can be waited for: waitFor starts it,
// if it hasn't started, and waits at most d for it, reporting whether it
// is built.
type waiter interface{ waitFor(d time.Duration) bool }

// rewindWait waits, at most engineRetry and without s.mu, for the Engine
// of chat id's story to rewind, if it is built only once played and
// isn't yet: whether a checkpoint saved by another build fits it is
// known only once it is (markFitsLocked).
func (s *server) rewindWait(id string) {
	s.mu.Lock()
	var e story.Engine
	if ch := s.chats[id]; ch != nil {
		if sid, _, _, _ := playedLocked(ch); s.stories[sid] != nil {
			e = s.stories[sid].Engine
		}
	}
	s.mu.Unlock()
	if w, ok := e.(waiter); ok && !engineBuilt(e) {
		w.waitFor(engineRetry)
	}
}

// engineBuilt reports whether e can play now, as engineReady does, but
// starts no build.
func engineBuilt(e story.Engine) bool {
	if pk, ok := e.(peeker); ok {
		return pk.Built()
	}
	return engineReady(e)
}

// engineEnterLocked is enterLocked for an engine story, st: p plays on
// along name, a token of st's Engine (story.Engine's Step), and the turn
// becomes p's, as a passage's render does. A mark the turn reaches is a
// checkpoint reached, its state kept in p's chat. Where p is in the story
// lives only in its State: its Passage is the turn's Place, an id st.Has
// accepts. While the Engine is being built, p waits and asks again; a
// chat's play whose state the Engine, once built, finds no longer fits
// carries over (carryOnLocked). s.mu is held.
func (s *server) engineEnterLocked(st *story.Story, p *play, name string, m *mapState) error {
	if !engineReady(st.Engine) {
		engineLoadingLocked(p, name)
		return nil
	}
	if p.Passage == "" {
		p.Told = s.keptNowLocked(p) // (said before its mark, so not again)
	}
	if p.Passage == "" && p.Next == "" { // new, at a mark: its next step waits for the chapter's videos, or enters it
		if _, ok := s.mediaNeedLocked(p); ok {
			p.Next = name
			return nil
		}
	}
	t, err := st.Engine.Step(p.State, name, readerVars(st.Engine, p))
	if err != nil {
		if ch := s.stateChatLocked(p); errChanged(err) && p.State != nil && ch != nil && ch.Play == p {
			// Saved by a build this one, built since, doesn't fit.
			return s.carryOnLocked(st, ch, p)
		}
		return err
	}
	p.loading, p.loadWaited, p.rewoundUnsure = false, false, false
	s.namesHintLocked(st.Engine, p, t)
	if t.Mark != nil {
		reachLocked(p, mark{Story: p.Story, Passage: t.Mark.ID, Label: t.Mark.Label, Vars: maps.Clone(t.Mark.Vars),
			State: keepStateLocked(s.stateChatLocked(p), t.Mark.State), Speaker: p.Speaker})
	}
	p.State, p.Vars = t.State, t.Vars
	if p.Vars == nil {
		p.Vars = story.Vars{}
	}
	p.Visits = nil
	p.PictureOffer, p.PictureNotices = nil, nil
	p.Passage, p.Previous = t.Place, ""
	s.applyRenderLocked(st, p, m, t.Result)
	return nil
}

// readerVars are the vars p's Step of engine e is given: p's own, and,
// if e takes the reader's names (story.NameTaker), those p's reader
// last gave (play.reader), which no Turn keeps.
func readerVars(e story.Engine, p *play) story.Vars {
	nt, ok := e.(story.NameTaker)
	if !ok || !nt.TakesNames() || p.reader == (readerNames{}) {
		return p.Vars
	}
	vars := maps.Clone(p.Vars)
	if vars == nil {
		vars = story.Vars{}
	}
	if p.reader.name != "" {
		vars[story.ReaderName] = p.reader.name
	}
	if p.reader.handle != "" {
		vars[story.ReaderHandle] = p.reader.handle
	}
	return vars
}

// namesHintLocked logs a line, at a turn t of engine e with input,
// naming the add-on permission that would have given p's reader what
// was missing: names for a display name to offer, handles for a
// username as the screen name (else taken from the display name's
// first word, or asked when both are missing). Each permission is named
// at most once per server, so a missing username, common where usernames
// are optional or handles is left off, doesn't use up the names line;
// both missing at once share one line. s.mu is held.
func (s *server) namesHintLocked(e story.Engine, p *play, t story.Turn) {
	if t.Input == nil {
		return
	}
	names := p.reader.name == "" && !s.namesHinted
	handles := p.reader.handle == "" && !s.handlesHinted
	if !names && !handles {
		return
	}
	if nt, ok := e.(story.NameTaker); !ok || !nt.TakesNames() {
		return
	}
	s.namesHinted, s.handlesHinted = s.namesHinted || names, s.handlesHinted || handles
	switch {
	case names && handles:
		s.log.Printf("a story asks the reader's name and screen name with none to offer, as the chat network gave neither: the add-on's \"names\" permission (display names) and \"handles\" permission (usernames) are off, or the sender has neither there")
	case names:
		s.log.Printf("a story asks the reader's name with none to offer, as the chat network gave no display name: the add-on's \"names\" permission is off, or the sender has no name there")
	default:
		s.log.Printf("a story takes the reader's screen name from their display name, as the chat network gave no username: the add-on's \"handles\" permission is off, or the sender has no username there")
	}
}

// engineLoadingLocked makes p wait and then go along name again, its
// Engine not built yet: nothing is asked meanwhile. The first wait is
// engineFirstRetry, saying nothing; the next posts engineLoading and
// lasts the rest of engineRetry, and each after it is engineRetry. Its
// State is as it was.
func engineLoadingLocked(p *play, name string) {
	p.SpeechKeys, p.ChoiceKeys = nil, nil
	p.Lines, p.Choices, p.Input, p.Open, p.Ask, p.AskPost, p.AskText = nil, nil, nil, false, "", "", ""
	delay := engineRetry
	switch {
	case !p.loadWaited && !p.loading:
		p.loadWaited, delay = true, engineFirstRetry
	case !p.loading:
		p.Lines, p.loading, delay = []string{engineLoading}, true, engineRetry-engineFirstRetry
	}
	p.Delay, p.OwnBusy, p.Waiting, p.Next, p.End = delay, true, false, name, false
	p.Views, p.Look = nil, 0
}

// stateChatLocked is the chat whose States table p keeps its marks'
// states in: the one it was made for, else the one it plays in; nil if
// neither is known. s.mu is held.
func (s *server) stateChatLocked(p *play) *chat {
	if p.ch == nil {
		for _, ch := range s.chats {
			if ch.Play == p {
				p.ch = ch
				break
			}
		}
	}
	return p.ch
}

// stateKey is the key of state b in a chat's States: the first 12 bytes
// of its SHA-256, in hex.
func stateKey(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:12])
}

// keepStateLocked keeps state b in ch's States, once however many marks
// and questions have it, and is its key; "" for no state, or no chat to
// keep it in. pruneStatesLocked lets it go once nothing names it. s.mu
// is held.
func keepStateLocked(ch *chat, b []byte) string {
	if ch == nil || b == nil {
		return ""
	}
	k := stateKey(b)
	if ch.States == nil {
		ch.States = map[string][]byte{}
	}
	if _, ok := ch.States[k]; !ok {
		ch.States[k] = slices.Clone(b)
	}
	return k
}

// stateOfLocked is the state ch keeps under key k; nil if none. s.mu is
// held.
func stateOfLocked(ch *chat, k string) []byte {
	if ch == nil || k == "" {
		return nil
	}
	return slices.Clone(ch.States[k])
}

// pruneStatesLocked lets go of the states ch keeps that no play, mark or
// question of its names, and of the lists of marks no question names.
// s.mu is held.
func pruneStatesLocked(ch *chat) {
	if len(ch.States) == 0 {
		ch.States = nil
		return
	}
	named := map[string]bool{}
	marks := func(ms []mark) {
		for _, m := range ms {
			named[m.State] = true
		}
	}
	for _, p := range ch.plays() {
		if p.Mark != nil {
			marks([]mark{*p.Mark})
		}
		marks(p.Reached)
	}
	if ch.Back != nil {
		marks([]mark{*ch.Back})
	}
	marks(ch.Reached)
	lists := map[string]bool{}
	for _, a := range ch.Asked {
		named[a.State] = true
		marks(a.Reached)
		lists[a.Marks] = true
	}
	maps.DeleteFunc(ch.Marks, func(k string, _ []mark) bool { return !lists[k] })
	for _, ms := range ch.Marks {
		marks(ms)
	}
	maps.DeleteFunc(ch.States, func(k string, _ []byte) bool { return !named[k] })
	if len(ch.States) == 0 {
		ch.States = nil
	}
	if len(ch.Marks) == 0 {
		ch.Marks = nil
	}
}

// keepMarksLocked keeps ms, the checkpoints a question of an engine story
// had reached, in ch's Marks, once however many questions had the same,
// and is its key; "" for none. pruneStatesLocked lets it go once no
// question names it. s.mu is held.
func keepMarksLocked(ch *chat, ms []mark) string {
	if len(ms) == 0 {
		return ""
	}
	b, err := json.Marshal(ms)
	if err != nil {
		return ""
	}
	k := stateKey(b)
	if ch.Marks == nil {
		ch.Marks = map[string][]mark{}
	}
	if _, ok := ch.Marks[k]; !ok {
		ch.Marks[k] = ms
	}
	return k
}

// reachedAt is the checkpoints question a, of ch, had reached: its own,
// or those it shares in ch's Marks. s.mu is held.
func reachedAt(ch *chat, a *asked) []mark {
	if a.Marks != "" {
		return slices.Clone(ch.Marks[a.Marks])
	}
	return slices.Clone(a.Reached)
}

// markFitsLocked reports whether checkpoint at, of ch's story st, can
// still be played from: for a story of passages, if it has its passage;
// for an engine story, if its Engine has the mark and the mark's state,
// saved perhaps by another build of the story, carries onto this one
// exactly. s.mu is held.
func (s *server) markFitsLocked(ch *chat, st *story.Story, at *mark) bool {
	if !st.Has(at.Passage) {
		return false
	}
	if st.Engine == nil || !engineReady(st.Engine) {
		return st.Engine == nil || at.State != "" // being built: Step says if it fits
	}
	state := stateOfLocked(ch, at.State)
	if state == nil {
		return false
	}
	_, exact, _, err := st.Engine.Carry(state)
	return err == nil && exact
}

// How a play of an engine story was carried onto the story read now, for
// the log: its state as it was, from a checkpoint, or from the start.
const (
	carriedExact      = "exact"
	carriedCheckpoint = "from a checkpoint"
	carriedStart      = "from the start"
)

// carryLocked carries p, chat id's play of an engine story, onto the
// Engine read now (story.Engine's Carry), as the stories are read: where
// every choice it made still fits, it plays on as it was; else it starts
// again from the last checkpoint passed that fits, or from the start,
// and says so first. It is the play on now. An Engine not built yet is
// not asked, nor its build started: the play's first Step, once it is
// built, carries it then if it must (carryOnLocked). s.mu is held.
func (s *server) carryLocked(id string, ch *chat, p *play) *play {
	st := s.stories[p.Story]
	if st == nil || st.Engine == nil || p.State == nil || !engineBuilt(st.Engine) {
		return p
	}
	p.ch = ch
	now, exact, at, err := st.Engine.Carry(p.State)
	if err == nil && exact {
		if !bytes.Equal(now, p.State) {
			p.State = now
			s.log.Printf("story %s carried over: %s", p.Story, carriedExact)
		}
		return p
	}
	if err != nil {
		at = nil
	}
	c := &addon.Context{Chat: id, Buttons: p.Buttons, Keyboard: p.Keyboard, KeyboardMax: p.KeyMax, MaxImages: p.MaxImages, EditVideo: p.EditVideo, EditImages: p.EditImages}
	np, how, err := s.carriedPlayLocked(c, ch, st, p, at)
	if err != nil {
		s.log.Printf("story %s can't carry over: %s", p.Story, errKind(err))
		return p
	}
	np.Active, np.Paused = p.Active, p.Paused
	s.installLocked(c, ch, np)
	s.markLocked(id, p, "■ Restarted")
	s.dueFirst(np, s.fastLocked(id, np), s.clock.Now(), "")
	s.log.Printf("story %s carried over: %s", p.Story, how)
	return np
}

// carryOnLocked is carryLocked for p, the play on in ch, whose state its
// Engine, built after the stories were read, found no longer fits
// (ErrChanged): p itself starts again, in place, from the checkpoint
// Carry gives, the newest one reached that fits, or the start, saying
// so first, as a new run of the chat. A play rewound to a checkpoint
// before its Engine was built (rewoundUnsure) starts from the start,
// saying its checkpoint is gone (checkpointGone). s.mu is held.
func (s *server) carryOnLocked(st *story.Story, ch *chat, p *play) error {
	id := ""
	for k, c := range s.chats {
		if c == ch {
			id = k
			break
		}
	}
	c := &addon.Context{Chat: id, Buttons: p.Buttons, Keyboard: p.Keyboard, KeyboardMax: p.KeyMax, MaxImages: p.MaxImages, EditVideo: p.EditVideo, EditImages: p.EditImages}
	var np *play
	var how string
	if p.rewoundUnsure {
		// Rewound, before the Engine was built, to a checkpoint it now
		// finds gone: as a rewind to it after the build would have, it
		// starts from the start.
		var err error
		if np, err = s.playWithLocked(c, p.Story, nil, nil, p.Edits); err != nil {
			return err
		}
		np.Lines, how = append([]string{checkpointGone}, np.Lines...), carriedStart
	} else {
		_, exact, at, err := st.Engine.Carry(p.State)
		if err != nil || exact { // exact, yet Step refused it: no mark to trust
			at = nil
		}
		if np, how, err = s.carriedPlayLocked(c, ch, st, p, at); err != nil {
			return err
		}
	}
	s.markLocked(id, p, "■ Restarted")
	s.dropRunLocked(id, p.Run)
	np.Watch, np.Keys, np.KeysRun, np.KeysStep, np.UsedKeys = p.Watch, p.Keys, p.KeysRun, p.KeysStep, p.UsedKeys
	np.Active, np.Paused = p.Active, p.Paused
	ch.Run++
	np.Run = ch.Run
	ch.Map, np.mapAt = np.mapAt, nil
	*p = *np
	s.log.Printf("story %s carried over: %s", p.Story, how)
	return nil
}

// carriedPlayLocked is p, chat c's play of engine story st, started again
// as carryLocked does: from at, Carry's checkpoint, if st has it; else
// the newest checkpoint p reached that carries exactly; else the start.
// Its first line says so. It is not yet the chat's, and how is how it
// carried over, for the log. s.mu is held.
func (s *server) carriedPlayLocked(c *addon.Context, ch *chat, st *story.Story, p *play, at *story.Mark) (np *play, how string, err error) {
	var from *mark
	var before []mark
	reached := reachedOf(p.Reached, p.Mark)
	if at != nil && st.Has(at.ID) {
		from = &mark{Story: p.Story, Passage: at.ID, Label: at.Label, Vars: maps.Clone(at.Vars), State: keepStateLocked(ch, at.State)}
	} else {
		for k := len(reached) - 1; k >= 0 && from == nil; k-- {
			m := reached[k]
			if m.State == "" || !st.Has(m.Passage) {
				continue
			}
			if b, ok, _, err := st.Engine.Carry(stateOfLocked(ch, m.State)); err == nil && ok {
				m.State = keepStateLocked(ch, b)
				from = &m
			}
		}
	}
	if from != nil {
		if k := slices.IndexFunc(reached, func(m mark) bool { return m.Passage == from.Passage }); k >= 0 {
			before = reached[:k]
			from.Speaker = reached[k].Speaker
		}
	}
	// It keeps what p's chat can do with drafts: the bot, maybe not yet
	// connected, is not asked; a draft it can't edit stops the play then.
	np, err = s.playWithLocked(c, p.Story, from, before, p.Edits)
	if err != nil && from != nil {
		from = nil
		np, err = s.playWithLocked(c, p.Story, nil, nil, p.Edits)
	}
	if err != nil {
		return nil, "", err
	}
	how, where := carriedStart, "the start"
	if from != nil {
		how, where = carriedCheckpoint, from.Label
	}
	np.Lines = append([]string{"[The story was updated, so it goes on from " + where + ".]"}, np.Lines...)
	return np, how, nil
}

// errChanged reports whether err is an Engine's ErrChanged: a state saved
// by another build of the story that no longer fits it.
func errChanged(err error) bool {
	var e *story.Error
	return errors.Is(err, story.ErrChanged) || errors.As(err, &e) && e.Kind == story.ErrChanged.Kind
}
