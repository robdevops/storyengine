package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"
)

// progressOut is where a command draws its progress bar: stderr, when
// main finds it is a terminal (terminalStderr); nil, the default, as in
// tests, draws none, so the command writes what it always has.
var progressOut io.Writer

// progressCols is how many columns the terminal progressOut is has,
// read before each line is drawn so that it never wraps.
var progressCols = func() int { return terminalCols(os.Stderr) }

// The bar's look and pace.
const (
	progressBarCells = 20
	progressEvery    = 100 * time.Millisecond // at most one line drawn in this time
	progressFull     = "█"
	progressEmpty    = "░"
	progressClear    = "\r\x1b[K" // to the line's start, and erase it
	progressQuiet    = "-q"       // the flag that draws no bar
	defaultCols      = 80
)

// terminalStderr is os.Stderr if it is a terminal that can draw the
// bar, else nil: a pipe, a file, /dev/null, or TERM=dumb.
func terminalStderr() io.Writer {
	if os.Getenv("TERM") == "dumb" || !isTerminal(os.Stderr) {
		return nil
	}
	return os.Stderr
}

// progress is a command's progress bar: a single line, redrawn in place
// on a terminal, "CMD NAME  [██████░░░░]  58%  STAGE". A nil *progress
// draws nothing, and each of its methods does nothing, so a command
// that runs headless writes what it always has. It is safe for
// concurrent use.
type progress struct {
	mu    sync.Mutex
	w     io.Writer
	clock clock
	cols  func() int
	cmd   string

	name, stage string
	frac        float64 // done, from 0 to 1, never going back
	lo, hi      float64 // the share of the whole the stage is
	shown       string  // the line last drawn, "" if none is on screen
	shownPct    int
	last        time.Time // when it was drawn
	timer       stopper   // a redraw waiting for progressEvery to pass
	midLine     bool      // the output last written ended mid-line: nothing is drawn below it until it ends
	ended       bool
}

// newProgress is cmd's bar, nil if it is not to be drawn: quiet (-q),
// or no terminal (progressOut).
func newProgress(cmd string, quiet bool) *progress {
	if quiet || progressOut == nil {
		return nil
	}
	return &progress{w: progressOut, clock: realClock{}, cols: progressCols, cmd: cmd, hi: 1, shownPct: -1}
}

// Begin starts the bar again, at 0, for the thing it is named for: a
// package, in a command that does several one after another.
func (p *progress) Begin(name string) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.name, p.stage, p.frac, p.lo, p.hi = name, "", 0, 0, 1
	p.drawLocked(true)
}

// Stage names what is being done, which is the share from lo to hi of
// the whole; the bar moves to lo if it is not past it yet.
func (p *progress) Stage(stage string, lo, hi float64) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stage, p.lo, p.hi = stage, lo, max(lo, hi)
	p.setLocked(lo)
	p.drawLocked(false)
}

// Step is done of total units of the stage done.
func (p *progress) Step(done, total int64) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.setLocked(p.lo + (p.hi-p.lo)*fraction(done, total))
	p.drawLocked(false)
}

// fraction is done of total, from 0 to 1; 1 if total is 0.
func fraction(done, total int64) float64 {
	if total <= 0 {
		return 1
	}
	return min(float64(max(done, 0))/float64(total), 1)
}

// StageStep is Stage and then Step, drawn once: done of total units of
// stage done, which is the whole bar.
func (p *progress) StageStep(stage string, done, total int64) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stage, p.lo, p.hi = stage, 0, 1
	p.setLocked(fraction(done, total))
	p.drawLocked(false)
}

// setLocked moves the bar to f, never back, nor past the end.
func (p *progress) setLocked(f float64) {
	p.frac = min(max(p.frac, f), 1)
}

// End takes the bar off the screen; it draws no more.
func (p *progress) End() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.clearLocked()
	p.ended = true
}

