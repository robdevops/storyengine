//go:build local

package clrvm_test

import (
	"archive/zip"
	"io"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clrvm"
)

// TestLocalScan is a check on a game's own scripts, never run in CI
// (build tag local): it reads the scripts assembly of the Unity build in
// the zip STORYENGINE_LOCAL_PACKAGE, in memory, and checks each method's
// code against the VM's instructions, printing counts and opcode names
// only. Then, for each story script found by shape (a class whose
// abstract base, a component, has an int field), it runs to their end,
// after the engine's Awake, every coroutine method with no parameters,
// with every engine call stubbed, as are the base's void methods that
// take parameters, and every int field 0, printing only how many steps
// and yields each took:
//
//	STORYENGINE_LOCAL_PACKAGE=PKG.zip go test -tags local -run TestLocalScan -count=1 -v ./internal/clrvm
func TestLocalScan(t *testing.T) {
	pkg := os.Getenv("STORYENGINE_LOCAL_PACKAGE")
	if pkg == "" {
		t.Skip("set STORYENGINE_LOCAL_PACKAGE")
	}
	z, err := zip.OpenReader(pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var asm *clr.Assembly
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "/Managed/Assembly-CSharp.dll") {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(r)
			r.Close()
			if err != nil {
				t.Fatal(err)
			}
			if asm, err = clr.Read(b); err != nil {
				t.Fatal(err)
			}
		}
	}
	if asm == nil {
		t.Fatal("no scripts assembly")
	}
	var d clr.Domain
	if err := d.Add(asm); err != nil {
		t.Fatal(err)
	}
	stub := &stubHost{asm: asm, dom: &d}
	vm := clrvm.New(&d, stub)
	ok, bad, moveOK, moveBad := 0, 0, 0, 0
	why := map[string]int{}
	for _, ty := range asm.Types {
		for _, m := range ty.Methods {
			if m.RVA == 0 {
				continue
			}
			err := vm.Check(m)
			mn := m.Name == "MoveNext"
			if mn {
				top := ty
				for top.Outer != nil {
					top = top.Outer
				}
				if err != nil && inStory(&d, top) {
					t.Errorf("a story coroutine's MoveNext doesn't load: %v", err)
				}
			}
			switch {
			case err == nil && mn:
				moveOK++
			case err == nil:
				ok++
			case mn:
				moveBad++
			default:
				bad++
			}
			if err != nil {
				s := err.Error()
				if i := strings.LastIndex(s, ", "); i >= 0 {
					s = s[i+2:]
				}
				if strings.Contains(err.Error(), "instruction it doesn't know") {
					why[s+map[bool]string{true: " (MoveNext)", false: ""}[mn]]++
				} else {
					why["other"+map[bool]string{true: " (MoveNext)", false: ""}[mn]]++
				}
			}
		}
	}
	t.Logf("MoveNext: %d load, %d don't; other methods: %d load, %d don't", moveOK, moveBad, ok, bad)
	keys := make([]string, 0, len(why))
	for k := range why {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t.Logf("  %s: %d", k, why[k])
	}
	for i, ty := range asm.Types {
		base, ok := storyBase(&d, ty)
		if !ok {
			continue
		}
		obj, err := vm.New(ty)
		if err != nil {
			t.Fatal(err)
		}
		if aw := base.Method("Awake"); aw != nil && len(aw.Sig.Params) == 0 {
			if _, err := vm.CallVirt(aw, clrvm.ObjectValue(obj)); err != nil {
				t.Fatalf("type %d: %v", i, err)
			}
		}
		for j, run := range ty.Methods {
			if run.Static() || len(run.Sig.Params) != 0 || run.Sig.Ret.Named() == nil || !run.Sig.Ret.Named().Is("System.Collections", "IEnumerator") {
				continue
			}
			it, err := vm.Call(run, clrvm.ObjectValue(obj))
			if err != nil {
				t.Fatalf("type %d method %d: %v", i, j, err)
			}
			mn := it.AsObject().Type().Method("MoveNext")
			before := vm.Steps()
			yields := 0
			for ; ; yields++ {
				v, err := vm.CallVirt(mn, it)
				if err != nil {
					t.Fatalf("type %d method %d after %d yields: %v", i, j, yields, err)
				}
				if b, _ := v.AsBool(); !b || yields > 10000 {
					break
				}
			}
			t.Logf("type %d method %d: %d yields, %d steps, %d stubbed calls", i, j, yields, vm.Steps()-before, stub.calls)
		}
	}
}

// storyBase is t's base type, if t is a story script: a class whose
// abstract base, a component, has an int field.
func storyBase(d *clr.Domain, t *clr.Type) (*clr.Type, bool) {
	if t.Abstract() {
		return nil, false
	}
	b, _, ok := d.Base(t)
	if !ok || !b.Abstract() || !d.Derives(b, "UnityEngine", "MonoBehaviour") {
		return nil, false
	}
	for _, f := range b.Fields {
		if !f.Static() && f.Sig.Elem == clr.ElemI4 {
			return b, true
		}
	}
	return nil, false
}

// inStory reports whether t is a story script or its base, or nested in
// one.
func inStory(d *clr.Domain, t *clr.Type) bool {
	for t.Outer != nil {
		t = t.Outer
	}
	if _, ok := storyBase(d, t); ok {
		return true
	}
	for _, x := range d.Assemblies()[0].Types {
		if b, ok := storyBase(d, x); ok && b == t {
			return true
		}
	}
	return false
}

// stubHost does every call of a method of a type the scripts don't
// define, of a component type that isn't a story script, or of a void
// method with parameters of a story script's base, giving back a zero
// value, or a handle for an object.
type stubHost struct {
	asm   *clr.Assembly
	dom   *clr.Domain
	calls int
}

func (h *stubHost) Method(r clrvm.Ref) (clrvm.Func, bool) {
	ns, name := "", r.Type
	if i := strings.LastIndexByte(r.Type, '.'); i >= 0 && !strings.Contains(r.Type[i:], "/") {
		ns, name = r.Type[:i], r.Type[i+1:]
	}
	if t, ok := h.asm.Lookup(ns, name); ok {
		_, story := storyBase(h.dom, t)
		helper := !story && t.Abstract() && strings.HasSuffix(r.Sig, ")void") && !strings.HasPrefix(r.Sig, "()")
		if (!h.dom.Derives(t, "UnityEngine", "MonoBehaviour") || inStory(h.dom, t)) && !helper {
			return nil, false
		}
	}
	return func(vm *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
		h.calls++
		if c.New {
			return clrvm.Handle(r.String()), nil
		}
		ret := r.Sig[strings.LastIndexByte(r.Sig, ')')+1:]
		switch ret {
		case "bool", "int", "uint", "char", "byte", "short":
			return clrvm.Int(0), nil
		case "float":
			return clrvm.Float(0), nil
		case "string":
			return clrvm.String(""), nil
		case "void":
			return clrvm.Null, nil
		}
		return clrvm.Handle(r.String()), nil
	}, true
}

func (h *stubHost) Static(r clrvm.Ref) (clrvm.Value, bool) {
	if r.Sig == "string" {
		return clrvm.String(""), true
	}
	return clrvm.Null, false
}
