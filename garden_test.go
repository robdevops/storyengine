package main

import (
	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/i2/i2test"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// The garden game's lines, by their terms.
var gardenTerms = [][2]string{
	{"who/alice", "Alice"},
	{"d1/hello", "Hello, Bob."},
	{"d1/gate", "I open the gate."},
	{"d1/card", "A card for you."},
}

// gardenGraph is the garden game's story, a node graph: Alice says
// hello, Bob opens the gate, and she sends him a postcard, a quarter of
// a texture whose pixels are in it, or stream from the resource file
// stream.
func gardenGraph(stream string) nct.Build {
	alice := nct.Ref{Shared: 1}
	card := nct.Fields{"size": 8, "dxt1": gardenCard()}
	if stream != "" {
		card["stream"] = stream
	}
	in := func(class string, f nct.Fields, to ...int) nct.Node {
		return nct.Node{Object: nct.Object{Class: class, Fields: f}, Under: 1, To: to}
	}
	start := in("ProgressNode", nct.Fields{"progressFlag": "one"}, 2)
	start.Under, start.Props = 0, []nct.Object{{Class: "SinglePartnerPropertyComponent", Fields: nct.Fields{"character": alice}}}
	send := in("EventNode", nil, 5)
	send.Events = []nct.Object{{Class: "SendMediaEventComponent", Fields: nct.Fields{"character": alice, "mediaName": "card"}}}
	return nct.Build{
		Shared: []nct.Object{
			{Class: "CharacterSheet", Fields: nct.Fields{"yedName": "al", "gameName": "who/alice", "writingSpeedModi": 1.0}},
			{Class: nct.ClassTexture, Fields: card},
			{Class: nct.ClassSprite, Fields: nct.Fields{"texture": nct.Ref{Shared: 2}, "size": 4, "from": [2]float32{4, 0}}},
			{Class: "CharacterRelatedPackageContainer", Fields: nct.Fields{"yedName": "card", "mediaType": 1, "relatedCharacter": alice, "mediaTarget": nct.Ref{Shared: 3}}},
			{Class: "CharacterRelatedPackageManager", Fields: nct.Fields{"dataList": []nct.Ref{{Shared: 4}}}},
			{Class: "GameLibrary", Fields: nct.Fields{"mediaLibs": []nct.Ref{{Shared: 5}}}},
		},
		Episodes: []nct.Episode{{Nodes: []nct.Node{
			start,
			in("ChatNode", nct.Fields{"textContent": "d1/hello", "character": alice}, 3),
			in("ReplyNode", nct.Fields{"textContent": "d1/gate"}, 4),
			send,
			in("ChatNode", nct.Fields{"textContent": "d1/card", "character": alice}, 6),
			in("ChapterNode", nil),
		}}},
	}
}

// gardenBuilt is the files of the data folder of g, a garden game's
// graph, but its code, by name.
func gardenBuilt(g nct.Build) unitytest.FS {
	var terms []i2test.Term
	for _, t := range gardenTerms {
		terms = append(terms, i2test.Term{Key: t[0], Texts: []string{t[1]}})
	}
	g.Refers = append([]string{"resources.assets"}, g.Refers...)
	fs := g.FS()
	src := i2test.Build{NoResources: true, Sources: []i2test.Source{{Name: i2.GlobalName, Body: i2test.Asset(glueLangs("en"), terms, i2test.Options{})}}}
	fs["resources.assets"] = src.FS()["resources.assets"]
	return fs
}

// gardenCode is the garden game's code, as its Managed folder has it: its
// assemblies by file name.
func gardenCode() map[string][]byte {
	as := nct.Assemblies()
	i2as := i2test.Assemblies("")
	as[i2test.Corlib], as[i2test.I2] = i2as[i2test.Corlib], i2as[i2test.I2]
	files := map[string][]byte{}
	for name, b := range as {
		files[name+".dll"] = b
	}
	return files
}

// gardenFiles is the garden game's build, by path from the folder its
// data folder is in, as a computer's game has it: loose files, and its
// code in Managed/.
func gardenFiles() map[string][]byte {
	files := map[string][]byte{"Alice at the Gate.x86_64": []byte("ELF")}
	for name, b := range gardenBuilt(gardenGraph("")) {
		files[gardenData+"/"+name] = b
	}
	for name, b := range gardenCode() {
		files[gardenData+"/Managed/"+name] = b
	}
	return files
}
