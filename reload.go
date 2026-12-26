package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/robdevops/storyengine/story"
)

const reloadSocket = "reload.sock"

// The reload socket's protocol: a client sends a request on a line, and
// the server answers with a line, "Added N stories" or "error: …", and
// closes. A client that draws a progress bar asks reloadProgressRequest
// instead, and the server sends first a line "progress DONE TOTAL NAME"
// as it reads each thing in the stories folder; a server older than it
// closes at once without an answer, and the client asks again the plain
// way. An older client never asks for progress, and gets only the line.
const (
	reloadRequest         = "reload"
	reloadProgressRequest = "reload progress"
	reloadProgressPrefix  = "progress "
	reloadWriteWait       = 5 * time.Second
)

// requestReload asks the engine running in dir, or found as reloadDir
// finds it, to reload, and is its answer.
func requestReload(dir string) (string, error) {
	return requestReloadProgress(dir, nil)
}

// requestReloadProgress is requestReload, calling progress, if it isn't
// nil, with how many of the things in the stories folder the engine has
// read, of how many, and the name of the next: it asks for them.
func requestReloadProgress(dir string, progress func(done, total int, name string)) (string, error) {
	dir, err := reloadDir(dir)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, reloadSocket)
	if progress != nil {
		msg, answered, err := askReload(path, reloadProgressRequest, progress)
		if answered || err != nil {
			return msg, err
		}
		// an older engine, which closed without a word: ask it the plain way
	}
	msg, answered, err := askReload(path, reloadRequest, nil)
	if err == nil && !answered {
		err = io.EOF
	}
	return msg, err
}

// askReload sends req to the socket at path and is the answer, and
// whether one came: none, and no error, if it closed before a line.
func askReload(path, req string, progress func(done, total int, name string)) (string, bool, error) {
	c, err := net.DialTimeout("unix", path, 5*time.Second)
	if err != nil {
		return "", false, err
	}
	defer c.Close()
	if _, err = fmt.Fprintln(c, req); err != nil {
		return "", false, err
	}
	r := bufio.NewReader(c)
	lines := 0
	for {
		line, err := r.ReadString('\n')
		if errors.Is(err, io.EOF) && line == "" && lines == 0 {
			return "", false, nil
		}
		if err != nil {
			if lines > 0 && errors.Is(err, io.EOF) {
				err = errors.New("the engine closed the connection before it answered")
			}
			return "", true, err
		}
		lines++
		if rest, ok := strings.CutPrefix(line, reloadProgressPrefix); ok && progress != nil {
			if done, total, name, ok := parseReloadProgress(rest); ok {
				progress(done, total, name)
			}
			continue
		}
		if msg, ok := strings.CutPrefix(line, "error: "); ok {
			return "", true, errors.New(strings.TrimSpace(msg))
		}
		return strings.TrimSpace(line), true, nil
	}
}

// parseReloadProgress reads "DONE TOTAL NAME" of a progress line.
func parseReloadProgress(s string) (done, total int, name string, ok bool) {
	f := strings.SplitN(strings.TrimRight(s, "\r\n"), " ", 3)
	if len(f) < 2 {
		return 0, 0, "", false
	}
	done, err1 := strconv.Atoi(f[0])
	total, err2 := strconv.Atoi(f[1])
	if err1 != nil || err2 != nil || done < 0 || total < 0 {
		return 0, 0, "", false
	}
	if len(f) == 3 {
		name = f[2]
	}
	return done, total, name, true
}

// reloadDir is dir, or if it is "", the current folder or its parent,
// whichever has a reload socket.
func reloadDir(dir string) (string, error) {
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
	return dir, nil
}

// Serve one local request at a time.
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
			cmd, err := bufio.NewReader(c).ReadSlice('\n')
			if req := strings.TrimSuffix(string(cmd), "\n"); err == nil && (req == reloadRequest || req == reloadProgressRequest) {
				<-s.loaded
				var progress func(done, total int, name string)
				if req == reloadProgressRequest {
					progress = reloadProgressTo(c)
				}
				done, err := s.reloadProgress(progress)
				wait := time.Duration(0) // a plain reload's one line, into an empty buffer, can't block
				if progress != nil {
					wait = reloadWriteWait // a client that stopped reading must not hold up later reloads
				}
				answerReload(c, done, err, wait)
			}
			c.Close()
		}
	}()
	return l, nil
}

// reloaded is what a reload did: how many stories it added, in how many
// it changed the text, and what it couldn't get of the translations at
// STORY_TRANSLATIONS, "" for nothing.
type reloaded struct {
	added, updated int
	trouble        string
}

// String is a reload's answer, one line.
func (r reloaded) String() string {
	out := "Added " + plural(r.added, "story", "stories")
	if r.updated > 0 {
		out += ", updated the text of " + strconv.Itoa(r.updated)
	}
	if r.trouble != "" {
		out += "; " + printable(r.trouble)
	}
	return out
}

// answerReload writes a reload's answer to c: within wait if it isn't
// 0, else with no deadline, as a plain reload always has.
func answerReload(c net.Conn, done reloaded, err error, wait time.Duration) {
	deadline := time.Time{}
	if wait > 0 {
		deadline = time.Now().Add(wait)
	}
	c.SetWriteDeadline(deadline)
	if err != nil {
		fmt.Fprintln(c, "error:", err)
	} else {
		fmt.Fprintln(c, done)
	}
}

