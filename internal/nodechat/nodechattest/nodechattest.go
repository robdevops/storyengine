// Package nodechattest writes small builds of a chat story kept as node
// components for tests: the .NET assembly with the graph kit's classes,
// of the field names package nodechat reads, and the serialized files of
// a build that holds the scenes.
package nodechattest

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/crunch"
	sct "github.com/robdevops/storyengine/internal/scenecanvas/scenecanvastest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// Game is the assembly the kit's classes are in.
const Game = "Assembly-CSharp"

// The build's files: the first scene, "level0", holds the
// ChapterManager, and those after it an episode each.
const (
	managers = "globalgamemanagers"
	scripts  = "globalgamemanagers.assets"
	shared   = "sharedassets0.assets"
)

// A field's kind.
const (
	kStr = iota
	kBool
	kInt
	kFloat
	kChar   // a rune
	kRef    // a reference to any object
	kRefs   // a List of them
	kStruct // a value of class to
	kList   // a List of values of class to
)

type field struct {
	name string
	kind int
	to   string
}

type class struct {
	name   string
	base   string // "" for a MonoBehaviour, "-" for a plain saved class
	fields []field
}

func fields(kind int, names ...string) []field {
	out := make([]field, len(names))
	for i, n := range names {
		out[i] = field{name: n, kind: kind}
	}
	return out
}

func of(kind int, to string, names ...string) []field {
	out := fields(kind, names...)
	for i := range out {
		out[i].to = to
	}
	return out
}

