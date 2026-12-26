package nodechat

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// MaxNodes bounds an episode's nodes, and MaxEpisodes the episodes.
const (
	MaxNodes    = 50000
	MaxEpisodes = 200
)

// ErrNone is a build with no such story.
var ErrNone = errors.New("no chat node graph in the Unity build")

// The script classes the story is found by.
const (
	classManager = "ChapterManager"
	classScene   = "GameChapterPrefabManager"
	classHolder  = "GameHolder"
)

var kinds = map[string]Kind{
	"ChatNode": Chat, "ReplyNode": Reply, "EmptyDecisionNode": Decision, "TimeNode": Wait,
	"ConditionNode": Condition, "EventNode": Events, "ProgressNode": Progress, "LoopNode": Loop,
	"PearlChainNode": Pearl, "TeleportNode": Port, "CallbackNode": Callback,
	"BlockadeNode": Blockade, "ChapterNode": Chapter, "VoidNode": Void,
}

var eventKinds = map[string]EventKind{
	"StatusChangeEventComponent": EventStatus, "SendMediaEventComponent": EventMedia,
	"StartsTypingEventComponent": EventTyping, "GenericEventComponent": EventGeneric,
	"StoryEventComponent": EventStory, "NewContactEventComponent": EventNewContact,
	"NewGroupEventComponent": EventNewGroup, "ChatAddEventComponent": EventAdd,
	"ChatRemoveEventComponent": EventRemove, "ChatLeaveEventComponent": EventLeave,
	"ChangeGroupNameEventComponent": EventGroupName, "SpecialSystemMessageEventComponent": EventSystem,
	"RelationPlusComponent": EventRelation, "RelationMinusComponent": EventRelation,
}

type key struct {
	f  *unity.SFile
	id int64
}

type object struct {
	key key
	mb  unity.MonoBehaviour
	s   unity.MonoScript
}

// ref names the object, the same each time a build is read.
func (o *object) ref() string { return fmt.Sprintf("%s:%d", o.key.f.Name, o.key.id) }

type reader struct {
	b       *unity.Build
	l       *layout.Layouts
	scripts map[key]unity.MonoScript
	g       *Game
	people  map[key]int
	media   map[key]int
	pending map[key]bool
	libs    []library // each chapter's, in their order
}

// Is reports whether b holds such a story: a ChapterManager in a scene
// whose class also has a graph class beside it.
func Is(b *unity.Build, l *layout.Layouts) bool {
	r := &reader{b: b, l: l, scripts: map[key]unity.MonoScript{}, g: &Game{Notes: map[string]int{}}}
	o, _ := r.manager()
	return o != nil
}

// manager is the scene's ChapterManager, decoded.
func (r *reader) manager() (*object, layout.Value) {
	scenes, err := r.b.Scenes()
	if err != nil {
		return nil, layout.Value{}
	}
	for _, s := range scenes {
		f, err := r.b.File(s.File)
		if err != nil {
			continue
		}
		for o := range r.objects(f) {
			if o.s.Class != classManager {
				continue
			}
			v, err := r.decode(o)
			if err != nil {
				continue
			}
			if ch, _ := v.Field("chapters"); len(ch.Items) > 0 {
				if _, ok := ch.Items[0].Field("chapterTarget"); ok {
					return o, v
				}
			}
		}
	}
	return nil, layout.Value{}
}

// objects are f's script objects, in path id order.
func (r *reader) objects(f *unity.SFile) func(func(*object) bool) {
	return func(yield func(*object) bool) {
		objs := f.Objects()
		slices.SortFunc(objs, func(a, b unity.Object) int { return cmp.Compare(a.PathID, b.PathID) })
		for _, o := range objs {
			if o.ClassID != unity.ClassMonoBehaviour {
				continue
			}
			if x, err := r.object(f, o); err == nil && !yield(x) {
				return
			}
		}
	}
}

func (r *reader) object(f *unity.SFile, o unity.Object) (*object, error) {
	mb, err := f.MonoBehaviour(o)
	if err != nil {
		return nil, err
	}
	at := key{f, mb.Script.PathID<<8 ^ int64(mb.Script.FileID)}
	s, ok := r.scripts[at]
	if !ok {
		if s, err = r.b.Script(f, mb); err != nil {
			return nil, err
		}
		r.scripts[at] = s
	}
	return &object{key{f, o.PathID}, mb, s}, nil
}

