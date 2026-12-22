package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"log"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

const v2mount = "30 23 0:26 / /sys/fs/cgroup rw,nosuid - cgroup2 cgroup2 rw\n"

// denyFS refuses to read one file, as a cgroup file the user can't read.
type denyFS struct {
	fstest.MapFS
	deny string
}

func (d denyFS) ReadFile(n string) ([]byte, error) {
	if n == d.deny {
		return nil, &fs.PathError{Op: "open", Path: n, Err: fs.ErrPermission}
	}
	return d.MapFS.ReadFile(n)
}

func cgFile(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func TestCgroupLimit(t *testing.T) {
	svc := "sys/fs/cgroup/system.slice/alice.slice/alice@bob.service/"
	for _, c := range []struct {
		name    string
		fs      fs.FS
		want    int64
		setting string
		unit    string
		dir     string
		root    bool
		version int
		err     bool
	}{
		{"v2 service, high below max", fstest.MapFS{
			"proc/7/cgroup":     cgFile("0::/system.slice/alice.slice/alice@bob.service\n"),
			"proc/7/mountinfo":  cgFile(v2mount),
			svc + "memory.high": cgFile("314572800\n"), svc + "memory.max": cgFile("536870912\n"),
			"sys/fs/cgroup/system.slice/memory.high": cgFile("max\n"), "sys/fs/cgroup/system.slice/memory.max": cgFile("max\n"),
		}, 314572800, "MemoryHigh", "alice@bob.service", "/system.slice/alice.slice/alice@bob.service", false, 2, false},
		{"lower limit on an ancestor slice", fstest.MapFS{
			"proc/7/cgroup":     cgFile("0::/system.slice/alice.slice/alice@bob.service\n"),
			"proc/7/mountinfo":  cgFile(v2mount),
			svc + "memory.high": cgFile("max\n"), svc + "memory.max": cgFile("536870912\n"),
			"sys/fs/cgroup/system.slice/alice.slice/memory.max": cgFile("268435456\n"),
		}, 268435456, "MemoryMax", "alice.slice", "/system.slice/alice.slice", false, 2, false},
		{"container root, v2 namespace", fstest.MapFS{
			"proc/7/cgroup":             cgFile("0::/\n"),
			"proc/7/mountinfo":          cgFile("600 590 0:26 / /sys/fs/cgroup ro,nosuid - cgroup2 cgroup rw\n"),
			"sys/fs/cgroup/memory.max":  cgFile("314572800\n"),
			"sys/fs/cgroup/memory.high": cgFile("max\n"),
		}, 314572800, "MemoryMax", "", "/", true, 2, false},
		{"container, v1 with no namespace", fstest.MapFS{
			"proc/7/cgroup":    cgFile("12:memory:/docker/abc\n11:cpu,cpuacct:/docker/abc\n"),
			"proc/7/mountinfo": cgFile("700 690 0:40 /docker/abc /sys/fs/cgroup/memory ro - cgroup cgroup rw,memory\n"),
			"sys/fs/cgroup/memory/memory.limit_in_bytes": cgFile("314572800\n"),
		}, 314572800, "MemoryLimit", "", "/docker/abc", true, 1, false},
		{"v1 service on a hybrid host", fstest.MapFS{
			"proc/7/cgroup":    cgFile("4:memory:/system.slice/bob.service\n0::/system.slice/bob.service\n"),
			"proc/7/mountinfo": cgFile("45 41 0:33 / /sys/fs/cgroup/memory rw - cgroup cgroup rw,memory\n51 41 0:39 / /sys/fs/cgroup/unified rw - cgroup2 cgroup2 rw\n"),
			"sys/fs/cgroup/memory/system.slice/bob.service/memory.limit_in_bytes": cgFile("419430400\n"),
			"sys/fs/cgroup/memory/system.slice/memory.limit_in_bytes":             cgFile("9223372036854771712\n"),
		}, 419430400, "MemoryLimit", "bob.service", "/system.slice/bob.service", false, 1, false},
		{"v1, no limit", fstest.MapFS{
			"proc/7/cgroup":    cgFile("4:memory:/a\n0::/\n"),
			"proc/7/mountinfo": cgFile("45 41 0:33 / /sys/fs/cgroup/memory rw - cgroup cgroup rw,memory\n51 41 0:39 / /sys/fs/cgroup/unified rw - cgroup2 cgroup2 rw\n"),
			"sys/fs/cgroup/memory/a/memory.limit_in_bytes": cgFile("9223372036854771712\n"),
			"sys/fs/cgroup/memory/memory.limit_in_bytes":   cgFile("9223372036854771712\n"),
		}, 0, "", "", "", false, 1, false},
		{"v2, no limit", fstest.MapFS{
			"proc/7/cgroup":                          cgFile("0::/user.slice\n"),
			"proc/7/mountinfo":                       cgFile(v2mount),
			"sys/fs/cgroup/user.slice/memory.high":   cgFile("max\n"),
			"sys/fs/cgroup/user.slice/memory.max":    cgFile("max\n"),
			"sys/fs/cgroup/user.slice/memory.ignore": cgFile("0\n"),
		}, 0, "", "", "", false, 2, false},
		{"no cgroup mount", fstest.MapFS{
			"proc/7/cgroup":    cgFile("0::/x\n"),
			"proc/7/mountinfo": cgFile("1 0 8:1 / / rw - ext4 /dev/sda rw\n"),
		}, 0, "", "", "", false, 0, true},
		{"no proc", fstest.MapFS{}, 0, "", "", "", false, 0, true},
		{"memory.high unreadable, memory.max read", denyFS{fstest.MapFS{
			"proc/7/cgroup":    cgFile("0::/system.slice/alice.service\n"),
			"proc/7/mountinfo": cgFile(v2mount),
			"sys/fs/cgroup/system.slice/alice.service/memory.high": cgFile("1\n"),
			"sys/fs/cgroup/system.slice/alice.service/memory.max":  cgFile("536870912\n"),
		}, "sys/fs/cgroup/system.slice/alice.service/memory.high"}, 536870912, "MemoryMax", "alice.service", "/system.slice/alice.service", false, 2, false},
		{"every limit unreadable", denyFS{fstest.MapFS{
			"proc/7/cgroup":                            cgFile("0::/alice.scope\n"),
			"proc/7/mountinfo":                         cgFile(v2mount),
			"sys/fs/cgroup/alice.scope/memory.max":     cgFile("536870912\n"),
			"sys/fs/cgroup/alice.scope/memory.high":    cgFile("max\n"),
			"sys/fs/cgroup/alice.scope/memory.current": cgFile("1\n"),
		}, "sys/fs/cgroup/alice.scope/memory.max"}, 0, "", "", "", false, 2, true},
		{"proc/7/cgroup unreadable", denyFS{fstest.MapFS{
			"proc/7/cgroup":    cgFile("0::/\n"),
			"proc/7/mountinfo": cgFile(v2mount),
		}, "proc/7/cgroup"}, 0, "", "", "", false, 0, true},
		{"escaped space in the path", fstest.MapFS{
			"proc/7/cgroup":                    cgFile("0::/a b\n"),
			"proc/7/mountinfo":                 cgFile("30 23 0:26 / /sys/fs/cgroup\\040x rw - cgroup2 cgroup2 rw\n"),
			"sys/fs/cgroup x/a b/memory.max":   cgFile("104857600\n"),
			"sys/fs/cgroup x/a b/memory.high":  cgFile("garbage\n"),
			"sys/fs/cgroup x/memory.max":       cgFile("0\n"),
			"sys/fs/cgroup x/memory.high":      cgFile("-1\n"),
			"sys/fs/cgroup x/a b/memory.other": cgFile("1\n"),
		}, 104857600, "MemoryMax", "", "/a b", false, 2, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			oldFS, oldProc := cgroupFS, cgroupProc
			defer func() { cgroupFS, cgroupProc = oldFS, oldProc }()
			cgroupFS, cgroupProc = c.fs, "proc/7"
			l, err := cgroupLimit()
			if l.Bytes != c.want || l.Setting != c.setting || l.Unit != c.unit || l.Dir != c.dir || l.Root != c.root || l.Version != c.version || (err != nil) != c.err {
				t.Errorf("got %+v, %v", l, err)
			}
		})
	}
}