// classes are the kit's, a class before those that hold or extend it.
var classes = []class{
	{"Range", "-", fields(kFloat, "min", "max")},
	{"Timing", "-", slices.Concat(of(kStruct, "Range", "useableTime"), fields(kFloat, "timePerLetter"))},
	{"Speed", "-", of(kStruct, "Timing", "typingTiming", "textReactionTiming")},
	{"GlobalSettingsScript", "", slices.Concat(of(kList, "Speed", "textSpeeds"), fields(kInt, "useableSpeed"),
		of(kStruct, "Range", "regularActionTime", "regularReactionTime", "regularTextReactAddition"), fields(kFloat, "selfWrittenReactionModi"))},
	{"TPHC_UsernameContainer", "", fields(kStr, "placeHolderTrigger")},
	{"CharacterSheet", "", slices.Concat(fields(kStr, "yedName", "gameName"), fields(kFloat, "writingSpeedModi"), fields(kRef, "defaultIcon"))},
	{"CharacterRelatedPackageContainer", "", slices.Concat(fields(kStr, "yedName", "title"), fields(kInt, "mediaType"), fields(kRef, "relatedCharacter", "mediaTarget"))},
	{"Pack", "-", slices.Concat(fields(kStr, "langCode", "fullMediaUrl"), fields(kInt, "fullMediaMbSize"), fields(kStr, "episodeMediaUrl"), fields(kInt, "episodeMediaMbSize"))},
	{"PackLanguage", "-", slices.Concat(fields(kStr, "langCode"), of(kStruct, "Pack", "target"))},
	{"PackLanguages", "-", slices.Concat(of(kList, "PackLanguage", "langTargets"), of(kStruct, "Pack", "defaultTarget"))},
	{"CharacterRelatedPackageManager", "", slices.Concat(fields(kRefs, "dataList"), of(kStruct, "PackLanguages", "languageTargets"))},
	{"GameLibrary", "", fields(kRefs, "mediaLibs")},
	{"Addition", "-", fields(kStr, "a", "b")},
	{"MultiLanguageLinkTargetItem", "", slices.Concat(fields(kStr, "linkTarget"), of(kList, "Addition", "triggerAdditions"))},
	{"LanguageLinks", "-", slices.Concat(fields(kStr, "langRef"), fields(kRefs, "langLinksToContact"))},
	{"MultiLanguageLinkManager", "", slices.Concat(of(kList, "LanguageLinks", "targetLangLinks"), of(kStruct, "LanguageLinks", "defaultLangLinks"))},
	{"CharacterMottoContainer", "", fields(kStr, "headline", "motto")},
	{"CharacterLinkContainer", "", fields(kStr, "headline", "link")},
	{"Subtitle", "-", slices.Concat(fields(kStr, "nameRef", "subtitleRef"), fields(kFloat, "startTime", "endTime"))},
	{"SubtitleHolder", "", of(kList, "Subtitle", "eventList")},
	{"Video", "-", slices.Concat(fields(kStr, "videoUrl"), fields(kRef, "thumbnail", "subtitle", "audioClip"), fields(kBool, "forcedStreamingAssets"))},
	{"VideoLanguage", "-", slices.Concat(fields(kStr, "langCode"), of(kStruct, "Video", "target"))},
	{"VideoLanguages", "-", slices.Concat(of(kList, "VideoLanguage", "targets"), of(kStruct, "Video", "defaultTarget"))},
	{"VideoHolder", "", of(kStruct, "VideoLanguages", "languageTargets")},
	{"Argument", "-", slices.Concat(fields(kRef, "m_ObjectArgument"), fields(kInt, "m_IntArgument"), fields(kStr, "m_StringArgument"), fields(kBool, "m_BoolArgument"))},
	{"Called", "-", slices.Concat(fields(kRef, "m_Target"), fields(kStr, "m_MethodName"), fields(kInt, "m_Mode", "m_CallState"), of(kStruct, "Argument", "m_Arguments"))},
	{"Calls", "-", of(kList, "Called", "m_Calls")},
	{"Happening", "-", of(kStruct, "Calls", "m_PersistentCalls")},
	{"NamedName", "-", fields(kStr, "flagReference", "locReference")},
	{"NamedEvent", "-", slices.Concat(fields(kStr, "reference"), of(kStruct, "Happening", "onEvent"))},
	{"NamedContact", "-", slices.Concat(fields(kStr, "reference"), fields(kRef, "contactOnStart"), of(kStruct, "Happening", "onStart", "onEnd", "useableEventOne"))},
	{"GameHolder", "", slices.Concat(fields(kStr, "sceneRefName"), of(kList, "NamedName", "localizeReturns"),
		of(kList, "NamedEvent", "events"), of(kList, "NamedContact", "contacts"))},
	{"ChapterEntry", "-", fields(kRef, "chapterTarget")},
	{"ChapterManager", "", of(kList, "ChapterEntry", "chapters")},
	{"GameChapterPrefabManager", "", fields(kRef, "startNode")},
	{"GenericInputOutputData", "", slices.Concat(fields(kStr, "validAnswer"), fields(kBool, "localizedAnswer"))},
	{"GivenMetaProofContacter", "", slices.Concat(fields(kInt, "proof", "comparison"), fields(kStr, "useableValue"))},
	{"ChangeIngameCharNameHandler", "", fields(kRef, "targetCharacter")},
	{"GenericContactWatcher", "", nil},
	{"Target", "-", slices.Concat(fields(kRef, "connection"), fields(kBool, "isAlt"))},
	{"Targets", "-", of(kList, "Target", "targets")},
	{"BaseNode", "", slices.Concat(fields(kStr, "id"), of(kStruct, "Targets", "connections"))},
	{"ChatNode", "BaseNode", slices.Concat(fields(kStr, "textContent"), fields(kRef, "character"))},
	{"ReplyNode", "BaseNode", slices.Concat(fields(kStr, "textContent"), fields(kFloat, "xPos"))},
	{"EmptyDecisionNode", "BaseNode", nil},
	{"TimeNode", "BaseNode", fields(kFloat, "waitTime")},
	{"ConditionNode", "BaseNode", slices.Concat(fields(kInt, "conditionType"), fields(kStr, "trigger", "additionalCondition"))},
	{"EventNode", "BaseNode", fields(kRefs, "attachedEvents")},
	{"ProgressNode", "BaseNode", fields(kStr, "progressFlag")},
	{"LoopNode", "BaseNode", slices.Concat(fields(kInt, "loopType"), fields(kStr, "flag"), fields(kRefs, "loopTargets"))},
	{"PearlChainNode", "BaseNode", slices.Concat(fields(kInt, "pearlType"), fields(kStr, "flag"), fields(kRefs, "pearlTargets"))},
	{"TeleportNode", "BaseNode", slices.Concat(fields(kInt, "portType"), fields(kStr, "flag"))},
	{"CallbackNode", "BaseNode", fields(kStr, "flag")},
	{"BlockadeNode", "BaseNode", slices.Concat(fields(kInt, "blockadeType"), fields(kFloat, "stageNeed"))},
	{"ChapterNode", "BaseNode", nil},
	{"VoidNode", "BaseNode", fields(kStr, "content")},
	{"SendMediaEventComponent", "", slices.Concat(fields(kRef, "character"), fields(kStr, "mediaName"))},
	{"GenericEventComponent", "", fields(kStr, "flag")},
	{"NewContactEventComponent", "", fields(kRef, "character", "progressReference")},
	{"ChatAddEventComponent", "", slices.Concat(fields(kRef, "character"), fields(kRefs, "charsToAdd"))},
	{"ChatLeaveEventComponent", "", fields(kRef, "character")},
	{"ChangeGroupNameEventComponent", "", slices.Concat(fields(kRef, "character"), fields(kStr, "flag"))},
	{"IfConditionPropertyComponent", "", slices.Concat(fields(kInt, "conditionType"), fields(kStr, "condition"))},
	{"SinglePartnerPropertyComponent", "", fields(kRef, "character")},
	{"MultiPartnersPropertyComponent", "", fields(kRefs, "characters")},
	{"HiddenChatPropertyComponent", "", nil},
	{"GenericMainSceneLinkHandler", "", slices.Concat(fields(kStr, "sceneToLoad"), of(kStruct, "Happening", "onEnded"))},
	{"GenericContactSubStateWatcher", "", nil},
	{"VideoPlayerModificator", "", of(kStruct, "Happening", "onEndReached")},
	{"GenericOnEnable", "", of(kStruct, "Happening", "onEnable")},
	{"ViewsHandler", "", fields(kRefs, "library")},
	{"NamedMedia", "-", slices.Concat(fields(kStr, "name"), fields(kRef, "target"))},
	{"FilesHandler", "", of(kList, "NamedMedia", "files")},
	{"NumberedEvent", "-", slices.Concat(fields(kInt, "reference"), of(kStruct, "Happening", "genericEvent"))},
	{"NumberReceiver", "", of(kList, "NumberedEvent", "targetEvents")},
	{"MediaEvent", "-", slices.Concat(fields(kRef, "reference"), of(kStruct, "Happening", "genericEvent"))},
	{"GenericMediaReactionHandler", "", of(kList, "MediaEvent", "charPackageReactions")},
	{"EvidenceSendingMainHandler", "", slices.Concat(fields(kRefs, "possibleSetups"), fields(kStr, "useableSendingPath"))},
	{"SendingSetup", "", slices.Concat(fields(kStr, "collectionTrigger"), fields(kInt, "rightContainerToSendId"), fields(kRefs, "containerToDisplay"))},
	{"SendingItem", "", slices.Concat(fields(kRef, "content"), fields(kStr, "fakeFileName"))},
	{"Localize", "", fields(kStr, "mTerm")},
	{"DeskSpot", "-", slices.Concat(fields(kStr, "reference"), fields(kRef, "uiTargetPosRef"))},
	{"DeskWindow", "", slices.Concat(fields(kStr, "contactTriggerContent"), of(kList, "DeskSpot", "possibleCallbackHooks"))},
	{"Tint", "-", fields(kFloat, "r", "g", "b", "a")},
	{"Image", "", slices.Concat(fields(kRef, "m_Sprite"), of(kStruct, "Tint", "m_Color"), fields(kInt, "m_Type"), fields(kBool, "m_PreserveAspect"), fields(kFloat, "m_PixelsPerUnitMultiplier"))},
	{"SVGImageCustom", "", slices.Concat(fields(kRef, "m_Sprite"), of(kStruct, "Tint", "m_Color"))},
	{"Point", "-", fields(kFloat, "x", "y")},
	{"SpotPicture", "-", fields(kRef, "sprite")},
	{"Spot", "", slices.Concat(fields(kStr, "reference", "spotName", "detailTextContent"), of(kStruct, "Point", "spotPos"), of(kList, "SpotPicture", "mapPictures"))},
	{"SpotList", "", fields(kRefs, "dataList")},
	{"MapState", "", fields(kStr, "mapSceneToLoad")},
	{"Pool", "-", fields(kRef, "prefab")},
	{"TwoEvents", "-", of(kStruct, "Happening", "firstUseableEvent", "secondUseableEvent")},
	{"PlaceEvents", "-", slices.Concat(fields(kStr, "reference"), of(kStruct, "TwoEvents", "genericEvents"))},
	{"MapManager", "", slices.Concat(fields(kRef, "mapSpots", "mapCamera", "movement"), of(kStruct, "Range", "spotScaleRange"), of(kStruct, "Pool", "spotButtonPool"),
		of(kStruct, "Happening", "onRegularUIEnable"), of(kList, "PlaceEvents", "additionalReferenceEvents"))},
	{"MapMovement", "", of(kStruct, "Range", "zoomRange")},
	{"MapMark", "", fields(kRef, "isNewEvents")},
	{"OnAndOff", "", of(kStruct, "Happening", "onEnable", "onDisable")},
	{"Fader", "", fields(kRef, "targetRenderer")},
	{"AspectRatioFitter", "", fields(kFloat, "m_AspectRatio")},
	{"Mask", "", nil},
	{"ScrollRect", "", fields(kRef, "m_Content")},
	{"Pager", "", of(kStruct, "Happening", "onPage")},
	{"PageHandler", "", fields(kRef, "turned")},
	{"Words", "", slices.Concat(fields(kStr, "locaReference"), fields(kBool, "useTranslation"))},
	{"Button", "", nil},
	{"Fact", "-", slices.Concat(fields(kStr, "reference"), fields(kInt, "type"))},
	{"MainRememberHolder", "", of(kList, "Fact", "toRemember")},
	{"Letter", "-", slices.Concat(fields(kChar, "rep"), fields(kStr, "poss"))},
	{"BinaryListToStringManager", "", slices.Concat(fields(kInt, "possibilitiesToCover"), of(kList, "Letter", "possibilityConversionList"))},
	{"TextGameInfoToSerialSaveStringHandler", "", slices.Concat(fields(kRef, "mainRemembers", "serialStringMngr"), fields(kStr, "serializationFormat"))},
}

