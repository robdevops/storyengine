package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

const ifHeading = "interactive fiction (IF)"

func isIF(ext string) bool {
	switch strings.ToLower(ext) {
	case ".ulx", ".gblorb", ".glb", ".blorb", ".zblorb", ".zlb",
		".z1", ".z2", ".z3", ".z4", ".z5", ".z6", ".z7", ".z8":
		return true
	}
	return false
}

func readIF(path, id string) (*story.Story, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	var header [12]byte
	if _, err := io.ReadFull(file, header[:]); err != nil {
		return nil, err
	}
	title := filepath.Base(path)
	title = strings.TrimSuffix(title, filepath.Ext(title))
	zcode := header[0] >= 1 && header[0] <= 8
	if !zcode && string(header[:4]) != "Glul" {
		end := int64(binary.BigEndian.Uint32(header[4:8])) + 8
		if string(header[:4]) != "FORM" || string(header[8:]) != "IFRS" || end < 12 || end > info.Size() {
			return nil, errors.New("invalid interactive fiction container")
		}
		found := false
		for pos := int64(12); pos+8 <= end; {
			if _, err := file.ReadAt(header[:8], pos); err != nil {
				return nil, err
			}
			size := int64(binary.BigEndian.Uint32(header[4:8]))
			start := pos + 8
			pos = start + size + size%2
			if pos > end {
				return nil, errors.New("invalid Blorb chunk size")
			}
			switch string(header[:4]) {
			case "GLUL":
				if size >= 36 {
					if _, err := file.ReadAt(header[:4], start); err != nil {
						return nil, err
					}
					found = string(header[:4]) == "Glul"
				}
			case "ZCOD":
				if size >= 64 {
					if _, err := file.ReadAt(header[:1], start); err != nil {
						return nil, err
					}
					zcode = header[0] >= 1 && header[0] <= 8
					found = found || zcode
				}
			case "IFmd":
				var metadata struct {
					Title string `xml:"story>bibliographic>title"`
				}
				if size <= 1<<20 && xml.NewDecoder(io.NewSectionReader(file, start, size)).Decode(&metadata) == nil {
					if name := strings.Join(strings.Fields(metadata.Title), " "); name != "" {
						title = name
					}
				}
			}
		}
		if !found {
			return nil, errors.New("Blorb contains no supported program")
		}
	} else if zcode && info.Size() < 64 {
		return nil, errors.New("truncated Z-code header")
	} else if info.Size() < 36 {
		return nil, errors.New("truncated Glulx header")
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	st, err := story.Parse(strings.NewReader(":: Start\n<<textinput $command \"[[Command|Start]]\">>\n"), id)
	if err != nil {
		return nil, err
	}
	st.Title, st.Category, st.IFPath = title, ifHeading, path
	st.IFZCode = zcode
	return st, nil
}

// ifSaves is the folder in STORY_STATE_DIR where each parser game's
// play keeps its interpreter's autosave, in a folder of its own.
const ifSaves = "interactive"

const (
	ifTurnTimeout   = 10 * time.Second // one command, from the autosave
	ifReplayTimeout = 2 * time.Minute  // a play saved before autosaves, replayed once
	ifExitGrace     = time.Second      // for the interpreter to exit once its input ends
	ifOutputLimit   = 16 << 20         // bytes read from the interpreter in one run
	ifStderrLimit   = 4 << 10          // bytes of its stderr kept
	ifStderrLogged  = 300              // characters of that logged
	ifWidth         = 80               // the screen the interpreter is told it has, in characters
	ifHeight        = 24
	ifReplaySeed    = "1"     // the random seed plays saved before autosaves were played with
	ifFreshSeed     = 1 << 31 // set in every other seed, so none is ifReplaySeed
	ifPostBytes     = 1800    // the longest post a game's answer is split into
)

// ifError is a parser game's interpreter failing, by its kind: for the
// log and errKind, never the game's text.
type ifError struct{ kind string }

func (e *ifError) Error() string { return e.kind }

// The kinds of ifError.
const (
	ifCantStart = "the interpreter can't be started"
	ifTimedOut  = "the interpreter took too long"
	ifBadOutput = "the interpreter's output can't be read"
	ifReported  = "the interpreter reported an error"
	ifBadInput  = "the game asked for input the chat can't give"
	ifReplayEnd = "the game ended during replay"
	ifNoSave    = "the play's autosave is missing"
	ifNoRestore = "the play's autosave can't be restored"
)

// ifTurn is one run of a parser game's interpreter, for one play.
type ifTurn struct {
	path, dir string // the game file, and the play's autosave folder
	zcode     bool
	// replay is, for a play saved before autosaves, the commands it was
	// played with: the game starts afresh, they are sent first, with the
	// random seed they were played with, and command after them.
	replay  []string
	command string // the command to send, from the autosave; "" starts the game afresh
}

// ifOutcome is what a turn gave.
type ifOutcome struct {
	result story.Result
	status string // the status window's text now, "" for none
	file   string // the file the game asked for and was refused: "save", "restore" or "other"; "" for none
	stderr string // what the interpreter wrote to stderr, and any error it reported
}

// glkSpan is a run of text in one style.
type glkSpan struct {
	Text  string
	Style string
}

// glkUpdate is one update from a RemGlk interpreter.
type glkUpdate struct {
	Type    string
	Message string // an error's
	Gen     int
	Input   []struct {
		ID   int
		Type string
	}
	Content []struct {
		ID   int
		Text []struct { // a buffer window's paragraphs
			Content []glkSpan
		}
		Lines []struct { // a grid window's changed lines, such as the status line
			Line    int
			Content []glkSpan
		}
	}
	SpecialInput *struct {
		Type     string
		FileMode string
		FileType string
	}
}

// text is u's buffer windows' new text, without the player's own input.
func (u glkUpdate) text() string {
	var output strings.Builder
	for _, window := range u.Content {
		for _, paragraph := range window.Text {
			for _, span := range paragraph.Content {
				if span.Style != "input" {
					output.WriteString(ifClean(span.Text))
				}
			}
			output.WriteByte('\n')
		}
	}
	return output.String()
}

// ifClean is text without control characters, but for line breaks and
// tabs, so the game's text can't make the engine's line marks.
func ifClean(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text)
}