func TestDefaultMemLimitFor(t *testing.T) {
	for _, c := range []struct{ l, want int64 }{
		{0, 512 << 20},
		{300 << 20, 150 << 20},
		{400 << 20, 200 << 20},
		{512 << 20, 256 << 20},
		{1 << 30, 512 << 20},
		{8 << 30, 512 << 20},
		{200 << 20, 72 << 20},
		{100 << 20, 32 << 20}, // the floor
		{16 << 20, 16 << 20},  // never above the cgroup's
	} {
		if got := defaultMemLimitFor(c.l); got != c.want {
			t.Errorf("defaultMemLimitFor(%d MiB) = %d MiB, want %d MiB", c.l>>20, got>>20, c.want>>20)
		}
	}
}

func TestChooseMemLimit(t *testing.T) {
	svc := memLimit{Bytes: 300 << 20, Setting: "MemoryHigh", Unit: "alice@bob.service", Version: 2}
	box := memLimit{Bytes: 300 << 20, File: "sys/fs/cgroup/memory.max", Setting: "MemoryMax", Dir: "/", Root: true, Version: 2}
	small := memLimit{Bytes: 200 << 20, Setting: "MemoryHigh", Unit: "alice@bob.service", Version: 2}
	big := memLimit{Bytes: 4 << 30, File: "sys/fs/cgroup/memory/a/memory.limit_in_bytes", Setting: "MemoryLimit", Dir: "/a", Version: 1}
	for _, c := range []struct {
		name  string
		set   bool
		exp   int64
		l     memLimit
		err   error
		want  int64
		level string
		note  string
	}{
		{"from a unit", false, 512 << 20, svc, nil, 150 << 20, "info", "memory limit 150MiB, from MemoryHigh=300M of alice@bob.service (half)"},
		{"from a container", false, 512 << 20, box, nil, 150 << 20, "info", "memory limit 150MiB, from the container's memory.max=300M (half)"},
		{"small", false, 512 << 20, small, nil, 72 << 20, "info", "memory limit 72MiB, from MemoryHigh=200M of alice@bob.service (less 128MiB)"},
		{"the least", false, 512 << 20, memLimit{Bytes: 40 << 20, Setting: "MemoryHigh", Unit: "alice.service"}, nil, 32 << 20, "info", "memory limit 32MiB, from MemoryHigh=40M of alice.service (the least by default)"},
		{"all of it", false, 512 << 20, memLimit{Bytes: 20 << 20, Setting: "MemoryHigh", Unit: "alice.service"}, nil, 20 << 20, "info", "memory limit 20MiB, from MemoryHigh=20M of alice.service (all of it)"},
		{"the most", false, 512 << 20, big, nil, 512 << 20, "info", "memory limit 512MiB (the most by default), under memory.limit_in_bytes=4G of cgroup /a"},
		{"set above a container's", true, 400 << 20, box, nil, 400 << 20, "warning", "memory limit 400MiB, from STORY_MEMLIMIT, is above the container's memory.max=300M, which the kernel enforces first: lower STORY_MEMLIMIT or raise that limit"},
		{"set wins", true, 100 << 20, svc, nil, 100 << 20, "info", "memory limit 100MiB, from STORY_MEMLIMIT"},
		{"set above the cgroup's", true, 400 << 20, svc, nil, 400 << 20, "warning", "memory limit 400MiB, from STORY_MEMLIMIT, is above MemoryHigh=300M of alice@bob.service, which the kernel enforces first: lower STORY_MEMLIMIT or raise MemoryHigh"},
		{"none", false, 512 << 20, memLimit{}, nil, 512 << 20, "info", "memory limit 512MiB, the default: no cgroup memory limit"},
		{"unreadable", false, 512 << 20, memLimit{}, fs.ErrPermission, 512 << 20, "info", "memory limit 512MiB, the default: the cgroup's memory limit can't be read (permission denied)"},
	} {
		got, level, note := chooseMemLimit(c.set, c.exp, c.l, c.err)
		if got != c.want || level != c.level || note != c.note {
			t.Errorf("%s: got %d MiB, %s %q", c.name, got>>20, level, note)
		}
	}
}

