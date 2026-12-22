package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"runtime/debug"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
)

// The Go runtime reads only the CPU limits of its cgroup, so the engine
// reads the memory limit itself, to default STORY_MEMLIMIT below it.

// cgroupFS is where /proc and /sys are read from, and cgroupProc this
// process's directory in it; tests give an fstest.MapFS and a pid of
// their own. The paths have no leading slash.
var (
	cgroupFS   fs.FS = os.DirFS("/")
	cgroupProc       = "proc/" + strconv.Itoa(os.Getpid())
)

// memLimit is the tightest cgroup memory limit over this process.
type memLimit struct {
	Bytes   int64  // 0: none found
	File    string // e.g. sys/fs/cgroup/system.slice/x.service/memory.high
	Dir     string // the limited cgroup, as the process's cgroup file names it
	Setting string // MemoryHigh, MemoryMax or MemoryLimit (v1)
	Unit    string // the systemd unit or slice the limited cgroup is, if it is one
	Root    bool   // the limit is at the cgroup mount's root: a container's
	Version int
}

// cgroupNoLimit and above is "no limit": v1 writes 9223372036854771712.
const cgroupNoLimit = 1 << 62

// cgroupLimit finds the memory limit over this process: the lowest
// memory.high or memory.max (v2), or memory.limit_in_bytes (v1), from its
// cgroup up to the mount's root. No limit is a zero Bytes; an error says
// nothing could be read.
func cgroupLimit() (memLimit, error) {
	b, err := fs.ReadFile(cgroupFS, path.Join(cgroupProc, "cgroup"))
	if err != nil {
		return memLimit{}, err
	}
	var v2, v1 string
	haveV2, haveV1 := false, false
	for line := range strings.SplitSeq(string(b), "\n") {
		id, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		ctl, p, ok := strings.Cut(rest, ":")
		if !ok {
			continue
		}
		if id == "0" && ctl == "" {
			v2, haveV2 = p, true
		}
		for c := range strings.SplitSeq(ctl, ",") {
			if c == "memory" {
				v1, haveV1 = p, true
			}
		}
	}
	mi, err := fs.ReadFile(cgroupFS, path.Join(cgroupProc, "mountinfo"))
	if err != nil {
		return memLimit{}, err
	}
	// The v1 memory controller wins when there is one: on a hybrid host
	// the v2 tree has no memory controller.
	if haveV1 {
		if m, ok := cgroupMount(mi, "cgroup", "memory", v1); ok {
			return cgroupWalk(m, v1, 1, []string{"memory.limit_in_bytes"})
		}
	}
	if haveV2 {
		if m, ok := cgroupMount(mi, "cgroup2", "", v2); ok {
			return cgroupWalk(m, v2, 2, []string{"memory.high", "memory.max"})
		}
	}
	return memLimit{}, errors.New("no memory cgroup found")
}

// cgroupDirs is a cgroup's directory, and its mount point, in cgroupFS.
type cgroupDirs struct{ dir, top string }

// cgroupMount finds the mount of fstype (with option opt) whose root holds
// cgroup p.
func cgroupMount(mi []byte, fstype, opt, p string) (cgroupDirs, bool) {
	sc := bufio.NewScanner(bytes.NewReader(mi))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		sep := -1
		for i, x := range f {
			if x == "-" {
				sep = i
				break
			}
		}
		if sep < 5 || len(f) < sep+4 || f[sep+1] != fstype {
			continue
		}
		if opt != "" && !strings.Contains(","+f[sep+3]+",", ","+opt+",") {
			continue
		}
		root, mnt := mountUnescape(f[3]), mountUnescape(f[4])
		rel, ok := cgroupWithin(p, root)
		if !ok {
			continue
		}
		return cgroupDirs{strings.TrimPrefix(path.Join(mnt, rel), "/"), strings.TrimPrefix(mnt, "/")}, true
	}
	return cgroupDirs{}, false
}

// cgroupWithin is p relative to a mount's root; in a cgroup namespace,
// p "/" sits at the root.
func cgroupWithin(p, root string) (string, bool) {
	if root == "/" {
		return p, true
	}
	if p == root {
		return "/", true
	}
	if r, ok := strings.CutPrefix(p, root+"/"); ok {
		return "/" + r, true
	}
	return "", false
}