func (r *reader) decode(o *object) (layout.Value, error) {
	n, err := r.l.Script(o.s.Assembly, o.s.Namespace, o.s.Class)
	if err != nil {
		return layout.Value{}, err
	}
	return layout.Decode(n, o.mb.Body)
}

// at is the script object p refers to from f, nil for none.
func (r *reader) at(f *unity.SFile, p unity.PPtr) *object {
	if p.Null() {
		return nil
	}
	g, o, err := r.b.Resolve(f, p)
	if err != nil || o.ClassID != unity.ClassMonoBehaviour {
		return nil
	}
	x, err := r.object(g, o)
	if err != nil {
		return nil
	}
	return x
}

func (r *reader) note(s string) { r.g.Notes[s]++ }

func field(v layout.Value, name ...string) layout.Value { x, _ := v.Get(name...); return x }
func str(v layout.Value, name string) string            { return field(v, name).String }
func num(v layout.Value, name string) float64           { return number(field(v, name)) }
func number(v layout.Value) float64 {
	switch v.Kind {
	case layout.KindFloat:
		return v.Float
	case layout.KindInt:
		return float64(v.Int)
	case layout.KindUint:
		return float64(v.Uint)
	}
	return 0
}
func span(v layout.Value) Span { return Span{num(v, "min"), num(v, "max")} }

// Read is the story of b, laid out by l: the episodes the ChapterManager
// lists, in its order, each a scene's graph.
func Read(b *unity.Build, l *layout.Layouts) (*Game, error) {
	r := &reader{b: b, l: l, scripts: map[key]unity.MonoScript{}, people: map[key]int{}, media: map[key]int{},
		g: &Game{Notes: map[string]int{}, Dates: map[string]int{}}}
	man, v := r.manager()
	if man == nil {
		return nil, ErrNone
	}
	scenes, err := b.Scenes()
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, s := range scenes {
		files[strings.TrimSuffix(path.Base(s.Path), path.Ext(s.Path))] = s.File
	}
	r.shared()
	list := field(v, "chapters").Items
	if len(list) > MaxEpisodes {
		return nil, fmt.Errorf("%w: more than %d chapters", layout.ErrFormat, MaxEpisodes)
	}
	for i, c := range list {
		h := r.at(man.key.f, field(c, "chapterTarget").PPtr)
		if h == nil || h.s.Class != classHolder {
			return nil, fmt.Errorf("%w: chapter %d has no holder", layout.ErrFormat, i+1)
		}
		hv, err := r.decode(h)
		if err != nil {
			return nil, err
		}
		name, ok := files[str(hv, "sceneRefName")]
		if !ok {
			r.note("chapters with no scene in the package")
			continue
		}
		f, err := b.File(name)
		if err != nil {
			return nil, err
		}
		ep, err := r.episode(f)
		if err != nil {
			return nil, fmt.Errorf("chapter %d: %w", i+1, err)
		}
		r.holder(ep, h.key.f, hv)
		if i < len(r.libs) {
			ep.library = r.libs[i]
		}
		r.g.Episodes = append(r.g.Episodes, *ep)
	}
	if len(r.g.Episodes) == 0 {
		return nil, ErrNone
	}
	r.sides(man.key.f, files)
	r.places(man.key.f, files)
	return r.g, nil
}

// shared reads what belongs to no episode: the characters, the media
// packages, the writing speeds and the texts replaced as they are shown.
func (r *reader) shared() {
	for _, name := range r.b.Files() {
		f, err := r.b.File(name)
		if err != nil {
			continue
		}
		for o := range r.objects(f) {
			switch o.s.Class {
			case "CharacterSheet":
				r.person(o)
			case "CharacterRelatedPackageContainer":
				r.pack(o)
			case "GameLibrary":
				if len(r.libs) == 0 {
					r.libraries(o)
				}
			case "MultiLanguageLinkManager":
				if r.g.Online.Info == nil {
					r.links(o)
				}
			case "TextGameInfoToSerialSaveStringHandler":
				if r.g.Code == nil {
					r.code(o)
				}
			case "GlobalSettingsScript":
				if r.g.Times.PerTyping < 0.001 { // the first of the real ones: another is for tests, with next to no time
					r.times(o)
				}
			case "TPHC_UsernameContainer", "TPHC_MonthManipulatedContainer":
				v, err := r.decode(o)
				if s := str(v, "placeHolderTrigger"); err != nil || s == "" {
					continue
				} else if o.s.Class == "TPHC_UsernameContainer" {
					if !slices.Contains(r.g.Marks, s) {
						r.g.Marks = append(r.g.Marks, s)
					}
				} else {
					r.g.Dates[s] = int(num(v, "monthsToAdd")) + 12*int(num(v, "yearsToAdd"))
				}
			}
		}
	}
}

