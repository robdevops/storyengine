package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// testBar is a bar drawn on term, a terminal of cols columns, by the
// fake clock c.
func testBar(term io.Writer, c clock, cols int) *progress {
	return &progress{w: term, clock: c, cols: func() int { return cols }, cmd: "slim", hi: 1, shownPct: -1}
}

// barLine is the line drawn for name at pct and stage, as the terminal gets it.
func barLine(name string, pct int, stage string) string {
	filled := pct * progressBarCells / 100
	line := "\rslim"
	if name != "" {
		line += " " + name
	}
	line += fmt.Sprintf("  [%s%s]  %3d%%", strings.Repeat("█", filled), strings.Repeat("░", progressBarCells-filled), pct)
	if stage != "" {
		line += "  " + stage
	}
	return line + "\x1b[K"
}

func TestProgressRender(t *testing.T) {
	var term bytes.Buffer
	c := &fakeClock{now: time.Unix(0, 0)}
	p := testBar(&term, c, 80)
	p.Begin("alice.apk")
	if got, want := term.String(), barLine("alice.apk", 0, ""); got != want {
		t.Fatalf("begin:\n%q\nwant\n%q", got, want)
	}
	term.Reset()
	c.advance(time.Second)
	p.Stage("playing", 0, 0.5)
	p.Step(1, 1)
	c.advance(progressEvery)
	if got, want := term.String(), barLine("alice.apk", 50, "playing"); !strings.HasSuffix(got, want) {
		t.Fatalf("stage:\n%q\nwant\n%q", got, want)
	}
	// a name with control characters can't move the cursor
	term.Reset()
	p.Begin("bob\x1b[2J\n.apk")
	if got := term.String(); strings.Contains(got, "\x1b[2J") || strings.Contains(got, "\n") || !strings.Contains(got, "bob?[2J?.apk") {
		t.Fatalf("control characters: %q", got)
	}
	// a narrow terminal: the line is cut to fit, the bar kept
	for _, cols := range []int{60, 40, 31} {
		term.Reset()
		p := testBar(&term, c, cols)
		p.Begin(strings.Repeat("Alice ", 20))
		p.Stage(strings.Repeat("reading Bob ", 10), 0, 0)
		line := strings.TrimSuffix(strings.TrimPrefix(term.String(), "\r"), "\x1b[K")
		if strings.Contains(line, "\r") {
			line = line[strings.LastIndex(line, "\r")+1:]
		}
		if w := displayWidth(line); w > cols-1 || !strings.Contains(line, "[") || !strings.Contains(line, "%") {
			t.Errorf("%d columns: %d wide: %q", cols, w, line)
		}
	}
	// narrower than the bar: nothing is drawn, so nothing wraps, and a
	// line drawn before the terminal narrowed is taken off
	for _, cols := range []int{30, 20, 1} {
		term.Reset()
		p := testBar(&term, c, cols)
		p.Begin("alice.apk")
		p.Stage("reading", 0, 1)
		p.Step(1, 2)
		p.End()
		if term.Len() != 0 {
			t.Errorf("%d columns: %q", cols, term.String())
		}
	}
	term.Reset()
	width := 80
	p = &progress{w: &term, clock: c, cols: func() int { return width }, cmd: "slim", hi: 1, shownPct: -1}
	p.Begin("alice.apk")
	width = 20
	c.advance(time.Second)
	p.Step(1, 2)
	if got, want := term.String(), barLine("alice.apk", 0, "")+progressClear; got != want {
		t.Fatalf("narrowed:\n%q\nwant\n%q", got, want)
	}
}