// ifGrid is the text of a game's grid windows: each window's lines, by
// window and line number.
type ifGrid map[int]map[int]string

// add takes in u's grid lines.
func (g ifGrid) add(u glkUpdate) {
	for _, window := range u.Content {
		for _, line := range window.Lines {
			if g[window.ID] == nil {
				g[window.ID] = map[int]string{}
			}
			var text strings.Builder
			for _, span := range line.Content {
				text.WriteString(ifClean(span.Text))
			}
			g[window.ID][line.Line] = text.String()
		}
	}
}

// ifColumns splits a grid line where it leaves a gap of two spaces or more.
var ifColumns = regexp.MustCompile(`\s{2,}`)

// status is g's text for a post: each window's lines in order, those
// with nothing on them left out, a gap between columns shown as " · ".
func (g ifGrid) status() string {
	var lines []string
	for _, id := range slices.Sorted(maps.Keys(g)) {
		for _, n := range slices.Sorted(maps.Keys(g[id])) {
			var columns []string
			for _, c := range ifColumns.Split(strings.TrimSpace(g[id][n]), -1) {
				if c != "" {
					columns = append(columns, c)
				}
			}
			if len(columns) > 0 {
				lines = append(lines, strings.Join(columns, " · "))
			}
		}
	}
	return strings.Join(lines, "\n")
}

