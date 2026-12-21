package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGlulxCatalog(t *testing.T) {
	var container bytes.Buffer
	container.WriteString("FORM\x00\x00\x00\x00IFRS")
	chunk := func(kind string, data []byte) {
		container.WriteString(kind)
		binary.Write(&container, binary.BigEndian, uint32(len(data)))
		container.Write(data)
		if len(data)%2 != 0 {
			container.WriteByte(0)
		}
	}
	program := make([]byte, 36)
	copy(program, "Glul")
	chunk("GLUL", program)
	chunk("IFmd", []byte("<ifindex><story><bibliographic><title>Alice and Bob</title></bibliographic></story></ifindex>"))
	data := container.Bytes()
	binary.BigEndian.PutUint32(data[4:8], uint32(len(data)-8))

	r := newRig(t, nil)
	path := filepath.Join(r.s.cfg.StoryDir, "sample.gblorb")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if added, err := r.s.reload(); err != nil || added != 1 {
		t.Fatalf("reload: %d, %v", added, err)
	}
	st := r.s.stories["sample"]
	if st == nil || st.Title != "Alice and Bob" || st.Category != ifHeading || st.IFPath != path {
		t.Fatalf("unexpected story: %#v", st)
	}
}

func TestZCodeCatalog(t *testing.T) {
	r := newRig(t, nil)
	raw := make([]byte, 64)
	raw[0] = 8
	var blorb bytes.Buffer
	blorb.WriteString("FORM\x00\x00\x00LIFRSZCOD\x00\x00\x00@")
	blorb.Write(raw)
	for name, data := range map[string][]byte{"alice.z8": raw, "bob.zblorb": blorb.Bytes()} {
		if err := os.WriteFile(filepath.Join(r.s.cfg.StoryDir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if added, err := r.s.reload(); err != nil || added != 2 {
		t.Fatalf("reload: %d, %v", added, err)
	}
	for _, name := range []string{"alice", "bob"} {
		st := r.s.stories[name]
		if st == nil || !st.IFZCode || st.Category != ifHeading {
			t.Fatalf("unexpected story: %#v", st)
		}
	}
}

func TestMain(m *testing.M) {
	if os.Getenv(fakeIFEnv) != "" {
		fakeInterpreter()
		return
	}
	os.Exit(m.Run())
}

// gameID is the parser game's id in ifRig.
const gameID = "game"

// ifRig is a rig with a parser game, gameID, that the fake interpreter
// plays, as a Z-code game or a Glulx one.
func ifRig(t *testing.T, zcode bool) *rig {
	t.Helper()
	self, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeIFEnv, "1")
	t.Setenv("STORY_GLULXE", self)
	t.Setenv("STORY_BOCFEL", self)
	r := newRig(t, nil)
	name, data := gameID+".ulx", append([]byte("Glul"), make([]byte, 32)...)
	if zcode {
		name, data = gameID+".z5", append([]byte{5}, make([]byte, 63)...)
	}
	if err := os.WriteFile(filepath.Join(r.s.cfg.StoryDir, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	return r
}

// settle lets every command under way finish and every post due go out,
// and is the posts.
func (r *rig) settle() []string {
	r.t.Helper()
	var got []string
	for range 50 {
		r.s.ifTurns.Wait()
		r.clock.advance(time.Minute)
		posts := r.posts()
		r.s.mu.Lock()
		busy := len(r.s.ifBusy) > 0
		r.s.mu.Unlock()
		got = append(got, posts...)
		if len(posts) == 0 && !busy {
			return got
		}
	}
	r.t.Fatalf("never settled: %q", got)
	return nil
}

// gamePlay is alice's play now, under the lock, for f.
func (r *rig) gamePlay(f func(p *play)) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	f(r.s.chats[aliceDM].Play)
}

// runs is what the fake interpreter noted of its runs for alice's play.
func (r *rig) runs() []string {
	r.t.Helper()
	var dir string
	r.gamePlay(func(p *play) { dir = r.s.ifSaveDir(p) })
	data, err := os.ReadFile(filepath.Join(dir, fakeRuns))
	if err != nil {
		r.t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

// hasPost reports whether posts has want.
func hasPost(posts []string, want string) bool { return slices.Contains(posts, want) }

// TestParserGameAutosave: each command is one run of the interpreter
// from the play's autosave, with no history replayed, for Glulx and
// Z-code alike; the play goes on after a restart, and its autosave
// goes once it is stopped or replaced.
func TestParserGameAutosave(t *testing.T) {
	for _, zcode := range []bool{false, true} {
		t.Run(fmt.Sprint("zcode=", zcode), func(t *testing.T) {
			r := ifRig(t, zcode)
			r.story(gameID, aliceDM, alice, false)
			if posts := r.settle(); !hasPost(posts, "Welcome, Alice. Bob waits next door.\n>") || !hasPost(posts, typeHint) {
				t.Fatalf("the start %q", posts)
			}
			r.reply("east", aliceDM, alice)
			if posts := r.settle(); !hasPost(posts, "Bob's room. Alice's is west.\n>") {
				t.Fatalf("east %q", posts)
			}
			r.restart(nil)
			r.reply("west", aliceDM, alice)
			if posts := r.settle(); !hasPost(posts, "Alice's room. Bob's is east.\n>") {
				t.Fatalf("west, after a restart %q", posts)
			}
			seed := "none" // glulxe keeps its random numbers' state in its autosave
			if zcode {
				seed = "fresh"
			}
			run := "run restore=true seed=" + seed
			want := []string{"run restore=false seed=" + seed, run, "command east", run, "command west"}
			if got := r.runs(); !slices.Equal(got, want) {
				t.Fatalf("runs %q, want %q", got, want)
			}
			r.gamePlay(func(p *play) {
				if p.IFCommands != nil {
					t.Errorf("a history kept: %q", p.IFCommands)
				}
			})
			r.story("stop", aliceDM, alice, false)
			if entries, _ := os.ReadDir(filepath.Join(r.dir, ifSaves)); len(entries) != 0 {
				t.Errorf("autosaves left after a stop: %v", entries)
			}
			r.story(gameID, aliceDM, alice, false)
			r.story("test", aliceDM, alice, false)
			if entries, _ := os.ReadDir(filepath.Join(r.dir, ifSaves)); len(entries) != 0 {
				t.Errorf("autosaves left after another story: %v", entries)
			}
		})
	}
}

// TestParserGameQueue: commands typed while the game's answer is still
// being posted, or while the game is answering, are each sent in turn,
// in the order typed, while the server stays free.
func TestParserGameQueue(t *testing.T) {
	r := ifRig(t, false)
	r.story(gameID, aliceDM, alice, false)
	r.settle()
	r.reply("east", aliceDM, alice)
	r.reply("west", aliceDM, alice)
	r.reply("hello", aliceDM, alice)
	var answers []string
	for _, p := range r.settle() {
		if p != typeHint {
			answers = append(answers, p)
		}
	}
	if want := []string{"Bob's room. Alice's is west.\n>", "Alice's room. Bob's is east.\n>", "You typed hello.\n>"}; !slices.Equal(answers, want) {
		t.Fatalf("answers %q, want %q", answers, want)
	}

	r.reply("slow", aliceDM, alice)
	r.reply("east", aliceDM, alice) // answered at once, the game still running
	r.gamePlay(func(p *play) {
		if !r.s.ifBusy[p.IFSave] || !slices.Equal(p.IFQueue, []string{"east"}) {
			t.Errorf("busy %t, queued %q", r.s.ifBusy[p.IFSave], p.IFQueue)
		}
	})
	var dir string
	r.gamePlay(func(p *play) { dir = r.s.ifSaveDir(p) })
	if err := os.WriteFile(filepath.Join(dir, fakeGate), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	answers = nil
	for _, p := range r.settle() {
		if p != typeHint {
			answers = append(answers, p)
		}
	}
	if want := []string{"Done waiting.\n>", "Bob's room. Alice's is west.\n>"}; !slices.Equal(answers, want) {
		t.Fatalf("answers %q, want %q", answers, want)
	}
}

// TestParserGameFailures: the interpreter's stderr is logged, with no
// path of the game's, and its failures are told as the interpreter's,
// not as a mistake in the story; the game goes on after one.
func TestParserGameFailures(t *testing.T) {
	r := ifRig(t, false)
	r.story(gameID, aliceDM, alice, false)
	r.settle()
	r.reply("fail", aliceDM, alice)
	if posts := r.settle(); !slices.Equal(posts, []string{statusLine(ifTurnFailed)}) {
		t.Fatalf("a failed turn %q", posts)
	}
	logs := r.logs.String()
	if !strings.Contains(logs, "parser game interpreter said: fake interpreter broke at <game>") ||
		strings.Contains(logs, r.s.cfg.StoryDir) || !strings.Contains(logs, "parser game turn failed: "+ifBadOutput) {
		t.Fatalf("the log %q", logs)
	}
	r.reply("east", aliceDM, alice)
	if posts := r.settle(); !hasPost(posts, "Bob's room. Alice's is west.\n>") {
		t.Fatalf("after a failure %q", posts)
	}

	var dir string
	r.gamePlay(func(p *play) { dir = r.s.ifSaveDir(p) })
	if err := os.WriteFile(filepath.Join(dir, fakeSave), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.reply("west", aliceDM, alice)
	if posts := r.settle(); !slices.Equal(posts, []string{statusLine(ifTurnFailed)}) {
		t.Fatalf("an autosave that can't be restored %q", posts)
	}
	if logs := r.logs.String(); !strings.Contains(logs, "parser game turn failed: "+ifNoRestore) {
		t.Fatalf("the log %q", logs)
	}

	t.Setenv("STORY_GLULXE", filepath.Join(t.TempDir(), "missing"))
	r.story("stop", aliceDM, alice, false)
	if got := words(r.story(gameID, aliceDM, alice, false)); got != cantInterpret {
		t.Fatalf("no interpreter: %q", got)
	}
	if logs := r.logs.String(); !strings.Contains(logs, "can't start: "+ifCantStart) {
		t.Fatalf("the log %q", logs)
	}
}

// TestParserGameFiles: a save or restore is answered by the chat, which
// keeps the game's place itself, not as a failure; another file the game
// asks for is refused with a note; the game goes on.
func TestParserGameFiles(t *testing.T) {
	r := ifRig(t, false)
	r.story(gameID, aliceDM, alice, false)
	r.settle()
	for _, c := range []struct{ command, want string }{
		{"save", statusLine(ifSaveNote)},
		{"restore", statusLine(ifRestoreNote)},
		{"script", statusLine(ifFileNote)},
	} {
		r.reply(c.command, aliceDM, alice)
		posts := r.settle()
		if !hasPost(posts, c.want) || c.command != "script" && slices.ContainsFunc(posts, func(p string) bool { return strings.Contains(p, "Failed.") }) {
			t.Fatalf("%s: %q", c.command, posts)
		}
	}
	r.reply("east", aliceDM, alice)
	if posts := r.settle(); !hasPost(posts, "Bob's room. Alice's is west.\n>") {
		t.Fatalf("after the files %q", posts)
	}
	r.reply("key", aliceDM, alice)
	r.settle()
	r.reply("zebra", aliceDM, alice)
	if posts := r.settle(); !hasPost(posts, "You pressed z.\n>") {
		t.Fatalf("a key %q", posts)
	}
}

// TestParserGameStatus: status, typed to the game or as /story status,
// shows its status window as last seen, every line of it, without a
// command sent to the game.
func TestParserGameStatus(t *testing.T) {
	r := ifRig(t, false)
	r.story(gameID, aliceDM, alice, false)
	r.settle()
	r.reply("Status", aliceDM, alice)
	if posts := r.settle(); !slices.Equal(posts, []string{"_[Alice's room · Moves: 0]_\n_[Score: 0]_"}) {
		t.Fatalf("status %q", posts)
	}
	r.reply("east", aliceDM, alice)
	r.settle()
	if got := words(r.story("status", aliceDM, alice, false)); got != "_[Bob's room · Moves: 1]_\n_[Score: 0]_" {
		t.Fatalf("/story status %q", got)
	}
	if runs := r.runs(); slices.Contains(runs, "command status") || slices.Contains(runs, "command Status") {
		t.Fatalf("sent to the game: %q", runs)
	}
}

// TestParserGameReplay: a play saved before autosaves, with only its
// commands, has them replayed once, with the seed they were played
// with, into a new autosave; the next command picks up from that.
func TestParserGameReplay(t *testing.T) {
	r := ifRig(t, false)
	r.story(gameID, aliceDM, alice, false)
	r.settle()
	r.gamePlay(func(p *play) { p.IFSave, p.IFCommands = "", []string{"east"} })
	r.reply("seed", aliceDM, alice)
	if posts := r.settle(); !hasPost(posts, "seed "+ifReplaySeed+"\n>") {
		t.Fatalf("the replay %q", posts)
	}
	r.reply("west", aliceDM, alice)
	if posts := r.settle(); !hasPost(posts, "Alice's room. Bob's is east.\n>") {
		t.Fatalf("after the replay %q", posts)
	}
	want := []string{"run restore=false seed=" + ifReplaySeed, "command east", "command seed", "run restore=true seed=none", "command west"}
	if got := r.runs(); !slices.Equal(got, want) {
		t.Fatalf("runs %q, want %q", got, want)
	}
	r.gamePlay(func(p *play) {
		if p.IFCommands != nil || p.IFSave == "" {
			t.Errorf("history %q, autosave %q", p.IFCommands, p.IFSave)
		}
	})
}

// gameDir is the autosave folder of alice's play now.
func (r *rig) gameDir() string {
	var dir string
	r.gamePlay(func(p *play) { dir = r.s.ifSaveDir(p) })
	return dir
}

// answers is posts without the type hints.
func answers(posts []string) []string {
	return slices.DeleteFunc(slices.Clone(posts), func(p string) bool { return p == typeHint })
}

// TestParserGameRestartDuringTurn: a game started again while its last
// command still runs asks for a command at once and answers the next
// at once; the old run's answer is dropped when it ends.
func TestParserGameRestartDuringTurn(t *testing.T) {
	r := ifRig(t, false)
	r.story(gameID, aliceDM, alice, false)
	r.settle()
	r.reply("slow", aliceDM, alice)
	old := r.gameDir()
	r.story("restart", aliceDM, alice, false)
	var posts []string
	for range 10 { // the old command still running
		r.clock.advance(time.Minute)
		posts = append(posts, r.posts()...)
	}
	if !hasPost(posts, typeHint) {
		t.Fatalf("no hint after the restart: %q", posts)
	}
	r.reply("east", aliceDM, alice)
	r.reply("west", aliceDM, alice)
	if err := os.MkdirAll(old, 0o700); err != nil { // swept by the restart
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, fakeGate), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, want := answers(r.settle()), []string{"Bob's room. Alice's is west.\n>", "Alice's room. Bob's is east.\n>"}; !slices.Equal(got, want) {
		t.Fatalf("answers %q, want %q", got, want)
	}
	r.gamePlay(func(p *play) {
		if len(p.IFQueue) != 0 {
			t.Errorf("left queued: %q", p.IFQueue)
		}
	})
}

// TestParserGameQueueAfterBotRestart: commands still queued when the
// bot stops are sent once it starts again, without another typed.
func TestParserGameQueueAfterBotRestart(t *testing.T) {
	r := ifRig(t, false)
	r.story(gameID, aliceDM, alice, false)
	r.settle()
	r.gamePlay(func(p *play) { p.IFQueue = []string{"east", "west"} })
	r.restart(nil)
	if got, want := answers(r.settle()), []string{"Bob's room. Alice's is west.\n>", "Alice's room. Bob's is east.\n>"}; !slices.Equal(got, want) {
		t.Fatalf("answers %q, want %q", got, want)
	}
}

// TestParserGameChangedZCode: a Z-code game whose file changed finds no
// autosave of its own, as Bocfel names them after the game, and would
// start afresh: the command fails instead, the play's autosave kept, and
// the play goes on from it once the file is as it was.
func TestParserGameChangedZCode(t *testing.T) {
	r := ifRig(t, true)
	r.story(gameID, aliceDM, alice, false)
	r.settle()
	r.reply("east", aliceDM, alice)
	r.settle()
	game := filepath.Join(r.s.cfg.StoryDir, gameID+".z5")
	data, err := os.ReadFile(game)
	if err != nil {
		t.Fatal(err)
	}
	kept := fakeSaveName(game)
	changed := slices.Clone(data)
	changed[len(changed)-1]++
	if err := os.WriteFile(game, changed, 0o600); err != nil {
		t.Fatal(err)
	}
	r.reply("west", aliceDM, alice)
	if posts := r.settle(); !slices.Equal(posts, []string{statusLine(ifTurnFailed)}) {
		t.Fatalf("a changed game %q", posts)
	}
	if logs := r.logs.String(); !strings.Contains(logs, "parser game turn failed: "+ifNoRestore) {
		t.Fatalf("the log %q", logs)
	}
	if saves := autosaves(r.gameDir()); len(saves) != 1 || !saves[kept] {
		t.Fatalf("autosaves %v", saves)
	}
	if err := os.WriteFile(game, data, 0o600); err != nil {
		t.Fatal(err)
	}
	r.reply("west", aliceDM, alice)
	r.settle()
	if got := words(r.story("status", aliceDM, alice, false)); got != "_[Alice's room · Moves: 2]_\n_[Score: 0]_" {
		t.Fatalf("status %q", got)
	}
}

// TestStatusWithNoParserGame: /story status with no story on, or with a
// choice story on, says why there's no status line instead of looking
// for a story called status; in a group it gets no answer, as /story map
// does. A story that is called status still starts by that name.
func TestStatusWithNoParserGame(t *testing.T) {
	r := newRig(t, nil)
	if got := words(r.story("status", aliceDM, alice, false)); got != statusLine(noStoryText) {
		t.Errorf("/story status with no story %q", got)
	}
	r.story("test", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.ops()
	if got := words(r.story("status", aliceDM, alice, false)); got != ifOnlyStatus {
		t.Errorf("/story status in a choice story %q", got)
	}
	g := groupRig(t, "discord", nil)
	if res := g.groupStory("status", alice, aliceDM, ""); !empty(res) {
		t.Errorf("/story status in a group %+v", res)
	}
	if ops := g.ops(); len(ops) != 0 {
		t.Errorf("/story status in a group: ops %+v", ops)
	}
	writeStory(t, filepath.Join(g.dir, "stories"), "status", ":: Start\nAlice waves.\n")
	g.restart(nil)
	g.groupStory("status", alice, aliceDM, "")
	g.clock.advance(time.Minute)
	if ops := g.ops(); !slices.ContainsFunc(ops, func(o outboxOp) bool { return o.Chat == aliceDM && o.Op == "post" }) {
		t.Errorf("a story called status from a group: ops %+v", ops)
	}
}
