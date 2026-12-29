// Command storyengine plays interactive stories in signalbot's chats: a
// story's lines arrive one at a time, with real-time waits between them,
// and the reader picks what happens next with buttons, where the chat
// shows them, or /pick. Stories are Twee files (Twine 1, Tweego), or
// folders in a waypoints/categories JSON format; see docs/bots/formats/README.md.
//
// It is an MCP server on stdio (protocol 2025-06-18, newline-delimited
// JSON-RPC) that speaks signalbot's addon extension: signalbot starts it
// as a child process, calls its tools for /story, /pick and button
// presses, and reads its outbox for its posts. Stdout carries nothing but
// the protocol. It keeps its state and routine log in STORY_STATE_DIR.
// The log never holds a story's text, a passage's name or a chat's messages.
//
// "storyengine check [-v] FILE…" checks story files and folder stories
// and exits, for authors; -v lists each passage no path reaches, not
// only each block of them, and how each passage derived from a game
// package was found.
//
// "storyengine fixstamp [-check] PACKAGE FIXFILE" fills in the English
// fingerprints of a fix file's corrections (fix.go), printing counts only.
//
// "storyengine slim [PACKAGE|FOLDER] [-o OUT]" writes a slim copy of an Android
// game package or a zipped Unity build, holding only what storyengine reads of it, once it has
// checked that every story plays the same from it (slim.go).
//
// On a terminal, these commands, playthrough and reload draw a progress
// bar on stderr (progress.go); headless, or with -q, they draw none.
//
// Every setting is a STORY_ variable, which signalbot passes to an addon
// server called story; see docs/bots/settings.md.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"
)

// helpText is "storyengine help": the subcommands, and how the engine
// itself is run.
const helpText = `storyengine: plays chat stories, as an addon of signalbot.

  storyengine                 run as signalbot's addon (signalbot starts it)
  storyengine check [-q] [FILE…]
                              what in each story, folder or package can't be played;
                              -v (--verbose) shows every note, -vv more detail;
                              with no FILE, the current folder
  storyengine playthrough STORY|FOLDER [-runs N] [-seed N] [-steps N] [-q]
                              seeded random runs, a table of counts by file and language;
                              -hash adds each package's checksum, -json prints the
                              results as JSON instead; -o FILE saves results,
                              -compare FILE compares the counts with saved results
  storyengine reload|scan [-q]
                              load new stories from the state or stories directory
                              (STORY_STATE_DIR overrides socket discovery)
  storyengine slim [-v] [-q] [PACKAGE|FOLDER] [-o OUT]
                              a copy of a game package with only what stories need;
                              a folder's packages each, by default the current one
  storyengine fixstamp [-check] [-q] PACKAGE FIXFILE
                              fill in a fix file's English and source stamps
  storyengine help            this help (also -h, --help)

On a terminal, check, playthrough, reload, slim and fixstamp show their
progress on stderr: a bar on one line, redrawn in place and erased before
anything else is printed. -q, or stderr not a terminal (a pipe, a file,
TERM=dumb), shows none, and they print only what they always have.

docs/bots/README.md says how to set it up and how it plays.
`

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "reload", "scan", "playthrough", "check", "fixstamp", "slim":
			progressOut = terminalStderr() // a command's progress bar, on a terminal only
		}
		switch os.Args[1] {
		case "reload", "scan":
			quiet, rest := hasQuiet(os.Args[2:])
			if len(rest) != 0 {
				fmt.Fprintln(os.Stderr, "usage: storyengine "+os.Args[1]+" [-q]")
				os.Exit(2)
			}
			bar := newProgress(os.Args[1], quiet)
			var progress func(done, total int, name string)
			if bar != nil {
				bar.Stage("waiting for the engine", 0, 1)
				progress = func(done, total int, name string) {
					stage := "reading " + name
					if name == "" {
						stage = "adding the stories"
					}
					bar.StageStep(stage, int64(done), int64(total))
				}
			}
			msg, err := requestReloadProgress(os.Getenv("STORY_STATE_DIR"), progress)
			bar.End()
			if err != nil {
				fmt.Fprintln(os.Stderr, "storyengine "+os.Args[1]+":", err)
				os.Exit(1)
			}
			fmt.Println(msg)
			return
		case "playthrough":
			code := playthrough(os.Args[2:], os.Stdout, os.Stderr)
			dropStoryZips()
			os.Exit(code)
		case "help", "-h", "--help", "-help":
			fmt.Print(helpText)
			os.Exit(0)
		}
	}
	if len(os.Args) > 1 && os.Args[1] == "check" {
		r, err := newRemote(os.Getenv("STORY_TRANSLATIONS"), nil)
		if err != nil {
			fmt.Println(err)
		}
		remote = r
		code := checkFiles(os.Args[2:], os.Stdout)
		dropStoryZips()
		os.Exit(code)
	}
	if len(os.Args) > 1 && os.Args[1] == "fixstamp" {
		os.Exit(fixStamp(os.Args[2:], os.Stdout))
	}
	if len(os.Args) > 1 && os.Args[1] == "slim" {
		os.Exit(slimPackage(os.Args[2:], os.Stdout))
	}
	os.Exit(run())
}

