package nodechattest

import "github.com/robdevops/storyengine/internal/fsb/fsbtest"

// SoundFile is the file of the Sample's sound: its one clip, which no
// chat plays, after five bytes of another's.
const SoundFile = "sharedassets0.resource"

// Clip is the Sample's sound clip.
func Clip() []byte { return fsbtest.Clip(fsbtest.Setup, 9*1024, fsbtest.Packets(10, 30)...) }

// SoundBytes is SoundFile.
func SoundBytes() []byte { return append([]byte("other"), Clip()...) }

// MediaHost is the Sample's server of the videos its package lacks, and
// Literals the strings of its app's code, those it asks it with among them.
const MediaHost = "https://example.com"

var Literals = []string{"some text", "where.php?key=", "https://example.com/other.php?key=", "askDownloadPlaceOfServer"}

// Sample is a story of two days: Alice writes, the reader answers, she
// calls, asks for a word, and Bob writes in a group.
func Sample() Build {
	call := func(method, text string, on Ref) Fields {
		return Fields{"m_PersistentCalls": Fields{"m_Calls": []Fields{{"m_MethodName": method,
			"m_Arguments": Fields{"m_StringArgument": text, "m_ObjectArgument": on}}}}}
	}
	alice, bob := Ref{Shared: 1}, Ref{Shared: 2}
	in := func(path int, class string, f Fields, to ...int) Node {
		return Node{Object: Object{class, f}, Under: path, To: to}
	}
	with := func(n Node, p ...Object) Node { n.Props = p; return n }
	do := func(n Node, e ...Object) Node { n.Events = e; return n }
	return Build{
		Shared: []Object{
			{"CharacterSheet", Fields{"yedName": "al", "gameName": "who/alice", "writingSpeedModi": 1.0}},
			{"CharacterSheet", Fields{"yedName": "bo", "gameName": "who/bob", "writingSpeedModi": 2.0}},
			{"SubtitleHolder", Fields{"eventList": []Fields{{"nameRef": "who/alice", "subtitleRef": "call/hello", "startTime": 1.0, "endTime": 3.0}}}},
			{"VideoHolder", Fields{"languageTargets": Fields{"targets": []Fields{{"langCode": "en", "target": Fields{"videoUrl": "garden"}},
				{"langCode": "de", "target": Fields{"videoUrl": "garten", "subtitle": Ref{Shared: 3}, "forcedStreamingAssets": true}}},
				"defaultTarget": Fields{"videoUrl": "garden", "subtitle": Ref{Shared: 3}}}}},
			{"CharacterRelatedPackageContainer", Fields{"yedName": "garden", "mediaType": 2, "relatedCharacter": alice, "mediaTarget": Ref{Shared: 4}}},
			{"GenericInputOutputData", Fields{"validAnswer": "d1/key", "localizedAnswer": true}},
			{"TPHC_UsernameContainer", Fields{"placeHolderTrigger": "[reader]"}},
			{"GlobalSettingsScript", Fields{"selfWrittenReactionModi": 0.5, "regularActionTime": Fields{"min": 1.0, "max": 3.0},
				"textSpeeds": []Fields{{"typingTiming": Fields{"useableTime": Fields{"min": 1.0, "max": 5.0}, "timePerLetter": 0.125},
					"textReactionTiming": Fields{"useableTime": Fields{"min": 1.0, "max": 4.0}, "timePerLetter": 0.0625}}}}},
			{ClassClip, Fields{"source": SoundFile, "offset": 5, "size": len(Clip())}},
			{"VideoHolder", Fields{"languageTargets": Fields{"defaultTarget": Fields{"audioClip": Ref{Shared: 9}}}}},
			{"CharacterRelatedPackageContainer", Fields{"yedName": "hum", "mediaType": 3, "relatedCharacter": alice, "mediaTarget": Ref{Shared: 10}}},
			{"CharacterRelatedPackageManager", Fields{"dataList": []Ref{{Shared: 11}}}},
			{"CharacterRelatedPackageManager", Fields{"dataList": []Ref{{Shared: 5}}, "languageTargets": Fields{
				"langTargets":   []Fields{{"langCode": "de", "target": Fields{"fullMediaUrl": "two/all_de.zip", "fullMediaMbSize": 3}}},
				"defaultTarget": Fields{"fullMediaUrl": "two/all.zip", "fullMediaMbSize": 3, "episodeMediaUrl": "two/own.zip", "episodeMediaMbSize": 2}}}},
			{"GameLibrary", Fields{"mediaLibs": []Ref{{Shared: 12}, {Shared: 13}}}},
			{"MultiLanguageLinkTargetItem", Fields{"linkTarget": MediaHost, "triggerAdditions": []Fields{{"a": "download_info", "b": "/first/"}}}},
			{"MultiLanguageLinkTargetItem", Fields{"linkTarget": MediaHost, "triggerAdditions": []Fields{{"a": "download_info", "b": "/second/"}, {"a": "media_download", "b": "/base/"}}}},
			{"MultiLanguageLinkManager", Fields{"targetLangLinks": []Fields{{"langRef": "de", "langLinksToContact": []Ref{{Shared: 16}}}},
				"defaultLangLinks": Fields{"langLinksToContact": []Ref{{Shared: 15}, {Shared: 16}}}}},
		},
		Episodes: []Episode{{
			Holder: Fields{"contacts": []Fields{
				{"reference": "talk", "onStart": call("ActivatePhoneCall", "garden", Ref{})},
				{"reference": "ask", "contactOnStart": Ref{Shared: 6}, "onStart": call("EnableGenericInputContacter", "", Ref{Shared: 6})}}},
			Nodes: []Node{
				with(in(0, "ProgressNode", Fields{"progressFlag": "one"}, 2), Object{"SinglePartnerPropertyComponent", Fields{"character": alice}}),
				in(1, "ChatNode", Fields{"textContent": "d1/hi", "character": alice}, 3),
				in(1, "EmptyDecisionNode", nil, 4, 5),
				in(1, "ReplyNode", Fields{"textContent": "d1/yes", "xPos": 2.0}, 7),
				in(1, "ReplyNode", Fields{"textContent": "d1/no", "xPos": 1.0}, 6),
				in(1, "CallbackNode", Fields{"flag": "talk"}, 8),
				in(1, "ConditionNode", Fields{"conditionType": 1, "trigger": "kind"}, 6),
				in(1, "CallbackNode", Fields{"flag": "ask"}, 11, -10),
				in(1, "TimeNode", Fields{"waitTime": 1.0}), // nothing leads here
				in(1, "ChatNode", Fields{"textContent": "d1/wrong", "character": alice}, 8),
				with(in(0, "ProgressNode", Fields{"progressFlag": "all"}, 12), Object{"MultiPartnersPropertyComponent", Fields{"characters": []Ref{alice, bob}}}),
				do(in(11, "EventNode", nil, 13), Object{"ChatAddEventComponent", Fields{"character": alice, "charsToAdd": []Ref{bob}}}),
				in(11, "ConditionNode", Fields{"conditionType": 2, "trigger": "kind"}, 14, -15),
				in(11, "ChatNode", Fields{"textContent": "d1/kind", "character": bob}, 16),
				in(11, "ChatNode", Fields{"textContent": "d1/unkind", "character": bob}, 16),
				in(11, "TimeNode", Fields{"waitTime": 120.0}, 17),
				in(11, "BlockadeNode", Fields{"blockadeType": 2, "stageNeed": 1.0}, 18),
				in(11, "ChapterNode", nil),
			},
		}, {
			Nodes: []Node{
				with(in(0, "ProgressNode", Fields{"progressFlag": "one"}, 2), Object{"SinglePartnerPropertyComponent", Fields{"character": alice}}),
				in(1, "ChatNode", Fields{"textContent": "d2/bye", "character": alice}, 3),
				in(1, "ChapterNode", nil),
			},
		}},
	}
}