func TestAnswerReloadDeadline(t *testing.T) {
	// a client that asked for progress and stopped reading: the answer
	// gives up, so the next reload isn't held up behind it
	server, client := net.Pipe()
	defer client.Close()
	done := make(chan struct{})
	go func() {
		answerReload(server, reloaded{added: 2}, nil, 50*time.Millisecond)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the answer blocked on a client that doesn't read")
	}
	server.Close()
	// a client that reads gets the answer, with or without a deadline
	for _, wait := range []time.Duration{0, time.Second} {
		server, client := net.Pipe()
		go func() {
			answerReload(server, reloaded{added: 1}, nil, wait)
			server.Close()
		}()
		b, err := io.ReadAll(client)
		client.Close()
		if err != nil || string(b) != "Added 1 story\n" {
			t.Fatalf("wait %v: %q %v", wait, b, err)
		}
	}
	server, client = net.Pipe()
	go func() {
		answerReload(server, reloaded{added: 0}, errors.New("no stories"), 0)
		server.Close()
	}()
	if b, _ := io.ReadAll(client); string(b) != "error: no stories\n" {
		t.Fatalf("error: %q", b)
	}
	client.Close()
}

func TestProgressRateLimit(t *testing.T) {
	var term bytes.Buffer
	c := &fakeClock{now: time.Unix(0, 0)}
	p := testBar(&term, c, 80)
	p.Begin("alice.apk")
	p.Stage("playing", 0, 1)
	term.Reset()
	for i := range 50 {
		p.Step(int64(i), 100) // within 100 ms of the first line: none drawn
	}
	if term.Len() != 0 {
		t.Fatalf("drawn within %v: %q", progressEvery, term.String())
	}
	c.advance(progressEvery)
	if got, want := term.String(), barLine("alice.apk", 49, "playing"); got != want {
		t.Fatalf("after the wait:\n%q\nwant\n%q", got, want)
	}
	term.Reset()
	c.advance(time.Second)
	p.Step(49, 100) // nothing changed: nothing drawn
	if term.Len() != 0 {
		t.Fatalf("unchanged line drawn: %q", term.String())
	}
	p.Step(60, 100)
	if got, want := term.String(), barLine("alice.apk", 60, "playing"); got != want {
		t.Fatalf("a while later:\n%q\nwant\n%q", got, want)
	}
}

func TestProgressCap(t *testing.T) {
	var term bytes.Buffer
	c := &fakeClock{now: time.Unix(0, 0)}
	p := testBar(&term, c, 80)
	p.Begin("")
	p.Stage("x", 0.5, 2) // a share past the end
	c.advance(time.Second)
	p.Step(10, 1) // more done than there is
	c.advance(time.Second)
	p.Step(1, 0)
	c.advance(time.Second)
	p.Stage("y", 0, 0.1) // back to the start: the bar doesn't go back
	c.advance(time.Second)
	p.Step(0, 1)
	got := term.String()
	if strings.Contains(got, "101%") || !strings.HasSuffix(got, barLine("", 100, "y")) || strings.Contains(got, "  0%  y") {
		t.Fatalf("%q", got)
	}
	if p.frac != 1 {
		t.Fatal(p.frac)
	}
}

func TestProgressClearsBeforeOutput(t *testing.T) {
	var term bytes.Buffer
	c := &fakeClock{now: time.Unix(0, 0)}
	p := testBar(&term, c, 80)
	out := p.Wrap(&term) // stdout and stderr on the same terminal
	p.Begin("alice.apk")
	fmt.Fprintln(out, "alice.apk: OK")
	want := barLine("alice.apk", 0, "") + progressClear + "alice.apk: OK\n"
	if got := term.String(); got != want {
		t.Fatalf("\n%q\nwant\n%q", got, want)
	}
	// nothing drawn below a line not ended yet
	term.Reset()
	c.advance(time.Second)
	fmt.Fprint(out, "| Alice ")
	p.Step(1, 2)
	c.advance(time.Second)
	if got := term.String(); got != "| Alice " {
		t.Fatalf("mid-line: %q", got)
	}
	fmt.Fprint(out, "|\n")
	p.Step(1, 2)
	if got := term.String(); got != "| Alice |\n"+barLine("alice.apk", 50, "") {
		t.Fatalf("after the line: %q", got)
	}
	// a redraw waiting is dropped by output, and End erases the bar
	term.Reset()
	p.Step(3, 4)
	fmt.Fprintln(out, "Bob")
	p.End()
	c.advance(time.Second)
	p.Step(4, 4)
	fmt.Fprintln(out, "done")
	if got := term.String(); got != progressClear+"Bob\ndone\n" && got != "Bob\ndone\n" {
		t.Fatalf("end: %q", got)
	}
}