// Wrap is w, written through p: the bar is taken off the screen before
// anything else is written, so that what is written never mixes with
// it. For a nil p it is w itself.
func (p *progress) Wrap(w io.Writer) io.Writer {
	if p == nil {
		return w
	}
	return progressWriter{p, w}
}

type progressWriter struct {
	p *progress
	w io.Writer
}

func (pw progressWriter) Write(b []byte) (int, error) {
	p := pw.p
	p.mu.Lock()
	defer p.mu.Unlock()
	p.clearLocked()
	if len(b) > 0 {
		p.midLine = b[len(b)-1] != '\n'
	}
	return pw.w.Write(b)
}

// clearLocked erases the line drawn, if any, and any redraw waiting.
func (p *progress) clearLocked() {
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	if p.shown != "" {
		io.WriteString(p.w, progressClear)
		p.shown = ""
	}
}

// drawLocked draws the line if it changed: at once if force is set or
// none has been drawn for progressEvery, else once that has passed.
func (p *progress) drawLocked(force bool) {
	if p.ended || p.midLine {
		return
	}
	pct := min(int(p.frac*100), 100)
	if !force && p.shown != "" && pct == p.shownPct && p.line(pct) == p.shown {
		return
	}
	now := p.clock.Now()
	if wait := progressEvery - now.Sub(p.last); !force && !p.last.IsZero() && wait > 0 {
		if p.timer == nil {
			var t stopper
			t = p.clock.AfterFunc(wait, func() {
				p.mu.Lock()
				defer p.mu.Unlock()
				if p.timer == t { // else it was stopped, or another waits
					p.timer = nil
					p.drawLocked(false)
				}
			})
			p.timer = t
		}
		return
	}
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	line := p.line(pct)
	if line == "" { // too narrow a terminal: what is drawn would wrap
		p.clearLocked()
		return
	}
	io.WriteString(p.w, "\r"+line+"\x1b[K")
	p.shown, p.shownPct, p.last = line, pct, now
}

// line is the bar's text at pct, cut to fit the terminal; "" if the
// bar itself would not fit.
func (p *progress) line(pct int) string {
	filled := pct * progressBarCells / 100
	bar := fmt.Sprintf("  [%s%s]  %3d%%", strings.Repeat(progressFull, filled), strings.Repeat(progressEmpty, progressBarCells-filled), pct)
	head, tail := printable(p.cmd), ""
	if name := printable(p.name); name != "" {
		head += " " + name
	}
	if stage := printable(p.stage); stage != "" {
		tail = "  " + stage
	}
	room := defaultCols
	if p.cols != nil {
		if c := p.cols(); c > 0 {
			room = c
		}
	}
	room-- // leave the rightmost column free, where some terminals wrap
	room -= displayWidth(bar)
	if room < 0 {
		return "" // not even the bar fits: draw nothing
	}
	if displayWidth(head)+displayWidth(tail) > room {
		tail = cutWidth(tail, max(room-displayWidth(head), 0))
		head = cutWidth(head, max(room-displayWidth(tail), 0))
	}
	return head + bar + tail
}

// printable is s on one line, with no control characters, so that a
// file's name can't move the cursor or change the terminal.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return '?'
		}
		return r
	}, s)
}

// cutWidth is s cut to at most w columns, ending "…" if it was cut.
func cutWidth(s string, w int) string {
	if displayWidth(s) <= w {
		return s
	}
	if w <= 0 {
		return ""
	}
	n := 0
	var b strings.Builder
	for _, r := range s {
		rw := runeWidth(r)
		if n+rw > w-1 {
			break
		}
		b.WriteRune(r)
		n += rw
	}
	return b.String() + "…"
}

// hasQuiet reports whether args hold the flag -q, and are args without it.
func hasQuiet(args []string) (bool, []string) {
	quiet := false
	rest := make([]string, 0, len(args))
	for _, a := range args {
		if a == progressQuiet {
			quiet = true
			continue
		}
		rest = append(rest, a)
	}
	return quiet, rest
}
