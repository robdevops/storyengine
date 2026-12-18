package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/robdevops/storyengine/story"
)

const reloadSocket = "reload.sock"

func requestReload(dir string) (string, error) {
	// An explicit state directory always wins, even if its server is down.
	if dir == "" {
		for _, candidate := range []string{".", ".."} {
			path := filepath.Join(candidate, reloadSocket)
			info, err := os.Lstat(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return "", err
			}
			if info.Mode()&os.ModeSocket != 0 {
				dir = candidate
				break
			}
		}
		if dir == "" {
			return "", errors.New("no reload.sock in the current or parent directory; run from the engine's state or stories directory, or set STORY_STATE_DIR")
		}
	}
	c, err := net.DialTimeout("unix", filepath.Join(dir, reloadSocket), 5*time.Second)
	if err != nil {
		return "", err
	}
	defer c.Close()
	if _, err = fmt.Fprintln(c, "reload"); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		return "", err
	}
	if msg, ok := strings.CutPrefix(line, "error: "); ok {
		return "", errors.New(strings.TrimSpace(msg))
	}
	return strings.TrimSpace(line), nil
}

// Serve one local request at a time so scans never overlap.
func (s *server) listenReload() (net.Listener, error) {
	path := filepath.Join(s.cfg.StateDir, reloadSocket)
	l, err := net.Listen("unix", path)
	if errors.Is(err, syscall.EADDRINUSE) {
		// A crash can leave the socket behind. Never unlink a live listener or regular file.
		if fi, e := os.Lstat(path); e == nil && fi.Mode()&os.ModeSocket != 0 {
			c, e := net.DialTimeout("unix", path, time.Second)
			if e == nil {
				c.Close()
			} else if errors.Is(e, syscall.ECONNREFUSED) && os.Remove(path) == nil {
				l, err = net.Listen("unix", path)
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if err = os.Chmod(path, 0600); err != nil {
		l.Close()
		return nil, err
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.SetReadDeadline(time.Now().Add(5 * time.Second))
			if cmd, err := bufio.NewReader(c).ReadSlice('\n'); err == nil && string(cmd) == "reload\n" {
				<-s.loaded
				if n, err := s.reload(); err != nil {
					fmt.Fprintln(c, "error:", err)
				} else {
					fmt.Fprintf(c, "Added %s\n", plural(n, "story", "stories"))
				}
			}
			c.Close()
		}
	}()
	return l, nil
}

// Scan off the play lock. Keep existing stories and their extras together:
// running plays may still refer to passages from the original version.
func (s *server) reload() (int, error) {
	next := &server{cfg: s.cfg, log: s.log, srv: s.srv, clock: s.clock, stories: map[string]*story.Story{}}
	if err := next.loadStories(); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	before := len(s.stories)
	for id, st := range next.stories {
		if next.extraOf[id] != "" || s.stories[id] != nil {
			continue
		}
		s.stories[id] = st
		for _, x := range next.extras[id] {
			if s.stories[x] != nil {
				continue
			}
			s.stories[x] = next.stories[x]
			s.extras[id] = append(s.extras[id], x)
			s.extraOf[x], s.extraAt[x] = id, next.extraAt[x]
		}
	}
	s.gamesLocked()
	n := len(s.stories) - before
	s.log.Printf("reload: added %d stories, %d total", n, len(s.stories))
	return n, nil
}