func TestProgressNil(t *testing.T) {
	prev := progressOut
	t.Cleanup(func() { progressOut = prev })
	progressOut = nil
	if p := newProgress("check", false); p != nil {
		t.Fatal("a bar with no terminal")
	}
	progressOut = io.Discard
	if p := newProgress("check", true); p != nil {
		t.Fatal("a bar with -q")
	}
	var p *progress
	var out bytes.Buffer
	if p.Wrap(&out) != io.Writer(&out) {
		t.Fatal("wrapped")
	}
	p.Begin("x")
	p.Stage("y", 0, 1)
	p.Step(1, 2)
	p.End()
}

func TestProgressConcurrent(t *testing.T) {
	var term syncBuffer
	p := testBar(&term, realClock{}, 80)
	out := p.Wrap(&term)
	p.Begin("alice.apk")
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				p.Step(int64(i), 200)
				if i%50 == 0 {
					fmt.Fprintf(out, "worker %d: %d\n", w, i)
				}
			}
		}()
	}
	wg.Wait()
	p.End()
	time.Sleep(2 * progressEvery) // a redraw left waiting would draw now
	got := term.String()
	// every output line starts on a line of its own, and the bar ends erased
	for _, line := range strings.Split(got, "\n") {
		if i := strings.Index(line, "worker"); i > 0 && !strings.HasSuffix(line[:i], progressClear) {
			t.Fatalf("output after the bar: %q", line)
		}
	}
	if !strings.HasSuffix(got, progressClear) && !strings.HasSuffix(got, "\n") {
		t.Fatalf("bar left on screen: %q", got[max(0, len(got)-80):])
	}
}

func TestTerminalStderr(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "err")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	for _, f := range []*os.File{file, w, null} {
		if isTerminal(f) {
			t.Errorf("%s is a terminal", f.Name())
		}
	}
	t.Setenv("TERM", "dumb")
	if terminalStderr() != nil {
		t.Error("a bar on a dumb terminal")
	}
}

// withBar runs f with each command's bar drawn on term, as on a
// terminal, and is what f returns.
func withBar[T any](t *testing.T, term io.Writer, f func() T) T {
	t.Helper()
	prev, cols := progressOut, progressCols
	progressOut, progressCols = term, func() int { return 80 }
	defer func() { progressOut, progressCols = prev, cols }()
	return f()
}

