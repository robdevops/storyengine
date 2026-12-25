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

// Keys are the Sample's terms, and Texts their texts in each language.
var (
	Keys  = []string{"who/alice", "who/bob", "call/hello", "d1/key", "d1/hi", "d1/yes", "d1/no", "d1/wrong", "d1/kind", "d1/unkind", "d2/bye"}
	Texts = map[string][]string{
		"en": {"Alice", "Bob", "Alice on the phone here", "Teapot", "Hi [reader]", "Glad to help", "Rather not", "No, not that", "Bob likes you", "Bob is cross", "Bye [reader]"},
		"de": {"Alice", "Bob", "Alice am Telefon, hallo!", "Teekanne", "Hallo [reader]", "Gerne", "Heute kein Tee", "Falsches Wort", "Bob mag dich", "Bob ist sauer", "Tschüss [reader]"},
	}
)
