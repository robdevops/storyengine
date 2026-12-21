package inkchat

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/ink"
)

// All fixtures are invented, in the shapes inklecate writes.

// fxGlobals is a test story's declarations: name and initial value, in
// order.
type fxGlobals [][2]string

// fxStory builds a compiled ink story whose root runs body (tokens,
// comma-separated, each ending with a comma) and then stops, with a knot
// "later" for conditional diverts and the given globals.
func fxStory(decl fxGlobals, body ...string) string {
	var d strings.Builder
	for _, g := range decl {
		fmt.Fprintf(&d, `%s,{"VAR=":%q},`, g[1], g[0])
	}
	return `{"inkVersion":21,"root":[[` + strings.Join(body, "") + `"done",null],"done",` +
		`{"later":["^Alice = Later.","\n","end",null],` +
		`"global decl":["ev",` + d.String() + `"/ev","end",null]}]}`
}

// Statement shapes, as inklecate compiles them.
func fxCmp(v, op string, c int) string {
	return fmt.Sprintf(`"ev",{"VAR?":%q},%d,%q,"/ev",{"->":"later","c":true},`, v, c, op)
}
func fxPrint(v string) string {
	return fmt.Sprintf(`"^Alice = You have ","ev",{"VAR?":%q},"out","/ev","\n",`, v)
}
func fxSub(v string, c int) string {
	return fmt.Sprintf(`"ev",{"VAR?":%q},%d,"-","/ev",{"VAR=":%q,"re":true},`, v, c, v)
}
func fxSet(v string, c int) string {
	return fmt.Sprintf(`"ev",%d,"/ev",{"VAR=":%q,"re":true},`, c, v)
}

func fxUses(t *testing.T, src string) map[string]ink.VarUse {
	t.Helper()
	p, err := ink.Load([]byte(src))
	if err != nil {
		t.Fatalf("load: %v\n%s", err, src)
	}
	return p.Uses()
}

var fxDayGlobals = fxGlobals{{"day", "0"}, {"fee", "50"}, {"coins", "0"}}

func TestDayVar(t *testing.T) {
	body := []string{fxCmp("day", "<", 10), fxPrint("fee"), fxSet("coins", 3), fxPrint("coins")}
	u := fxUses(t, fxStory(fxDayGlobals, body...))
	if name, why := DayVar(u, true); name != "day" || why != "" {
		t.Errorf("DayVar = %q, %q; want day", name, why)
	}
	// Read-only fee, declared 50 and only printed, is never a candidate,
	// and without a clock there is no day counter at all.
	if name, why := DayVar(u, false); name != "" || why == "" {
		t.Errorf("no clock: DayVar = %q, %q", name, why)
	}
	// Assigned once: not a counter the host owns.
	u = fxUses(t, fxStory(fxDayGlobals, append(body, fxSet("day", 2))...))
	if name, why := DayVar(u, true); name != "" || !strings.Contains(why, "no integer global") {
		t.Errorf("assigned: DayVar = %q, %q", name, why)
	}
	// Read, never assigned, declared 0, but only printed: not ordered.
	u = fxUses(t, fxStory(fxDayGlobals, fxPrint("day"), fxPrint("fee")))
	if name, _ := DayVar(u, true); name != "" {
		t.Errorf("unordered: DayVar = %q", name)
	}
	// Arithmetic counts as ordered use.
	u = fxUses(t, fxStory(fxDayGlobals, `"ev",{"VAR?":"day"},1,"+","out","/ev","\n",`))
	if name, _ := DayVar(u, true); name != "day" {
		t.Errorf("arithmetic: DayVar = %q", name)
	}
	// Two that fit: none, and the reason counts them without names.
	two := fxGlobals{{"dawn", "0"}, {"week", "0"}}
	u = fxUses(t, fxStory(two, fxCmp("dawn", "<", 10), fxCmp("week", ">=", 2)))
	name, why := DayVar(u, true)
	if name != "" || !strings.Contains(why, "2 globals") || strings.Contains(why, "dawn") || strings.Contains(why, "week") {
		t.Errorf("two: DayVar = %q, %q", name, why)
	}
	// A boolean is not a counter.
	u = fxUses(t, fxStory(fxGlobals{{"day", "false"}}, fxCmp("day", "<", 1)))
	if name, _ := DayVar(u, true); name != "" {
		t.Errorf("boolean: DayVar = %q", name)
	}
}