// TestProgressHeadless: each command prints the same with no terminal
// (headless, as today), with -q, and with the bar drawn, which goes
// only to the terminal.
func TestProgressHeadless(t *testing.T) {
	story := ":: StoryTitle\nAlice\n\n:: Start\nHello, Bob.\n[[Go->End]]\n\n:: End\nBye, Alice.\n"
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"alice.twee": story})
	writeFiles(t, filepath.Join(dir, "more"), map[string]string{"bob.twee": strings.ReplaceAll(story, "Alice", "Bob")})
	_, pkg := fixGame(t, t.TempDir())
	fix := writeFix(t, pkg, `[{"id": "W:Start#0", "text": "Halo, Bob."}]`)
	fixed, _ := os.ReadFile(fix)
	type run struct {
		name string
		do   func(args []string, out io.Writer) int
		args []string
		want string // the output today, "" if only compared
	}
	results := filepath.Join(t.TempDir(), "results.json")
	slimDir := filepath.Join(t.TempDir(), "slim")
	runs := []run{
		{"check", checkFiles, []string{dir}, "Alice — 1 language\n1 story checked; all can be played.\n"},
		{"check -vv", checkFiles, []string{"-vv", filepath.Join(dir, "alice.twee")}, ""},
		{"playthrough", func(args []string, out io.Writer) int {
			os.Remove(results) // each run without the one before to compare with
			return playthrough(args, out, out)
		},
			[]string{dir, "-runs", "2", "-o", results},
			"Seed 1, 2 runs per story, 10000 steps per run\n\n### alice.twee\n\n" +
				"| Language | Title | Runs | Endings reached/listed | Errors | Stuck | Never offered |\n" +
				"|----------|-------|-----:|-----------------------:|-------:|------:|--------------:|\n" +
				"| -        | Alice |    2 |                    1/1 |      0 |     0 |             0 |\n\n### bob.twee\n\n" +
				"| Language | Title | Runs | Endings reached/listed | Errors | Stuck | Never offered |\n" +
				"|----------|-------|-----:|-----------------------:|-------:|------:|--------------:|\n" +
				"| -        | Bob   |    2 |                    1/1 |      0 |     0 |             0 |\n"},
		{"fixstamp", func(args []string, out io.Writer) int {
			os.WriteFile(fix, fixed, 0o600)
			return fixStamp(args, out)
		}, []string{pkg, fix}, fix + ": 1 stamped, 0 already up to date, 0 unknown id\n"},
		{"slim", func(args []string, out io.Writer) int {
			os.RemoveAll(slimDir) // each run writes the copy anew
			return slimPackage(args, out)
		}, []string{pkg, "-o", slimDir + string(filepath.Separator)}, ""},
	}
	for _, r := range runs {
		var headless bytes.Buffer
		code := r.do(r.args, &headless)
		if r.want != "" && headless.String() != r.want {
			t.Errorf("%s: today's output changed:\n%q\nwant\n%q", r.name, headless.String(), r.want)
		}
		var quiet bytes.Buffer
		var term syncBuffer
		if c := withBar(t, &term, func() int { return r.do(append(slices.Clone(r.args), progressQuiet), &quiet) }); c != code || quiet.String() != headless.String() || term.String() != "" {
			t.Errorf("%s -q: %d %q, drew %q", r.name, c, quiet.String(), term.String())
		}
		var shown bytes.Buffer
		if c := withBar(t, &term, func() int { return r.do(r.args, &shown) }); c != code || shown.String() != headless.String() {
			t.Errorf("%s on a terminal: %d\n%q\nwant\n%q", r.name, c, shown.String(), headless.String())
		}
		if drawn := term.String(); !strings.Contains(drawn, "%") || !strings.HasSuffix(drawn, progressClear) {
			t.Errorf("%s: bar %q", r.name, drawn)
		}
	}
}

// oldReloadServer serves the socket in dir as a server before progress
// did: one plain request, answered with answer; it is each request read.
func oldReloadServer(t *testing.T, dir, answer string) func() []string {
	t.Helper()
	l, err := net.Listen("unix", filepath.Join(dir, reloadSocket))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	var mu sync.Mutex
	var got []string
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			cmd, err := bufio.NewReader(c).ReadSlice('\n')
			mu.Lock()
			got = append(got, string(cmd))
			mu.Unlock()
			if err == nil && string(cmd) == "reload\n" {
				fmt.Fprint(c, answer)
			}
			c.Close()
		}
	}()
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(got)
	}
}

