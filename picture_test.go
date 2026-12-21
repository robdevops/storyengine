package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
)

// slowPictureRig is a rig playing a story whose pictures are slow to
// read: each read waits for release. Its reads come on opened.
func slowPictureRig(t *testing.T) (r *rig, opened chan string, release chan struct{}) {
	r = newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "garden", ":: Start\nHello.\n<<img a.png>>Here is the garden.\nDone.\n")
	r.restart(nil)
	opened, release = make(chan string, 4), make(chan struct{})
	r.s.mu.Lock()
	r.s.stories["garden"].Picture = &story.Picture{Slow: true, Open: func(name string) ([]byte, error) {
		opened <- name
		<-release
		return []byte(pngA), nil
	}}
	r.s.mu.Unlock()
	r.story("garden", aliceDM, alice, true)
	for range 100 {
		r.clock.advance(100 * time.Millisecond)
		select {
		case <-opened:
			return r, opened, release
		default:
		}
	}
	t.Fatal("the picture isn't read ahead of its line")
	return nil, nil, nil
}

// posted is the posts among ops with text.
func posted(ops []outboxOp, text string) []outboxOp {
	return slices.DeleteFunc(slices.Clone(ops), func(op outboxOp) bool { return op.Op != "post" || op.Text != text })
}

// TestSlowPictureOutsideLock: a story's picture that is slow to read is
// read ahead of its line, without the server's lock; its line waits for
// it, then is posted with it.
func TestSlowPictureOutsideLock(t *testing.T) {
	r, _, release := slowPictureRig(t)
	locked := false
	for range 100 {
		if r.s.mu.TryLock() {
			r.s.mu.Unlock()
			locked = true
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !locked {
		t.Fatal("the lock is held while a picture is read")
	}
	r.clock.advance(5 * time.Second)
	ops := r.ops()
	if len(posted(ops, "Hello.")) != 1 || len(posted(ops, "Here is the garden.")) != 0 {
		t.Fatalf("the picture's line didn't wait for it: %+v", ops)
	}
	close(release)
	r.s.pictureReads.Wait()
	r.clock.advance(time.Minute)
	ops = r.ops()
	if got := posted(ops, "Here is the garden."); len(got) != 1 || len(got[0].Images) != 1 {
		t.Fatalf("the line posted without its picture: %+v", ops)
	}
	if len(posted(ops, "Done.")) != 1 {
		t.Fatalf("the story didn't go on: %+v", ops)
	}
}

// TestSlowPictureTooLong: a picture still being read after
// picturePatience is left out, and its line posted without it, which
// is logged once.
func TestSlowPictureTooLong(t *testing.T) {
	r, _, release := slowPictureRig(t)
	defer func() {
		close(release)
		r.s.pictureReads.Wait()
	}()
	r.clock.advance(picturePatience + time.Minute)
	ops := r.ops()
	if got := posted(ops, "Here is the garden."); len(got) != 1 || len(got[0].Images) != 0 {
		t.Fatalf("the line waited past its patience: %+v", ops)
	}
	if n := strings.Count(r.logs.String(), "posted without it"); n != 1 {
		t.Errorf("logged %d times:\n%s", n, r.logs.String())
	}
}

// TestPictureType: a picture's type and name are its file's, but a JPEG
// named as a PNG, as a Unity picture is, is posted as a JPEG.
func TestPictureType(t *testing.T) {
	jpg, png := []byte(jpegStart+"Alice"), []byte("\x89PNG\r\n\x1a\nBob")
	for _, c := range []struct {
		file       string
		b          []byte
		mime, name string
	}{
		{"level0/0/12.png", jpg, "image/jpeg", "12.jpg"},
		{"level0/0/12.png", png, "image/png", "12.png"},
		{"pictures/gate.jpeg", jpg, "image/jpeg", "gate.jpeg"},
		{"pictures/gate.webp", []byte("RIFF"), "image/webp", "gate.webp"},
	} {
		if mime, name := pictureType(c.file, c.b); mime != c.mime || name != c.name {
			t.Errorf("%s: %s %s, want %s %s", c.file, mime, name, c.mime, c.name)
		}
	}
}
