package main

import (
	"path"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/dexvm"
	"github.com/robdevops/storyengine/internal/objc"
)

// An iPhone app written in Objective-C runs its macros and chooses its
// picture rows in methods of its classes, as an Android app does in
// those of its dex files: the shapes here are the same rules' as
// appcode.go's, and package objc runs the methods. It finds the same
// rules in one written in Swift, by shapes of its own, and runs their
// functions (swiftRule).

// ruleCode is a method of an app's code, an Android app's (dexvm) or an
// iPhone app's (objcRule), run with a story's variables.
type ruleCode interface {
	Run(host dexvm.Host, args ...any) (any, error)
}

// objcRule is an iPhone app's method, as a ruleCode.
type objcRule struct{ m *objc.Method }

func (r objcRule) Run(h dexvm.Host, args ...any) (any, error) {
	var ns []int64
	for _, a := range args {
		n, ok := a.(int)
		if !ok {
			return nil, objc.ErrRun
		}
		ns = append(ns, int64(n))
	}
	return r.m.Run(objc.Host{Get: h.Get, Set: h.Set}, ns...)
}

// swiftRule is a function of an iPhone app's written in Swift, as a
// ruleCode: one that takes a macro's whole number, or gives a picture's
// name.
type swiftRule struct {
	f     *objc.Func
	macro bool
}

func (r swiftRule) Run(h dexvm.Host, args ...any) (any, error) {
	host := objc.Host{Get: h.Get, Set: h.Set}
	if !r.macro {
		return r.f.Text(host)
	}
	if len(args) == 1 {
		if n, ok := args[0].(int); ok {
			return nil, r.f.Whole(host, int64(n))
		}
	}
	return nil, objc.ErrRun
}

// readSwift adds to c the macros and picture rows of b, an iPhone app's
// executable, that its functions written in Swift are for, but none it
// has. One whose code can't be run has the error of trying it, with no
// variable set and with each set to 1.
func (c *appCode) readSwift(b []byte) {
	app, err := objc.ReadSwift(b)
	if err != nil {
		return
	}
	try := func(r swiftRule, args ...any) error {
		for _, set := range []bool{false, true} {
			get := func(string) (string, bool) { return "1", set }
			if _, err := r.Run(dexvm.Host{Get: get}, args...); err != nil {
				return err
			}
		}
		return nil
	}
	macros, pics := app.Rules()
	for _, m := range macros {
		name := strings.ToLower(m.Name)
		if !slices.ContainsFunc(c.macros, func(q codeMacro) bool { return q.name == name }) {
			r := swiftRule{m.Run, true}
			c.macros = append(c.macros, codeMacro{name, r, try(r, 1)})
		}
	}
	for _, p := range pics {
		if !slices.ContainsFunc(c.pics, func(q codePicture) bool { return q.marker == p.Marker }) {
			r := swiftRule{p.Choose, false}
			c.pics = append(c.pics, codePicture{marker: p.Marker, prog: r, err: try(r), names: p.Choose.Strings()})
		}
	}
}

// objcRuleOf is m as a ruleCode; the error says why none can be made.
func objcRuleOf(m *objc.Method) (ruleCode, error) {
	if err := m.Check(); err != nil {
		return nil, err
	}
	return objcRule{m}, nil
}

// readObjC adds to c the macros, picture rows and header of b, an iPhone app's
// executable; nothing if it has no Objective-C class that can be read.
func (c *appCode) readObjC(b []byte) {
	f, err := objc.Read(b)
	if err != nil {
		if c.status.rule == nil {
			c.status.why = "it has no Objective-C code that can be read"
		}
		return
	}
	byName := map[string][]*objc.Method{}
	for _, m := range f.Methods {
		byName[m.Name] = append(byName[m.Name], m)
	}
	if c.status.rule == nil {
		c.status = objcStatus(f)
	}
	c.macros = append(c.macros, objcMacros(f, byName)...)
	for _, m := range f.Methods {
		for _, p := range objcPictures(m, byName) {
			if !slices.ContainsFunc(c.pics, func(q codePicture) bool { return q.marker == p.marker }) {
				c.pics = append(c.pics, p)
			}
		}
	}
	c.styled = objcStyleFaces(f, byName)
}