// mountUnescape undoes mountinfo's \ooo escapes of space, tab, newline
// and backslash.
func mountUnescape(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

var cgroupSettings = map[string]string{"memory.high": "MemoryHigh", "memory.max": "MemoryMax", "memory.limit_in_bytes": "MemoryLimit"}

// cgroupWalk reads the files from the cgroup's directory up to the mount
// point, keeping the lowest limit. A file that can't be read is passed
// over; its error is returned only if no limit was read at all.
func cgroupWalk(d cgroupDirs, cg string, version int, files []string) (memLimit, error) {
	best := memLimit{Version: version}
	dir := d.dir
	var firstErr error
	for {
		for _, f := range files {
			name := path.Join(dir, f)
			b, err := fs.ReadFile(cgroupFS, name)
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) && firstErr == nil {
					firstErr = err
				}
				continue
			}
			n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
			if err != nil || n <= 0 || n >= cgroupNoLimit { // "max" and the v1 "none" too
				continue
			}
			if best.Bytes == 0 || n < best.Bytes {
				best.Bytes, best.File, best.Setting = n, name, cgroupSettings[f]
				best.Root = dir == d.top
				// cg less the levels walked up
				best.Dir = path.Clean("/" + strings.TrimSuffix(cg, strings.TrimPrefix(d.dir, dir)))
				best.Unit = ""
				if u := path.Base(dir); strings.HasSuffix(u, ".service") || strings.HasSuffix(u, ".slice") || strings.HasSuffix(u, ".scope") {
					best.Unit = u
				}
			}
		}
		if dir == d.top || dir == "." || dir == "" {
			break
		}
		dir = path.Dir(dir)
	}
	if best.Bytes == 0 {
		return best, firstErr
	}
	return best, nil
}

// The engine's memory limit with no STORY_MEMLIMIT: at most 512MiB, and
// at least the floor, unless the cgroup's limit is below it.
const (
	maxDefaultMemLimit = 512 << 20
	minDefaultMemLimit = 32 << 20
)

// defaultMemLimitFor is the engine's limit under a cgroup limit of l (0:
// none): it leaves half of l, and at least 128MiB, for signalbot and the
// other addons in the same cgroup.
func defaultMemLimitFor(l int64) int64 {
	if l <= 0 {
		return maxDefaultMemLimit
	}
	return min(l, max(minDefaultMemLimit, min(maxDefaultMemLimit, l-max(128<<20, l/2))))
}

// chooseMemLimit is the engine's memory limit: STORY_MEMLIMIT if it is set,
// else defaultMemLimitFor the cgroup's. It says where the limit came from,
// at level info, or warning when STORY_MEMLIMIT is above the cgroup's.
func chooseMemLimit(set bool, explicit int64, l memLimit, err error) (limit int64, level, note string) {
	switch {
	case set && l.Bytes > 0 && explicit > l.Bytes:
		raise := l.Setting // a systemd unit's
		if l.Unit == "" {
			raise = "that limit"
		}
		return explicit, "warning", fmt.Sprintf("memory limit %s, from STORY_MEMLIMIT, is above %s, which the kernel enforces first: lower STORY_MEMLIMIT or raise %s",
			mibText(explicit), l.source(), raise)
	case set:
		return explicit, "info", fmt.Sprintf("memory limit %s, from STORY_MEMLIMIT", mibText(explicit))
	case l.Bytes > 0:
		limit = defaultMemLimitFor(l.Bytes)
		if limit == maxDefaultMemLimit {
			return limit, "info", fmt.Sprintf("memory limit %s (the most by default), under %s", mibText(limit), l.source())
		}
		return limit, "info", fmt.Sprintf("memory limit %s, from %s%s", mibText(limit), l.source(), memLimitHow(l.Bytes, limit))
	case err != nil:
		return maxDefaultMemLimit, "info", fmt.Sprintf("memory limit %s, the default: the cgroup's memory limit can't be read (%v)", mibText(maxDefaultMemLimit), err)
	}
	return maxDefaultMemLimit, "info", fmt.Sprintf("memory limit %s, the default: no cgroup memory limit", mibText(maxDefaultMemLimit))
}

// memLimitHow is how defaultMemLimitFor made limit of the cgroup's limit
// l, below the most, as " (half)".
func memLimitHow(l, limit int64) string {
	switch {
	case limit == l:
		return " (all of it)"
	case limit == minDefaultMemLimit:
		return " (the least by default)"
	case limit == l/2:
		return " (half)"
	case limit == l-128<<20:
		return " (less 128MiB)"
	}
	return ""
}

// source is the setting and where it is, such as "MemoryHigh=300M of
// alice.service".
func (l memLimit) source() string {
	switch {
	case l.Unit != "":
		return fmt.Sprintf("%s=%s of %s", l.Setting, cgroupSize(l.Bytes), l.Unit)
	case l.Root:
		return fmt.Sprintf("the container's %s=%s", path.Base(l.File), cgroupSize(l.Bytes))
	}
	return fmt.Sprintf("%s=%s of cgroup %s", path.Base(l.File), cgroupSize(l.Bytes), l.Dir)
}

