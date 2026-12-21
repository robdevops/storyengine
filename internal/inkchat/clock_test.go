package inkchat

import (
	"math"
	"testing"
	"time"
)

func fxHM(h, m int) time.Duration { return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute }

func TestClockSet(t *testing.T) {
	var c Clock
	if c.Date() != 0 || c.Since() != 0 {
		t.Fatalf("zero clock: %d, %v", c.Date(), c.Since())
	}
	if jump, _ := c.Set(7, 5); jump != fxHM(7, 5) || c.Date() != 0 {
		t.Errorf("7:05 from midnight: jump %v, date %d", jump, c.Date())
	}
	// The same time again moves nothing.
	if jump, _ := c.Set(7, 5); jump != 0 || c.Since() != fxHM(7, 5) {
		t.Errorf("7:05 again: jump %v, at %v", jump, c.Since())
	}
	// Later the same day.
	if jump, _ := c.Set(23, 50); jump != fxHM(16, 45) || c.Date() != 0 {
		t.Errorf("23:50: jump %v, date %d", jump, c.Date())
	}
	// Earlier than now: rolls to the next day.
	if jump, _ := c.Set(7, 5); jump != fxHM(7, 15) || c.Date() != 1 || c.Since() != 24*time.Hour+fxHM(7, 5) {
		t.Errorf("7:05 after 23:50: jump %v, date %d, at %v", jump, c.Date(), c.Since())
	}
	// A minute earlier than now: almost a whole day.
	if jump, _ := c.Set(7, 4); jump != 24*time.Hour-time.Minute || c.Date() != 2 {
		t.Errorf("7:04 after 7:05: jump %v, date %d", jump, c.Date())
	}
}

// A time off the clock face is refused and moves nothing.
func TestClockSetOutOfRange(t *testing.T) {
	var c Clock
	c.Set(23, 0)
	for _, hm := range [][2]int{{24, 0}, {25, 0}, {7, 60}, {7, 75}, {-1, 0}, {7, -1}} {
		if jump, ok := c.Set(hm[0], hm[1]); ok || jump != 0 || c.Since() != fxHM(23, 0) {
			t.Errorf("Set(%d, %d): jump %v, ok %v, at %v", hm[0], hm[1], jump, ok, c.Since())
		}
	}
	if jump, ok := c.Set(23, 59); !ok || jump != 59*time.Minute {
		t.Errorf("Set(23, 59): jump %v, ok %v", jump, ok)
	}
	if jump, ok := c.Set(0, 0); !ok || jump != time.Minute || c.Date() != 1 {
		t.Errorf("Set(0, 0): jump %v, ok %v, date %d", jump, ok, c.Date())
	}
}

func TestClockWait(t *testing.T) {
	cases := []struct {
		d    time.Duration
		k    float64
		want time.Duration
	}{
		{10 * time.Second, 3, 10 * time.Second},
		{5 * time.Minute, 3, 5 * time.Minute}, // not over longWait
		{5*time.Minute + time.Second, 3, 15*time.Minute + 3*time.Second},
		{10 * time.Minute, 3, 30 * time.Minute},
		{10 * time.Minute, 1.5, 15 * time.Minute},
		{2 * time.Hour, 1, 2 * time.Hour},
		{0, 3, 0},
		{-time.Minute, 3, 0},
	}
	for _, tc := range cases {
		var c Clock
		c.Wait(tc.d, tc.k)
		if c.Since() != tc.want {
			t.Errorf("Wait(%v, %v) moved %v, want %v", tc.d, tc.k, c.Since(), tc.want)
		}
	}
}

func TestClockDateAcrossMidnight(t *testing.T) {
	var c Clock
	c.Set(23, 50)
	c.Wait(4*time.Minute, 3) // face value: 23:54
	if c.Date() != 0 {
		t.Fatalf("23:54 is day %d", c.Date())
	}
	c.Wait(10*time.Minute, 3) // ×3: 00:24 the next day
	if c.Date() != 1 || c.Since() != 24*time.Hour+fxHM(0, 24) {
		t.Errorf("after the long wait: day %d at %v", c.Date(), c.Since())
	}
	// Setting a time on the new day stays on it.
	if jump, _ := c.Set(9, 0); c.Date() != 1 || jump != fxHM(8, 36) {
		t.Errorf("9:00: day %d, jump %v", c.Date(), jump)
	}
	// Several days of waiting.
	c.Wait(30*time.Hour, 2)
	if c.Date() != 3 || c.Since() != 3*24*time.Hour+fxHM(21, 0) {
		t.Errorf("after 30 h ×2: day %d at %v", c.Date(), c.Since())
	}
}

// fxScorer is a score func over a curve, with n clock lines, recording the
// k it was asked for.
func fxScorer(n int, f func(k float64) float64, asked *[]float64) func(float64) (float64, int) {
	return func(k float64) (float64, int) {
		if asked != nil {
			*asked = append(*asked, k)
		}
		return f(k), n
	}
}

