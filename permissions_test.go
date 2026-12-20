package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Permission failures in the stories directory, and in the files and
// folders it holds, reach the bot as warnings, without losing the other
// readable stories or sending story text to its log.
func TestStoryPermissionWarnings(t *testing.T) {
	for _, name := range []string{"stories", "blocked.twee", "nested", "nested/blocked.txt", "blocked.add.twee", "blocked.zip", "nested/blocked.apk"} {
		t.Run(name, func(t *testing.T) {
			state := t.TempDir()
			dir := filepath.Join(state, "stories")
			if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o700); err != nil {
				t.Fatal(err)
			}
			writeStory(t, dir, "readable", ":: Start\nHello, Alice.\n")
			path := filepath.Join(dir, name)
			switch name {
			case "stories":
				path = dir
			case "nested":
			default:
				if err := os.WriteFile(path, []byte(":: Start\nHello, Bob.\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				if strings.HasSuffix(name, ".add.twee") {
					writeStory(t, dir, "blocked", ":: Start\nHello, Bob.\n")
				}
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(path, info.Mode().Perm()) })
			if f, err := os.Open(path); err == nil {
				f.Close()
				t.Skip("filesystem permissions are not enforced for this user")
			} else if !errors.Is(err, fs.ErrPermission) {
				t.Fatal(err)
			}

			var wire bytes.Buffer
			s, _, err := openServer(config{StoryDir: dir, StateDir: state}, realClock{}, nil)
			if err != nil {
				t.Fatal(err)
			}
			s.loadStories()
			if (s.stories["readable"] != nil) != (name != "stories") {
				t.Fatal("unexpected result for the readable story")
			}
			if err := s.srv.Run(context.Background(), strings.NewReader(""), &wire); err != nil {
				t.Fatal(err)
			}
			if !hasPermissionWarning(t, &wire, path) {
				t.Fatalf("no permission warning in bot log: %s", wire.String())
			}
			if _, err := os.Stat(filepath.Join(state, "storyengine.log")); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("unexpected local log: %v", err)
			}
			if strings.Contains(wire.String(), "Hello, Bob.") {
				t.Fatal("story text reached the bot log")
			}
		})
	}
}

func hasPermissionWarning(t *testing.T, wire *bytes.Buffer, path string) bool {
	t.Helper()
	for _, line := range bytes.Split(wire.Bytes(), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var m struct {
			Method string
			Params struct{ Level, Data string }
		}
		if err := json.Unmarshal(line, &m); err != nil {
			t.Fatal(err)
		}
		if m.Method == "notifications/message" && m.Params.Level == "warning" &&
			strings.Contains(m.Params.Data, "permission denied") && strings.Contains(m.Params.Data, path) {
			return true
		}
	}
	return false
}

func TestMissingStoriesDirectoryIsNotPermissionWarning(t *testing.T) {
	state := t.TempDir()
	var wire bytes.Buffer
	s, _, err := openServer(config{StoryDir: filepath.Join(state, "missing"), StateDir: state}, realClock{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.loadStories()
	if err := s.srv.Run(context.Background(), strings.NewReader(""), &wire); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(wire.String(), `"level":"warning"`) {
		t.Fatalf("missing directory reported as permission warning: %s", wire.String())
	}
}

func TestStoryDiagnosticsStayInLocalLog(t *testing.T) {
	state := t.TempDir()
	logger, closeLog, err := openLog(state)
	if err != nil {
		t.Fatal(err)
	}
	defer closeLog()
	s, _, err := openServer(config{StateDir: state}, realClock{}, logger)
	if err != nil {
		t.Fatal(err)
	}
	const diagnostic = "story test: 7 problems; run storyengine check"
	s.log.Printf("%s", diagnostic)
	s.log.Log("notice", "ready")
	var wire bytes.Buffer
	if err := s.srv.Run(context.Background(), strings.NewReader(""), &wire); err != nil {
		t.Fatal(err)
	}
	local, err := os.ReadFile(filepath.Join(state, "storyengine.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(local), diagnostic) || strings.Contains(wire.String(), diagnostic) ||
		!strings.Contains(wire.String(), "ready") {
		t.Fatalf("incorrect log routing: local %q, wire %q", local, wire.String())
	}
}
