//go:build local

package chatvm_test

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// TestRefLocal compares the local game's runs with the reference
// driver's, never in CI (build tag local). The driver, outside the
// repo, plays the game's own code under .NET; this plays it on chatvm.
// Both print a line of hashes and counts per run, which must match:
// seeded runs of each chapter alone and of the whole game (with and
// without a random icon per chapter), and runs from carried flags, a
// level, an icon set before, other names and explicit answers.
//
//	STORYENGINE_LOCAL_PACKAGE=PKG.zip STORYENGINE_REF_DRIVER=bin/Driver.dll \
//	go test -tags local -run TestRefLocal -count=1 ./internal/chatvm
//
// STORYENGINE_REF_SEEDS is the seeds of each sweep, FIRST-LAST
// (default 1-300); STORYENGINE_REF_LINES, if set, a file of more choice
// lines. It prints counts and hashes only.
func TestRefLocal(t *testing.T) {
	g := localGame(t)
	driver := os.Getenv("STORYENGINE_REF_DRIVER")
	if driver == "" {
		t.Skip("STORYENGINE_REF_DRIVER not set")
	}
	pkg := os.Getenv("STORYENGINE_LOCAL_PACKAGE")
	seeds := os.Getenv("STORYENGINE_REF_SEEDS")
	if seeds == "" {
		seeds = "1-300"
	}
	k, err := findRefKeys(g)
	if err != nil {
		t.Fatal(err)
	}
	n := len(g.Story())
	t.Logf("%d chapters; keys: name %t, screen %t, icon %t, level %t; %d flag setters; icon lists %d",
		n, k.name != "", k.screen != "", k.icon != "", k.level != "", len(k.flags), len(k.icons))

	// the flags in the driver's order, matched by their keys' digests
	out, err := exec.Command("dotnet", driver, pkg, "--flags").Output()
	if err != nil {
		t.Fatalf("driver --flags: %v", err)
	}
	byDigest := map[string]refFlag{}
	for _, f := range k.flags {
		sum := sha256.Sum256([]byte(f.key))
		byDigest[hex.EncodeToString(sum[:])[:8]] = f
	}
	var flags []refFlag
	for _, l := range bytes.Split(bytes.TrimSpace(out), []byte("\n")) {
		var v struct {
			Flag     int    `json:"flag"`
			Type     string `json:"type"`
			Sha      string `json:"key_sha8"`
			Chapters int    `json:"chapters"`
			Sets     []int  `json:"icon_sets"`
		}
		if err := json.Unmarshal(l, &v); err != nil {
			t.Fatal(err)
		}
		if v.Flag == 0 {
			if v.Chapters != n || len(v.Sets) != len(k.icons) {
				t.Fatalf("driver: %d chapters, %d icon lists; here %d, %d", v.Chapters, len(v.Sets), n, len(k.icons))
			}
			for i, s := range v.Sets {
				if s != len(k.icons[i]) {
					t.Fatalf("icon list %d: %d icons, here %d", i+1, s, len(k.icons[i]))
				}
			}
			continue
		}
		f, ok := byDigest[v.Sha]
		if !ok || f.bool != (v.Type == "bool") {
			t.Fatalf("driver flag %d (%s) has no setter here", v.Flag, v.Type)
		}
		flags = append(flags, f)
	}
	t.Logf("%d flags matched", len(flags))
	k.flags = flags

	var lines []string
	for c := 1; c <= n; c++ {
		lines = append(lines, fmt.Sprintf("ch=%d seed=%s label=ch%d", c, seeds, c))
	}
	r := strings.TrimSuffix(strings.Repeat("r,", n), ",")
	lines = append(lines,
		"ch=all seed="+seeds+" label=all",
		"ch=all seed="+seeds+" icons="+r+" label=allicons",
		"ch=all seed=1-20 name=Bob%20B screen=bob label=names",
		"ch=1 seed=1-20 icon0=3:1 label=staleicon",
		"ch=1 seed=1-12 icons=r label=ch1icons",
		"ch=all answers=1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1 label=short",
		"ch=1 answers=2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2 label=leftover",
	)
	if n >= 2 {
		lines = append(lines, "ch=2-"+fmt.Sprint(n)+" seed=1-20 level=1 label=replay2")
	}
	// each flag alone, at each of its values the game sets, before the
	// chapter after the one it is for and before the last
	for i, f := range k.flags {
		vals := []int{1}
		if !f.bool {
			vals = []int{1, 2, 3}
		}
		for _, v := range vals {
			for _, c := range []int{min(n, 2+i*n/len(k.flags)), n} {
				lines = append(lines, fmt.Sprintf("ch=%d seed=1-10 flags=%d:%d label=flag%d.%d.%d", c, i+1, v, i+1, v, c))
			}
		}
	}
	// malformed lines, so the driver's badline readings are compared too
	lines = append(lines,
		"ch=0 seed=1", "seed=1 icons=0", "seed=1 flags=99:1", "seed=+3 label=plus",
		"seed=1 name=%zz screen=%FF label=escapes", "seed=1 name=B%C3%A9%FFb screen=%85x label=escapes2",
		"seed=1 name=%ED%A0%80 screen=%E2%82%2 label=escapes3", "seed=-1", "seed=18446744073709551616", "seed=1-",
		"seed=1  ch=1\tlabel=tab", "ch=\t1 seed=2 label=tabnum", "seed=1 icons="+r+",r",
	)
	if extra := os.Getenv("STORYENGINE_REF_LINES"); extra != "" {
		b, err := os.ReadFile(extra)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
				lines = append(lines, l)
			}
		}
	}

	start := time.Now()
	cmd := exec.Command("dotnet", driver, pkg, "-")
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\n")
	cmd.Stderr = os.Stderr
	ref, err := cmd.Output()
	// the driver exits 1 when a line was bad, having printed them all
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 && len(ref) > 0 {
		err = nil
	}
	if err != nil {
		t.Fatalf("driver: %v", err)
	}
	refTime := time.Since(start)
	var want []string
	sc := bufio.NewScanner(bytes.NewReader(ref))
	sc.Buffer(nil, 1<<24)
	for sc.Scan() {
		want = append(want, sc.Text())
	}

	start = time.Now()
	var got []string
	for i, l := range lines {
		specs, err := parseRefLine(l, i+1, n)
		if err != nil {
			got = append(got, `{"line":`+fmt.Sprint(i+1)+`,"status":"badline","why":`+refJSON(err.Error())+`}`)
			continue
		}
		for _, s := range specs {
			got = append(got, refRun(g, k, s))
		}
	}
	goTime := time.Since(start)
	t.Logf("%d runs: the driver in %v, here in %v", len(want), refTime.Round(time.Millisecond), goTime.Round(time.Millisecond))
	bad := func(ls []string) int {
		n := 0
		for _, l := range ls {
			if strings.Contains(l, `"status":"badline"`) {
				n++
			}
		}
		return n
	}
	t.Logf("%d bad lines here, %d by the driver", bad(got), bad(want))
	if len(got) != len(want) {
		t.Fatalf("%d runs here, %d by the driver", len(got), len(want))
	}

	type tally struct{ runs, same, diff int }
	byLabel := map[string]*tally{}
	fields := map[string]int{}
	shown := 0
	for i := range got {
		var a, b map[string]any
		if json.Unmarshal([]byte(got[i]), &a) != nil || json.Unmarshal([]byte(want[i]), &b) != nil {
			t.Fatalf("run %d: a line that isn't JSON", i+1)
		}
		label, _ := b["label"].(string)
		tl := byLabel[label]
		if tl == nil {
			tl = &tally{}
			byLabel[label] = tl
		}
		tl.runs++
		if got[i] == want[i] {
			tl.same++
			continue
		}
		var diff []string
		for key := range b {
			if !reflect.DeepEqual(a[key], b[key]) {
				diff = append(diff, key)
			}
		}
		for key := range a {
			if _, ok := b[key]; !ok {
				diff = append(diff, key)
			}
		}
		sort.Strings(diff)
		for _, d := range diff {
			fields[d]++
		}
		tl.diff++
		if shown < 10 {
			shown++
			t.Logf("differs: %s seed %v: %v (status %v/%v)", label, b["seed"], diff, a["status"], b["status"])
			if pa, ok := a["per_chapter"].([]any); ok {
				pb, _ := b["per_chapter"].([]any)
				for c := range min(len(pa), len(pb)) {
					if !reflect.DeepEqual(pa[c], pb[c]) {
						ca, cb := pa[c].(map[string]any), pb[c].(map[string]any)
						t.Logf("  chapter %v: events %v/%v, choices %v/%v, ms %v/%v", ca["ch"], ca["events"], cb["events"], ca["choices"], cb["choices"], ca["ms"], cb["ms"])
						break
					}
				}
			}
			if ca, ok := a["counts"].(map[string]any); ok {
				cb, _ := b["counts"].(map[string]any)
				for key := range cb {
					if !reflect.DeepEqual(ca[key], cb[key]) {
						t.Logf("  count %s: %v here, %v by the driver", key, ca[key], cb[key])
					}
				}
				for key := range ca {
					if _, ok := cb[key]; !ok {
						t.Logf("  count %s: %v here, none by the driver", key, ca[key])
					}
				}
			}
		}
	}
	var labels []string
	for l := range byLabel {
		labels = append(labels, l)
	}
	sort.Strings(labels)
	total := 0
	for _, l := range labels {
		tl := byLabel[l]
		total += tl.diff
		if tl.diff > 0 || !strings.HasPrefix(l, "flag") {
			t.Logf("%s: %d runs, %d the same, %d differ", l, tl.runs, tl.same, tl.diff)
		}
	}
	t.Logf("%d of %d runs differ; by field %v", total, len(got), fields)
	if total > 0 {
		t.Errorf("%d runs differ from the driver's", total)
	}
}