func TestCalibrate(t *testing.T) {
	var asked []float64
	// A sharp minimum at 3.
	curve := map[float64]float64{1: 300, 1.5: 250, 2: 200, 2.5: 150, 3: 100, 3.5: 160, 4: 220, 5: 280, 6: 330}
	k, sharp := Calibrate(fxScorer(40, func(k float64) float64 { return curve[k] }, &asked))
	if k != 3 || !sharp {
		t.Errorf("minimum at 3: got %v, sharp %v", k, sharp)
	}
	if want := []float64{1, 1.5, 2, 2.5, 3, 3.5, 4, 5, 6}; len(asked) != len(want) {
		t.Errorf("asked %v, want the grid %v", asked, want)
	} else {
		for i := range want {
			if asked[i] != want[i] {
				t.Errorf("asked %v, want the grid %v", asked, want)
				break
			}
		}
	}

	// A continuous curve with its minimum at 2.9 gives the grid point 3,
	// never 2.9.
	k, sharp = Calibrate(fxScorer(40, func(k float64) float64 { return 1000 + 5000*(k-2.9)*(k-2.9) }, nil))
	if k != 3 || !sharp {
		t.Errorf("minimum at 2.9: got %v, sharp %v", k, sharp)
	}

	// No clock lines: 1, not sharp, whatever the sums.
	k, sharp = Calibrate(fxScorer(0, func(k float64) float64 { return math.Abs(k - 3) }, nil))
	if k != 1 || sharp {
		t.Errorf("no clock lines: got %v, sharp %v", k, sharp)
	}

	// Flat: not sharp, so 1.
	k, sharp = Calibrate(fxScorer(40, func(float64) float64 { return 500 }, nil))
	if k != 1 || sharp {
		t.Errorf("flat: got %v, sharp %v", k, sharp)
	}

	// Almost flat: the best is less than 10% under its neighbours.
	k, sharp = Calibrate(fxScorer(40, func(k float64) float64 {
		if k == 4 {
			return 95
		}
		return 100
	}, nil))
	if k != 1 || sharp {
		t.Errorf("shallow: got %v, sharp %v", k, sharp)
	}

	// Exactly 0.9 of the lower neighbour is sharp enough.
	k, sharp = Calibrate(fxScorer(40, func(k float64) float64 {
		switch k {
		case 2:
			return 90
		case 1.5:
			return 100
		}
		return 200
	}, nil))
	if k != 2 || !sharp {
		t.Errorf("at 0.9: got %v, sharp %v", k, sharp)
	}

	// The best at an end of the grid is judged against its one neighbour.
	k, sharp = Calibrate(fxScorer(40, func(k float64) float64 { return k * 100 }, nil))
	if k != 1 || !sharp {
		t.Errorf("rising: got %v, sharp %v", k, sharp)
	}
	k, sharp = Calibrate(fxScorer(40, func(k float64) float64 { return 1000 - k*100 }, nil))
	if k != 6 || !sharp {
		t.Errorf("falling: got %v, sharp %v", k, sharp)
	}

	// A grid point whose runs met no clock line is not scored, even with
	// a zero sum.
	k, sharp = Calibrate(func(k float64) (float64, int) {
		if k == 5 {
			return 0, 0
		}
		return curve[k], 40
	})
	if k != 3 || !sharp {
		t.Errorf("one unscored point: got %v, sharp %v", k, sharp)
	}
}

// The reading time: a minute once the count is over 500 characters, the
// rest carried on.
func TestClockRead(t *testing.T) {
	var c Clock
	c.Read(500)
	if c.Since() != 0 {
		t.Errorf("500 characters moved the clock: %v", c.Since())
	}
	c.Read(1)
	if c.Since() != time.Minute {
		t.Errorf("501 characters: %v", c.Since())
	}
	// The one character over is carried: 499 more make 500, no minute;
	// one more makes 501.
	c.Read(499)
	if c.Since() != time.Minute {
		t.Errorf("carried 1 + 499: %v", c.Since())
	}
	c.Read(1)
	if c.Since() != 2*time.Minute {
		t.Errorf("carried 1 + 499 + 1: %v", c.Since())
	}
	// Many characters at once: a minute for each 500 over.
	var d Clock
	d.Read(1501)
	if d.Since() != 3*time.Minute {
		t.Errorf("1501 characters: %v", d.Since())
	}
	d.Read(0)
	d.Read(-40)
	if d.Since() != 3*time.Minute {
		t.Errorf("no characters moved the clock: %v", d.Since())
	}
	// Reading carries past midnight like any wait.
	var e Clock
	e.Set(23, 59)
	e.Read(501)
	if e.Date() != 1 || e.Since() != 24*time.Hour {
		t.Errorf("23:59 and a minute of reading: date %d at %v", e.Date(), e.Since())
	}
}