// objcMacros is the macros the app's classes run: a class with a
// macro's regular expression in its code (macroRE), and a method called
// as the macro is, that takes one whole number and returns nothing,
// which a method of the class that reads a whole number of a text sends.
// A name with two such methods is none.
func objcMacros(f *objc.File, byName map[string][]*objc.Method) []codeMacro {
	var out []codeMacro
	done := map[string]bool{}
	sends := map[string]map[string]bool{} // by class, the messages its methods that read a whole number send
	var found [][2]string                 // class, macro
	for _, m := range f.Methods {
		strs, sels := m.Refs()
		for _, s := range strs {
			if mm := macroRE.FindStringSubmatch(s); mm != nil {
				found = append(found, [2]string{m.Class, mm[1]})
			}
		}
		if slices.Contains(sels, "integerValue") || slices.Contains(sels, "intValue") {
			if sends[m.Class] == nil {
				sends[m.Class] = map[string]bool{}
			}
			for _, s := range sels {
				sends[m.Class][s] = true
			}
		}
	}
	for _, x := range found {
		class, name := x[0], x[1]
		if done[name] || !sends[class][name+":"] {
			continue
		}
		done[name] = true
		var run []*objc.Method
		for _, m := range byName[name+":"] {
			if s := m.Shape(); m.Class == class && (s == "vq" || s == "vi") {
				run = append(run, m)
			}
		}
		if len(run) != 1 {
			continue
		}
		cm := codeMacro{name: strings.ToLower(name)}
		cm.prog, cm.err = objcRuleOf(run[0])
		out = append(out, cm)
	}
	return out
}

// objcTests are the messages that compare a line with a marker.
var objcTests = []string{"isEqual:", "isEqualToString:", "containsString:"}

// objcPictures is the picture rows m makes: after it compares a line
// with a marker, and with no text put up between, an image put up that
// is the one named by what a method of the app's returns.
func objcPictures(m *objc.Method, byName map[string][]*objc.Method) []codePicture {
	var out []codePicture
	sends := m.Sends()
	marker := ""
	for _, s := range sends {
		switch {
		case slices.Contains(objcTests, s.Sel) && s.Str[0] != "":
			marker = s.Str[0]
		case strings.HasPrefix(s.Sel, "setTitle:"), s.Sel == "setText:", s.Sel == "setAttributedText:":
			marker = ""
		case s.Sel == "setImage:" && s.Arg >= 0 && marker != "":
			img := sends[s.Arg]
			if img.Sel != "imageNamed:" || img.Arg < 0 {
				continue
			}
			var choose []*objc.Method
			for _, c := range byName[sends[img.Arg].Sel] {
				if c.Shape() == "@" {
					choose = append(choose, c)
				}
			}
			if len(choose) != 1 {
				continue
			}
			cp := codePicture{marker: marker}
			cp.names, _ = choose[0].Refs()
			cp.prog, cp.err = objcRuleOf(choose[0])
			out = append(out, cp)
			marker = ""
		}
	}
	return out
}

// ipaPictures is where ipaView puts the pictures at the top of an iPhone
// app's folder.
const ipaPictures = "pictures/"

// isIPAPicture is whether the file called name is a picture ipaView
// keeps.
func isIPAPicture(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".png", ".jpg", ".jpeg":
		return true
	}
	return false
}

// pictureNamed is the file of the picture an iPhone app's code calls
// name, the one with most pixels of those for each kind of screen, else
// the one its asset catalog has (catalogPicture); "" if it has none.
func (p *pkgApp) pictureNamed(name string) string {
	if p == nil || p.files == nil || name == "" {
		return ""
	}
	p.pOnce.Do(func() {
		p.pics = map[string]bool{}
		files := p.files()
		defer files.Close()
		for _, z := range files.zips {
			for _, f := range z.File {
				if strings.HasPrefix(f.Name, ipaPictures) {
					p.pics[f.Name] = true
				}
			}
		}
	})
	exts := []string{".png", ".jpg", ".jpeg"}
	if isIPAPicture(name) {
		e := path.Ext(name)
		name, exts = strings.TrimSuffix(name, e), []string{e}
	}
	for _, of := range []string{"@3x", "@2x", ""} {
		for _, e := range exts {
			if f := ipaPictures + name + of + e; p.pics[f] {
				return f
			}
		}
	}
	if len(exts) == 1 { // a file's name is none of a catalog's
		return ""
	}
	return p.catalogPicture(name)
}

// ruleFile is the file of the app the picture x is, as a rule's code
// gives it: its resource id, or in an iPhone app its name; "" if none.
func (p *pkgApp) ruleFile(x any) string {
	switch x := x.(type) {
	case int64:
		if t := p.resources(); t != nil {
			f, _ := t.File(uint32(x))
			return f
		}
	case string:
		return p.pictureNamed(x)
	}
	return ""
}

// files lists p's files of the pictures cp's code chooses from: each
// whose resource id, or name, it holds; none if the code can't run.
func (cp codePicture) files(p *pkgApp) []string {
	var out []string
	if cp.err != nil {
		return nil
	}
	for _, s := range cp.names {
		if f := p.pictureNamed(s); f != "" && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	if prog, ok := cp.prog.(*dexvm.Program); ok {
		if t := p.resources(); t != nil {
			for _, id := range prog.Consts() {
				if f, ok := t.File(uint32(id)); ok && t.Type(uint32(id)) == drawableType {
					out = append(out, f)
				}
			}
		}
	}
	return out
}
