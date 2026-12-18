// Command storyengine plays interactive stories in signalbot's chats: a
// story's lines arrive one at a time, with real-time waits between them,
// and the reader picks what happens next with buttons, where the chat
// shows them, or /pick. Stories are Twee files (Twine 1, Tweego), or
// folders in a waypoints/categories JSON format; see docs/FORMAT.md.
//
// It is an MCP server on stdio (protocol 2025-06-18, newline-delimited
// JSON-RPC) that speaks signalbot's addon extension: signalbot starts it
// as a child process, calls its tools for /story, /pick and button
// presses, and reads its outbox for its posts. Stdout carries nothing but
// the protocol. It keeps its state and its own log in STORY_STATE_DIR; the
// log never holds a story's text, a passage's name or a chat's messages.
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
// Every setting is a STORY_ variable, which signalbot passes to an addon
// server called story; see README.md.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"
)

// maxLog is the size past which the log is moved aside at start, keeping
// one old log.
const maxLog = 4 << 20

// helpText is "storyengine help": the subcommands, and how the engine
// itself is run.
const helpText = `storyengine: plays chat stories, as an addon of signalbot.

  storyengine                 run as signalbot's addon (signalbot starts it)
  storyengine check [FILE…]   what in each story, folder or package can't be played;
                              -v (--verbose) shows every note, -vv more detail;
                              with no FILE, the current folder
  storyengine playthrough STORY|FOLDER [-runs N] [-seed N] [-steps N]
                              seeded random runs, counts only; -o FILE saves results,
                              -compare FILE compares with a previous report
  storyengine reload|scan     load new stories from the state or stories directory
                              (STORY_STATE_DIR overrides socket discovery)
  storyengine slim [-v] [PACKAGE|FOLDER] [-o OUT]
                              a copy of a game package with only what stories need;
                              a folder's packages each, by default the current one
  storyengine fixstamp [-check] PACKAGE FIXFILE
                              fill in a fix file's English and source stamps
  storyengine help            this help (also -h, --help)

The README says how to set it up, and docs/DETAILS.md how it plays.
`

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "reload", "scan":
			if len(os.Args) != 2 {
				fmt.Fprintln(os.Stderr, "usage: storyengine "+os.Args[1])
				os.Exit(2)
			}
			msg, err := requestReload(os.Getenv("STORY_STATE_DIR"))
			if err != nil {
				fmt.Fprintln(os.Stderr, "storyengine "+os.Args[1]+":", err)
				os.Exit(1)
			}
			fmt.Println(msg)
			return
		case "playthrough":
			os.Exit(playthrough(os.Args[2:], os.Stdout))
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
		os.Exit(checkFiles(os.Args[2:], os.Stdout))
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
		fmt.Fprintf(os.Stderr, "storyengine: %v\n", err)
		return 1
	}
	debug.SetMemoryLimit(cfg.MemLimit)
	logger, closeLog, err := openLog(cfg.StateDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "storyengine: %v\n", err)
		return 1
	}
	defer closeLog()
	if remote, err = newRemote(cfg.Translations, logger.Printf); err != nil {
		logger.Printf("%v", err)
	}
	s, st, err := openServer(cfg, realClock{}, logger)
	if err != nil {
		logger.Printf("can't start: %v", err)
		fmt.Fprintf(os.Stderr, "storyengine: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if listener, err := s.listenReload(); err != nil {
		logger.Printf("reload unavailable: %v", err)
	} else {
		defer listener.Close()
	}
	go s.finish(st)
	err = s.srv.Run(ctx, os.Stdin, stdout)
	if s.isLoaded() { // else nothing has changed, and finish may still be restoring
		s.stopTimers()
		s.save()
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		logger.Printf("stopped: %v", err)
		return 1
	}
	logger.Printf("stopped")
	return 0
}

// openLog opens the engine's own log, storyengine.log in dir, moving a
// large one aside to storyengine.log.1 first.
func openLog(dir string) (*log.Logger, func(), error) {
	path := filepath.Join(dir, "storyengine.log")
	if st, err := os.Stat(path); err == nil && st.Size() > maxLog {
		os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return nil, nil, fmt.Errorf("can't open its log in STORY_STATE_DIR: %v", err)
	}
	return log.New(f, "", log.LstdFlags), func() { f.Close() }, nil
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
