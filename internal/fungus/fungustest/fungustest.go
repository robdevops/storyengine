// Package fungustest writes small Fungus games for tests: the .NET
// assemblies with a cut-down Fungus of the same class shapes, a garden
// game's own classes, and Unity scenes of flowcharts, blocks, commands,
// variables and clickable things, as package fungus reads them.
package fungustest

import (
	"fmt"
	"slices"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// The assemblies' names.
const (
	Corlib = "mscorlib"
	Core   = "UnityEngine.CoreModule"
	UI     = "UnityEngine.UI"
	Game   = "Assembly-CSharp"
)

const (
	public    = clr.FieldPublic
	private   = 0x1
	enumValue = 0x606
	ser       = clr.TypeSerializable
)

func ext(asm, ns, name string) *clrtest.Ext { return &clrtest.Ext{Asm: asm, Namespace: ns, Name: name} }
func base(t clrtest.T) *clrtest.T           { return clrtest.Ptr(t) }

var (
	sysObject = ext(Corlib, "System", "Object")
	sysEnum   = ext(Corlib, "System", "Enum")
	sysList   = ext(Corlib, "System.Collections.Generic", "List`1")
	serialize = ext(Core, "UnityEngine", "SerializeField")
	ueObject  = ext(Core, "UnityEngine", "Object")
	mono      = clrtest.Class(ext(Core, "UnityEngine", "MonoBehaviour"))
	event0    = ext(Core, "UnityEngine.Events", "UnityEvent")
	event1    = ext(Core, "UnityEngine.Events", "UnityEvent`1")
)

// Assemblies are the game's assemblies, by name: the runtime's, the
// engine's, its UI's and the game's own, which holds Fungus as Fungus
// games do.
func Assemblies() map[string][]byte {
	return map[string][]byte{Corlib: corlib(), Core: core(), UI: ui(), Game: game()}
}

// Domain is the assemblies, read.
func Domain() (*clr.Domain, error) {
	var d clr.Domain
	as := Assemblies()
	for _, name := range []string{Corlib, Core, UI, Game} {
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

func cls(ns, name string, flags uint32, b clrtest.Ref, fs ...*clrtest.Field) *clrtest.Type {
	return &clrtest.Type{Namespace: ns, Name: name, Flags: flags, Base: base(clrtest.Class(b)), Fields: fs}
}

func field(name string, t clrtest.T, attrs ...clrtest.Ref) *clrtest.Field {
	flags := uint16(public)
	if len(attrs) > 0 {
		flags = private
	}
	return &clrtest.Field{Name: name, Flags: flags, Type: t, Attrs: attrs}
}

func corlib() []byte {
	obj := &clrtest.Type{Namespace: "System", Name: "Object"}
	value := cls("System", "ValueType", clr.TypeAbstract|ser, obj)
	enum := cls("System", "Enum", clr.TypeAbstract|ser, value)
	attr := cls("System", "Attribute", clr.TypeAbstract, obj)
	list := cls("System.Collections.Generic", "List`1", ser, obj)
	list.Generics = []string{"T"}
	a := clrtest.Asm{Name: Corlib, Types: []*clrtest.Type{obj, value, enum, attr, list}}
	return a.Bytes()
}

func enum(ns, name string) *clrtest.Type {
	return cls(ns, name, clr.TypeSealed, sysEnum, &clrtest.Field{Name: "value__", Flags: enumValue, Type: clrtest.I4})
}

// core is the engine's object classes and events, as Unity 2019 has
// them.
func core() []byte {
	obj := cls("UnityEngine", "Object", 0, sysObject)
	comp := cls("UnityEngine", "Component", 0, obj)
	behav := cls("UnityEngine", "Behaviour", 0, comp)
	mb := cls("UnityEngine", "MonoBehaviour", 0, behav)
	sprite := cls("UnityEngine", "Sprite", 0, obj)
	gobj := cls("UnityEngine", "GameObject", clr.TypeSealed, obj)
	attr := cls("UnityEngine", "SerializeField", clr.TypeSealed, ext(Corlib, "System", "Attribute"))
	mode, state := enum("UnityEngine.Events", "PersistentListenerMode"), enum("UnityEngine.Events", "UnityEventCallState")
	sf := []clrtest.Ref{serialize}
	args := cls("UnityEngine.Events", "ArgumentCache", ser, sysObject,
		field("m_ObjectArgument", clrtest.Class(obj), sf...),
		field("m_ObjectArgumentAssemblyTypeName", clrtest.String, sf...),
		field("m_IntArgument", clrtest.I4, sf...),
		field("m_FloatArgument", clrtest.R4, sf...),
		field("m_StringArgument", clrtest.String, sf...),
		field("m_BoolArgument", clrtest.Bool, sf...))
	call := cls("UnityEngine.Events", "PersistentCall", ser, sysObject,
		field("m_Target", clrtest.Class(obj), sf...),
		field("m_MethodName", clrtest.String, sf...),
		field("m_Mode", clrtest.ValueType(mode), sf...),
		field("m_Arguments", clrtest.Class(args), sf...),
		field("m_CallState", clrtest.ValueType(state), sf...))
	group := cls("UnityEngine.Events", "PersistentCallGroup", ser, sysObject,
		field("m_Calls", clrtest.Generic(sysList, clrtest.Class(call)), sf...))
	eventBase := cls("UnityEngine.Events", "UnityEventBase", clr.TypeAbstract|ser, sysObject,
		field("m_PersistentCalls", clrtest.Class(group), sf...))
	event := cls("UnityEngine.Events", "UnityEvent", ser, eventBase)
	event1 := cls("UnityEngine.Events", "UnityEvent`1", clr.TypeAbstract|ser, eventBase)
	event1.Generics = []string{"T0"}
	a := clrtest.Asm{Name: Core, Types: []*clrtest.Type{obj, comp, behav, mb, sprite, gobj, attr, mode, state, args, call, group, eventBase, event, event1}}
	return a.Bytes()
}

// ui is the engine's button, whose click is an event, its event
// trigger, with an event for each kind of pointer event it is given, its
// text, its image and its canvas scaler.
func ui() []byte {
	clicked := cls("UnityEngine.UI", "ButtonClickedEvent", ser, event0)
	button := &clrtest.Type{Namespace: "UnityEngine.UI", Name: "Button", Base: base(mono),
		Fields: []*clrtest.Field{field("m_OnClick", clrtest.Class(clicked), serialize)}}
	clicked.Outer = button
	clicked.Namespace = ""
	const ns = "UnityEngine.EventSystems"
	data := cls(ns, "BaseEventData", 0, sysObject)
	kind := enum(ns, "EventTriggerType")
	triggerEvent := &clrtest.Type{Name: "TriggerEvent", Flags: ser, Base: base(clrtest.Generic(event1, clrtest.Class(data)))}
	entry := cls("", "Entry", ser, sysObject, field("eventID", clrtest.ValueType(kind)), field("callback", clrtest.Class(triggerEvent)))
	trigger := &clrtest.Type{Namespace: ns, Name: "EventTrigger", Base: base(mono),
		Fields: []*clrtest.Field{field("m_Delegates", clrtest.Generic(sysList, clrtest.Class(entry)), serialize)}}
	triggerEvent.Outer, entry.Outer = trigger, trigger
	text := &clrtest.Type{Namespace: "UnityEngine.UI", Name: "Text", Base: base(mono),
		Fields: []*clrtest.Field{field("m_Text", clrtest.String, serialize)}}
	image := &clrtest.Type{Namespace: "UnityEngine.UI", Name: "Image", Base: base(mono),
		Fields: []*clrtest.Field{field("m_Sprite", clrtest.Class(ext(Core, "UnityEngine", "Sprite")), serialize)}}
	scaleMode := enum("", "ScaleMode")
	scaler := &clrtest.Type{Namespace: "UnityEngine.UI", Name: "CanvasScaler", Base: base(mono),
		Fields: []*clrtest.Field{field("m_UiScaleMode", clrtest.ValueType(scaleMode), serialize),
			field("m_ReferenceResolution", clrtest.ValueType(ext(Core, "UnityEngine", "Vector2")), serialize)}}
	scaleMode.Outer = scaler
	a := clrtest.Asm{Name: UI, Types: []*clrtest.Type{button, clicked, data, kind, trigger, triggerEvent, entry, text, image, scaler, scaleMode}}
	return a.Bytes()
}

// game is the game's own assembly: Fungus, cut down to the fields the
// tests use, and the garden's classes.
func game() []byte {
	var ts []*clrtest.Type
	typ := func(ns, name string, flags uint32, b clrtest.T, fs ...*clrtest.Field) *clrtest.Type {
		t := &clrtest.Type{Namespace: ns, Name: name, Flags: flags, Base: base(b), Fields: fs}
		ts = append(ts, t)
		return t
	}
	fungus := func(name string, flags uint32, b clrtest.T, fs ...*clrtest.Field) *clrtest.Type {
		return typ("Fungus", name, flags, b, fs...)
	}
	sf := []clrtest.Ref{serialize}
	variable := fungus("Variable", clr.TypeAbstract, mono)
	scope := fungus("VariableScope", clr.TypeSealed, clrtest.Class(sysEnum), &clrtest.Field{Name: "value__", Flags: enumValue, Type: clrtest.I4})
	variable.Fields = []*clrtest.Field{field("scope", clrtest.ValueType(scope), sf...), field("key", clrtest.String, sf...)}
	vbase := fungus("VariableBase`1", clr.TypeAbstract, clrtest.Class(variable), field("value", clrtest.Var(0), sf...))
	vbase.Generics = []string{"T"}
	intVar := fungus("IntegerVariable", 0, clrtest.Generic(vbase, clrtest.I4))
	fungus("BooleanVariable", 0, clrtest.Generic(vbase, clrtest.Bool))
	fungus("StringVariable", 0, clrtest.Generic(vbase, clrtest.String))
	intData := fungus("IntegerData", clr.TypeSealed|ser, clrtest.Class(ext(Corlib, "System", "ValueType")),
		field("integerRef", clrtest.Class(intVar)), field("integerVal", clrtest.I4))

	flowchart := fungus("Flowchart", 0, mono)
	block := fungus("Block", 0, mono)
	command := fungus("Command", clr.TypeAbstract, mono, field("itemId", clrtest.I4, sf...), field("indentLevel", clrtest.I4, sf...))
	handler := fungus("EventHandler", clr.TypeAbstract, mono, field("parentBlock", clrtest.Class(block), sf...))
	flowchart.Fields = []*clrtest.Field{field("variables", clrtest.Generic(sysList, clrtest.Class(variable)), sf...),
		field("description", clrtest.String, sf...)}
	block.Fields = []*clrtest.Field{field("itemId", clrtest.I4, sf...), field("blockName", clrtest.String, sf...),
		field("eventHandler", clrtest.Class(handler), sf...), field("commandList", clrtest.Generic(sysList, clrtest.Class(command)), sf...)}
	fungus("FlowchartEnabled", 0, clrtest.Class(handler))
	fungus("MessageReceived", 0, clrtest.Class(handler), field("message", clrtest.String, sf...))
	fungus("GameStarted", 0, clrtest.Class(handler), field("waitForFrame", clrtest.Bool, sf...))
	fungus("KeyPressed", 0, clrtest.Class(handler))
	character := fungus("Character", 0, mono, field("nameText", clrtest.String, sf...))
	say := fungus("Say", 0, clrtest.Class(command), field("character", clrtest.Class(character), sf...),
		field("storyText", clrtest.String, sf...), field("extendPrevious", clrtest.Bool, sf...))
	// A dialog box lines are shown in, and the writer that writes them
	// into its text; the Say a line is shown in, unsaved here.
	textT := clrtest.Class(ext(UI, "UnityEngine.UI", "Text"))
	sayDialog := fungus("SayDialog", 0, mono, field("nameText", textT, sf...), field("storyText", textT, sf...))
	fungus("Writer", 0, mono, field("targetTextObject", clrtest.Class(ext(Core, "UnityEngine", "GameObject")), sf...))
	say.Fields = append(say.Fields, &clrtest.Field{Name: "setSayDialog", Flags: private, Type: clrtest.Class(sayDialog)})
	fungus("Menu", 0, clrtest.Class(command), field("text", clrtest.String, sf...),
		field("targetBlock", clrtest.Class(block), sf...), field("hideIfVisited", clrtest.Bool, sf...))
	fungus("If", 0, clrtest.Class(command), field("compareOperator", clrtest.I4, sf...),
		field("variable", clrtest.Class(variable), sf...), field("integerData", clrtest.ValueType(intData), sf...))
	fungus("End", 0, clrtest.Class(command))
	fungus("InvokeEvent", 0, clrtest.Class(command), field("staticEvent", clrtest.Class(event0), sf...))

	flowT := clrtest.Class(flowchart)
	flowchart.Methods = []*clrtest.Method{
		{Name: "SendFungusMessage", Ret: clrtest.Void, Args: []clrtest.T{clrtest.String}, Params: []string{"message"}, Code: []clrtest.Ins{clrtest.Ret}},
		{Name: "BroadcastFungusMessage", Flags: clr.MethodStatic, Ret: clrtest.Void, Args: []clrtest.T{clrtest.String}, Params: []string{"message"}, Code: []clrtest.Ins{clrtest.Ret}},
		{Name: "ExecuteBlock", Ret: clrtest.Bool, Args: []clrtest.T{clrtest.String}, Params: []string{"blockName"}, Code: []clrtest.Ins{clrtest.LdcI4(1), clrtest.Ret}},
		{Name: "StopAllBlocks", Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Ret}},
	}
	broadcast := clrtest.Call(flowT, "BroadcastFungusMessage", true, clrtest.Void, clrtest.String)

	// Alice's lines and Bob's thoughts are each shown in the dialog box
	// a script of its own sits on, as its OnEnter says.
	dialogT := clrtest.Class(sayDialog)
	for _, n := range [][2]string{{"AliceSays", "AliceBox"}, {"BobThinks", "ThoughtBox"}} {
		box := typ("Garden", n[1], 0, mono)
		box.Methods = []*clrtest.Method{{Name: "get_Instance", Flags: clr.MethodStatic, Ret: dialogT, Code: []clrtest.Ins{clrtest.Op(0x14), clrtest.Ret}}}
		sayer := typ("Garden", n[0], 0, clrtest.Class(say))
		sayer.Methods = []*clrtest.Method{{Name: "OnEnter", Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Op(0x02),
			clrtest.Call(clrtest.Class(box), "get_Instance", true, dialogT), clrtest.Stfld(clrtest.Class(say), "setSayDialog", dialogT), clrtest.Ret}}}
	}
	// A bell passes the message it is given on; Hover only shows it,
	// and Ring with a number only counts.
	bell := typ("Garden", "Bell", 0, mono, field("rings", clrtest.I4))
	bell.Methods = []*clrtest.Method{
		{Name: "Ring", Ret: clrtest.Void, Args: []clrtest.T{clrtest.I4}, Params: []string{"times"},
			Code: []clrtest.Ins{clrtest.Op(0x03), clrtest.Op(0x26), clrtest.Ret}},
		{Name: "Ring", Ret: clrtest.Void, Args: []clrtest.T{clrtest.String}, Params: []string{"message"},
			Code: []clrtest.Ins{clrtest.Op(0x03), broadcast, clrtest.Ret}},
		{Name: "Hover", Ret: clrtest.Void, Args: []clrtest.T{clrtest.String}, Params: []string{"label"},
			Code: []clrtest.Ins{clrtest.Op(0x03), clrtest.Op(0x26), clrtest.Ret}},
	}
	// A knocker sends its own message field; a mute knocker the same,
	// but by a method of a base class.
	knocker := typ("Garden", "Knocker", 0, mono, field("note", clrtest.String), field("count", clrtest.I4))
	knocker.Methods = []*clrtest.Method{
		{Name: "Knock", Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Op(0x02),
			clrtest.Ldfld(clrtest.Class(knocker), "note", clrtest.String), broadcast, clrtest.Ret}},
		{Name: "Count", Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Op(0x02),
			clrtest.Ldfld(clrtest.Class(knocker), "count", clrtest.I4), clrtest.Op(0x26), clrtest.Ret}},
	}
	typ("Garden", "BrassKnocker", 0, clrtest.Class(knocker))

	// A keeper closes the gate, stopping the flowchart's blocks and
	// starting its Gate block, or opens the block it is told; Count
	// starts two blocks, Wave none, and Rename one it no longer has as
	// it was told.
	execute := clrtest.Callvirt(flowT, "ExecuteBlock", clrtest.Bool, clrtest.String)
	ldarg1, ldarg2 := clrtest.Op(0x03), clrtest.Op(0x04)
	keeper := typ("Garden", "Keeper", 0, mono)
	keeper.Methods = []*clrtest.Method{
		{Name: "Close", Ret: clrtest.Void, Args: []clrtest.T{flowT}, Params: []string{"flowchart"}, Code: []clrtest.Ins{
			ldarg1, clrtest.Callvirt(flowT, "StopAllBlocks", clrtest.Void), ldarg1, clrtest.Ldstr("Gate"), execute, clrtest.Op(0x26), clrtest.Ret}},
		{Name: "Open", Ret: clrtest.Void, Args: []clrtest.T{flowT, clrtest.String}, Params: []string{"flowchart", "block"}, Code: []clrtest.Ins{
			ldarg1, ldarg2, execute, clrtest.Op(0x26), clrtest.Ret}},
		{Name: "Count", Ret: clrtest.Void, Args: []clrtest.T{flowT}, Params: []string{"flowchart"}, Code: []clrtest.Ins{
			ldarg1, clrtest.Ldstr("Gate"), execute, clrtest.Op(0x26), ldarg1, clrtest.Ldstr("Path"), execute, clrtest.Op(0x26), clrtest.Ret}},
		{Name: "Wave", Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Ret}},
		{Name: "Rename", Ret: clrtest.Void, Args: []clrtest.T{flowT, clrtest.String}, Params: []string{"flowchart", "block"}, Code: []clrtest.Ins{
			clrtest.Ldstr("Path"), clrtest.Op(0x10, 2), ldarg1, ldarg2, execute, clrtest.Op(0x26), clrtest.Ret}},
	}

	// Saving: stock Fungus's commands, which save under the key as it is.
	cmdT := clrtest.Class(command)
	fungus("SaveVariable", 0, cmdT, field("key", clrtest.String, sf...), field("variable", clrtest.Class(variable), sf...))
	fungus("LoadVariable", 0, cmdT, field("key", clrtest.String, sf...), field("variable", clrtest.Class(variable), sf...))

	// The garden's own commands, whose code alone says what they do.
	prefsT := clrtest.Class(ext(Core, "UnityEngine", "PlayerPrefs"))
	getInt := clrtest.Call(prefsT, "GetInt", true, clrtest.I4, clrtest.String)
	getIntOr := clrtest.Call(prefsT, "GetInt", true, clrtest.I4, clrtest.String, clrtest.I4)
	setInt := clrtest.Call(prefsT, "SetInt", true, clrtest.Void, clrtest.String, clrtest.I4)
	concat := clrtest.Call(clrtest.Class(ext(Corlib, "System", "String")), "Concat", true, clrtest.String, clrtest.Object, clrtest.Object)
	box := clrtest.Op(0x8c, 0, 0, 0, 0)
	ldarg0, ldloc0, stloc0, add, pop := clrtest.Op(0x02), clrtest.Op(0x06), clrtest.Op(0x0a), clrtest.Op(0x58), clrtest.Op(0x26)
	enter := func(code ...clrtest.Ins) []*clrtest.Method {
		return []*clrtest.Method{{Name: "OnEnter", Ret: clrtest.Void, Code: append(code, clrtest.Ret)}}
	}
	spriteT := clrtest.Class(ext(Core, "UnityEngine", "Sprite"))
	// A postcard Alice sends shows its picture and line; taken, the
	// mailbox sends the chain's next message, unless it is the last,
	// and saves the hour it was taken at.
	typ("Garden", "Postcard", 0, cmdT, field("card", spriteT), field("note", clrtest.String), field("last", clrtest.Bool))
	mailbox := typ("Garden", "Mailbox", 0, mono)
	mailbox.Methods = []*clrtest.Method{{Name: "Take", Ret: clrtest.Void, Code: []clrtest.Ins{
		clrtest.Ldstr(ChainKey), getInt, stloc0, clrtest.Ldstr(ChainPrefix), ldloc0, clrtest.LdcI4(1), add, box, concat, broadcast,
		clrtest.Ldstr(TakenKey), clrtest.Ldstr(HourKey), getInt, setInt, clrtest.Ret}}}
	// A photo Bob sends: a picture and a line, with no flag.
	typ("Garden", "Photo", 0, cmdT, field("photo", spriteT), field("caption", clrtest.String))
	// A separate notification panel, with two buttons routed through a
	// controller. Only opening reads the picture before dismissing it.
	panel := typ("Garden", "ParcelPanel", 0, mono)
	panelT := clrtest.Class(panel)
	panel.Methods = []*clrtest.Method{
		{Name: "Show", Ret: clrtest.Void, Args: []clrtest.T{spriteT, clrtest.String}, Code: []clrtest.Ins{
			clrtest.Op(0x14), ldarg1, clrtest.Callvirt(clrtest.Class(ext(UI, "UnityEngine.UI", "Image")), "set_sprite", clrtest.Void, spriteT), clrtest.Ret}},
		{Name: "Read", Ret: spriteT, Code: []clrtest.Ins{clrtest.Op(0x14), clrtest.Ret}},
		{Name: "Hide", Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Ret}},
	}
	controller := typ("Garden", "ParcelDesk", 0, mono, field("panel", panelT))
	deskT := clrtest.Class(controller)
	loadPanel := clrtest.Ldfld(deskT, "panel", panelT)
	hidePanel := clrtest.Callvirt(panelT, "Hide", clrtest.Void)
	controller.Methods = []*clrtest.Method{
		{Name: "Present", Ret: clrtest.Void, Args: []clrtest.T{spriteT, clrtest.String, clrtest.Bool}, Code: []clrtest.Ins{
			ldarg0, loadPanel, ldarg1, ldarg2, clrtest.Callvirt(panelT, "Show", clrtest.Void, spriteT, clrtest.String), clrtest.Ret}},
		{Name: "OpenParcel", Ret: clrtest.Void, Code: []clrtest.Ins{
			ldarg0, loadPanel, clrtest.Callvirt(panelT, "Read", spriteT), pop, ldarg0, loadPanel, hidePanel, clrtest.Ret}},
		{Name: "CloseParcel", Ret: clrtest.Void, Code: []clrtest.Ins{ldarg0, loadPanel, hidePanel, clrtest.Ret}},
	}
	parcel := typ("Garden", "Parcel", 0, cmdT, field("picture", spriteT), field("message", clrtest.String), field("last", clrtest.Bool))
	parcelT := clrtest.Class(parcel)
	parcel.Methods = enter(clrtest.Op(0x14),
		ldarg0, clrtest.Ldfld(parcelT, "picture", spriteT),
		ldarg0, clrtest.Ldfld(parcelT, "message", clrtest.String),
		ldarg0, clrtest.Ldfld(parcelT, "last", clrtest.Bool),
		clrtest.Callvirt(deskT, "Present", clrtest.Void, spriteT, clrtest.String, clrtest.Bool))
	// A doorbell sends the chain's message again, as it stands.
	bellCmd := typ("Garden", "Doorbell", 0, cmdT)
	bellCmd.Methods = enter(clrtest.Ldstr(ChainPrefix), clrtest.Ldstr(ChainKey), getInt, box, concat, broadcast)
	// A sweep deletes every saved value but the medals.
	sweep := typ("Garden", "Sweep", 0, cmdT)
	sweep.Methods = enter(clrtest.Ldstr(MedalKey), clrtest.LdcI4(0), getIntOr, stloc0,
		clrtest.Call(prefsT, "DeleteAll", true, clrtest.Void), clrtest.Ldstr(MedalKey), ldloc0, setInt)
	// A path loads the scene its field names.
	path := typ("Garden", "Path", 0, cmdT, field("scene", clrtest.String))
	path.Methods = enter(ldarg0, clrtest.Ldfld(clrtest.Class(path), "scene", clrtest.String),
		clrtest.Call(clrtest.Class(ext(Core, "UnityEngine.SceneManagement", "SceneManager")), "LoadScene", true, clrtest.Void, clrtest.String))
	// A medal unlocks the achievement its kind names, through a trophy
	// case.
	kind := typ("Garden", "MedalKind", clr.TypeSealed, clrtest.Class(sysEnum), &clrtest.Field{Name: "value__", Flags: enumValue, Type: clrtest.I4})
	trophy := typ("Garden", "Trophies", 0, mono)
	unlock := &clrtest.Method{Name: "Unlock", Flags: clr.MethodStatic, Ret: clrtest.Void, Args: []clrtest.T{clrtest.String}, Params: []string{"id"},
		Code: []clrtest.Ins{clrtest.Op(0x02), clrtest.Call(clrtest.Class(ext("Cabinet", "Cabinet", "Shelf")), "SetAchievement", true, clrtest.Bool, clrtest.String), pop, clrtest.Ret}}
	trophy.Methods = []*clrtest.Method{unlock}
	medal := typ("Garden", "Medal", 0, cmdT, field("kind", clrtest.ValueType(kind)))
	medal.Methods = enter(ldarg0, clrtest.Ldfld(clrtest.Class(medal), "kind", clrtest.ValueType(kind)), box,
		clrtest.Callvirt(clrtest.Class(sysObject), "ToString", clrtest.String), clrtest.Call(clrtest.Class(trophy), "Unlock", true, clrtest.Void, clrtest.String))
	typ("Garden", "Broken", 0, mono, field("lost", clrtest.Class(ext("Elsewhere", "Garden", "Lost"))))

	// Commands that set game objects active by their own code. A lamp
	// turns on the one its field names, if it has one, then goes on.
	goT := clrtest.Class(ext(Core, "UnityEngine", "GameObject"))
	behavT := clrtest.Class(ext(Core, "UnityEngine", "Behaviour"))
	compT := clrtest.Class(ext(Core, "UnityEngine", "Component"))
	setActive := clrtest.Callvirt(goT, "SetActive", clrtest.Void, clrtest.Bool)
	getGO := clrtest.Callvirt(compT, "get_gameObject", goT)
	goOn := clrtest.Callvirt(cmdT, "Continue", clrtest.Void)
	actionT := clrtest.Class(ext(Corlib, "System", "Action"))
	newAction := clrtest.Newobj(actionT, clrtest.Object, clrtest.IntPtr)
	notNull := clrtest.Call(clrtest.Class(ueObject), "op_Inequality", true, clrtest.Bool, clrtest.Class(ueObject), clrtest.Class(ueObject))
	ldnull, ldc0, ldc1 := clrtest.Op(0x14), clrtest.LdcI4(0), clrtest.LdcI4(1)
	brfalse := func(n byte) clrtest.Ins { return clrtest.Op(0x2c, n) }
	lamp := typ("Garden", "Lamp", 0, cmdT, field("light", goT))
	lampF := clrtest.Ldfld(clrtest.Class(lamp), "light", goT)
	lamp.Methods = enter(ldarg0, lampF, ldnull, notNull, brfalse(12), ldarg0, lampF, ldc1, setActive, ldarg0, goOn)
	// A curtain fades: once its tween ends, a closure turns off the game
	// object the component it shuts is on, and on the one it shows, a
	// copy of its field, and then goes on.
	curtain := typ("Garden", "Curtain", 0, cmdT, field("shut", behavT), field("show", behavT), field("time", clrtest.R4))
	curtainT := clrtest.Class(curtain)
	closure := &clrtest.Type{Name: "<>c__DisplayClass0_0", Outer: curtain, Base: base(clrtest.Class(sysObject)),
		Fields: []*clrtest.Field{field("<>4__this", curtainT), field("show", behavT)}}
	ts = append(ts, closure)
	closureT := clrtest.Class(closure)
	this := clrtest.Ldfld(closureT, "<>4__this", curtainT)
	closure.Methods = []*clrtest.Method{
		{Name: ".ctor", Flags: 0x1886, Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Ret}},
		{Name: "<OnEnter>b__0", Ret: clrtest.Void, Code: []clrtest.Ins{
			ldarg0, this, clrtest.Ldfld(curtainT, "shut", behavT), getGO, ldc0, setActive,
			ldarg0, clrtest.Ldfld(closureT, "show", behavT), getGO, ldc1, setActive,
			ldarg0, ldarg0, clrtest.Ldftn(closureT, "<OnEnter>b__1", false, clrtest.Void), newAction, pop, clrtest.Ret}},
		{Name: "<OnEnter>b__1", Ret: clrtest.Void, Code: []clrtest.Ins{ldarg0, this, goOn, clrtest.Ret}},
	}
	curtain.Methods = enter(clrtest.Newobj(closureT), stloc0, ldloc0, ldarg0, clrtest.Stfld(closureT, "<>4__this", curtainT),
		ldloc0, ldarg0, clrtest.Ldfld(curtainT, "show", behavT), clrtest.Stfld(closureT, "show", behavT),
		ldloc0, clrtest.Ldftn(closureT, "<OnEnter>b__0", false, clrtest.Void), newAction, pop)
	// None of these counts: a torch turns on a game object it finds by
	// name, a switch its own by a bool it has, a beacon its own only
	// after it has gone on, by a lambda run later, and a flare only if
	// its bool is set.
	torch := typ("Garden", "Torch", 0, cmdT, field("light", goT))
	torch.Methods = enter(clrtest.Ldstr("Torch"), clrtest.Call(goT, "Find", true, goT, clrtest.String), ldc1, setActive, ldarg0, goOn)
	sw := typ("Garden", "Switch", 0, cmdT, field("light", goT), field("on", clrtest.Bool))
	swT := clrtest.Class(sw)
	sw.Methods = enter(ldarg0, clrtest.Ldfld(swT, "light", goT), ldarg0, clrtest.Ldfld(swT, "on", clrtest.Bool), setActive, ldarg0, goOn)
	beacon := typ("Garden", "Beacon", 0, cmdT, field("light", goT))
	beaconT := clrtest.Class(beacon)
	beacon.Methods = append(enter(ldarg0, clrtest.Ldftn(beaconT, "<OnEnter>b__0_0", false, clrtest.Void), newAction, pop, ldarg0, goOn),
		&clrtest.Method{Name: "<OnEnter>b__0_0", Ret: clrtest.Void, Code: []clrtest.Ins{
			ldarg0, clrtest.Ldfld(beaconT, "light", goT), ldc1, setActive, clrtest.Ret}})
	flare := typ("Garden", "Flare", 0, cmdT, field("light", goT), field("lit", clrtest.Bool))
	flareT := clrtest.Class(flare)
	flare.Methods = enter(ldarg0, clrtest.Ldfld(flareT, "lit", clrtest.Bool), brfalse(12),
		ldarg0, clrtest.Ldfld(flareT, "light", goT), ldc1, setActive, ldarg0, goOn)
	// Nor these: a fader turns its own on once its tween ends, but goes
	// on at once unless it waits; a lantern's helper makes the delegate
	// that turns it on, and then the lantern goes on itself; a swap
	// first sets its field to a game object it finds by name; and a
	// toggle turns its own on in both arms of an if.
	brtrue := func(n byte) clrtest.Ins { return clrtest.Op(0x2d, n) }
	br := func(n byte) clrtest.Ins { return clrtest.Op(0x2b, n) }
	fader := typ("Garden", "Fader", 0, cmdT, field("light", goT), field("wait", clrtest.Bool))
	faderT := clrtest.Class(fader)
	faderWait := clrtest.Ldfld(faderT, "wait", clrtest.Bool)
	fader.Methods = append(enter(ldarg0, ldarg0, clrtest.Ldftn(faderT, "<OnEnter>b__0_0", false, clrtest.Void), newAction, pop,
		ldarg0, faderWait, brtrue(6), ldarg0, goOn),
		&clrtest.Method{Name: "<OnEnter>b__0_0", Ret: clrtest.Void, Code: []clrtest.Ins{
			ldarg0, clrtest.Ldfld(faderT, "light", goT), ldc1, setActive,
			ldarg0, faderWait, brfalse(6), ldarg0, goOn, clrtest.Ret}})
	lantern := typ("Garden", "Lantern", 0, cmdT, field("light", goT))
	lanternT := clrtest.Class(lantern)
	lantern.Methods = append(enter(ldarg0, clrtest.Call(lanternT, "Start", false, clrtest.Void), ldarg0, goOn),
		&clrtest.Method{Name: "Start", Ret: clrtest.Void, Code: []clrtest.Ins{
			ldarg0, ldarg0, clrtest.Ldftn(lanternT, "<Start>b__1_0", false, clrtest.Void), newAction, pop, clrtest.Ret}},
		&clrtest.Method{Name: "<Start>b__1_0", Ret: clrtest.Void, Code: []clrtest.Ins{
			ldarg0, clrtest.Ldfld(lanternT, "light", goT), ldc1, setActive, ldarg0, goOn, clrtest.Ret}})
	swap := typ("Garden", "Swap", 0, cmdT, field("light", goT))
	swapT := clrtest.Class(swap)
	swap.Methods = enter(ldarg0, clrtest.Ldstr("Porch"), clrtest.Call(goT, "Find", true, goT, clrtest.String), clrtest.Stfld(swapT, "light", goT),
		ldarg0, clrtest.Ldfld(swapT, "light", goT), ldc1, setActive, ldarg0, goOn)
	toggle := typ("Garden", "Toggle", 0, cmdT, field("light", goT), field("on", clrtest.Bool))
	toggleT := clrtest.Class(toggle)
	toggleOn := []clrtest.Ins{ldarg0, clrtest.Ldfld(toggleT, "light", goT), ldc1, setActive}
	toggle.Methods = enter(slices.Concat([]clrtest.Ins{ldarg0, clrtest.Ldfld(toggleT, "on", clrtest.Bool), brfalse(14)},
		toggleOn, []clrtest.Ins{br(12)}, toggleOn, []clrtest.Ins{ldarg0, goOn})...)
	titleScreen(typ)
	a := clrtest.Asm{Name: Game, Types: ts}
	return a.Bytes()
}

