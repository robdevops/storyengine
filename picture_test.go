package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"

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

// galleryRig is a rig whose bot takes most pictures a post, 0 for an
// older bot, playing e, its pictures as open reads them; and its
// context.
func galleryRig(t *testing.T, most int, e story.Engine, open func(string) ([]byte, error)) (*rig, addon.Context) {
	t.Helper()
	r := newRig(t, nil)
	if most > 0 {
		r.caps = addon.Capability{MaxImages: 32, ImageBytes: 6 << 20}
	}
	st := engineStory("Chat", e)
	st.Plain = ""
	st.Picture = &story.Picture{Open: open, Slow: true}
	r.restartWith(map[string]*story.Story{"chat": st})
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Buttons, ctx.MaxImages = true, most
	return r, ctx
}

// pictured is each post of ops as its text and how many pictures it has.
func pictured(ops []outboxOp) (out []string) {
	for _, o := range ops {
		if o.Op == "post" {
			out = append(out, fmt.Sprint(o.Text, "|", len(o.Images)))
		}
	}
	return out
}

// TestGalleries: the pictures a story sends at once from one sender are
// one post, with the app's notice of them if it has one, or as few as the
// chat takes; ones apart, another's and ones with words are on their own.
func TestGalleries(t *testing.T) {
	res := story.Result{Pictures: map[int]string{}, System: map[int]bool{0: true}, Player: map[int]bool{}, Choices: []story.Link{{Text: "Go", Target: story.EngineChoice(0)}}}
	add := func(wait time.Duration, text, pic string) int {
		i := len(res.Lines)
		res.Lines, res.Waits = append(res.Lines, text), append(res.Waits, []story.Span{{D: wait}})
		if pic != "" {
			res.Pictures[i] = pic
		}
		return i
	}
	add(0, "Alice added a picture to their profile.", "")
	for range 3 {
		add(0, "", "a.png")
	}
	add(3*time.Second, "**Alice:**", "b.png")
	add(999*time.Millisecond, "**Alice:**", "bad.png")
	add(0, "**Alice:**", "c.png")
	add(time.Second, "**Alice:**", "d.png")
	add(0, "**Bob:**", "e.png")
	add(0, "**Bob:** This one", "f.png")
	add(0, "**Bob:**", "g.png")
	res.Player[add(2*time.Second, "", "h.png")] = true
	res.Player[add(0, "", "i.png")] = true
	add(0, "[group chat] **Alice:**", "j.png")
	for range 11 {
		add(0, "[group chat] **Alice:**", "j.png")
	}
	open := func(name string) ([]byte, error) {
		if name == "bad.png" {
			return nil, os.ErrNotExist
		}
		return []byte(pngA), nil
	}
	const notice, group = "_Alice added a picture to their profile._", "[group chat] **Alice:**"
	for most, want := range map[int][]string{
		10: {notice + "|3", "**Alice:**|2", "**Alice:**|1", "**Bob:**|1", "**Bob:** This one|1", "**Bob:**|1", "**You**:|2", "|6", group + "|6"},
		32: {notice + "|3", "**Alice:**|2", "**Alice:**|1", "**Bob:**|1", "**Bob:** This one|1", "**Bob:**|1", "**You**:|2", group + "|12"},
		0: slices.Concat([]string{notice + "|2", "|1", "**Alice:**|2", "**Alice:**|1", "**Bob:**|1", "**Bob:** This one|1", "**Bob:**|1", "**You**:|2"},
			slices.Repeat([]string{"|2"}, 5), []string{group + "|2"}),
	} {
		r, ctx := galleryRig(t, most, oneTurn{&chainEngine{version: 1}, res}, open)
		r.c.tool(storyTool, map[string]string{"args": "chat"}, ctx)
		var ops []outboxOp
		for range 1200 {
			r.clock.advance(100 * time.Millisecond)
			r.s.pictureReads.Wait()
			ops = append(ops, r.ops()...)
		}
		if got := pictured(ops); !slices.Equal(got, want) {
			t.Errorf("%d a post: %q\nwant %q", most, got, want)
		}
		p := r.chatState(aliceDM).Play
		if last := ops[len(ops)-1]; len(last.Buttons) == 0 || last.ID != p.AskPost || p.MaxImages != most {
			t.Errorf("%d a post: the buttons are on %+v, asked by %q", most, last.Buttons, p.AskPost)
		}
	}
}

