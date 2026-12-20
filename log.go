package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/robdevops/signalbot/addon"
)

// engineLogger keeps routine diagnostics local and forwards explicit
// protocol notices and warnings to Signalbot.
type engineLogger struct {
	srv   *addon.Server
	local *log.Logger
}

func (l engineLogger) Print(v ...any) {
	if l.local != nil {
		l.local.Print(v...)
	}
}

func (l engineLogger) Printf(f string, v ...any) {
	if l.local != nil {
		l.local.Printf(f, v...)
	}
}

func (l engineLogger) Log(level, text string) {
	l.Print(text)
	if l.srv != nil {
		l.srv.Log(level, text)
	}
}

// openLog keeps one rotated copy when the service starts with a large log.
func openLog(dir string) (*log.Logger, func(), error) {
	const maxLog = 4 << 20
	path := filepath.Join(dir, "storyengine.log")
	if st, err := os.Stat(path); err == nil && st.Size() > maxLog {
		os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return nil, nil, fmt.Errorf("can't open its log in STORY_STATE_DIR: %w", err)
	}
	return log.New(f, "", log.LstdFlags), func() { f.Close() }, nil
}