// The saved keys the title's code saves and deletes, none the garden's
// story has, and the scene it may start besides the garden.
const (
	VisitKey  = "lastVisit"
	VolumeKey = "volume"
	MusicKey  = "music"
	PorchPath = "Assets/Porch.unity"
	porch     = "Porch"
	// gardenScene is the garden's scene, by name.
	gardenScene = "Garden"
)

// titleScreen adds the title's class, whose methods its buttons call.
// Begin saves the day, deletes the volume and music, as a loop over an
// array of them does, and fades out, starting the porch, by name, once
// the medals saved are 2, else scene 1, by its index, by a lambda run
// once the fade ends. Plain starts scene 1; Back loads the title again.
// Odd starts the porch if the medals saved are the cards saved, Wipe
// deletes the taken picture's hour, then starts the porch, by its
// path, once a medal is saved, else scene 1, by LoadSceneAsync; Save
// saves no medals and starts scene 1. Pick and PickName load one scene
// both ways, which a ?: chooses, the porch where the medals saved are
// 2, else scene 1, by index and by name; Default starts the porch where
// the medals saved, 2 if none are, are 2; Unset starts the porch, by
// name and LoadSceneAsync, unless no medal is saved (brfalse), and Zero
// the same by brtrue, the medals read with a default of 0.
func titleScreen(typ func(ns, name string, flags uint32, b clrtest.T, fs ...*clrtest.Field) *clrtest.Type) {
	const static = clr.FieldPublic | 0x10
	prefsT := clrtest.Class(ext(Core, "UnityEngine", "PlayerPrefs"))
	scenesT := clrtest.Class(ext(Core, "UnityEngine.SceneManagement", "SceneManager"))
	actionT := clrtest.Class(ext(Corlib, "System", "Action"))
	getInt := clrtest.Call(prefsT, "GetInt", true, clrtest.I4, clrtest.String)
	getIntOr := clrtest.Call(prefsT, "GetInt", true, clrtest.I4, clrtest.String, clrtest.I4)
	loadAsyncName := clrtest.Call(scenesT, "LoadSceneAsync", true, clrtest.Class(ext(Core, "UnityEngine", "AsyncOperation")), clrtest.String)
	loadName := clrtest.Call(scenesT, "LoadScene", true, clrtest.Void, clrtest.String)
	loadIndex := clrtest.Call(scenesT, "LoadScene", true, clrtest.Void, clrtest.I4)
	loadAsync := clrtest.Call(scenesT, "LoadSceneAsync", true, clrtest.Class(ext(Core, "UnityEngine", "AsyncOperation")), clrtest.I4)
	deleteKey := clrtest.Call(prefsT, "DeleteKey", true, clrtest.Void, clrtest.String)
	op := clrtest.Op
	dup, pop, ldarg0 := op(0x25), op(0x26), op(0x02)
	ldloc0, ldloc1, stloc0, stloc1, add := op(0x06), op(0x07), op(0x0a), op(0x0b), op(0x58)
	newarr, stelem, ldelem, ldlen, convI4 := op(0x8d, 0, 0, 0, 0), op(0xa2), op(0x9a), op(0x8e), op(0x69)
	ret := clrtest.Ret

	title := typ("Garden", "TitleScreen", 0, mono)
	titleT := clrtest.Class(title)
	lambdas := typ("", "<>c", 0, clrtest.Class(sysObject))
	lambdas.Outer = title
	lambdasT := clrtest.Class(lambdas)
	lambdas.Fields = []*clrtest.Field{{Name: "<>9", Flags: static, Type: lambdasT}, {Name: "<>9__1_0", Flags: static, Type: actionT}}
	lambdas.Methods = []*clrtest.Method{{Name: "<Fade>b__1_0", Ret: clrtest.Void, Code: []clrtest.Ins{
		clrtest.Ldstr(MedalKey), getInt, clrtest.LdcI4(2), op(0x33, 11), // bne.un.s: not 2
		clrtest.Ldstr(porch), loadName, ret,
		clrtest.LdcI4(1), loadIndex, ret}}}
	title.Methods = []*clrtest.Method{
		{Name: "Begin", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldstr(VisitKey), clrtest.Ldstr("today"), clrtest.Call(prefsT, "SetString", true, clrtest.Void, clrtest.String, clrtest.String),
			clrtest.LdcI4(2), newarr,
			dup, clrtest.LdcI4(0), clrtest.Ldstr(VolumeKey), stelem,
			dup, clrtest.LdcI4(1), clrtest.Ldstr(MusicKey), stelem,
			stloc0, clrtest.LdcI4(0), stloc1, op(0x2b, 12), // br.s to the test
			ldloc0, ldloc1, ldelem, deleteKey,
			ldloc1, clrtest.LdcI4(1), add, stloc1,
			ldloc1, ldloc0, ldlen, convI4, op(0x32, 0xee), // blt.s back
			ldarg0, clrtest.Call(titleT, "Fade", false, clrtest.Void), ret}},
		{Name: "Fade", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldsfld(lambdasT, "<>9__1_0", actionT), dup, op(0x2d, 23), // brtrue.s: made before
			pop, clrtest.Ldsfld(lambdasT, "<>9", lambdasT), clrtest.Ldftn(lambdasT, "<Fade>b__1_0", false, clrtest.Void),
			clrtest.Newobj(actionT, clrtest.Object, clrtest.IntPtr), dup, clrtest.Stsfld(lambdasT, "<>9__1_0", actionT),
			clrtest.Call(clrtest.Class(ext("Tweens", "Tweens", "Tween")), "Then", true, clrtest.Void, actionT), ret}},
		{Name: "Plain", Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.LdcI4(1), loadIndex, ret}},
		{Name: "Back", Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Ldstr("Title"), loadName, ret}},
		{Name: "Odd", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldstr(MedalKey), getInt, clrtest.Ldstr(ChainKey), getInt, op(0x33, 11),
			clrtest.Ldstr(porch), loadName, ret,
			clrtest.LdcI4(1), loadIndex, ret}},
		{Name: "Wipe", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldstr(HourKey), deleteKey,
			clrtest.Ldstr(MedalKey), getInt, clrtest.LdcI4(1), op(0x3c, 8, 0, 0, 0), // bge: one or more
			clrtest.LdcI4(1), loadAsync, pop, ret,
			clrtest.Ldstr(PorchPath), loadName, ret}},
		{Name: "Save", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldstr(MedalKey), clrtest.LdcI4(0), clrtest.Call(prefsT, "SetInt", true, clrtest.Void, clrtest.String, clrtest.I4),
			clrtest.LdcI4(1), loadIndex, ret}},
		{Name: "Pick", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldstr(MedalKey), getInt, clrtest.LdcI4(2), op(0x2e, 3), // beq.s: 2
			clrtest.LdcI4(1), op(0x2b, 1), // br.s to the load
			clrtest.LdcI4(2), loadIndex, ret}},
		{Name: "PickName", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldstr(MedalKey), getInt, clrtest.LdcI4(2), op(0x2e, 7), // beq.s: 2
			clrtest.Ldstr(gardenScene), op(0x2b, 5), // br.s to the load
			clrtest.Ldstr(porch), loadName, ret}},
		{Name: "Default", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldstr(MedalKey), clrtest.LdcI4(2), getIntOr, clrtest.LdcI4(2), op(0x33, 11), // bne.un.s: not 2
			clrtest.Ldstr(porch), loadName, ret,
			clrtest.LdcI4(1), loadIndex, ret}},
		{Name: "Unset", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldstr(MedalKey), getInt, op(0x2c, 12), // brfalse.s: none
			clrtest.Ldstr(porch), loadAsyncName, pop, ret,
			clrtest.LdcI4(1), loadIndex, ret}},
		{Name: "Zero", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Ldstr(MedalKey), clrtest.LdcI4(0), getIntOr, op(0x2d, 7), // brtrue.s: some
			clrtest.LdcI4(1), loadIndex, ret,
			clrtest.Ldstr(porch), loadName, ret}},
	}
}