func (r *reader) times(o *object) {
	v, err := r.decode(o)
	if err != nil {
		return
	}
	sp := field(v, "textSpeeds").Items
	i := int(num(v, "useableSpeed"))
	if i < 0 || i >= len(sp) {
		return
	}
	t, d := field(sp[i], "typingTiming"), field(sp[i], "textReactionTiming")
	r.g.Times = Times{
		Typing: span(field(t, "useableTime")), PerTyping: num(t, "timePerLetter"),
		Reading: span(field(d, "useableTime")), PerReading: num(d, "timePerLetter"),
		Action: span(field(v, "regularActionTime")), Reaction: span(field(v, "regularReactionTime")),
		Extra: span(field(v, "regularTextReactAddition")), Own: num(v, "selfWrittenReactionModi"),
	}
}

// person is the index of the character o, read once.
func (r *reader) person(o *object) int {
	if o == nil || o.s.Class != "CharacterSheet" {
		return -1
	}
	if i, ok := r.people[o.key]; ok {
		return i
	}
	v, err := r.decode(o)
	if err != nil {
		r.note("characters that can't be read")
		return -1
	}
	i := len(r.g.People)
	r.people[o.key] = i
	r.g.People = append(r.g.People, Person{Ref: str(v, "yedName"), Name: str(v, "gameName"),
		Speed: num(v, "writingSpeedModi"), Icon: pic(o.key.f, field(v, "defaultIcon").PPtr),
		Face: pic(o.key.f, field(v, "defaultProfilePic").PPtr), Status: str(v, "defaultStatus"), Public: field(v, "publicProfile").Bool})
	return i
}

func pic(f *unity.SFile, p unity.PPtr) Pic {
	if p.Null() {
		return Pic{}
	}
	return Pic{File: f.Name, Index: p.FileID, ID: p.PathID}
}

// None reports that there is no picture.
func (p Pic) None() bool { return p.ID == 0 }

// pack is the index of the media package o, read once.
func (r *reader) pack(o *object) int {
	if o == nil || o.s.Class != "CharacterRelatedPackageContainer" {
		return -1
	}
	if i, ok := r.media[o.key]; ok {
		return i
	}
	v, err := r.decode(o)
	if err != nil {
		r.note("media packages that can't be read")
		return -1
	}
	i := len(r.g.Media)
	r.media[o.key] = i
	r.g.Media = append(r.g.Media, Media{})
	m := Media{Ref: str(v, "yedName"), Title: str(v, "title"), Kind: MediaKind(num(v, "mediaType")),
		Who: r.person(r.at(o.key.f, field(v, "relatedCharacter").PPtr)), Files: map[string]File{}}
	f, p := o.key.f, field(v, "mediaTarget").PPtr
	if m.Kind == MediaPicture && !p.Null() && r.at(f, p) == nil {
		m.Files[""] = File{Pic: pic(f, p)}
	}
	if t := r.at(f, p); t != nil {
		tv, err := r.decode(t)
		if err != nil {
			r.note("media that can't be read")
		}
		m.Head = str(tv, "headline")
		switch t.s.Class {
		case "CharacterStoryContainer":
			m.Text = str(tv, "text")
		case "CharacterLinkContainer":
			m.Text = str(tv, "link")
		case "CharacterMottoContainer":
			m.Text = str(tv, "motto")
		case "CharacterProfilePicContainer":
			m.Files[""] = File{Pic: pic(t.key.f, field(tv, "profilePic").PPtr)}
		case "CharacterMediaRelatedMultiContainer":
			for _, x := range field(tv, "targets").Items {
				if at := r.at(t.key.f, x.PPtr); at != nil && at.s.Class == "CharacterRelatedPackageContainer" {
					m.Parts = append(m.Parts, r.pack(at))
				} else if at == nil && !x.PPtr.Null() {
					r.g.Media = append(r.g.Media, Media{Kind: MediaPicture, Who: m.Who, Files: map[string]File{"": {Pic: pic(t.key.f, x.PPtr)}}})
					m.Parts = append(m.Parts, len(r.g.Media)-1)
				}
			}
		default:
			r.langs(&m, t.key.f, field(tv, "languageTargets"))
		}
	}
	r.g.Media[i] = m
	return i
}

