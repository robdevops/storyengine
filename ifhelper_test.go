package main

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// fakeIFEnv, set, makes the test binary a fake RemGlk interpreter
// (fakeInterpreter), as STORY_GLULXE or STORY_BOCFEL runs it.
const fakeIFEnv = "STORYENGINE_TEST_FAKE_IF"

// The fake game's windows' numbers, made new at each fresh start, as
// RemGlk's are: a command must be sent to the one the refresh names.
const (
	fakeBuffer   = 10
	fakeGrid     = 20
	fakeGate     = "go"        // the file a "slow" command waits for, in the autosave folder
	fakeRuns     = "runs.log"  // where each run notes how it started, in the autosave folder
	fakeSave     = "fake.json" // the fake's autosave, as glulxe; as Bocfel, named after the game (fakeSaveName)
	fakeGateWait = 5 * time.Second
	fakeGatePoll = 5 * time.Millisecond
	fakeFailExit = 3
)

// fakeState is the fake game's state, as its autosave keeps it.
type fakeState struct {
	Gen    int    `json:"gen"`
	Fresh  int    `json:"fresh"` // the window numbers' offset
	Bob    bool   `json:"bob"`   // in Bob's room, else Alice's
	Moves  int    `json:"moves"`
	Char   bool   `json:"char"`   // a key asked for
	Prompt string `json:"prompt"` // a file asked for: "save", "restore" or "transcript"
}