func find(name string) (int, class) {
	i := slices.IndexFunc(classes, func(c class) bool { return c.name == name })
	if i < 0 {
		panic("nodechattest: no class " + name)
	}
	return i, classes[i]
}

// Assemblies are the build's assemblies, by name.
func Assemblies() map[string][]byte {
	out := sct.Assemblies()
	out[Game] = game()
	return out
}

// Domain is the assemblies, read.
func Domain() (*clr.Domain, error) {
	var d clr.Domain
	as := Assemblies()
	for _, name := range []string{sct.Corlib, sct.Core, Game} {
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

func game() []byte {
	ext := func(asm, ns, name string) *clrtest.Ext { return &clrtest.Ext{Asm: asm, Namespace: ns, Name: name} }
	list := ext(sct.Corlib, "System.Collections.Generic", "List`1")
	object := clrtest.Class(ext(sct.Core, "UnityEngine", "Object"))
	types := map[string]*clrtest.Type{}
	var all []*clrtest.Type
	for _, c := range classes {
		var base clrtest.Ref
		switch c.base {
		case "":
			base = ext(sct.Core, "UnityEngine", "MonoBehaviour")
		case "-":
			base = ext(sct.Corlib, "System", "Object")
		default:
			base = types[c.base]
		}
		t := &clrtest.Type{Name: c.name, Flags: clr.TypeSerializable, Base: clrtest.Ptr(clrtest.Class(base))}
		for _, f := range c.fields {
			var typ clrtest.T
			switch f.kind {
			case kStr:
				typ = clrtest.String
			case kBool:
				typ = clrtest.Bool
			case kInt:
				typ = clrtest.I4
			case kFloat:
				typ = clrtest.R4
			case kChar:
				typ = clrtest.Char
			case kRef:
				typ = object
			case kRefs:
				typ = clrtest.Generic(list, object)
			case kStruct:
				typ = clrtest.Class(types[f.to])
			case kList:
				typ = clrtest.Generic(list, clrtest.Class(types[f.to]))
			}
			t.Fields = append(t.Fields, &clrtest.Field{Name: f.name, Flags: clr.FieldPublic, Type: typ})
		}
		types[c.name] = t
		all = append(all, t)
	}
	a := clrtest.Asm{Name: Game, Types: all}
	return a.Bytes()
}

// ClassClip is the Class of a sound clip, and ClassSource of what plays
// one, whose Fields are "loop".
const (
	ClassClip   = "AudioClip"
	ClassSource = "AudioSource"
)

// ClassSprite is the Class of a shared picture, whose Fields, if any, are
// its "texture", a shared one it is all of, or its "mesh", a []float32
// (unitytest.Sprite), its "tint", a [4]uint8, its "size", a square's side,
// its "border", all four the same, and its "from", a [2]float32, where it
// is cut from its texture. ClassTexture is that of a shared
// texture, a square whose Fields are its "size" and "tint", or its "dxt1",
// its pixels, crunched, and if they are in a resource file, from its
// start, that file's name, "stream".
const (
	ClassSprite  = "Sprite"
	ClassTexture = "Texture2D"
)

// ClassCanvas is the Class of a canvas that stands in the world, whose
// Fields are its "order", and ClassCamera that of a camera, whose Fields
// are its "back", a [4]float32, and "view".
const (
	ClassCanvas = "Canvas"
	ClassCamera = "Camera"
)

// Fields are an object's values by field: a string, bool, int, float64, rune,
// Ref, []Ref, Fields or []Fields. One not given is empty.
type Fields map[string]any

// Ref is a reference: to the shared object, or the node of the same
// episode, of this number from 1; or to a thing of the same scene, or,
// from a shared object, of the first: its game object, or its Part from
// 1. The zero Ref is none.
type Ref struct{ Shared, Node, Thing, Part int }

// Object is a script object, or one of ClassClip: a sound clip, whose
// Fields are its "source", "offset" and "size"; or one of the other
// Class constants.
type Object struct {
	Class  string
	Fields Fields
}

// Node is a node of an episode, on a game object of its own.
type Node struct {
	Object
	To    []int    // the nodes it leads to, from 1, one below 0 the other way
	Under int      // the node it is below, from 1, 0 for none
	Props []Object // the components beside it
	// Events are an EventNode's.
	Events []Object
}

// Episode is a scene, whose first node starts it, and its GameHolder.
type Episode struct {
	Nodes  []Node
	Holder Fields
}

// PartRect is the Part of a thing that is where it is.
const PartRect = 900

// Thing is a game object of a scene, and its parts. It can be Off, and
// is In another thing of its scene, from 1, 0 for none, whose edges it
// lies Over. At, if given, is where it is on that: its anchors, least and
// most, position, size and pivot, across and up each; and Turn how far it
// is turned to the left there, in degrees.
type Thing struct {
	Name  string
	Parts []Object
	Off   bool
	In    int
	Over  bool
	At    []float32
	Turn  float64
}

// Scene is a scene of things, for what is beside the story.
type Scene struct {
	Name   string
	Things []Thing
}

// Build is a build of episodes and the objects they share. Main are
// things of its first scene, and Sides are more scenes. Refers are files
// its first file refers to and nothing else does, and Player, if given,
// its player settings.
type Build struct {
	Shared   []Object
	Episodes []Episode
	Main     []Thing
	Sides    []Scene
	Refers   []string
	Player   *unitytest.PlayerSettings
}

// stride is how far a node's objects are from the next's, and
// classObject a GameObject's class.
const (
	stride      = 1000
	classObject = 1
	classSource = 82
	classRect   = 224
)

func nodePath(n int) int64        { return int64(n)*stride + 3 }
func thingPath(n, part int) int64 { return int64(n)*stride + int64(part) }

// things adds l to scene f.
func things(f *unitytest.File, l []Thing) {
	for i, x := range l {
		at := thingPath(i+1, 0)
		var parts []unitytest.Ref
		for k, p := range x.Parts {
			id := thingPath(i+1, k+1)
			parts = append(parts, unitytest.Ref{Path: id})
			if p.Class == ClassSource {
				b := make([]byte, 60)
				if loop, _ := p.Fields["loop"].(bool); loop {
					b[52] = 1
				}
				f.Add(id, classSource, b)
				continue
			}
			switch on := (unitytest.Ref{Path: at}); p.Class {
			case ClassCanvas:
				order, _ := p.Fields["order"].(int)
				f.Add(id, unity.ClassCanvas, unitytest.Canvas(on, unity.CanvasWorld, int16(order)))
			case ClassCamera:
				back, _ := p.Fields["back"].([4]float32)
				view, _ := p.Fields["view"].(float32)
				f.Add(id, unity.ClassCamera, unitytest.Camera(on, back, view))
			default:
				f.Add(id, 114, component(at, p, true))
			}
		}
		tr := unitytest.Transform{GameObject: unitytest.Ref{Path: at}, Rect: true, Turn: x.Turn}
		if x.In > 0 {
			tr.Father.Path = thingPath(x.In, PartRect)
		}
		if x.Over {
			tr.Anchors = []float32{-0.2, -0.3, 1.2, 1.3}
		}
		if x.At != nil {
			tr.Anchors = x.At
		}
		for k, y := range l {
			if y.In == i+1 {
				tr.Children = append(tr.Children, unitytest.Ref{Path: thingPath(k+1, PartRect)})
			}
		}
		f.Add(thingPath(i+1, PartRect), classRect, tr.Bytes())
		b := unitytest.GameObject(x.Name, append(parts, unitytest.Ref{Path: thingPath(i+1, PartRect)})...)
		if x.Off {
			b[len(b)-1] = 0 // the last it says is whether it is on
		}
		f.Add(at, classObject, b)
	}
}

// ref is r as a file sees it: a scene, or the shared file.
func (r Ref) ref(scene bool) unitytest.Ref {
	switch {
	case r.Node > 0:
		return unitytest.Ref{Path: nodePath(r.Node)}
	case r.Thing > 0 && scene:
		return unitytest.Ref{Path: thingPath(r.Thing, r.Part)}
	case r.Thing > 0:
		return unitytest.Ref{File: 2, Path: thingPath(r.Thing, r.Part)}
	case r.Shared > 0 && scene:
		return unitytest.Ref{File: 2, Path: int64(r.Shared)}
	}
	return unitytest.Ref{Path: int64(r.Shared)}
}

func write(w *unitytest.W, name string, v Fields, scene bool) {
	_, c := find(name)
	if c.base != "" && c.base != "-" {
		write(w, c.base, v, scene)
	}
	for _, f := range c.fields {
		x := v[f.name]
		switch f.kind {
		case kStr:
			s, _ := x.(string)
			w.Str(s)
		case kBool:
			var u uint8
			if b, _ := x.(bool); b {
				u = 1
			}
			w.U8(u).Align()
		case kInt:
			i, _ := x.(int)
			w.I32(int32(i))
		case kFloat:
			n, _ := x.(float64)
			w.F32(float32(n))
		case kChar:
			c, _ := x.(rune)
			w.U16(uint16(c)).Align()
		case kRef:
			r, _ := x.(Ref)
			w.PPtr(r.ref(scene))
		case kRefs:
			l, _ := x.([]Ref)
			w.I32(int32(len(l)))
			for _, r := range l {
				w.PPtr(r.ref(scene))
			}
		case kStruct:
			s, _ := x.(Fields)
			write(w, f.to, s, scene)
		case kList:
			l, _ := x.([]Fields)
			w.I32(int32(len(l)))
			for _, s := range l {
				write(w, f.to, s, scene)
			}
		}
	}
}

func component(on int64, o Object, scene bool) []byte {
	i, _ := find(o.Class)
	var w unitytest.W
	write(&w, o.Class, o.Fields, scene)
	return unitytest.MonoBehaviour(unitytest.Ref{Path: on}, unitytest.Ref{File: 1, Path: int64(i + 1)}, "", w.Out())
}

// sprite is the shared picture v.
func sprite(v Fields) unitytest.Sprite {
	s := unitytest.Sprite{Unity: "2022.3"}
	texture, _ := v["texture"].(Ref)
	size, _ := v["size"].(int)
	border, _ := v["border"].(int)
	s.Texture.Path = int64(texture.Shared)
	s.Rect = [4]float32{0, 0, float32(size), float32(size)}
	if from, ok := v["from"].([2]float32); ok {
		s.Rect[0], s.Rect[1] = from[0], from[1]
	}
	s.TextureRect = s.Rect
	for i := range s.Border {
		s.Border[i] = float32(border)
	}
	s.Mesh, _ = v["mesh"].([]float32)
	s.Tint, _ = v["tint"].([4]uint8)
	return s
}

// FS is the build's data folder.
func (b Build) FS() unitytest.FS {
	names := []string{"Assets/Scenes/Menu.unity"}
	for i := range b.Episodes {
		names = append(names, fmt.Sprintf("Assets/Scenes/Day%d.unity", i+1))
	}
	for _, s := range b.Sides {
		names = append(names, "Assets/Scenes/"+s.Name+".unity")
	}
	gm := unitytest.File{Unity: sct.Unity, Externals: append([]string{scripts}, b.Refers...)}
	gm.Add(1, 141, unitytest.BuildSettings(names...))
	if b.Player != nil {
		p := *b.Player
		p.Unity = "2022.3"
		gm.Add(2, 129, p.Bytes())
	}
	sc := unitytest.File{Unity: sct.Unity}
	for i, c := range classes {
		if c.base != "-" {
			sc.Add(int64(i+1), 115, unitytest.MonoScript(c.name, c.name, "", Game+".dll"))
		}
	}
	all := slices.Clone(b.Shared)
	var chapters []Fields
	for i, e := range b.Episodes {
		h := Fields{"sceneRefName": fmt.Sprintf("Day%d", i+1)}
		for k, v := range e.Holder {
			h[k] = v
		}
		all = append(all, Object{"GameHolder", h})
		chapters = append(chapters, Fields{"chapterTarget": Ref{Shared: len(all)}})
	}
	sh := unitytest.File{Unity: sct.Unity, Externals: []string{scripts, "level0"}}
	for i, o := range all {
		if o.Class == ClassClip {
			source, _ := o.Fields["source"].(string)
			offset, _ := o.Fields["offset"].(int)
			size, _ := o.Fields["size"].(int)
			sh.Add(int64(i+1), 83, unitytest.AudioClip("", source, uint64(offset), uint64(size)))
			continue
		}
		if o.Class == ClassSprite {
			sh.Add(int64(i+1), 213, sprite(o.Fields).Bytes())
			continue
		}
		if o.Class == ClassTexture {
			size, _ := o.Fields["size"].(int)
			tint, _ := o.Fields["tint"].([4]uint8)
			tex := unitytest.Texture{Unity: "2022.3", Width: int32(size), Height: int32(size), Format: 4, // RGBA32
				Data: bytes.Repeat(tint[:], size*size)}
			if px, ok := o.Fields["dxt1"].([]byte); ok {
				tex.Format, tex.Data = crunch.DXT1Crunched, px
				if tex.Stream, _ = o.Fields["stream"].(string); tex.Stream != "" {
					tex.Data, tex.Size = nil, uint32(len(px))
				}
			}
			sh.Add(int64(i+1), unity.ClassTexture2D, tex.Bytes())
			continue
		}
		sh.Add(int64(i+1), 114, component(0, o, false))
	}
	out := unitytest.FS{managers: gm.Bytes(), scripts: sc.Bytes(), shared: sh.Bytes()}
	scene := func() unitytest.File { return unitytest.File{Unity: sct.Unity, Externals: []string{scripts, shared}} }
	menu := scene()
	menu.Add(1, classObject, unitytest.GameObject("Menu", unitytest.Ref{Path: 2}))
	menu.Add(2, 114, component(1, Object{"ChapterManager", Fields{"chapters": chapters}}, true))
	things(&menu, b.Main)
	out["level0"] = menu.Bytes()
	for i, s := range b.Sides {
		f := scene()
		things(&f, s.Things)
		out[fmt.Sprintf("level%d", len(b.Episodes)+i+1)] = f.Bytes()
	}
	for i, e := range b.Episodes {
		f := scene()
		f.Add(1, classObject, unitytest.GameObject("Graph", unitytest.Ref{Path: 2}))
		f.Add(2, 114, component(1, Object{"GameChapterPrefabManager", Fields{"startNode": Ref{Node: 1}}}, true))
		for j, n := range e.Nodes {
			at := int64(j+1) * stride
			v := Fields{"id": fmt.Sprintf("n%d", j+1)}
			for k, x := range n.Fields {
				v[k] = x
			}
			var to []Fields
			for _, t := range n.To {
				to = append(to, Fields{"connection": Ref{Node: max(t, -t)}, "isAlt": t < 0})
			}
			v["connections"] = Fields{"targets": to}
			parts := []unitytest.Ref{{Path: at + 2}, {Path: at + 3}}
			for k, p := range n.Props {
				id := at + 10 + int64(k)
				f.Add(id, 114, component(at+1, p, true))
				parts = append(parts, unitytest.Ref{Path: id})
			}
			body := component(at+1, Object{n.Class, v}, true)
			if len(n.Events) > 0 {
				body = events(at, n, v)
				for k, x := range n.Events {
					f.Add(at+100+int64(k), 114, component(at+1, x, true))
				}
			}
			f.Add(at+1, classObject, unitytest.GameObject(fmt.Sprintf("Node %d", j+1), parts...))
			tr := unitytest.Transform{GameObject: unitytest.Ref{Path: at + 1}}
			if n.Under > 0 {
				tr.Father = unitytest.Ref{Path: int64(n.Under)*stride + 2}
			}
			f.Add(at+2, 4, tr.Bytes())
			f.Add(at+3, 114, body)
		}
		out[fmt.Sprintf("level%d", i+1)] = f.Bytes()
	}
	return out
}

// events is an EventNode's component, whose events are objects of the
// scene that are no nodes.
func events(at int64, n Node, v Fields) []byte {
	i, _ := find(n.Class)
	var w unitytest.W
	write(&w, "BaseNode", v, true)
	w.I32(int32(len(n.Events)))
	for k := range n.Events {
		w.PPtr(unitytest.Ref{Path: at + 100 + int64(k)})
	}
	return unitytest.MonoBehaviour(unitytest.Ref{Path: at + 1}, unitytest.Ref{File: 1, Path: int64(i + 1)}, "", w.Out())
}