// mibText is n bytes in MiB, rounded.
func mibText(n int64) string { return fmt.Sprintf("%dMiB", (n+1<<19)>>20) }

// cgroupSize is n bytes as systemd and compose write it, M being MiB.
func cgroupSize(n int64) string {
	switch {
	case n%(1<<30) == 0:
		return fmt.Sprintf("%dG", n>>30)
	case n%(1<<20) == 0:
		return fmt.Sprintf("%dM", n>>20)
	case n%(1<<10) == 0:
		return fmt.Sprintf("%dK", n>>10)
	}
	return strconv.FormatInt(n, 10)
}

// settleMemory waits for the stories to be read (and for any engine
// started meanwhile to be built, though usually none has started then),
// then hands the memory freed since back to the kernel, once, and warns
// if what is left is near the limit. Engines built later, as stories
// are first played, are checked by the hook each build calls
// (lazyBuilt), which hands back each build's garbage too; the warning
// is given once.
func (s *server) settleMemory(ctx context.Context, limit int64, set bool, l memLimit) {
	select {
	case <-s.loaded:
	case <-ctx.Done():
		return
	}
	s.mu.Lock()
	sts := slices.Collect(maps.Values(s.stories))
	s.mu.Unlock()
	waitStarted(sts)
	if ctx.Err() != nil {
		return
	}
	var warned atomic.Bool
	check := func(collect func()) {
		if ctx.Err() != nil {
			return
		}
		collect()
		if warned.Load() {
			return
		}
		live := liveHeap()
		if live < 0 || ctx.Err() != nil {
			return
		}
		if w := tightMemory(live, limit, set, l); w != "" && warned.CompareAndSwap(false, true) {
			s.log.Log("warning", w)
		}
	}
	// Set before the collection below, so that an engine built since
	// waitStarted is in it or checks itself.
	later := func() { check(debug.FreeOSMemory) }
	lazyBuilt.Store(&later)
	check(debug.FreeOSMemory) // collects first
}

// liveHeap is the live heap at the last collection, in bytes; -1 if the
// runtime doesn't say. Tests replace it.
var liveHeap = func() int64 {
	m := []metrics.Sample{{Name: "/gc/heap/live:bytes"}}
	metrics.Read(m)
	if m[0].Value.Kind() != metrics.KindUint64 {
		return -1
	}
	return int64(m[0].Value.Uint64())
}

// tightMemory is the warning when a live heap of live bytes, once the
// stories are read or an engine built, is above 0.8 of the limit: the
// garbage collector then runs almost all the time. It names what to
// raise, to leave a third of the limit free.
func tightMemory(live, limit int64, set bool, l memLimit) string {
	if live*5 <= limit*4 {
		return ""
	}
	const step = 50 << 20
	need := (live*3/2 + step - 1) / step * step // STORY_MEMLIMIT
	var needL int64                             // the cgroup's limit whose default is need
	for c := int64(100 << 20); c <= 64<<30; c += 100 << 20 {
		if defaultMemLimitFor(c) >= need {
			needL = c
			break
		}
	}
	msg := fmt.Sprintf("memory: the stories read and built take %s, near the limit of %s, so the engine collects garbage almost all the time: ", mibText(live), mibText(limit))
	setting := "MemoryHigh and MemoryMax"
	if l.Version == 1 {
		setting = "MemoryMax (MemoryLimit on cgroup v1)"
	}
	switch {
	case set || l.Bytes == 0 || needL == 0:
		msg += fmt.Sprintf("set STORY_MEMLIMIT to at least %s", mibText(need))
		if l.Bytes > 0 && need > l.Bytes*3/4 {
			msg += fmt.Sprintf(", and raise %s above it", l.source())
		}
	case l.Unit != "":
		msg += fmt.Sprintf("raise %s to at least %s in %s, or set STORY_MEMLIMIT to at least %s", setting, cgroupSize(needL), l.Unit, mibText(need))
	case l.Root:
		msg += fmt.Sprintf("raise the container's memory limit (mem_limit in compose.yaml) to at least %s, or set STORY_MEMLIMIT to at least %s", cgroupSize(needL), mibText(need))
	default:
		msg += fmt.Sprintf("raise %s to at least %s, or set STORY_MEMLIMIT to at least %s", l.source(), cgroupSize(needL), mibText(need))
	}
	return msg
}