// ifResult is a game's answer as a story's result: text split into
// posts of at most ifPostBytes, on a line break where it can be, and a
// command asked for next, or the end.
func ifResult(text string, input bool) story.Result {
	var result story.Result
	for message := strings.TrimSpace(text); message != ""; {
		if len(message) <= ifPostBytes {
			result.Lines = append(result.Lines, message)
			break
		}
		cut := strings.LastIndexByte(message[:ifPostBytes], '\n')
		if cut <= 0 {
			cut = ifPostBytes
			for message[cut]&0xc0 == 0x80 {
				cut--
			}
		}
		result.Lines = append(result.Lines, message[:cut])
		message = strings.TrimSpace(message[cut:])
	}
	if input {
		result.Input = &story.Input{Var: "command", Target: "Start", Text: "Enter a command"}
	} else {
		result.End = true
	}
	return result
}

// hasAutosave reports whether dir holds an interpreter's autosave.
func hasAutosave(dir string) bool {
	return len(autosaves(dir)) > 0
}

// autosaves is the names of the interpreters' autosaves in dir.
func autosaves(dir string) map[string]bool {
	entries, _ := os.ReadDir(dir)
	names := map[string]bool{}
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".json" {
			names[e.Name()] = true
		}
	}
	return names
}

// cappedBuffer keeps the first limit bytes written to it.
type cappedBuffer struct {
	buf   []byte
	limit int
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if room := b.limit - len(b.buf); room > 0 {
		b.buf = append(b.buf, p[:min(room, len(p))]...)
	}
	return len(p), nil
}

// program is the interpreter t runs and its arguments, with the
// environment it runs in. Each turn picks up from the play's autosave:
// glulxe's --autosave and --autorestore, Bocfel's autosave with the
// library's state, both kept in t.dir.
func (t ifTurn) program(restore bool) (string, []string, []string) {
	program, variable := "glulxe-remglk", "STORY_GLULXE"
	args := []string{"--autosave", "--autodir", t.dir}
	if restore {
		args = append(args, "--autorestore")
	}
	if t.replay != nil {
		args = append(args, "--rngseed", ifReplaySeed)
	}
	env := os.Environ()
	if t.zcode {
		// Bocfel seeds its random numbers afresh at each run, from the
		// clock's second unless told: commands sent in the same second
		// would all draw the same.
		seed := strconv.FormatUint(uint64(rand.Uint32()|ifFreshSeed), 10)
		if t.replay != nil {
			seed = ifReplaySeed
		}
		program, variable, args = "bocfel-remglk", "STORY_BOCFEL", []string{"-z", seed}
		env = append(env, "BOCFEL_AUTOSAVE=1", "BOCFEL_AUTOSAVE_LIBRARYSTATE=1", "BOCFEL_AUTOSAVE_DIRECTORY="+t.dir)
	}
	if override := os.Getenv(variable); override != "" {
		program = override
		// A relative path would be read from the autosave folder, where
		// the interpreter runs.
		if strings.ContainsRune(program, filepath.Separator) && !filepath.IsAbs(program) {
			if abs, err := filepath.Abs(program); err == nil {
				program = abs
			}
		}
	}
	return program, append(args, t.path), env
}