// langs reads a holder of one target a language, and one for the rest.
func (r *reader) langs(m *Media, f *unity.SFile, v layout.Value) {
	for _, e := range v.Fields {
		switch {
		case e.Value.Kind == layout.KindList:
			for _, it := range e.Value.Items {
				if t, ok := it.Field("target"); ok {
					m.Files[str(it, "langCode")] = r.file(f, t)
				}
			}
		case e.Name == "defaultTarget":
			m.Files[""] = r.file(f, e.Value)
		}
	}
}

// file is a media package's file in one language, t.
func (r *reader) file(f *unity.SFile, t layout.Value) File {
	var x File
	switch t.Kind {
	case layout.KindPPtr:
		x.Pic = pic(f, t.PPtr)
	case layout.KindStruct:
		x.Pic = pic(f, field(t, "thumbnail").PPtr)
		x.Video = str(t, "videoUrl")
		x.Packed = field(t, "forcedStreamingAssets").Bool
		x.Sound = pic(f, field(t, "audioClip").PPtr)
		x.Said = r.said(r.at(f, field(t, "subtitle").PPtr))
	}
	return x
}

func (r *reader) said(o *object) []Said {
	if o == nil {
		return nil
	}
	v, err := r.decode(o)
	if err != nil {
		return nil
	}
	var out []Said
	for _, e := range field(v, "eventList").Items {
		out = append(out, Said{str(e, "nameRef"), str(e, "subtitleRef"), num(e, "startTime"), num(e, "endTime")})
	}
	return out
}

// episode reads the graph in the scene f.
func (r *reader) episode(f *unity.SFile) (*Episode, error) {
	ep := &Episode{Start: -1}
	at := map[int64]int{}    // a node's object to its place
	owner := map[int64]int{} // a game object to its node
	props := map[int64][]*object{}
	var nodes []*object
	var scene *object
	for o := range r.objects(f) {
		if o.s.Class == classScene {
			scene = o
		}
		_, node := kinds[o.s.Class]
		switch {
		case node:
			if len(nodes) == MaxNodes {
				return nil, fmt.Errorf("%w: more than %d nodes", layout.ErrFormat, MaxNodes)
			}
			at[o.key.id] = len(nodes)
			owner[o.mb.GameObject.PathID] = len(nodes)
			nodes = append(nodes, o)
		case strings.HasSuffix(o.s.Class, "PropertyComponent") || o.s.Class == "ChatPropertyNode" || o.s.Class == "BlockadeRewardAttachment":
			props[o.mb.GameObject.PathID] = append(props[o.mb.GameObject.PathID], o)
		}
	}
	if scene == nil || len(nodes) == 0 {
		return nil, ErrNone
	}
	to := func(p unity.PPtr) int {
		if i, ok := at[p.PathID]; ok && p.FileID == 0 {
			return i
		}
		if !p.Null() {
			r.note("links to no node")
		}
		return -1
	}
	above, err := r.above(f, nodes, owner)
	if err != nil {
		return nil, err
	}
	ep.Nodes = make([]Node, len(nodes))
	for i, o := range nodes {
		v, err := r.decode(o)
		if err != nil {
			return nil, err
		}
		n := &ep.Nodes[i]
		*n = Node{Kind: kinds[o.s.Class], ID: str(v, "id"), Path: above[i], Who: -1, From: n.From}
		for _, c := range field(v, "connections", "targets").Items {
			if t := to(field(c, "connection").PPtr); t >= 0 {
				n.Links = append(n.Links, Link{t, field(c, "isAlt").Bool})
				ep.Nodes[t].From = append(ep.Nodes[t].From, i)
			}
		}
		group := func(name string) {
			for _, x := range field(v, name).Items {
				if t := to(x.PPtr); t >= 0 {
					n.Group = append(n.Group, t)
				}
			}
		}
		switch n.Kind {
		case Chat:
			n.Who = r.person(r.at(f, field(v, "character").PPtr))
			n.Term = str(v, "textContent")
		case Reply:
			n.Term, n.X = str(v, "textContent"), num(v, "xPos")
		case Wait:
			n.Secs = num(v, "waitTime")
		case Condition:
			n.Op, n.Flag, n.Arg = int(num(v, "conditionType")), str(v, "trigger"), str(v, "additionalCondition")
		case Progress:
			n.Flag = str(v, "progressFlag")
		case Loop:
			n.Op, n.Flag = int(num(v, "loopType")), str(v, "flag")
			group("loopTargets")
		case Pearl:
			n.Op, n.Flag = int(num(v, "pearlType")), str(v, "flag")
			group("pearlTargets")
		case Port:
			n.Op, n.Flag = int(num(v, "portType")), str(v, "flag")
		case Callback:
			// What a contact is told, after its name.
			n.Flag, n.Arg, _ = strings.Cut(str(v, "flag"), "~")
		case Void:
			n.Arg = str(v, "content")
		case Blockade:
			n.Op, n.Secs = int(num(v, "blockadeType")), num(v, "stageNeed")
		case Events:
			for _, x := range field(v, "attachedEvents").Items {
				if e := r.at(f, x.PPtr); e != nil {
					n.Events = append(n.Events, r.event(e, to))
				}
			}
		}
		for _, p := range props[o.mb.GameObject.PathID] {
			r.prop(n, p)
		}
	}
	sv, err := r.decode(scene)
	if err != nil {
		return nil, err
	}
	ep.Start = to(field(sv, "startNode").PPtr)
	return ep, nil
}