// Scene is a scene being written: its game objects and their script
// objects, given path ids in the order they are added.
type Scene struct {
	Path    string
	objects []gameObject
	scripts map[string]int64
	items   []item
	next    int64
}

type item struct {
	id    int64
	class int32
	data  []byte
	obj   int // index in objects of a game object, or -1
	head  int // a script object's header's length
}

type gameObject struct {
	id         int64
	name       string
	active     bool
	components []int64
}

// Ref is a reference to an object of the scene.
func Ref(id int64) unitytest.Ref { return unitytest.Ref{Path: id} }

func (s *Scene) id() int64 {
	s.next++
	return s.next
}

// Object adds a game object and is its path id.
func (s *Scene) Object(name string, active bool) int64 {
	id := s.id()
	s.items = append(s.items, item{id: id, class: 1, obj: len(s.objects)})
	s.objects = append(s.objects, gameObject{id: id, name: name, active: active})
	return id
}

// Add adds a script object of class ns.class of the game's assembly to
// game object obj, with its saved fields body, and is its path id.
func (s *Scene) Add(obj int64, ns, class string, body []byte) int64 {
	return s.AddTo(obj, Game, ns, class, true, body)
}

// AddTo is Add with the class's assembly, and whether the object is
// enabled.
func (s *Scene) AddTo(obj int64, asm, ns, class string, enabled bool, body []byte) int64 {
	if s.scripts == nil {
		s.scripts = map[string]int64{}
	}
	key := asm + "/" + ns + "/" + class
	script, ok := s.scripts[key]
	if !ok {
		script = s.id()
		s.scripts[key] = script
		s.items = append(s.items, item{id: script, class: 115, data: unitytest.MonoScript(class, class, ns, asm+".dll"), obj: -1})
	}
	id := s.id()
	var w unitytest.W
	w.PPtr(Ref(obj)).U8(b2u(enabled)).Align().PPtr(Ref(script)).Str("")
	head := w.Len()
	w.Raw(body)
	s.items = append(s.items, item{id: id, class: 114, data: w.Out(), obj: -1, head: head})
	for i := range s.objects {
		if s.objects[i].id == obj {
			s.objects[i].components = append(s.objects[i].components, id)
		}
	}
	return id
}

