package main

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// config holds the story engine's environment settings.
type config struct {
	Keyboard             bool // STORY_KEYBOARD enables Telegram reply keys
	KeyboardOutgoingOnly bool
	StateDir             string  // STORY_STATE_DIR: where story.json and the log are kept
	StoryDir             string  // STORY_DIR: the story files; default the stories folder in StateDir
	Speed                float64 // STORY_SPEED: every wait and pause is multiplied by it
	MemLimit             int64   // STORY_MEMLIMIT, in bytes
	MemLimitSet          bool    // STORY_MEMLIMIT isn't blank: else run defaults MemLimit from the cgroup
	Rate                 int     // STORY_RATE: the posts a minute signalbot lets the addon make in a chat
	Burst                int     // STORY_BURST: and how many at once
	// STORY_TRANSLATIONS: an address to fetch translation and corrections
	// files from (remote.go); "" for none. newRemote checks it.
	Translations string
	// STORY_MEDIA: whether to download the videos a game's package lacks,
	// as its app does (mediafetch.go).
	Media bool
}

// The defaults of the settings. With STORY_MEMLIMIT unset, run sets the
// memory limit from the cgroup's instead, when there is one (chooseMemLimit).
const defaultMemLimit = "512MiB"

// loadConfig reads the settings through getenv (os.Getenv), failing with a
// message that names the setting.
func loadConfig(getenv func(string) string) (config, error) {
	c := config{
		StateDir:     strings.TrimSpace(getenv("STORY_STATE_DIR")),
		StoryDir:     strings.TrimSpace(getenv("STORY_DIR")),
		Speed:        1,
		Rate:         40,
		Burst:        10,
		Translations: strings.TrimSpace(getenv("STORY_TRANSLATIONS")),
	}
	var errs []error
	switch strings.ToLower(strings.TrimSpace(getenv("STORY_KEYBOARD"))) {
	case "", "outgoing":
		c.Keyboard, c.KeyboardOutgoingOnly = true, true
	case "off", "false", "0", "no":
	case "on", "true", "1", "yes":
		c.Keyboard = true
	default:
		errs = append(errs, errors.New("STORY_KEYBOARD must be outgoing, on, or off"))
	}
	switch strings.ToLower(strings.TrimSpace(getenv("STORY_MEDIA"))) {
	case "", "on", "true", "1", "yes":
		c.Media = true
	case "off", "false", "0", "no":
	default:
		errs = append(errs, errors.New("STORY_MEDIA must be on or off"))
	}
	if c.StateDir == "" {
		errs = append(errs, errors.New("STORY_STATE_DIR is not set: signalbot sets it for an addon called story from its own state directory, or set it to a directory the story engine may create or write"))
	} else if c.StoryDir == "" {
		c.StoryDir = filepath.Join(c.StateDir, "stories")
	}
	if v := strings.TrimSpace(getenv("STORY_SPEED")); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0.001 || f > 100 || math.IsNaN(f) {
			errs = append(errs, fmt.Errorf("STORY_SPEED is %q: use a number from 0.001 to 100, such as 0.1 to test, 1 for the story's own times", v))
		} else {
			c.Speed = f
		}
	}
	for _, n := range []struct {
		name string
		v    *int
	}{{"STORY_RATE", &c.Rate}, {"STORY_BURST", &c.Burst}} {
		if v := strings.TrimSpace(getenv(n.name)); v != "" {
			i, err := strconv.Atoi(v)
			if err != nil || i < 1 || i > 6000 {
				errs = append(errs, fmt.Errorf("%s is %q: use a whole number from 1 to 6000, at most the addon block's rate", n.name, v))
			} else {
				*n.v = i
			}
		}
	}
	var err error
	ml := strings.TrimSpace(getenv("STORY_MEMLIMIT"))
	c.MemLimitSet = ml != ""
	if c.MemLimit, err = parseSize(cmp.Or(ml, defaultMemLimit)); err != nil {
		errs = append(errs, fmt.Errorf("STORY_MEMLIMIT: %v", err))
	}
	return c, errors.Join(errs...)
}

// sizeUnits are the suffixes a size may have, longest first.
var sizeUnits = []struct {
	suffix string
	mult   int64
}{{"KiB", 1 << 10}, {"MiB", 1 << 20}, {"GiB", 1 << 30}, {"B", 1}}

// parseSize reads a size such as 64MiB, as GOMEMLIMIT is written.
func parseSize(s string) (int64, error) {
	mult := int64(1)
	num := s
	for _, u := range sizeUnits {
		if n, ok := strings.CutSuffix(s, u.suffix); ok {
			num, mult = n, u.mult
			break
		}
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(num), 64)
	if err != nil || n < 0 || n*float64(mult) >= math.MaxInt64 {
		return 0, fmt.Errorf("%q isn't a size: use a number of bytes with B, KiB, MiB or GiB, such as 64MiB", s)
	}
	if n*float64(mult) < 16<<20 {
		return 0, fmt.Errorf("%q is too small: the story engine needs at least 16MiB", s)
	}
	return int64(n * float64(mult)), nil
}

// checkDir creates dir, for the engine's user alone, if it isn't there,
// and fails unless it can be listed and written, leaving nothing.
func checkDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("STORY_STATE_DIR %s can't be created (%v): create it, writable by the bot's user", dir, err)
	}
	if _, err := os.ReadDir(dir); err != nil {
		return fmt.Errorf("STORY_STATE_DIR %s can't be read (%v): make it readable by the bot's user", dir, err)
	}
	f, err := os.CreateTemp(dir, ".check-*")
	if err == nil {
		f.Close()
		err = os.Remove(f.Name())
	}
	if err != nil {
		return fmt.Errorf("STORY_STATE_DIR %s can't be written (%v): make it writable by the bot's user", dir, err)
	}
	return nil
}