// reloadProgressTo is a reload's progress, written to c as progress
// lines, until a write fails: a client that is gone, or doesn't read.
func reloadProgressTo(c net.Conn) func(done, total int, name string) {
	failed := false
	return func(done, total int, name string) {
		if failed {
			return
		}
		c.SetWriteDeadline(time.Now().Add(reloadWriteWait))
		_, err := fmt.Fprintf(c, "%s%d %d %s\n", reloadProgressPrefix, done, total, printable(name))
		failed = err != nil
	}
}

// Scan off the play lock. Keep existing stories and their extras together:
// running plays may still refer to passages from the original version.
// Two kinds, though, are replaced with the one read now, and their extras
// with them: a story whose lazy Engine failed to build (buildFailed), and
// one whose package is the same but for its fix files, as when a
// translation has changed at STORY_TRANSLATIONS (textStamp.refixed). Fixes
// change text only, so the passages and choices a play is at are in the
// new one too, as they are after a restart: what the play has still to
// post of its passage keeps its old text, and the next is in the new.
// reload is how many stories were added.
func (s *server) reload() (int, error) {
	done, err := s.reloadProgress(nil)
	return done.added, err
}

// botReload is a reload the bot asked for, being told to reload itself
// (systemctl reload signalbot): what it did goes to the bot's log.
func (s *server) botReload(ctx context.Context) error {
	select {
	case <-s.loaded:
	case <-ctx.Done():
		return ctx.Err()
	}
	done, err := s.reloadProgress(nil)
	if err != nil {
		s.log.Log("warning", "reload failed: "+err.Error())
		return err
	}
	s.log.Log("notice", "reload: "+done.String())
	return nil
}

// fixesEvery is how often a running engine looks for changed files at
// STORY_TRANSLATIONS.
const fixesEvery = 24 * time.Hour

// dailyFixes looks for changed files at STORY_TRANSLATIONS every
// fixesEvery from now, until ctx is done; never, with no address.
func (s *server) dailyFixes(ctx context.Context) {
	if remote == nil {
		return
	}
	select {
	case <-s.loaded:
	case <-ctx.Done():
		return
	}
	var arm func()
	arm = func() {
		s.clock.AfterFunc(fixesEvery, func() {
			if ctx.Err() == nil {
				s.checkFixes()
				arm()
			}
		})
	}
	arm()
}

// checkFixes fetches the index at STORY_TRANSLATIONS, and reloads if it
// has changed. The bot's log hears only of new text or trouble.
func (s *server) checkFixes() {
	s.reloading.Lock() // a reload is using the address
	changed, err := remote.changed()
	s.reloading.Unlock()
	if err != nil {
		s.log.Log("warning", "the daily check for translations failed: "+err.Error())
		return
	}
	if !changed {
		return
	}
	done, err := s.reloadProgress(nil)
	switch {
	case err != nil:
		s.log.Log("warning", "the daily check for translations: reload failed: "+err.Error())
	case done.trouble != "":
		s.log.Log("warning", "the daily check for translations: "+done.String())
	case done.added+done.updated > 0:
		s.log.Log("notice", "the daily check for translations: "+done.String())
	}
}

// reloadProgress is reload, calling progress, if it isn't nil, as the
// scan reads each thing in the stories folder (loadStories).
func (s *server) reloadProgress(progress func(done, total int, name string)) (reloaded, error) {
	s.reloading.Lock()
	defer s.reloading.Unlock()
	next := &server{cfg: s.cfg, log: s.log, srv: s.srv, clock: s.clock, stories: map[string]*story.Story{}, progress: progress}
	if err := next.loadStories(); err != nil {
		return reloaded{}, err
	}
	next.unbuildLocked() // no play is on a story the reload adds
	s.mu.Lock()
	defer s.mu.Unlock()
	n, updated := 0, 0 // ids new to s.stories, and those with new text
	for id, st := range next.stories {
		if next.extraOf[id] != "" {
			continue
		}
		old := s.stories[id]
		refixed := old != nil && s.texts[id].refixed(next.texts[id])
		if old != nil && (s.extraOf[id] != "" || !refixed && !buildFailed(old)) {
			continue
		}
		// No play is part-way on an Engine that never built: its plays
		// are carried by the new one once it builds (carryOnLocked). The
		// extras the new story has replace the old story's; an old extra
		// it no longer has stays, so that no play's story goes missing.
		if old == nil {
			n++
		}
		if refixed {
			updated++
			s.mapImages = mapCache{} // drawn with the old names
		}
		s.stories[id], s.texts[id] = st, next.texts[id]
		for _, x := range next.extras[id] {
			if prev := s.stories[x]; prev != nil && (old == nil || s.extraOf[x] != id) {
				continue
			} else if prev == nil {
				n++
				s.extras[id] = append(s.extras[id], x)
			}
			s.stories[x] = next.stories[x]
			s.extraOf[x], s.extraAt[x] = id, next.extraAt[x]
		}
	}
	s.gamesLocked()
	for id, c := range s.chats {
		if s.putBackLocked(c) {
			s.armLocked(id, s.carryLocked(id, c, c.Play))
		}
	}
	s.log.Printf("reload: added %d stories, updated the text of %d, %d total", n, updated, len(s.stories))
	return reloaded{added: n, updated: updated, trouble: remote.trouble()}, nil
}

// buildFailed reports whether st's Engine is a lazy one whose build
// failed, as when its package was being replaced at its first play.
func buildFailed(st *story.Story) bool {
	l, ok := st.Engine.(*lazyEngine)
	return ok && l.Built() && l.err != nil
}