// Replace replaces the saved fields of script object id with body, for
// objects that refer to each other.
func (s *Scene) Replace(id int64, body []byte) {
	for i := range s.items {
		if it := &s.items[i]; it.id == id && it.class == 114 {
			it.data = append(it.data[:it.head:it.head], body...)
		}
	}
}

// Raw adds an object of a native class as it is.
func (s *Scene) Raw(class int32, data []byte) int64 {
	id := s.id()
	s.items = append(s.items, item{id: id, class: class, data: data, obj: -1})
	return id
}

// Component adds a native component of class to game object obj, with
// data as it is, and is its path id.
func (s *Scene) Component(obj int64, class int32, data []byte) int64 {
	id := s.Raw(class, data)
	for i := range s.objects {
		if s.objects[i].id == obj {
			s.objects[i].components = append(s.objects[i].components, id)
		}
	}
	return id
}

// ReplaceRaw replaces the data of native object id, for objects that
// refer to each other.
func (s *Scene) ReplaceRaw(id int64, data []byte) {
	for i := range s.items {
		if it := &s.items[i]; it.id == id && it.obj < 0 && it.class != 114 {
			it.data = data
		}
	}
}

// Move puts component c of game object obj at index i of its
// components.
func (s *Scene) Move(obj, c int64, i int) {
	for k := range s.objects {
		o := &s.objects[k]
		if o.id != obj {
			continue
		}
		if j := slices.Index(o.components, c); j >= 0 {
			o.components = slices.Insert(slices.Delete(o.components, j, j+1), i, c)
		}
	}
}

