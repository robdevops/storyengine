//go:build local

package layout_test

import (
	"cmp"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/il2cpp"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// TestIL2CPPLocal reads the code of an IL2CPP build given at run time,
// never run in CI (build tag local):
//
//   - STORYENGINE_IL2CPP_DATA: the build's data folder (assets/bin/Data of
//     an unpacked APK), with Managed/Metadata/global-metadata.dat;
//   - STORYENGINE_IL2CPP_BIN: its native library, libil2cpp.so;
//   - STORYENGINE_IL2CPP_DUMMY, if set: a folder of stand-in assemblies
//     made from the same build (an Il2CppDumper DummyDll folder).
//
// It checks that the code opens, that every script object that decodes
// through the stand-ins also decodes through IL2CPP, and that the two
// give identical layouts for every class both can lay out. It prints
// counts and class names only, never a value read from the data:
//
//	STORYENGINE_IL2CPP_DATA=DATA STORYENGINE_IL2CPP_BIN=libil2cpp.so \
//	STORYENGINE_IL2CPP_DUMMY=DummyDll \
//	go test -tags local -run TestIL2CPPLocal -count=1 -v ./internal/unity/layout
func TestIL2CPPLocal(t *testing.T) {
	data, binPath, dummy := os.Getenv("STORYENGINE_IL2CPP_DATA"), os.Getenv("STORYENGINE_IL2CPP_BIN"), os.Getenv("STORYENGINE_IL2CPP_DUMMY")
	if data == "" || binPath == "" {
		t.Skip("set STORYENGINE_IL2CPP_DATA and STORYENGINE_IL2CPP_BIN (and optionally STORYENGINE_IL2CPP_DUMMY)")
	}

	// 1. The code opens.
	meta, err := os.ReadFile(filepath.Join(data, "Managed", "Metadata", "global-metadata.dat"))
	if err != nil {
		t.Fatal(err)
	}
	md, err := il2cpp.ReadMetadata(meta)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(binPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	im, err := il2cpp.Open(f, fi.Size(), meta)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("metadata v%d: typedefs %d, typesCount %d, fields %d, methods %d, images %d, exported %d",
		im.Version(), im.Classes(), im.Types(), md.Fields(), md.Methods(), md.Images(), md.ExportedTypes())
	broken := 0
	for i := range im.Classes() {
		if _, err := im.Class(i); err != nil {
			if broken++; broken <= 5 {
				t.Logf("typedef %d: %v", i, err)
			}
		}
	}
	if broken > 0 {
		t.Errorf("%d of %d typedefs don't read", broken, im.Classes())
	}

	b, err := unity.OpenBuild(unity.DirFS(data))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	v, ok := unity.ParseVersion(b.Unity())
	if !ok {
		t.Fatalf("Unity version %q", b.Unity())
	}
	t.Logf("Unity %s, %d files", b.Unity(), len(b.Files()))

	// The script objects, and the assemblies their scripts name.
	type object struct {
		asm, ns, class string
		body           []byte
	}
	var objs []object
	named := map[string]bool{}
	noScript := 0
	for _, name := range b.Files() {
		sf, err := b.File(name)
		if err != nil {
			t.Errorf("file %s: %v", name, err)
			continue
		}
		for _, o := range sf.Objects() {
			if o.ClassID != unity.ClassMonoBehaviour {
				continue
			}
			mb, err := sf.MonoBehaviour(o)
			if err != nil {
				t.Errorf("file %s object %d: %v", name, o.PathID, err)
				continue
			}
			s, err := b.Script(sf, mb)
			if err != nil {
				noScript++
				continue
			}
			objs = append(objs, object{s.Assembly, s.Namespace, s.Class, mb.Body})
			named[strings.TrimSuffix(s.Assembly, ".dll")] = true
		}
	}
	t.Logf("%d script objects, %d without a script", len(objs), noScript)

	// The stand-in assemblies, those the scripts name first, as many as
	// a Domain holds.
	var d *clr.Domain
	if dummy != "" {
		d = dummyDomain(t, dummy, named)
	}

	// 2. Every script object decodes through IL2CPP, and through the
	// stand-ins when they have its class.
	il2 := layout.NewFor(layout.IL2CPP(im), v)
	var mono *layout.Layouts
	if d != nil {
		mono = layout.NewFor(layout.CLR(d), v)
	}
	type stat struct {
		ok, fail, nolayout, monoOK int
		err                        string
	}
	stats := map[string]*stat{}
	for _, o := range objs {
		key := o.asm + " " + fullName(o.ns, o.class)
		st := stats[key]
		if st == nil {
			st = &stat{}
			stats[key] = st
		}
		monoOK := false
		if mono != nil {
			if n, err := mono.Script(o.asm, o.ns, o.class); err == nil {
				if _, err := layout.Decode(n, o.body); err == nil {
					monoOK = true
					st.monoOK++
				}
			}
		}
		n, err := il2.Script(o.asm, o.ns, o.class)
		switch {
		case err != nil:
			st.nolayout++
		default:
			_, err = layout.Decode(n, o.body)
			if err != nil {
				st.fail++
			} else {
				st.ok++
			}
		}
		if err != nil {
			st.err = err.Error()
			if monoOK {
				t.Errorf("%s: decodes through the stand-ins, not through IL2CPP: %v", key, err)
			}
		}
	}
	var tot stat
	for _, key := range slices.Sorted(maps.Keys(stats)) {
		st := stats[key]
		tot.ok += st.ok
		tot.fail += st.fail
		tot.nolayout += st.nolayout
		tot.monoOK += st.monoOK
		if st.fail+st.nolayout > 0 {
			e := st.err
			if len(e) > 160 {
				e = e[:160]
			}
			t.Logf("not decoded: %s: ok %d, fail %d, no layout %d: %s", key, st.ok, st.fail, st.nolayout, e)
		}
	}
	t.Logf("script objects through IL2CPP: %d decoded, %d failed, %d without a layout, in %d classes", tot.ok, tot.fail, tot.nolayout, len(stats))
	if mono != nil {
		t.Logf("script objects through the stand-ins: %d decoded", tot.monoOK)
	}

	// 3. The same layout from both, class by class.
	if d == nil {
		return
	}
	var same, differ, monoOnly, il2Only, neither int
	for _, a := range d.Assemblies() {
		for _, ty := range a.Types {
			ns, name := ty.Full()
			want, werr := mono.Script(a.Name+".dll", ns, name)
			got, gerr := il2.Script(a.Name+".dll", ns, name)
			switch {
			case werr != nil && gerr != nil:
				neither++
			case werr != nil:
				il2Only++
			case gerr != nil:
				if monoOnly++; monoOnly <= 20 {
					t.Logf("only through the stand-ins: %s %s: %v", a.Name, ty, gerr)
				}
			case !reflect.DeepEqual(got, want):
				if differ++; differ <= 20 {
					t.Errorf("%s %s:\n got %s\nwant %s", a.Name, ty, describe(got), describe(want))
				}
			default:
				same++
			}
		}
	}
	t.Logf("classes: %d the same, %d differ, %d only through the stand-ins, %d only through IL2CPP, %d through neither",
		same, differ, monoOnly, il2Only, neither)
	if differ > 0 {
		t.Errorf("%d classes are laid out differently", differ)
	}
	if same == 0 {
		t.Error("no class laid out through both")
	}
}

// dummyDomain reads the stand-in assemblies in dir into a Domain: first
// those the build's scripts name, then the core libraries, then the
// rest by name, until the Domain is full. It reports what it left out.
func dummyDomain(t *testing.T, dir string, named map[string]bool) *clr.Domain {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.dll"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no assemblies in %s: %v", dir, err)
	}
	rank := func(f string) int {
		n := strings.TrimSuffix(filepath.Base(f), ".dll")
		switch {
		case named[n]:
			return 0
		case n == "mscorlib" || n == "netstandard" || n == "System" || n == "System.Core" || strings.HasPrefix(n, "UnityEngine"):
			return 1
		}
		return 2
	}
	slices.SortStableFunc(files, func(x, y string) int {
		return cmp.Or(cmp.Compare(rank(x), rank(y)), strings.Compare(x, y))
	})
	d := &clr.Domain{}
	unreadable, left := 0, 0
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		a, err := clr.Read(raw)
		if err != nil {
			unreadable++
			continue
		}
		if err := d.Add(a); err != nil {
			left++
			if rank(f) == 0 {
				t.Logf("left out a named assembly: %s: %v", filepath.Base(f), err)
			}
		}
	}
	t.Logf("stand-ins: %d assemblies read, %d unreadable, %d left out past the limit", len(d.Assemblies()), unreadable, left)
	if len(d.Assemblies()) == 0 {
		t.Fatal("no stand-in assembly read")
	}
	return d
}

func fullName(ns, name string) string {
	if ns == "" {
		return name
	}
	return ns + "." + name
}