// above is each node's path: the ProgressNode of its game object or of
// the nearest above it.
func (r *reader) above(f *unity.SFile, nodes []*object, owner map[int64]int) ([]int, error) {
	type tr struct{ obj, up int64 }
	trs := map[int64]tr{}
	of := map[int64]int64{}
	for _, o := range f.Objects() {
		if o.ClassID != unity.ClassTransform && o.ClassID != unity.ClassRectTransform {
			continue
		}
		t, err := f.Transform(o)
		if err != nil {
			return nil, err
		}
		trs[o.PathID] = tr{t.GameObject.PathID, t.Father.PathID}
		of[t.GameObject.PathID] = o.PathID
	}
	out := make([]int, len(nodes))
	for i, o := range nodes {
		out[i] = -1
		id := of[o.mb.GameObject.PathID]
		for range 100 {
			t, ok := trs[id]
			if !ok {
				break
			}
			if n, ok := owner[t.obj]; ok && nodes[n].s.Class == "ProgressNode" {
				out[i] = n
				break
			}
			id = t.up
		}
	}
	return out, nil
}

func (r *reader) event(o *object, to func(unity.PPtr) int) Event {
	k, ok := eventKinds[o.s.Class]
	v, err := r.decode(o)
	if !ok || err != nil {
		r.note("events not known")
		return Event{Who: -1, Path: -1}
	}
	e := Event{Kind: k, Who: r.person(r.at(o.key.f, field(v, "character").PPtr)), Path: -1}
	for _, n := range []string{"status", "mediaName", "flag", "storyName", "command"} {
		if s := str(v, n); s != "" {
			e.Arg = s
		}
	}
	for _, n := range []string{"charsToAdd", "charsToRemove"} {
		for _, x := range field(v, n).Items {
			if w := r.person(r.at(o.key.f, x.PPtr)); w >= 0 {
				e.Them = append(e.Them, w)
			}
		}
	}
	if p, ok := v.Field("progressReference"); ok {
		e.Path = to(p.PPtr)
	}
	e.N = num(v, "typingTime")
	return e
}