func b2u(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

// Bytes is the scene's file.
func (s *Scene) Bytes() []byte {
	var f unitytest.File
	for _, it := range s.items {
		if it.obj < 0 {
			f.Add(it.id, it.class, it.data)
			continue
		}
		o := s.objects[it.obj]
		var w unitytest.W
		w.I32(int32(len(o.components)))
		for _, c := range o.components {
			w.PPtr(Ref(c))
		}
		w.I32(0).Str(o.name).U16(0).U8(b2u(o.active)).Align()
		f.Add(it.id, 1, w.Out())
	}
	return f.Bytes()
}

// Build is a build's data folder of scenes, in build order.
func Build(scenes ...*Scene) unitytest.FS {
	var gm unitytest.File
	paths := make([]string, len(scenes))
	for i, s := range scenes {
		paths[i] = s.Path
	}
	gm.Add(1, 141, unitytest.BuildSettings(paths...))
	fs := unitytest.FS{"globalgamemanagers": gm.Bytes()}
	for i, s := range scenes {
		fs[fmt.Sprintf("level%d", i)] = s.Bytes()
	}
	return fs
}

// The saved keys and the message prefix of the garden's own commands.
const (
	ChainKey    = "cards"
	ChainPrefix = "card"
	MedalKey    = "medals"
	TakenKey    = "taken"
	HourKey     = "hour"
)

// The saved fields of the classes, as Unity writes them.

// Flowchart is a flowchart's, with its variables.
func Flowchart(vars ...int64) []byte {
	var w unitytest.W
	refs(&w, vars)
	return w.Str("").Out()
}

func refs(w *unitytest.W, ids []int64) {
	w.I32(int32(len(ids)))
	for _, id := range ids {
		w.PPtr(Ref(id))
	}
}

// Block is a block's: its name, handler (0 for none) and commands.
func Block(item int32, name string, handler int64, cmds ...int64) []byte {
	var w unitytest.W
	w.I32(item).Str(name).PPtr(Ref(handler))
	refs(&w, cmds)
	return w.Out()
}

// Command is the fields every command has.
func Command(item, indent int32) []byte {
	var w unitytest.W
	return w.I32(item).I32(indent).Out()
}

// Say is a Say's, or a class derived from it.
func Say(item, indent int32, text string, extend bool) []byte {
	return SayAs(item, indent, 0, text, extend)
}

// SayAs is a Say's, of the character that character is, 0 for none.
func SayAs(item, indent int32, character int64, text string, extend bool) []byte {
	var w unitytest.W
	return w.Raw(Command(item, indent)).PPtr(Ref(character)).Str(text).U8(b2u(extend)).Out()
}

// Character is a character's: the name it shows.
func Character(name string) []byte {
	var w unitytest.W
	return w.Str(name).Out()
}

// Menu is a Menu's.
func Menu(item, indent int32, text string, target int64, hide bool) []byte {
	var w unitytest.W
	return w.Raw(Command(item, indent)).Str(text).PPtr(Ref(target)).U8(b2u(hide)).Out()
}

// If is an If's, comparing variable v with n.
func If(item, indent, op int32, v int64, n int32) []byte {
	var w unitytest.W
	return w.Raw(Command(item, indent)).I32(op).PPtr(Ref(v)).PPtr(unitytest.Ref{}).I32(n).Out()
}

// Handler is the fields every handler has.
func Handler(block int64) []byte {
	var w unitytest.W
	return w.PPtr(Ref(block)).Out()
}

// Message is a MessageReceived's.
func Message(block int64, message string) []byte {
	var w unitytest.W
	return w.Raw(Handler(block)).Str(message).Out()
}

// GameStarted is a GameStarted's.
func GameStarted(block int64) []byte {
	var w unitytest.W
	return w.Raw(Handler(block)).U8(1).Align().Out()
}

// IntVar is an IntegerVariable's.
func IntVar(scope int32, key string, v int32) []byte {
	var w unitytest.W
	return w.I32(scope).Str(key).I32(v).Out()
}

// BoolVar is a BooleanVariable's.
func BoolVar(scope int32, key string, v bool) []byte {
	var w unitytest.W
	return w.I32(scope).Str(key).U8(b2u(v)).Out()
}

// StringVar is a StringVariable's.
func StringVar(scope int32, key, v string) []byte {
	var w unitytest.W
	return w.I32(scope).Str(key).Str(v).Out()
}

// Call is a persistent call of an event: to method of object target,
// with mode (1 for none, 5 for a string) and string argument, on (2)
// or off (0).
type Call struct {
	Target int64
	Method string
	Mode   int32
	Arg    string
	State  int32
}

// Event is an event's, of calls.
func Event(calls ...Call) []byte {
	var w unitytest.W
	w.I32(int32(len(calls)))
	for _, c := range calls {
		w.PPtr(Ref(c.Target)).Str(c.Method).I32(c.Mode)
		w.PPtr(unitytest.Ref{}).Str("").I32(0).F32(0).Str(c.Arg).U8(0).Align()
		w.I32(c.State)
	}
	return w.Out()
}

// Entry is an event trigger's entry: the kind of pointer event, as
// Unity numbers them (0 entering, 4 a click), and its calls.
type Entry struct {
	ID    int32
	Calls []Call
}

// Trigger is an event trigger's, of entries.
func Trigger(entries ...Entry) []byte {
	var w unitytest.W
	w.I32(int32(len(entries)))
	for _, e := range entries {
		w.I32(e.ID).Raw(Event(e.Calls...))
	}
	return w.Out()
}

// Bell is a garden bell's: how often it rang.
func Bell(rings int32) []byte {
	var w unitytest.W
	return w.I32(rings).Out()
}

// Knocker is a garden knocker's: its note and count.
func Knocker(note string, count int32) []byte {
	var w unitytest.W
	return w.Str(note).I32(count).Out()
}

// SaveVariable is a SaveVariable's, or a LoadVariable's: the key and the
// variable.
func SaveVariable(item, indent int32, key string, v int64) []byte {
	var w unitytest.W
	return w.Raw(Command(item, indent)).Str(key).PPtr(Ref(v)).Out()
}

// Picture is a postcard's (with its flag) or a photo's: a sprite, which
// may be 0 for none, and a line.
func Picture(item, indent int32, sprite int64, text string, last ...bool) []byte {
	var w unitytest.W
	w.Raw(Command(item, indent)).PPtr(Ref(sprite)).Str(text)
	for _, b := range last {
		w.U8(b2u(b)).Align()
	}
	return w.Out()
}

// Path is a path's: the scene it loads.
func Path(item, indent int32, scene string) []byte {
	var w unitytest.W
	return w.Raw(Command(item, indent)).Str(scene).Out()
}

// Medal is a medal's: its kind.
func Medal(item, indent, kind int32) []byte {
	var w unitytest.W
	return w.Raw(Command(item, indent)).I32(kind).Out()
}

// Dialog adds a dialog box to the scene and is its game object: a
// SayDialog, its writer and the garden's script holder on one game
// object, a child that holds the text its writer writes lines into,
// and, if label isn't "", another child with a text that shows label.
func (s *Scene) Dialog(holder, label string) int64 {
	box := s.Object(holder, true)
	kids := []int64{s.Object("Story text", true)}
	if label != "" {
		kids = append(kids, s.Object("Name", true))
	}
	var refs []unitytest.Ref
	for i, k := range kids {
		text := ""
		if i == 1 {
			text = label
		}
		var w unitytest.W
		s.AddTo(k, UI, "UnityEngine.UI", "Text", true, w.Str(text).Out())
		refs = append(refs, Ref(s.Raw(224, unitytest.Transform{GameObject: Ref(k), Rect: true}.Bytes())))
	}
	s.Raw(224, unitytest.Transform{GameObject: Ref(box), Children: refs, Rect: true}.Bytes())
	s.Add(box, "Garden", holder, nil)
	var w unitytest.W
	s.Add(box, "Fungus", "Writer", w.PPtr(Ref(kids[0])).Out())
	var d unitytest.W
	s.Add(box, "Fungus", "SayDialog", d.PPtr(Ref(0)).PPtr(Ref(0)).Out())
	return box
}