// run runs t: one interpreter process, which picks the game up from
// the play's autosave and answers t's command; or, with no command,
// starts the game afresh, the autosave folder emptied first.
func (t ifTurn) run(ctx context.Context) (out ifOutcome, err error) {
	restore := t.command != "" && t.replay == nil
	if !restore {
		if err := os.RemoveAll(t.dir); err != nil {
			return out, err
		}
	}
	if err := os.MkdirAll(t.dir, 0o700); err != nil {
		return out, err
	}
	if restore && !hasAutosave(t.dir) {
		return out, &ifError{ifNoSave}
	}
	var before map[string]bool // Bocfel's autosaves before the run
	if restore && t.zcode {
		before = autosaves(t.dir)
	}
	program, args, env := t.program(restore)
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir, cmd.Env = t.dir, env
	stderr := &cappedBuffer{limit: ifStderrLimit}
	cmd.Stderr = stderr
	input, err := cmd.StdinPipe()
	if err != nil {
		return out, err
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		input.Close()
		return out, err
	}
	if err := cmd.Start(); err != nil {
		input.Close()
		output.Close()
		out.stderr = err.Error()
		return out, &ifError{ifCantStart}
	}
	defer func() {
		input.Close() // the interpreter exits once its input ends; the autosave was written before its last update
		done := make(chan struct{})
		go func() { cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(ifExitGrace):
			cmd.Process.Kill()
			<-done
		}
		out.stderr = strings.TrimSpace(out.stderr + "\n" + string(stderr.buf))
		if err != nil && ctx.Err() != nil {
			err = &ifError{ifTimedOut}
		}
		// Bocfel names its autosave after the game's release, serial
		// and checksum. A new one means it found none for the game as it
		// is now and started it afresh, without a word: the run is
		// undone, and the play's own autosave kept.
		if before != nil {
			missed := false
			for name := range autosaves(t.dir) {
				if !before[name] {
					missed = true
					os.Remove(filepath.Join(t.dir, name))
					os.RemoveAll(filepath.Join(t.dir, strings.TrimSuffix(name, ".json")))
				}
			}
			if missed {
				out, err = ifOutcome{stderr: out.stderr}, &ifError{ifNoRestore}
			}
		}
	}()
	send := json.NewEncoder(input)
	receive := json.NewDecoder(io.LimitReader(output, ifOutputLimit))
	next := func() (glkUpdate, error) {
		var u glkUpdate
		if err := receive.Decode(&u); err != nil {
			return u, &ifError{ifBadOutput}
		}
		if u.Type == "error" {
			out.stderr = u.Message
			return u, &ifError{ifReported}
		}
		if u.Type != "update" {
			return u, &ifError{ifBadOutput}
		}
		return u, nil
	}
	if err := send.Encode(map[string]any{"type": "init", "gen": 0, "metrics": map[string]int{"width": ifWidth, "height": ifHeight}}); err != nil {
		return out, &ifError{ifBadOutput}
	}
	if restore { // an autorestored interpreter waits without an update: ask for the screen as it is
		if err := send.Encode(map[string]any{"type": "refresh", "gen": 0}); err != nil {
			return out, &ifError{ifBadOutput}
		}
	}
	commands := t.replay
	if t.command != "" {
		commands = append(slices.Clone(t.replay), t.command)
	}
	grid := ifGrid{}
	var text strings.Builder // the answer to the last command sent
	for refreshed := !restore; ; refreshed = true {
		u, err := next()
		if err != nil {
			return out, err
		}
		if !refreshed && len(u.Input) == 0 && u.SpecialInput == nil {
			// Its game was saved waiting for input: the interpreter
			// failed to restore it, as glulxe does for a changed file.
			return out, &ifError{ifNoRestore}
		}
		grid.add(u)
		text.WriteString(u.text()) // after a refresh, the screen so far: dropped as the command is sent
		if u.SpecialInput != nil { // a file prompt: refused, and the game goes on
			switch {
			case u.SpecialInput.FileType == "save" && u.SpecialInput.FileMode == "read":
				out.file = "restore"
			case u.SpecialInput.FileType == "save":
				out.file = "save"
			default:
				out.file = "other"
			}
			if err := send.Encode(map[string]any{"type": "specialresponse", "gen": u.Gen, "response": "fileref_prompt", "value": nil}); err != nil {
				return out, &ifError{ifBadOutput}
			}
			continue
		}
		if len(u.Input) == 0 || len(commands) == 0 {
			if len(commands) > 0 {
				return out, &ifError{ifReplayEnd}
			}
			out.result, out.status = ifResult(text.String(), len(u.Input) > 0), grid.status()
			return out, nil
		}
		request := u.Input[0]
		if request.Type != "line" && request.Type != "char" {
			return out, &ifError{ifBadInput}
		}
		value := commands[0]
		commands = commands[1:]
		if request.Type == "char" {
			if strings.EqualFold(value, "enter") {
				value = "return"
			} else {
				for _, key := range value {
					value = string(key)
					break
				}
			}
		}
		if err := send.Encode(map[string]any{"type": request.Type, "gen": u.Gen, "window": request.ID, "value": value}); err != nil {
			return out, &ifError{ifBadOutput}
		}
		text.Reset()
		out.file = ""
	}
}

