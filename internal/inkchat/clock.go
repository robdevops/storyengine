package inkchat

import (
	"math"
	"time"
)

// longWait is one of the engine's two story-behaviour rules, with the
// reading time below: waits over five minutes move the story clock k
// times as far (k from Calibrate); shorter ones move it by their face
// value. No content signal recovers it: cut-offs of 0, one minute and
// five minutes score within 1% of each other in calibration. Measured
// against the game rules it reproduces, dropping it changes the day
// counter read in 8 of 300 runs and the transcript in 2 of 300; with it
// and the reading time, 0 of 1800 runs differ. It is clock behaviour,
// not text or art.
const longWait = 5 * time.Minute

// readChars and readTime are the story clock's reading time: the clock
// gains readTime for every readChars characters of text posted, counted
// across lines, the remainder carried to the next line, and a minute
// gained only once the count is over readChars (501 characters move it,
// 500 do not). Like longWait, it is the app's clock rule, which no
// story's content gives away. Measured against the game rules it
// reproduces, leaving it out moves a day break in 3 to 13 of 300 runs
// per language and changes the day counter read in 2 to 4 of them.
// Which characters count is Host.ReadLength's rule.
const (
	readChars = 500
	readTime  = time.Minute
)

const clockDay = 24 * time.Hour

// Clock is the story clock: the time since midnight of day 0. The zero
// Clock is day 0 at 00:00.
type Clock struct {
	t     time.Duration
	chars int // characters read since the clock last gained readTime
}

// Wait moves the clock on by a wait of d: by k·d when d is over
// longWait, else by d. A wait of 0 or less does nothing.
func (c *Clock) Wait(d time.Duration, k float64) {
	if d <= 0 {
		return
	}
	if d > longWait {
		d = time.Duration(math.Round(float64(d) * k))
	}
	c.t += d
}

// Read counts n characters of posted text: the clock gains readTime
// each time the count goes over readChars, readChars being taken off the
// count each time, so the rest carries over. n of 0 or less does nothing.
func (c *Clock) Read(n int) {
	if n <= 0 {
		return
	}
	c.chars += n
	for c.chars > readChars {
		c.chars -= readChars
		c.t += readTime
	}
}

// Set moves the clock to h:m on its current day, or on the next day if
// that is earlier than the clock now, and returns how far it moved
// forward. Setting the time the clock already shows moves nothing. A time
// that is not on a clock face (h outside 0 to 23, m outside 0 to 59)
// leaves the clock as it is, with ok false.
func (c *Clock) Set(h, m int) (jump time.Duration, ok bool) {
	if h < 0 || h >= 24 || m < 0 || m >= 60 {
		return 0, false
	}
	at := time.Duration(c.Date())*clockDay + time.Duration(h)*time.Hour + time.Duration(m)*time.Minute
	if at < c.t {
		at += clockDay
	}
	jump = at - c.t
	c.t = at
	return jump, true
}

// Date is the clock's day number, from 0.
func (c *Clock) Date() int { return int(c.t / clockDay) }

// Since is the time since midnight of day 0.
func (c *Clock) Since() time.Duration { return c.t }

// calibrationGrid is the set of factors k the study measured. A finer
// grid was never measured, so none is used: an argmin between two of
// these would change pacing against the measurement.
var calibrationGrid = []float64{1, 1.5, 2, 2.5, 3, 3.5, 4, 5, 6}

// sharpness is how clearly the best k must win: its score at most this
// fraction of the lower of its grid neighbours' scores.
const sharpness = 0.9

// Calibrate picks the long-wait factor k from the package. score(k)
// replays the story at k (V7: seeded runs choosing at random) and gives
// the sum of the forward clock jumps at clock lines, and how many clock
// lines it met: the factor that makes the waits agree with the story's
// own clock lines scores lowest. The best grid k is used only when it is
// sharp: its score at most 0.9 of the lower of its grid neighbours'.
// When it is not sharp, or no run met a clock line, k is 1 (waits at
// face value), with sharp false. A grid point whose runs met no clock
// line is not scored.
func Calibrate(score func(k float64) (sum float64, clockLines int)) (k float64, sharp bool) {
	scores := make([]float64, len(calibrationGrid))
	best := -1
	for i, g := range calibrationGrid {
		s, n := score(g)
		if n == 0 || math.IsNaN(s) {
			s = math.Inf(1)
		}
		scores[i] = s
		if !math.IsInf(s, 1) && (best < 0 || s < scores[best]) {
			best = i
		}
	}
	if best < 0 {
		return 1, false
	}
	near := math.Inf(1)
	if best > 0 {
		near = scores[best-1]
	}
	if best+1 < len(scores) && scores[best+1] < near {
		near = scores[best+1]
	}
	if math.IsInf(near, 1) || scores[best] > sharpness*near {
		return 1, false
	}
	return calibrationGrid[best], true
}