func run() int {
	// Stdout is the protocol's: anything else printed by mistake goes to
	// stderr, which signalbot counts but never logs.
	stdout := os.Stdout
	os.Stdout = os.Stderr
	cfg, err := loadConfig(os.Getenv)
	if err == nil {
		err = checkDir(cfg.StateDir)
	}
	if err != nil {
		protocolLog(stdout, "error", fmt.Sprintf("can't start: %v", err))
		return 1
	}
	cg, cgErr := cgroupLimit()
	var memLevel, memNote string
	cfg.MemLimit, memLevel, memNote = chooseMemLimit(cfg.MemLimitSet, cfg.MemLimit, cg, cgErr)
	debug.SetMemoryLimit(cfg.MemLimit)
	logger, closeLog, err := openLog(cfg.StateDir)
	if err != nil {
		protocolLog(stdout, "error", fmt.Sprintf("can't start: %v", err))
		return 1
	}
	defer closeLog()
	s, st, err := openServer(cfg, realClock{}, logger)
	if err != nil {
		protocolLog(stdout, "error", fmt.Sprintf("can't start: %v", err))
		return 1
	}
	s.log.Log(memLevel, memNote)
	if remote, err = newRemote(cfg.Translations, s.log.Printf); err != nil {
		s.log.Log("warning", "invalid STORY_TRANSLATIONS: use an https address without credentials or query")
	}
	if cfg.Media {
		s.media = newMediaFetcher(s.log.Printf)
		s.media.ended = func() { s.mediaExpire() }
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if listener, err := s.listenReload(); err != nil {
		s.log.Printf("reload unavailable: %v", err)
	} else {
		defer listener.Close()
	}
	go s.finish(st)
	go s.dailyFixes(ctx)
	go s.settleMemory(ctx, cfg.MemLimit, cfg.MemLimitSet, cg)
	err = s.srv.Run(ctx, os.Stdin, stdout)
	if s.isLoaded() { // else nothing has changed, and finish may still be restoring
		s.stopTimers()
		s.save()
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		s.log.Printf("stopped: %v", err)
		return 1
	}
	s.log.Print("stopped")
	return 0
}

// protocolLog sends a protocol log even if configuration or state failed
// before the addon server could start. Signalbot reads notifications from
// the moment it launches the process.
func protocolLog(out io.Writer, level, text string) {
	json.NewEncoder(out).Encode(map[string]any{
		"jsonrpc": "2.0", "method": "notifications/message",
		"params": map[string]string{"level": level, "data": text},
	})
}

// clock is the time and timers, real or a test's.
type clock interface {
	Now() time.Time
	AfterFunc(d time.Duration, f func()) stopper
}

// stopper is a timer that can be stopped.
type stopper interface{ Stop() bool }

// realClock is the system's time.
type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

func (realClock) AfterFunc(d time.Duration, f func()) stopper { return time.AfterFunc(d, f) }