// WithCode is the Sample whose game gives a code at the end, of three
// letters: "zz-KK" if the reader was glad to help, and "zz-qK" if not, as
// no letter stands for the last three facts.
func WithCode() Build {
	b := Sample()
	fact := func(kind int, ref string) Fields { return Fields{"type": kind, "reference": ref} }
	seen := func(node string) Fields { return fact(2, node) }
	n := len(b.Shared)
	b.Shared = append(b.Shared,
		Object{"MainRememberHolder", Fields{"toRemember": []Fields{
			fact(1, "kind"), seen("1_n4"), fact(0, "nothing"), seen("1_n5"),
			seen("2_n2"), fact(3, "isTrue"), fact(3, "paid"),
			fact(1, "never"), seen("2_n4"), fact(3, "paid")}}},
		Object{"BinaryListToStringManager", Fields{"possibilitiesToCover": 3, "possibilityConversionList": []Fields{
			{"rep": 'K', "poss": "110"}, {"rep": 'q', "poss": "001"}, {"rep": 'x', "poss": "110"}}}},
		Object{"TextGameInfoToSerialSaveStringHandler", Fields{"mainRemembers": Ref{Shared: n + 1}, "serialStringMngr": Ref{Shared: n + 2}, "serializationFormat": "zz-{0}"}})
	return b
}