// fakeInterpreter speaks RemGlk on stdin and stdout, as glulxe or
// Bocfel built with it does, about a made-up game of two rooms: it
// autosaves in the folder --autodir or BOCFEL_AUTOSAVE_DIRECTORY names,
// restores from it with --autorestore or, as Bocfel, when one is there,
// and answers a refresh with the whole screen.
func fakeInterpreter() {
	args := os.Args[1:]
	dir, bocfel := os.Getenv("BOCFEL_AUTOSAVE_DIRECTORY"), true
	if i := slices.Index(args, "--autodir"); i >= 0 && i+1 < len(args) {
		dir, bocfel = args[i+1], false
	}
	seed := "none"
	for i, a := range args {
		if (a == "--rngseed" || a == "-z") && i+1 < len(args) {
			seed = args[i+1]
			if seed != ifReplaySeed {
				seed = "fresh"
			}
		}
	}
	out := json.NewEncoder(os.Stdout)
	in := json.NewDecoder(os.Stdin)
	fail := func(message string) {
		out.Encode(map[string]any{"type": "error", "message": message})
		os.Exit(1)
	}
	var st fakeState
	saveName := fakeSave
	if bocfel {
		saveName = fakeSaveName(args[len(args)-1])
	}
	data, err := os.ReadFile(filepath.Join(dir, saveName))
	restore := err == nil && (bocfel || slices.Contains(args, "--autorestore"))
	if !restore && slices.Contains(args, "--autorestore") {
		update(out, 1, nil, "Fake fatal error: autorestore failed.", nil)
		return
	}
	if restore {
		if json.Unmarshal(data, &st) != nil {
			update(out, 1, nil, "Fake fatal error: autorestore failed.", nil)
			return
		}
	} else {
		st = fakeState{Fresh: int(time.Now().UnixNano() % 7)}
	}
	note := func(format string, v ...any) {
		f, err := os.OpenFile(filepath.Join(dir, fakeRuns), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err == nil {
			fmt.Fprintf(f, format+"\n", v...)
			f.Close()
		}
	}
	note("run restore=%t seed=%s", restore, seed)
	var first map[string]any
	if in.Decode(&first) != nil || first["type"] != "init" {
		fail("First input event must be 'init'")
	}
	save := func() {
		data, _ := json.Marshal(st)
		os.WriteFile(filepath.Join(dir, saveName), data, 0o600)
	}
	grid := func(all bool) map[int]string {
		room := "Alice's room"
		if st.Bob {
			room = "Bob's room"
		}
		lines := map[int]string{0: fmt.Sprintf(" %-30s Moves: %d ", room, st.Moves)}
		if all {
			lines[1] = " Score: 0 "
		}
		return lines
	}
	answer := func(text string, all bool) {
		save() // before the update, as the interpreters autosave
		update(out, st.Gen, &st, text, grid(all))
	}
	if !restore {
		st.Gen = 1
		answer("Welcome, Alice. Bob waits next door.\n>", true)
	}
	for {
		var e struct {
			Type     string
			Gen      int
			Window   int
			Value    *string
			Response string
		}
		if err := in.Decode(&e); err == io.EOF {
			fail("data: Unexpected end of input")
		} else if err != nil {
			fail("bad input")
		}
		if e.Type == "refresh" {
			update(out, st.Gen, &st, "Earlier text.\n>", grid(true))
			continue
		}
		if e.Gen != st.Gen {
			fail("Input generation number does not match.")
		}
		value := ""
		if e.Value != nil {
			value = *e.Value
		}
		st.Gen++
		switch {
		case e.Type == "specialresponse":
			if st.Prompt == "" || e.Value != nil {
				fail("unexpected special response")
			}
			st.Prompt = ""
			answer("Failed.\n>", false)
			continue
		case st.Prompt != "":
			fail("a file was asked for")
		case e.Window != fakeBuffer+st.Fresh:
			fail("no such window")
		case st.Char:
			if e.Type != "char" {
				fail("a key was asked for")
			}
			st.Char = false
			note("key %s", value)
			answer("You pressed "+value+".\n>", false)
			continue
		case e.Type != "line":
			fail("a line was asked for")
		}
		note("command %s", value)
		st.Moves++
		switch value {
		case "east", "west":
			st.Bob = value == "east"
			room := "Alice's room. Bob's is east."
			if st.Bob {
				room = "Bob's room. Alice's is west."
			}
			answer(room+"\n>", false)
		case "seed":
			answer("seed "+seed+"\n>", false)
		case "save", "restore", "script":
			st.Prompt = value
			save()
			mode, kind := "write", "save"
			switch value {
			case "restore":
				mode = "read"
			case "script":
				kind = "transcript"
			}
			out.Encode(map[string]any{"type": "update", "gen": st.Gen, "input": []any{},
				"specialinput": map[string]any{"type": "fileref_prompt", "filemode": mode, "filetype": kind}})
		case "key":
			st.Char = true
			answer("Press a key.", false)
		case "slow":
			for start := time.Now(); time.Since(start) < fakeGateWait; time.Sleep(fakeGatePoll) {
				if _, err := os.Stat(filepath.Join(dir, fakeGate)); err == nil {
					break
				}
			}
			answer("Done waiting.\n>", false)
		case "fail":
			fmt.Fprintf(os.Stderr, "fake interpreter broke at %s\n", args[len(args)-1])
			os.Exit(fakeFailExit)
		case "quit":
			save()
			update(out, st.Gen, nil, "Bye, Alice.", grid(false))
		default:
			answer("You typed "+value+".\n>", false)
		}
	}
}

// fakeSaveName is the fake Bocfel's autosave for game: named, as
// Bocfel's is, after the game file's name and what is in it, so a game
// changed finds none and starts afresh, without a word.
func fakeSaveName(game string) string {
	data, _ := os.ReadFile(game)
	return fmt.Sprintf("%s-%08x.json", filepath.Base(game), crc32.ChecksumIEEE(data))
}

// update writes a RemGlk update: text in the buffer window, the grid's
// lines, and the input st asks for, none with st nil.
func update(out *json.Encoder, gen int, st *fakeState, text string, grid map[int]string) {
	offset := 0
	if st != nil {
		offset = st.Fresh
	}
	var paragraphs []any
	for _, line := range strings.Split(text, "\n") {
		paragraphs = append(paragraphs, map[string]any{"content": []any{map[string]any{"style": "normal", "text": line}}})
	}
	content := []any{map[string]any{"id": fakeBuffer + offset, "text": paragraphs}}
	if len(grid) > 0 {
		var lines []any
		for _, n := range slices.Sorted(maps.Keys(grid)) {
			lines = append(lines, map[string]any{"line": n, "content": []any{map[string]any{"style": "normal", "text": grid[n]}}})
		}
		content = append([]any{map[string]any{"id": fakeGrid + offset, "lines": lines}}, content...)
	}
	input := []any{}
	if st != nil {
		kind := "line"
		if st.Char {
			kind = "char"
		}
		input = append(input, map[string]any{"id": fakeBuffer + offset, "gen": gen, "type": kind})
	}
	out.Encode(map[string]any{"type": "update", "gen": gen, "content": content, "input": input})
}