// ifStartTimeout bounds a parser game's start, which runs with s.mu
// held, as a story's first passage does.
const ifStartTimeout = 3 * time.Second

// maxIFQueue is the most commands kept waiting for a parser game, and
// maxIFCommand the longest command, in bytes.
const (
	maxIFQueue   = 10
	maxIFCommand = 1024
)

// What a parser game's player is told when the game asks for a file:
// to save, to restore, or another.
const (
	ifSaveNote    = "There's no need to save: the chat keeps your place after every command."
	ifRestoreNote = "There's no save to restore: the chat keeps your place after every command. /story restart starts the game again."
	ifFileNote    = "The game asked for a file, which the chat can't give it."
	ifNoStatus    = "This game shows no status line yet."
	ifOnlyStatus  = "Only a parser game has a status line."
	ifTurnFailed  = "The game's interpreter couldn't answer that command. Try it again, or /story restart."
)

// ifStatusCommand, typed to a parser game, shows its status line, as
// /story status does: not sent to the game.
const ifStatusCommand = "status"

// ifSaveDir is the autosave folder of p, a parser game's play.
func (s *server) ifSaveDir(p *play) string {
	return filepath.Join(s.cfg.StateDir, ifSaves, p.IFSave)
}

// newIFSave is a new name for a play's autosave folder.
func newIFSave() string {
	return strconv.FormatUint(rand.Uint64(), 36)
}

// ifStartLocked starts p's game afresh, in a new autosave folder. It
// runs the interpreter with s.mu held, as a story's first passage is
// run; every command after it runs without (ifNextLocked).
func (s *server) ifStartLocked(st *story.Story, p *play) (story.Result, error) {
	p.IFSave, p.IFQueue, p.IFCommands = newIFSave(), nil, nil
	ctx, cancel := context.WithTimeout(context.Background(), ifStartTimeout)
	defer cancel()
	turn := ifTurn{path: st.IFPath, zcode: st.IFZCode, dir: s.ifSaveDir(p)}
	out, err := turn.run(ctx)
	s.ifLog(turn, out)
	p.IFStatus = out.status
	return out.result, err
}

// ifTypedLocked takes text, typed in chat, as a command to p's parser
// game: queued, and sent once the game waits for it, in the order typed.
// s.mu is held.
func (s *server) ifTypedLocked(chat string, p *play, text string) {
	command := strings.TrimSpace(text)
	switch {
	case command == "":
		s.hintLocked(chat, p)
		return
	case len(command) > maxIFCommand:
		s.queueLoud(addon.Op{Op: "post", Chat: chat, Text: statusLine("That command is too long.")})
		return
	case len(p.IFQueue) >= maxIFQueue:
		s.queueLoud(addon.Op{Op: "post", Chat: chat, Text: statusLine("The game is still answering. Send that again once it has.")})
		return
	}
	p.IFQueue = append(p.IFQueue, command)
	s.ifNextLocked(chat, p)
}

// ifNextLocked sends p's first queued command to its game, if the game
// waits for one: its last answer posted, and no command of this play's
// running, whatever a play it replaced still runs. It runs without s.mu
// (ifPlay). A status command is answered at once,
// from the status window last seen. s.mu is held.
func (s *server) ifNextLocked(chat string, p *play) {
	st := s.stories[p.Story]
	for st != nil && st.IFPath != "" && p.Open && p.Input != nil && len(p.IFQueue) > 0 && (p.IFSave == "" || !s.ifBusy[p.IFSave]) {
		command := p.IFQueue[0]
		p.IFQueue = p.IFQueue[1:]
		if strings.EqualFold(command, ifStatusCommand) {
			s.queue(addon.Op{Op: "post", Chat: chat, Text: ifStatusText(p)})
			continue
		}
		turn := ifTurn{path: st.IFPath, zcode: st.IFZCode, command: command}
		timeout := ifTurnTimeout
		if p.IFSave == "" { // a play saved before autosaves: its commands replayed once, into a new autosave
			p.IFSave = newIFSave()
			turn.replay, timeout = append([]string{}, p.IFCommands...), ifReplayTimeout
		}
		turn.dir = s.ifSaveDir(p)
		s.ifBusy[p.IFSave] = true
		s.ifTurns.Add(1)
		go s.ifPlay(chat, p.Run, p.IFSave, turn, timeout)
		return
	}
}