func TestTightMemory(t *testing.T) {
	svc := memLimit{Bytes: 300 << 20, Setting: "MemoryHigh", Unit: "alice@bob.service", Version: 2}
	v1 := memLimit{Bytes: 300 << 20, Setting: "MemoryLimit", Unit: "alice.service", Version: 1}
	box := memLimit{Bytes: 300 << 20, File: "sys/fs/cgroup/memory.max", Setting: "MemoryMax", Dir: "/", Root: true, Version: 2}
	other := memLimit{Bytes: 300 << 20, File: "sys/fs/cgroup/a/memory.max", Setting: "MemoryMax", Dir: "/a", Version: 2}
	const lead = "memory: the stories read and built take 140MiB, near the limit of 150MiB, so the engine collects garbage almost all the time: "
	for _, c := range []struct {
		name  string
		live  int64
		limit int64
		set   bool
		l     memLimit
		want  string
	}{
		{"room left", 120 << 20, 150 << 20, false, svc, ""},
		{"unit", 140 << 20, 150 << 20, false, svc, lead + "raise MemoryHigh and MemoryMax to at least 500M in alice@bob.service, or set STORY_MEMLIMIT to at least 250MiB"},
		{"v1 unit", 140 << 20, 150 << 20, false, v1, lead + "raise MemoryMax (MemoryLimit on cgroup v1) to at least 500M in alice.service, or set STORY_MEMLIMIT to at least 250MiB"},
		{"container", 140 << 20, 150 << 20, false, box, lead + "raise the container's memory limit (mem_limit in compose.yaml) to at least 500M, or set STORY_MEMLIMIT to at least 250MiB"},
		{"other cgroup", 140 << 20, 150 << 20, false, other, lead + "raise memory.max=300M of cgroup /a to at least 500M, or set STORY_MEMLIMIT to at least 250MiB"},
		{"set", 140 << 20, 150 << 20, true, svc, lead + "set STORY_MEMLIMIT to at least 250MiB, and raise MemoryHigh=300M of alice@bob.service above it"},
		{"no cgroup", 140 << 20, 150 << 20, true, memLimit{}, lead + "set STORY_MEMLIMIT to at least 250MiB"},
	} {
		if got := tightMemory(c.live, c.limit, c.set, c.l); got != c.want {
			t.Errorf("%s: got %q", c.name, got)
		}
	}
	// More than a default can give: only STORY_MEMLIMIT is named.
	if got := tightMemory(500<<20, 512<<20, false, memLimit{Bytes: 2 << 30, Setting: "MemoryMax", Unit: "bob.service", Version: 2}); !strings.HasSuffix(got, "set STORY_MEMLIMIT to at least 750MiB") {
		t.Errorf("past the default's cap: got %q", got)
	}
}