func TestReloadProgressNewServer(t *testing.T) {
	r := newRig(t, nil)
	listener, err := r.s.listenReload()
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	writeStory(t, r.s.cfg.StoryDir, "another", ":: StoryTitle\nAnother\n\n:: Start\nHello, Alice.\n")
	writeFiles(t, filepath.Join(r.s.cfg.StoryDir, "bob"), map[string]string{"bob.twee": ":: StoryTitle\nBob\n\n:: Start\nHello, Bob.\n"})
	// a new client: progress lines, then the answer
	type step struct {
		done, total int
		name        string
	}
	var steps []step
	got, err := requestReloadProgress(r.dir, func(done, total int, name string) { steps = append(steps, step{done, total, name}) })
	if err != nil || got != "Added 2 stories" {
		t.Fatalf("%q %v", got, err)
	}
	if len(steps) < 2 || steps[len(steps)-1].done != steps[len(steps)-1].total || steps[len(steps)-1].name != "" {
		t.Fatalf("progress %+v", steps)
	}
	for i, s := range steps {
		if s.done > s.total || i > 0 && s.done < steps[i-1].done {
			t.Fatalf("progress %+v", steps)
		}
	}
	// an old client: exactly the one line it always had
	for _, req := range []string{"reload\n", "reload please\n"} {
		c, err := net.Dial("unix", filepath.Join(r.dir, reloadSocket))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprint(c, req)
		b, err := io.ReadAll(c)
		c.Close()
		want := "Added 0 stories\n"
		if req != "reload\n" {
			want = "" // not a request: closed, as ever
		}
		if err != nil || string(b) != want {
			t.Fatalf("%q: %q %v", req, b, err)
		}
	}
	// and an old client's own call, with no progress asked
	if got, err := requestReload(r.dir); err != nil || got != "Added 0 stories" {
		t.Fatalf("plain: %q %v", got, err)
	}
}

func TestReloadProgressOldServer(t *testing.T) {
	dir := t.TempDir()
	got := oldReloadServer(t, dir, "Added 2 stories\n")
	called := false
	msg, err := requestReloadProgress(dir, func(int, int, string) { called = true })
	if err != nil || msg != "Added 2 stories" || called {
		t.Fatalf("new client: %q %v %t", msg, err, called)
	}
	if msg, err := requestReload(dir); err != nil || msg != "Added 2 stories" {
		t.Fatalf("old client: %q %v", msg, err)
	}
	time.Sleep(10 * time.Millisecond)
	if want := []string{"reload progress\n", "reload\n", "reload\n"}; !slices.Equal(got(), want) {
		t.Fatalf("requests %q", got())
	}
	// an error, and an engine gone mid-reload
	errDir := t.TempDir()
	oldReloadServer(t, errDir, "error: no stories\n")
	if _, err := requestReloadProgress(errDir, func(int, int, string) {}); err == nil || err.Error() != "no stories" {
		t.Fatal(err)
	}
	cutDir := t.TempDir()
	l, err := net.Listen("unix", filepath.Join(cutDir, reloadSocket))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		c, err := l.Accept()
		if err == nil {
			bufio.NewReader(c).ReadSlice('\n')
			fmt.Fprint(c, "progress 1 3 alice.apk\n")
			c.Close()
		}
	}()
	var names []string
	if _, err := requestReloadProgress(cutDir, func(_, _ int, name string) { names = append(names, name) }); err == nil || errors.Is(err, io.EOF) || len(names) != 1 || names[0] != "alice.apk" {
		t.Fatalf("cut: %v %q", err, names)
	}
}

func TestParseReloadProgress(t *testing.T) {
	for line, want := range map[string]string{
		"1 3 alice.apk\n":  "1 3 alice.apk true",
		"3 3 \n":           "3 3  true",
		"2 5 bob folder\n": "2 5 bob folder true",
		"0 0\n":            "0 0  true",
		"x 3 alice\n":      "0 0  false",
		"-1 3 alice\n":     "0 0  false",
		"1\n":              "0 0  false",
	} {
		done, total, name, ok := parseReloadProgress(line)
		if got := fmt.Sprintf("%d %d %s %t", done, total, name, ok); got != want {
			t.Errorf("%q: %q, want %q", line, got, want)
		}
	}
}