// Keys are the Sample's terms, and Texts their texts in each language.
var (
	Keys  = []string{"who/alice", "who/bob", "call/hello", "d1/key", "d1/hi", "d1/yes", "d1/no", "d1/wrong", "d1/kind", "d1/unkind", "d2/bye", "place/mill", "place/mill/said", "place/pond"}
	Texts = map[string][]string{
		"en": {"Alice", "Bob", "Alice on the phone here", "Teapot", "Hi [reader]", "Glad to help", "Rather not", "No, not that", "Bob likes you", "Bob is cross", "Bye [reader]", "The mill", "It grinds oats.", "The pond"},
		"de": {"Alice", "Bob", "Alice am Telefon, hallo!", "Teekanne", "Hallo [reader]", "Gerne", "Heute kein Tee", "Falsches Wort", "Bob mag dich", "Bob ist sauer", "Tschüss [reader]", "Die Mühle", "Sie mahlt Hafer.", "Der Teich"},
	}
)

// The colours of WithMap's map: the ground, a hut, and a mark.
var (
	Ground = [4]uint8{40, 160, 60, 255}
	Hut    = [4]uint8{200, 30, 40, 255}
	Mark   = [4]uint8{30, 60, 220, 255}
)

// WithMap is the Sample with a map of three places. Alice opens the mill
// with the first day's first line, and the pond, where a hut stands till
// then, with the second day's, which the reader answers; nothing opens
// the third. The mill has two
// pictures, and the pond one.
func WithMap() Build {
	b := Sample()
	first := len(b.Shared) + 1
	at := func(n int) Ref { return Ref{Shared: first + n} }
	picture := func(texture int, f Fields) Object {
		f["texture"], f["size"] = at(texture), 8
		return Object{ClassSprite, f}
	}
	spot := func(ref, name, text string, where [2]float64, pics ...int) Object {
		f := Fields{"reference": ref, "spotName": name, "detailTextContent": text, "spotPos": Fields{"x": where[0], "y": where[1]}}
		var l []Fields
		for _, n := range pics {
			l = append(l, Fields{"sprite": at(n)})
		}
		f["mapPictures"] = l
		return Object{"Spot", f}
	}
	b.Shared = append(b.Shared,
		Object{ClassTexture, Fields{"size": 8, "tint": Ground}}, // 0
		Object{ClassTexture, Fields{"size": 8, "tint": Hut}},
		picture(0, Fields{"border": 2}), // the ground
		picture(1, Fields{}),
		Object{ClassSprite, Fields{"size": 100, "tint": Mark, "mesh": []float32{-0.5, -0.5, -0.5, 0.5, 0.5, 0.5, -0.5, -0.5, 0.5, 0.5, 0.5, -0.5}}}, // 4
		spot("mill", "place/mill", "place/mill/said", [2]float64{-1.0, 1.0}, 2, 3),
		spot("shop", "place/shop", "", [2]float64{5, 5}, 3),
		spot("pond", "place/pond", "", [2]float64{1.0, -1.0}, 3),
		Object{"SpotList", Fields{"dataList": []Ref{at(5), at(6), at(7)}}}) // 8
	white := Fields{"r": 1.0, "g": 1.0, "b": 1.0, "a": 1.0}
	image := func(n int, more Fields) Object {
		f := Fields{"m_Sprite": at(n), "m_Color": white}
		for k, x := range more {
			f[k] = x
		}
		return Object{"Image", f}
	}
	calls := func(l ...Fields) Fields { return Fields{"m_PersistentCalls": Fields{"m_Calls": l}} }
	set := func(thing int, on bool) Fields {
		return Fields{"m_Target": Ref{Thing: thing}, "m_MethodName": "SetActive", "m_CallState": 2, "m_Mode": 6, "m_Arguments": Fields{"m_BoolArgument": on}}
	}
	whole := []float32{2: 1, 3: 1, 8: 0.5, 9: 0.5} // all of what it is on
	middle := func(x, y, w float32) []float32 {    // so far from its middle, half as high as wide
		return []float32{0.5, 0.5, 0.5, 0.5, x, y, w, w / 2, 0.5, 0.5}
	}
	b.Main = append(b.Main, Thing{Name: "map", Parts: []Object{{"MapState", Fields{"mapSceneToLoad": "Field"}}}})
	b.Sides = append(b.Sides, Scene{Name: "Field", Things: []Thing{
		{Name: "marks", At: []float32{0, 0, 0, 0, 0, 0, 10, 10, 0.5, 0.5}, Parts: []Object{{ClassCanvas, Fields{"order": 2}}}},
		{Name: "mark", In: 1, Off: true, At: []float32{0.5, 0.5, 0.5, 0.5, 9, 9, 0.5, 0.5, 0.5, 0}, Parts: []Object{
			{"SVGImageCustom", Fields{"m_Sprite": at(4), "m_Color": white}}, {"MapMark", Fields{"isNewEvents": Ref{Thing: 4, Part: 1}}}}},
		{Name: "new", In: 2, At: whole, Parts: []Object{image(3, nil)}},
		{Name: "is new", In: 2, Parts: []Object{{"OnAndOff", Fields{"onEnable": calls(set(3, true)), "onDisable": calls(set(3, false))}}}},
		{Name: "ground", At: []float32{0, 0, 0, 0, 0, 0, 10, 10, 0.5, 0.5}, Parts: []Object{{ClassCanvas, Fields{"order": 1}}, image(2, Fields{"m_Type": 1})}},
		{Name: "hut", In: 5, At: middle(1.0, -1.0, 2.0), Parts: []Object{image(3, Fields{"m_PreserveAspect": true})}},
		{Name: "camera", Parts: []Object{{ClassCamera, Fields{"back": [4]float32{0, 0, 0, 1}, "view": float32(90)}}}},
		{Name: "holder", Parts: []Object{
			{"MapManager", Fields{"mapSpots": at(8), "mapCamera": Ref{Thing: 7, Part: 1}, "movement": Ref{Thing: 8, Part: 2},
				"spotScaleRange": Fields{"min": 0.5, "max": 1.0}, "spotButtonPool": Fields{"prefab": Ref{Thing: 2, Part: 2}},
				"additionalReferenceEvents": []Fields{{"reference": "pond", "genericEvents": Fields{"secondUseableEvent": calls(set(6, false))}}}}},
			{"MapMovement", Fields{"zoomRange": Fields{"min": 1.0, "max": 1.5}}}}},
	}})
	open := func(e *Episode, ref string) {
		e.Holder = Fields{"contacts": e.Holder["contacts"], "events": []Fields{{"reference": "place", "onEvent": Fields{"m_PersistentCalls": Fields{"m_Calls": []Fields{
			{"m_MethodName": "AddAndShowMapUpdateOverlay", "m_Arguments": Fields{"m_StringArgument": ref}}}}}}}}
		n := len(e.Nodes) + 1
		e.Nodes = append(e.Nodes, Node{Object: Object{"EventNode", nil}, Under: 1, To: e.Nodes[1].To, Events: []Object{{"GenericEventComponent", Fields{"flag": "place"}}}})
		e.Nodes[1].To = []int{n}
	}
	open(&b.Episodes[0], "mill")
	last := &b.Episodes[1]
	last.Nodes = append(last.Nodes, Node{Object: Object{"ReplyNode", Fields{"textContent": "d1/yes"}}, Under: 1, To: last.Nodes[1].To})
	last.Nodes[1].To = []int{len(last.Nodes)}
	open(last, "pond")
	return b
}