// settleMemory waits for the engines being built when the stories are
// read, not those never started, then warns of a heap near the limit.
func TestSettleMemory(t *testing.T) {
	t.Cleanup(func() { lazyBuilt.Store(nil) })
	release := make(chan struct{})
	building := &lazyEngine{ready: make(chan struct{}), build: func() (story.Engine, error) {
		<-release
		return nil, errors.New("no engine")
	}}
	idle := &lazyEngine{ready: make(chan struct{}), build: func() (story.Engine, error) {
		t.Error("an engine not started was built")
		return nil, nil
	}}
	building.start()
	var out bytes.Buffer
	s := &server{loaded: make(chan struct{}), log: engineLogger{local: log.New(&out, "", 0)},
		stories: map[string]*story.Story{"alice": {Engine: building}, "bob": {Engine: idle}}}
	done := make(chan struct{})
	go func() {
		s.settleMemory(context.Background(), 1000, true, memLimit{}) // any heap is near it
		close(done)
	}()
	close(s.loaded)
	select {
	case <-done:
		t.Fatal("settled before the engine being built was")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	<-done
	if !strings.Contains(out.String(), "set STORY_MEMLIMIT to at least") {
		t.Errorf("logged %q", out.String())
	}
	if idle.started.Load() {
		t.Error("the idle engine was started")
	}

	// Stopped before the stories are read: nothing is done.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	out.Reset()
	(&server{loaded: make(chan struct{}), log: engineLogger{local: log.New(&out, "", 0)}}).settleMemory(ctx, 1<<20, true, memLimit{})
	if out.Len() != 0 {
		t.Errorf("logged %q", out.String())
	}
}

// An engine built after the stories are read, as one is first played, is
// checked once built: a heap near the limit then is warned of, once.
func TestSettleMemoryLater(t *testing.T) {
	live := int64(1)
	var mu sync.Mutex
	liveHeap0 := liveHeap
	liveHeap = func() int64 { mu.Lock(); defer mu.Unlock(); return live }
	t.Cleanup(func() { liveHeap = liveHeap0; lazyBuilt.Store(nil) })
	later := func() *lazyEngine {
		return &lazyEngine{ready: make(chan struct{}), build: func() (story.Engine, error) {
			return &enginetest.Fake{}, nil
		}}
	}
	alice, bob := later(), later()
	out := &lockedBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &server{loaded: make(chan struct{}), log: engineLogger{local: log.New(out, "", 0)},
		stories: map[string]*story.Story{"alice": {Engine: alice}, "bob": {Engine: bob}}}
	close(s.loaded)
	s.settleMemory(ctx, 100<<20, true, memLimit{})
	if out.String() != "" {
		t.Fatalf("logged %q at ready", out.String())
	}
	mu.Lock()
	live = 90 << 20
	mu.Unlock()
	for _, l := range []*lazyEngine{alice, bob} {
		l.start()
		<-l.ready
	}
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(out.String(), "set STORY_MEMLIMIT to at least 150MiB") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond) // for a second warning, if there were one
	if got := out.String(); strings.Count(got, "set STORY_MEMLIMIT") != 1 {
		t.Errorf("logged %q, want one warning", got)
	}

	// Once stopped, an engine built says nothing.
	cancel()
	lazyBuilt.Store(nil)
	out.Reset()
	s2 := &server{loaded: make(chan struct{}), log: engineLogger{local: log.New(out, "", 0)}}
	ctx2, cancel2 := context.WithCancel(context.Background())
	close(s2.loaded)
	s2.settleMemory(ctx2, 1<<30, true, memLimit{})
	cancel2()
	carol := later()
	carol.start()
	<-carol.ready
	time.Sleep(50 * time.Millisecond)
	if out.String() != "" {
		t.Errorf("logged %q after stopping", out.String())
	}
}

// lockedBuffer is a bytes.Buffer safe to write and read at once.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

func (b *lockedBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.b.Reset()
}