// ifPlay runs turn for chat's play run, whose autosave folder is save,
// and takes its answer as that play's next lines, unless the play has
// been stopped or replaced meanwhile: then the play that replaced it
// gets its next command, if one waits.
func (s *server) ifPlay(chat string, run int, save string, turn ifTurn, timeout time.Duration) {
	defer s.ifTurns.Done()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	out, err := turn.run(ctx)
	cancel()
	s.ifLog(turn, out)
	s.mu.Lock()
	delete(s.ifBusy, save)
	ch := s.chats[chat]
	if ch == nil || ch.Play == nil || ch.Play.Run != run || ch.Play.IFSave != save {
		if ch != nil && ch.Play != nil {
			s.ifNextLocked(chat, ch.Play)
		}
		s.mu.Unlock()
		s.save()
		return
	}
	p := ch.Play
	if err != nil {
		s.log.Printf("parser game turn failed: %s", errKind(err))
		p.IFQueue = nil // the rest would fail the same way
		if turn.replay != nil {
			p.IFSave = "" // replayed again with the next command
		}
		s.queueLoud(addon.Op{Op: "post", Chat: chat, Text: statusLine(ifTurnFailed)})
		s.mu.Unlock()
		s.save()
		return
	}
	p.IFCommands, p.IFStatus = nil, out.status
	r := out.result
	switch out.file { // the game's own "failed" is left out for a save or restore: nothing failed
	case "save":
		r.Lines = []string{statusLine(ifSaveNote)}
	case "restore":
		r.Lines = []string{statusLine(ifRestoreNote)}
	case "other":
		r.Lines = append([]string{statusLine(ifFileNote)}, r.Lines...)
	}
	p.PictureOffer, p.PictureNotices = nil, nil
	s.applyRenderLocked(s.stories[p.Story], p, ch.mapOfChat(p.Story), r)
	s.dueFirst(p, s.fastLocked(chat, p), s.clock.Now(), "")
	s.armLocked(chat, p)
	s.mu.Unlock()
	s.save()
}

// ifStatusText is the post that shows p's status window as last seen,
// each line in brackets.
func ifStatusText(p *play) string {
	if p.IFStatus == "" {
		return statusLine(ifNoStatus)
	}
	lines := strings.Split(p.IFStatus, "\n")
	for i, l := range lines {
		lines[i] = statusLine(l)
	}
	return strings.Join(lines, "\n")
}

// ifLog logs what the interpreter wrote to stderr in turn, on one line:
// the game's file and the play's folder named only as <game> and <save>,
// and cut to ifStderrLogged characters, as the log keeps no game's text.
func (s *server) ifLog(turn ifTurn, out ifOutcome) {
	if out.stderr == "" {
		return
	}
	text := strings.NewReplacer(turn.dir, "<save>", turn.path, "<game>", s.cfg.StateDir, "<state>", s.cfg.StoryDir, "<stories>").Replace(out.stderr)
	s.log.Printf("parser game interpreter said: %s", clamp(strings.Join(strings.Fields(ifClean(text)), " "), ifStderrLogged))
}

// sweepIFLocked removes the autosave folders no play has. s.mu is held.
func (s *server) sweepIFLocked() {
	dir := filepath.Join(s.cfg.StateDir, ifSaves)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	kept := map[string]bool{}
	for _, ch := range s.chats {
		if ch.Play != nil && ch.Play.IFSave != "" {
			kept[ch.Play.IFSave] = true
		}
	}
	for _, e := range entries {
		if !kept[e.Name()] {
			os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}