func (r *reader) prop(n *Node, o *object) {
	v, err := r.decode(o)
	if err != nil {
		r.note("properties that can't be read")
		return
	}
	p := &n.Props
	switch strings.TrimSuffix(o.s.Class, "PropertyComponent") {
	case "IfCondition":
		p.Ask = &Ask{int(num(v, "conditionType")), str(v, "condition")}
	case "RemoveRememberAfterQuestion":
		p.Forget = true
	case "ClearQueuedNodes":
		p.Clear = true
	case "HiddenChat":
		p.Hidden = true
	case "IsInitiallyInActive":
		p.Inactive = !field(v, "isInitiallyActive").Bool
	case "KeepLoopPathInLoop":
		p.Keep = true
	case "TimedAlternative":
		p.Timed = true
	case "SinglePartner":
		p.Partners = append(p.Partners, r.person(r.at(o.key.f, field(v, "character").PPtr)))
	case "MultiPartners":
		p.Group = true
		for _, x := range field(v, "characters").Items {
			p.Partners = append(p.Partners, r.person(r.at(o.key.f, x.PPtr)))
		}
	case "ChatPropertyNode":
		for _, b := range field(v, "behavings").Items {
			switch int(num(b, "behaveType")) {
			case 2:
				p.Typo += num(b, "useableFloat")
			case 3:
				p.Pause += num(b, "useableFloat")
			}
		}
	case "BlockadeRewardAttachment":
		p.MediaName = str(v, "mediaFile")
	}
}

// holder reads what the program does for an episode.
func (r *reader) holder(ep *Episode, f *unity.SFile, v layout.Value) {
	ep.Contacts, ep.Names, ep.Events = map[string]Contact{}, map[string]string{}, map[string][]Call{}
	for _, x := range field(v, "localizeReturns").Items {
		ep.Names[str(x, "flagReference")] = str(x, "locReference")
	}
	for _, x := range field(v, "events").Items {
		ep.Events[str(x, "reference")] = r.calls(f, field(x, "onEvent"))
	}
	for _, x := range field(v, "contacts").Items {
		var c Contact
		if o := r.at(f, field(x, "contactOnStart").PPtr); o != nil {
			c = r.data(o)
		}
		c.Start, c.Accept = r.calls(f, field(x, "onStart")), r.calls(f, field(x, "useableEventOne"))
		for _, s := range c.Start {
			if s.On.Input {
				c.Input, c.Answer, c.Term = true, s.On.Answer, s.On.Term
			}
		}
		if c.Proof == proofPearl {
			for _, s := range r.calls(f, field(x, "onEnd")) {
				c.Closes = c.Closes || s.Ref == c.Ref && s.Method == "ForceClosePearlChain"
			}
		}
		ep.Contacts[str(x, "reference")] = c
	}
}

// data is what of a component a puzzle needs.
func (r *reader) data(o *object) Contact {
	c := Contact{Class: o.s.Class, Ref: o.ref()}
	switch o.s.Class {
	case "GenericInputOutputData", "AdvancedGenericInputOutputData":
		if v, err := r.decode(o); err == nil {
			c.Input, c.Answer, c.Term = true, str(v, "validAnswer"), field(v, "localizedAnswer").Bool
		}
	case "GivenMetaProofContacter":
		if v, err := r.decode(o); err == nil {
			c.Proof, c.Compare, c.Value = int(num(v, "proof")), int(num(v, "comparison")), str(v, "useableValue")
		}
	}
	return c
}

func (r *reader) calls(f *unity.SFile, v layout.Value) []Call {
	var out []Call
	for _, c := range field(v, "m_PersistentCalls", "m_Calls").Items {
		a := field(c, "m_Arguments")
		x := Call{Method: str(c, "m_MethodName"), Text: str(a, "m_StringArgument"),
			Int: int(num(a, "m_IntArgument")), Bool: field(a, "m_BoolArgument").Bool, Who: -1, Whom: -1, Pack: -1}
		if o := r.at(f, field(c, "m_Target").PPtr); o != nil {
			x.Class, x.Ref = o.s.Class, o.ref()
			if x.Class == "ChangeIngameCharNameHandler" {
				if v, err := r.decode(o); err == nil {
					x.Who = r.person(r.at(o.key.f, field(v, "targetCharacter").PPtr))
				}
			}
		}
		if o := r.at(f, field(a, "m_ObjectArgument").PPtr); o != nil {
			x.On, x.Whom, x.Pack = r.data(o), r.person(o), r.pack(o)
		}
		out = append(out, x)
	}
	return out
}