// TestAlbumGallery: the photos of a scene's pages, with the pages' words on
// the first line, are as few posts as the chat takes, the words on the
// first.
func TestAlbumGallery(t *testing.T) {
	res := story.Result{Lines: append([]string{"A pond.\nA gate."}, make([]string, 16)...), Waits: slices.Repeat([][]story.Span{{{}}}, 17),
		Pictures: map[int]string{}, System: map[int]bool{0: true}}
	for i := range res.Lines {
		res.Pictures[i] = "a.png"
	}
	for most, want := range map[int][]string{10: {"_A pond._\n_A gate._|9", "|8"}, 32: {"_A pond._\n_A gate._|17"}} {
		r, ctx := galleryRig(t, most, oneTurn{&chainEngine{version: 1}, res}, func(string) ([]byte, error) { return []byte(pngA), nil })
		r.c.tool(storyTool, map[string]string{"args": "chat"}, ctx)
		var ops []outboxOp
		for range 300 {
			r.clock.advance(100 * time.Millisecond)
			r.s.pictureReads.Wait()
			ops = append(ops, r.ops()...)
		}
		if got := pictured(ops); !slices.Equal(got[:min(len(want), len(got))], want) {
			t.Errorf("%d a post: %q\nwant %q first", most, got, want)
		}
	}
}

// TestLargeGallery: pictures that are together more than the engine keeps
// or a post takes go as several galleries, none left out.
func TestLargeGallery(t *testing.T) {
	res := story.Result{Pictures: map[int]string{}}
	for i := range 9 {
		res.Lines, res.Waits = append(res.Lines, "**Alice:**"), append(res.Waits, []story.Span{{}})
		res.Pictures[i] = fmt.Sprint(i, ".png")
	}
	r, ctx := galleryRig(t, 10, oneTurn{&chainEngine{version: 1}, res}, func(string) ([]byte, error) { return append([]byte(pngA), make([]byte, 19<<16)...), nil })
	r.c.tool(storyTool, map[string]string{"args": "chat"}, ctx)
	got := 0
	for range 600 {
		r.clock.advance(100 * time.Millisecond)
		r.s.pictureReads.Wait()
		for _, o := range r.ops() {
			got += len(o.Images)
		}
	}
	if got != 9 || strings.Contains(r.logs.String(), "without it") || strings.Contains(r.logs.String(), "refused") {
		t.Errorf("%d pictures posted\n%s", got, r.logs.String())
	}
}

// TestEvidenceGallery: a set of pictures shown again is the answer, and,
// where that takes fewer, posts of the rest.
func TestEvidenceGallery(t *testing.T) {
	for most, want := range map[int][]int{10: {10}, 4: {4, 3, 3}, 0: slices.Repeat([]int{2}, 5)} {
		r, ctx := galleryRig(t, most, keeping{oneTurn{&chainEngine{version: 1}, story.Result{Lines: []string{"Hi"}, Choices: []story.Link{{Text: "Go", Target: story.EngineChoice(0)}}}}},
			func(string) ([]byte, error) { return []byte(pngA), nil })
		r.c.tool(storyTool, map[string]string{"args": "chat"}, ctx)
		r.clock.advance(time.Minute)
		r.ops()
		res := r.c.tool(storyTool, map[string]string{"args": "evidence 4"}, ctx)
		if words(res) != "**Bob:**" {
			t.Errorf("%d a post: the answer says %q", most, words(res))
		}
		got := []int{len(res.Content) - 1}
		for _, o := range r.ops() {
			if o.Text != "" || !o.Silent {
				t.Errorf("%d a post: %+v", most, o.Op)
			}
			got = append(got, len(o.Images))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%d a post: pictures %v, want %v", most, got, want)
		}
	}
}
