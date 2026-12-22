// Package i2test writes small I2 Localization sources for tests: the
// .NET assemblies with a cut-down I2 of the same class shapes, the saved
// bodies of its language sources, and builds that hold them, as package
// i2 reads them.
package i2test

import (
	"fmt"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// The assemblies' names: the runtime's, the engine's, and I2's own as
// its package names it.
const (
	Corlib = "mscorlib"
	Core   = "UnityEngine.CoreModule"
	I2     = "I2Localization"
)

// Unity is the engine version the builds say they were made with.
const Unity = "2022.3.6f1"

const (
	public    = clr.FieldPublic
	private   = 0x1
	enumValue = 0x606
	ser       = clr.TypeSerializable
)

func ext(asm, ns, name string) *clrtest.Ext { return &clrtest.Ext{Asm: asm, Namespace: ns, Name: name} }

var (
	sysObject = ext(Corlib, "System", "Object")
	sysEnum   = ext(Corlib, "System", "Enum")
	sysList   = ext(Corlib, "System.Collections.Generic", "List`1")
	sysDict   = ext(Corlib, "System.Collections.Generic", "Dictionary`2")
	serialize = ext(Core, "UnityEngine", "SerializeField")
	ueObject  = ext(Core, "UnityEngine", "Object")
)

func cls(ns, name string, flags uint32, b clrtest.Ref, fs ...*clrtest.Field) *clrtest.Type {
	return &clrtest.Type{Namespace: ns, Name: name, Flags: flags, Base: clrtest.Ptr(clrtest.Class(b)), Fields: fs}
}

func field(name string, t clrtest.T) *clrtest.Field {
	return &clrtest.Field{Name: name, Flags: public, Type: t}
}

func enum(ns, name string) *clrtest.Type {
	return cls(ns, name, clr.TypeSealed, sysEnum, &clrtest.Field{Name: "value__", Flags: enumValue, Type: clrtest.I4})
}

// Assemblies are the assemblies, by name, with I2's classes in the one
// named asm: I2 if empty.
func Assemblies(asm string) map[string][]byte {
	if asm == "" {
		asm = I2
	}
	return map[string][]byte{Corlib: corlib(), Core: core(), asm: i2(asm)}
}

// Domain is the assemblies, read, with I2's classes in asm.
func Domain(asm string) (*clr.Domain, error) {
	if asm == "" {
		asm = I2
	}
	var d clr.Domain
	as := Assemblies(asm)
	for _, name := range []string{Corlib, Core, asm} {
		a, err := clr.Read(as[name])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if err := d.Add(a); err != nil {
			return nil, err
		}
	}
	return &d, nil
}

func corlib() []byte {
	obj := &clrtest.Type{Namespace: "System", Name: "Object"}
	value := cls("System", "ValueType", clr.TypeAbstract|ser, obj)
	enum := cls("System", "Enum", clr.TypeAbstract|ser, value)
	attr := cls("System", "Attribute", clr.TypeAbstract, obj)
	list := cls("System.Collections.Generic", "List`1", ser, obj)
	list.Generics = []string{"T"}
	dict := cls("System.Collections.Generic", "Dictionary`2", ser, obj)
	dict.Generics = []string{"TKey", "TValue"}
	a := clrtest.Asm{Name: Corlib, Types: []*clrtest.Type{obj, value, enum, attr, list, dict}}
	return a.Bytes()
}

func core() []byte {
	obj := cls("UnityEngine", "Object", 0, sysObject)
	so := cls("UnityEngine", "ScriptableObject", 0, obj)
	comp := cls("UnityEngine", "Component", 0, obj)
	behav := cls("UnityEngine", "Behaviour", 0, comp)
	mb := cls("UnityEngine", "MonoBehaviour", 0, behav)
	attr := cls("UnityEngine", "SerializeField", clr.TypeSealed, ext(Corlib, "System", "Attribute"))
	a := clrtest.Asm{Name: Core, Types: []*clrtest.Type{obj, so, comp, behav, mb, attr}}
	return a.Bytes()
}

// i2 is I2's classes, cut down to the fields that matter: those read,
// an interface field and a Dictionary, which are never saved, a
// NotSerialized description, which isn't either, and a private saved
// field.
func i2(asm string) []byte {
	const ns = "I2.Loc"
	list := func(t clrtest.T) clrtest.T { return clrtest.Generic(sysList, t) }
	termType := enum(ns, "eTermType")
	google := enum(ns, "eGoogleUpdateFrequency")
	iface := &clrtest.Type{Namespace: ns, Name: "ILanguageSource", Flags: clr.TypeInterface | clr.TypeAbstract}
	term := cls(ns, "TermData", ser, sysObject,
		field("Term", clrtest.String),
		field("TermType", clrtest.ValueType(termType)),
		&clrtest.Field{Name: "Description", Flags: public | clr.FieldNotSerialized, Type: clrtest.String},
		field("Languages", clrtest.Array(clrtest.String)),
		field("Flags", clrtest.Array(clrtest.U1)),
		&clrtest.Field{Name: "Languages_Touch", Flags: private, Type: clrtest.Array(clrtest.String), Attrs: []clrtest.Ref{serialize}})
	lang := cls(ns, "LanguageData", ser, sysObject,
		field("Name", clrtest.String), field("Code", clrtest.String), field("Flags", clrtest.U1),
		&clrtest.Field{Name: "Compressed", Flags: public | clr.FieldNotSerialized, Type: clrtest.Bool})
	data := cls(ns, "LanguageSourceData", ser, sysObject)
	missing := enum("", "MissingTranslationAction")
	missing.Outer = data
	data.Fields = []*clrtest.Field{
		field("owner", clrtest.Class(iface)),
		field("UserAgreesToHaveItOnTheScene", clrtest.Bool),
		field("mTerms", list(clrtest.Class(term))),
		field("CaseInsensitiveTerms", clrtest.Bool),
		field("mDictionary", clrtest.Generic(sysDict, clrtest.String, clrtest.Class(term))),
		field("OnMissingTranslation", clrtest.ValueType(missing)),
		field("mTerm_AppName", clrtest.String),
		field("mLanguages", list(clrtest.Class(lang))),
		field("IgnoreDeviceLanguage", clrtest.Bool),
		field("GoogleUpdateFrequency", clrtest.ValueType(google)),
		field("Assets", list(clrtest.Class(ueObject))),
	}
	asset := cls(ns, "LanguageSourceAsset", 0, ext(Core, "UnityEngine", "ScriptableObject"),
		field("mSource", clrtest.Class(data)))
	// The component keeps the old fields, from before mSource, at the top.
	comp := cls(ns, "LanguageSource", 0, ext(Core, "UnityEngine", "MonoBehaviour"),
		field("mSource", clrtest.Class(data)),
		field("version", clrtest.I4),
		field("NeverDestroy", clrtest.Bool),
		field("mTerms", list(clrtest.Class(term))),
		field("CaseInsensitiveTerms", clrtest.Bool),
		field("OnMissingTranslation", clrtest.ValueType(missing)),
		field("mLanguages", list(clrtest.Class(lang))),
		field("GoogleUpdateFrequency", clrtest.ValueType(google)))
	a := clrtest.Asm{Name: asm, Types: []*clrtest.Type{termType, google, iface, term, lang, data, missing, asset, comp}}
	return a.Bytes()
}

// Lang is a language of a source.
type Lang struct {
	Name, Code string
	Flags      uint8 // 1 disabled, 4 not loaded
}

// Term is a term: its key, type (0 Text, 1 Font) and a text per
// language.
type Term struct {
	Key   string
	Type  int32
	Texts []string
}

// Options are a source's settings.
type Options struct {
	CaseInsensitive bool
	Missing         int32 // OnMissingTranslation
	Google          int32 // GoogleUpdateFrequency; Never (1) if 0
}

// data writes a LanguageSourceData.
func data(w *unitytest.W, langs []Lang, terms []Term, opt Options) {
	w.U8(0).Align() // UserAgreesToHaveItOnTheScene
	termList(w, terms)
	w.U8(b2u(opt.CaseInsensitive)).Align()
	w.I32(opt.Missing)
	w.Str("") // mTerm_AppName
	langList(w, langs)
	w.U8(0).Align() // IgnoreDeviceLanguage
	w.I32(google(opt))
	w.I32(0) // Assets
}

func google(opt Options) int32 {
	if opt.Google == 0 {
		return 1
	}
	return opt.Google
}

func termList(w *unitytest.W, terms []Term) {
	w.I32(int32(len(terms)))
	for _, t := range terms {
		w.Str(t.Key).I32(t.Type)
		strs(w, t.Texts)
		w.Bytes(make([]byte, len(t.Texts))) // Flags
		w.I32(0)                            // Languages_Touch
	}
}

func langList(w *unitytest.W, langs []Lang) {
	w.I32(int32(len(langs)))
	for _, l := range langs {
		w.Str(l.Name).Str(l.Code).U8(l.Flags).Align()
	}
}

func strs(w *unitytest.W, ss []string) {
	w.I32(int32(len(ss)))
	for _, s := range ss {
		w.Str(s)
	}
}

// Asset is the body of a LanguageSourceAsset.
func Asset(langs []Lang, terms []Term, opt Options) []byte {
	var w unitytest.W
	data(&w, langs, terms, opt)
	return w.Out()
}

// Component is the body of a scene's LanguageSource, its data in mSource.
func Component(langs []Lang, terms []Term, opt Options) []byte {
	var w unitytest.W
	data(&w, langs, terms, opt)
	w.I32(1).U8(0).Align() // version, NeverDestroy
	termList(&w, nil)
	w.U8(0).Align().I32(0)
	langList(&w, nil)
	w.I32(1)
	return w.Out()
}

// OldComponent is the body of an old LanguageSource, with an empty
// mSource and its data in its own top-level fields.
func OldComponent(langs []Lang, terms []Term, opt Options) []byte {
	var w unitytest.W
	data(&w, nil, nil, Options{})
	w.I32(0).U8(0).Align() // version, NeverDestroy
	termList(&w, terms)
	w.U8(b2u(opt.CaseInsensitive)).Align().I32(opt.Missing)
	langList(&w, langs)
	w.I32(google(opt))
	return w.Out()
}

func b2u(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

// Source is a source to put in a build.
type Source struct {
	Name string // its m_Name
	// Component puts it in the scene level0 as a LanguageSource, else it
	// is a LanguageSourceAsset in resources.assets.
	Component bool
	// Resource, for an asset, is its path in the build's
	// ResourceManager, if it has one.
	Resource string
	Body     []byte
}

// Build is a build's data folder holding the sources, with I2's classes
// in assembly Asm (I2 if empty): one scene, level0, and the assets in
// resources.assets. The path ids of each file's sources follow their
// order, from 10 on, after their files' scripts.
type Build struct {
	Asm     string
	Sources []Source
	// NoResources leaves the ResourceManager out of globalgamemanagers.
	NoResources bool
}

// The path ids of each file's scripts.
const (
	scriptAsset     = 2
	scriptComponent = 3
	firstSource     = 10
)

// FS is the build's data folder.
func (b Build) FS() unitytest.FS {
	asm := b.Asm
	if asm == "" {
		asm = I2
	}
	asm += ".dll"
	gm := unitytest.File{Unity: Unity, Externals: []string{"resources.assets"}}
	gm.Add(1, 141, unitytest.BuildSettings("Assets/Garden.unity"))
	assets := unitytest.File{Unity: Unity}
	level := unitytest.File{Unity: Unity}
	for _, f := range []*unitytest.File{&assets, &level} {
		f.Add(scriptAsset, 115, unitytest.MonoScript("LanguageSourceAsset", "LanguageSourceAsset", "I2.Loc", asm))
		f.Add(scriptComponent, 115, unitytest.MonoScript("LanguageSource", "LanguageSource", "I2.Loc", asm))
	}
	var rm unitytest.W
	var resources int32
	ids := map[*unitytest.File]int64{&assets: firstSource, &level: firstSource}
	for _, s := range b.Sources {
		f, script, obj := &assets, scriptAsset, unitytest.Ref{}
		if s.Component {
			f, script = &level, scriptComponent
			obj = unitytest.Ref{Path: ids[f] + 1}
		}
		id := ids[f]
		f.Add(id, 114, unitytest.MonoBehaviour(obj, unitytest.Ref{Path: int64(script)}, s.Name, s.Body))
		if s.Component {
			f.Add(id+1, 1, unitytest.GameObject(s.Name, unitytest.Ref{Path: id}))
		}
		ids[f] += 2
		if !s.Component && s.Resource != "" {
			rm.Str(s.Resource).PPtr(unitytest.Ref{File: 1, Path: id})
			resources++
		}
	}
	if !b.NoResources {
		var w unitytest.W
		w.I32(resources).Raw(rm.Out()).I32(0) // m_Container; no dependent assets
		gm.Add(2, 147, w.Out())
	}
	return unitytest.FS{"globalgamemanagers": gm.Bytes(), "resources.assets": assets.Bytes(), "level0": level.Bytes()}
}