func TestFloorSet(t *testing.T) {
	decl := fxGlobals{{"coins", "100"}, {"mood", "0"}, {"score", "10"}, {"debt", "-5"}, {"tips", "0"}}
	body := []string{
		fxSub("coins", 30), fxPrint("coins"), fxCmp("coins", ">", 0), fxCmp("coins", ">=", 20),
		fxSub("mood", 1), fxPrint("mood"), fxCmp("mood", ">", -5),
		fxSub("score", 2), fxCmp("score", ">", 0),
		fxSub("debt", 2), fxPrint("debt"), fxCmp("debt", ">", 0),
		fxSub("tips", 2), fxPrint("tips"),
	}
	got := FloorSet(fxUses(t, fxStory(decl, body...)))
	if want := []string{"coins"}; !reflect.DeepEqual(got, want) {
		t.Errorf("FloorSet = %v, want %v (mood: compared below 0; score: not printed; debt: declared below 0; tips: never compared)", got, want)
	}
	// Without the subtraction there is nothing to floor.
	got = FloorSet(fxUses(t, fxStory(decl, fxPrint("coins"), fxCmp("coins", ">", 0), fxSet("coins", 5))))
	if len(got) != 0 {
		t.Errorf("no subtraction: FloorSet = %v", got)
	}
}

func TestPlaceCandidates(t *testing.T) {
	decl := fxGlobals{{"spot", "0"}, {"door", "0"}, {"seen", "0"}, {"mixed", "0"}}
	var body []string
	for i := 1; i <= 10; i++ {
		body = append(body, fxSet("spot", i*3), fxSet("seen", i), fxSet("mixed", i))
	}
	body = append(body, fxSet("spot", 3), fxSet("door", 1), fxSet("door", 2), fxCmp("seen", ">", 4),
		`"ev",{"VAR?":"fee"},"/ev",{"VAR=":"mixed","re":true},`)
	got := PlaceCandidates(fxUses(t, fxStory(append(decl, [2]string{"fee", "1"}), body...)))
	want := map[string][]int{"spot": {3, 6, 9, 12, 15, 18, 21, 24, 27, 30}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PlaceCandidates = %v, want %v (door: 2 values; seen: read; mixed: a non-literal)", got, want)
	}
	// Nine distinct values are below the floor.
	body = nil
	for i := 1; i <= 9; i++ {
		body = append(body, fxSet("spot", i), fxSet("spot", i))
	}
	if got := PlaceCandidates(fxUses(t, fxStory(decl, body...))); len(got) != 0 {
		t.Errorf("nine values: %v", got)
	}
}

// fxChoiceShow is a choice whose label shows v (string building).
func fxChoiceShow(v string) string {
	return fmt.Sprintf(`"ev","str","^You have ","ev",{"VAR?":%q},"out","/ev","/str","/ev",{"*":"later","flg":20},`, v)
}

// fxChoiceSum is a choice whose label shows v + 1.
func fxChoiceSum(v string) string {
	return fmt.Sprintf(`"ev","str","^Day ","ev",{"VAR?":%q},1,"+","out","/ev","/str","/ev",{"*":"later","flg":20},`, v)
}

// Reads inside a choice's label count like any other.
func TestDetectReadsInChoiceLabels(t *testing.T) {
	decl := fxGlobals{{"spot", "0"}, {"day", "0"}, {"coins", "100"}}
	var body []string
	for i := 1; i <= 10; i++ {
		body = append(body, fxSet("spot", i))
	}
	body = append(body, fxChoiceShow("spot"), fxChoiceSum("day"),
		fxSub("coins", 30), fxCmp("coins", ">", 0), fxChoiceShow("coins"))
	u := fxUses(t, fxStory(decl, body...))
	if got := PlaceCandidates(u); len(got) != 0 {
		t.Errorf("PlaceCandidates = %v, want none (spot is shown in a label)", got)
	}
	if name, _ := DayVar(u, true); name != "day" {
		t.Errorf("DayVar = %q, want day (read only in a label)", name)
	}
	if got := FloorSet(u); !reflect.DeepEqual(got, []string{"coins"}) {
		t.Errorf("FloorSet = %v, want [coins] (printed only in a label)", got)
	}
}

// A global passed by reference can be assigned by the callee: it is no
// day counter, no place and not in the floor set.
func TestDetectByRef(t *testing.T) {
	ref := func(v string) string {
		return fmt.Sprintf(`"ev",{"^var":%q,"ci":-1},"/ev",{"f()":"later"},"pop",`, v)
	}
	decl := fxGlobals{{"day", "0"}, {"coins", "100"}, {"spot", "0"}}
	body := []string{fxCmp("day", "<", 3), ref("day"),
		fxSub("coins", 30), fxPrint("coins"), fxCmp("coins", ">", 0), ref("coins")}
	for i := 1; i <= 10; i++ {
		body = append(body, fxSet("spot", i))
	}
	body = append(body, ref("spot"))
	u := fxUses(t, fxStory(decl, body...))
	if name, _ := DayVar(u, true); name != "" {
		t.Errorf("DayVar = %q, want none", name)
	}
	if got := FloorSet(u); len(got) != 0 {
		t.Errorf("FloorSet = %v, want none", got)
	}
	if got := PlaceCandidates(u); len(got) != 0 {
		t.Errorf("PlaceCandidates = %v, want none", got)
	}
}
