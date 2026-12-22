// Package scenecanvas reads what the story engine needs of a Unity game
// whose story is a set of node graphs, one SceneCanvas object for each
// chapter: each graph's nodes in the order the canvas lists them, what
// each kind of node leads to, its wait and its line's term, the chat's
// contacts and how many optional items the graph can set. The model is
// plain data with no Unity types, so a story converter can be built and
// tested without a build to read. Nothing is named from the graph's
// titles or other names; lines are kept as their terms, for the reader
// of the model to translate.
package scenecanvas

// Kind is what a node does, from its script class.
type Kind uint8

// The node kinds.
const (
	Start         Kind = iota // StartNode: where a chapter begins
	Text                      // TextNode: a line, then on to Next
	Decision                  // DecisionNode: a line, then two choices to One and Two
	Death                     // DeathNode: a line, then a retry from Next
	NextChapter               // NextChapterNode: a line, then the next canvas
	End                       // EndNode: a line, and the story ends
	Obtain                    // ObtainOptiStoryNode: sets Item, then on to Next
	Optional                  // OptionalStoryNode: to Opti if Item is set, else to Next
	StatAdd                   // StatisticAddNode: passed through to Next
	StatCalc                  // StatisticCalculationNode: passed through to Next
	AddContact                // AddContactNode: passed through to Next
	SwitchContact             // SwitchContactNode: passed through to Next
	Content                   // a ContentNode, such as TextContentNode: read only through the nodes that hold it
	Other                     // a class not known: passed through to Next, and counted
)

// Ref is a node: its canvas's index in Game.Canvases and its index in
// that canvas's Nodes. Node is -1 for no node.
type Ref struct{ Canvas, Node int }

// Null is the Ref of no node.
var Null = Ref{Canvas: -1, Node: -1}

// IsNull reports whether r is no node.
func (r Ref) IsNull() bool { return r.Node < 0 }

// Node is one of a canvas's nodes, with the fields its kind uses; the
// others are zero, or Null and -1.
type Node struct {
	Kind Kind
	// Class is the script class, for notes on Other; "" for a window
	// the reader left out (null, listed twice, or not readable), a node
	// of kind Other that plays as no node.
	Class string
	Next  Ref // leadTo
	One   Ref // DecisionNode leadToOne
	Two   Ref // DecisionNode leadToTwo
	Opti  Ref // OptionalStoryNode leadToOpti
	// The wait before the node plays, as the game saves it.
	Hours, Minutes, Seconds float64
	AddTyping               float32 // addiTypingTime, added to the typing time
	Term                    string  // the term of content's c_Text, "" for none
	OptOne, OptTwo          string  // the terms of decisionOne and decisionTwo's c_Text
	From                    int     // textFrom's index in Game.Contacts, -1 for none
	Item                    int     // optiItem or obtainOptiItem's index among the items, -1 for none
	EndSwitch               bool    // EndNode endSwitch
}

// Canvas is one chapter's graph.
type Canvas struct {
	Nodes []Node // windows, in order: a node's index is the game's node id
	Next  int    // leadToChapter's index in Game.Canvases, -1 for none
}

// Contact is a person the chat is with. Name is the game's own text,
// read when the game is played and never kept.
type Contact struct{ Name string }

// Game is a game's graphs in chapter order, the first being the one
// the game starts with, with its contacts and what was left out.
type Game struct {
	Canvases []Canvas
	Contacts []Contact
	Items    int            // the optional items known, in OptionalList order
	Notes    map[string]int // what the reader left out, counted
}
