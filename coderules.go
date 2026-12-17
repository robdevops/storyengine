package main

import (
	"fmt"
	"strings"

	"github.com/robdevops/storyengine/internal/arsc"
	"github.com/robdevops/storyengine/internal/dexvm"
	"github.com/robdevops/storyengine/story"
)

// A Twee game's app may run part of its story in its own code: a macro
// the story's text holds, <<name n>>, that changes its variables, or a
// line the app's list shows as a picture, chosen by them (appcode.go).
// codeRules gives a story read from a package each of these that it
// uses, run from the code itself by package dexvm.

// codeRules sets st's Macros and Picture from v's package's code, each
// that st uses, and is a line for each, made or not, for check -v.
func codeRules(v variant, st *story.Story) (made []string, detail []string) {
	app := v.app.get()
	if app == nil {
		return nil, nil
	}
	for _, cm := range app.macros {
		n := st.MacroUses(cm.name)
		if n == 0 {
			continue
		}
		label := "macro <<" + cm.name + ">>"
		if cm.err != nil {
			detail = append(detail, fmt.Sprintf("derived %s: not made, as its code can't be run (%v); its %d uses are left out", label, cm.err, n))
			continue
		}
		if st.Macros == nil {
			st.Macros = map[string]story.Macro{}
		}
		prog := cm.prog
		st.Macros[cm.name] = func(vars story.Vars, n int) error {
			_, err := prog.Run(host(vars), n)
			return err
		}
		made = append(made, label)
		detail = append(detail, fmt.Sprintf("derived %s: run from the code, where a line of the code's regular expression passes its whole number to a method; %d uses", label, n))
	}
	for _, cp := range app.pics {
		n := st.MarkerLines(cp.marker)
		if n == 0 {
			continue
		}
		table := v.app.resources()
		files := cp.files(table)
		switch {
		case cp.err != nil:
			detail = append(detail, fmt.Sprintf("derived picture rows: not made, as the code choosing the picture can't be run (%v); %d lines are shown as text", cp.err, n))
			continue
		case len(files) == 0:
			detail = append(detail, fmt.Sprintf("derived picture rows: not made, as no picture the code may choose is in the package's resources; %d lines are shown as text", n))
			continue
		}
		prog, open := cp.prog, v.app.open
		st.Picture = &story.Picture{
			Marker: cp.marker,
			Choose: func(vars story.Vars) (string, error) {
				r, err := prog.Run(host(vars))
				if err != nil {
					return "", err
				}
				id, ok := r.(int64)
				if !ok {
					return "", fmt.Errorf("the code chose no picture")
				}
				f, ok := table.File(uint32(id))
				if !ok {
					return "", fmt.Errorf("the code chose a picture the package hasn't")
				}
				return f, nil
			},
			Open: func(name string) ([]byte, error) { return open(name, maxPicture) },
		}
		made = append(made, "picture rows")
		detail = append(detail, fmt.Sprintf("derived picture rows: a line with the marker the code's list tests for, %q, shows the picture the code chooses by the story's variables, of %d; %d lines", cp.marker, len(files), n))
		break
	}
	return made, detail
}

// files is the pictures cp's code may choose, as table has them: each
// picture whose resource id its code holds; none if it can't be run.
func (cp codePicture) files(table *arsc.Table) []string {
	var out []string
	if cp.err != nil || table == nil {
		return nil
	}
	for _, id := range cp.prog.Consts() {
		if f, ok := table.File(uint32(id)); ok && table.Type(uint32(id)) == drawableType {
			out = append(out, f)
		}
	}
	return out
}

// host is vars as a run of the app's code sees them: each by its name
// with a "$", as text; a number it writes is kept as one.
func host(vars story.Vars) dexvm.Host {
	return dexvm.Host{
		Get: func(name string) (string, bool) {
			x, ok := vars[strings.TrimPrefix(name, "$")]
			if !ok || !strings.HasPrefix(name, "$") {
				return "", false
			}
			return story.Format(x), true
		},
		Set: func(name, value string) {
			if k, ok := strings.CutPrefix(name, "$"); ok && k != "" {
				vars[k] = story.Value(value)
			}
		},
	}
}
