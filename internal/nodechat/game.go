// Package nodechat reads and plays a chat story kept as a graph of node
// components in the scenes of a Unity build: one scene an episode, one
// ProgressNode object a chat (a path), its nodes below it, and links
// from node to node, some of them the other way ("alt") a condition or a
// puzzle takes. Several paths run at once, each with a queue of its own,
// so the game is played by an engine of its own (Engine) rather than as
// passages. Texts are terms of an I2 table, looked up by the caller.
package nodechat

// Kind is what a node does.
type Kind uint8

const (
	Other     Kind = iota // does nothing, and goes on
	Chat                  // a character's message
	Reply                 // an answer the player can give
	Decision              // the fork before answers
	Wait                  // a pause
	Condition             // remembers, or asks
	Events                // runs its events
	Progress              // starts a path: a chat
	Loop                  // answers each used once
	Pearl                 // paths started together, some closed by others
	Port                  // goes on in another path
	Callback              // asks the program: a call, a puzzle
	Blockade              // a match-3 level to pass
	Chapter               // the episode's end
	Void                  // nothing
)

var kindNames = [...]string{"other", "chat", "reply", "decision", "wait", "condition", "events",
	"progress", "loop", "pearl", "port", "callback", "blockade", "chapter", "void"}

func (k Kind) String() string { return kindNames[k] }

// What a Condition node does, its Node.Op, as the game numbers them.
const (
	condNone = iota
	condRemember
	condIf
	condComplexRemember
	condComplexIf
	condNode
)

// A Loop's Node.Op.
const (
	loopBranch = iota
	loopStart
	loopRewind
	loopClose
)

// A Pearl's Node.Op.
const (
	pearlNone = iota
	pearlOpen
	pearlClose
	pearlBranch
	pearlOccupy
	pearlRewind
)

// A Blockade's Node.Op.
const (
	blockNone = iota
	blockUnlock
	blockNeed
	blockReward
)

// What an answer's, or a branch's, condition asks: Ask.Op.
const (
	askIf = iota + 1
	askMiss
	askComplexIf
	askComplexMiss
	askNode
	askNodeMiss
)

// Game is a whole game.
type Game struct {
	Episodes []Episode
	People   []Person
	Media    []Media
	Times    Times
	// Marks are the texts replaced by the player's name.
	Marks []string
	// Dates are the texts replaced by a month and year, so many months
	// from today.
	Dates map[string]int
	// Online is where the app gets the media its package lacks.
	Online Online
	Map    *Map  // of the places the story opens, nil for none
	Code   *Code // what the game gives at the end, nil for none
	// Notes count what the reader passed over.
	Notes map[string]int
}

// Episode is one chapter's graph.
type Episode struct {
	Start    int // the first node, -1 for none
	Nodes    []Node
	Contacts map[string]Contact
	Names    map[string]string // a name given to a group: its term
	Events   map[string][]Call
	library  // its media, and the zips the app fetches it in
}

// Link is a way on from a node.
type Link struct {
	To  int
	Alt bool
}

// Node is one node of an episode.
type Node struct {
	Kind   Kind
	Op     int
	ID     string
	Path   int // its path: the Progress node above it, -1 for none
	Links  []Link
	From   []int // the nodes whose links lead here
	Who    int   // who writes, -1 for nobody
	Term   string
	X      float64 // an answer's place among answers
	Secs   float64
	Flag   string
	Arg    string
	Group  []int // a Loop's or Pearl's others, in order
	Events []Event
	Props  Props
	// A Callback's, whose side scene isn't played: the media it shows. If
	// the player looks round among several views there, what each of them
	// shows, and which one is to be found.
	Shows, Views []int
	View         int
	Pick         *Pick
	// Spots are where the things to look at are on the pictures it shows.
	Spots []Spot
	Album *Album
}

// Album is the pages a side scene has the player go through: their
// photos, each once, and the terms of the words on them, in order.
type Album struct {
	Photos []int
	Words  []string
}

// Pick is what the player sends in a side scene that a Callback waits
// for: one of several things, of which one goes on along its first way.
type Pick struct {
	Things []Thing
	Right  int
	Chat   string // the chat it is sent in
}

// Thing is a thing to send: its name, a term or a text, and its media.
type Thing struct {
	Term  string
	Media int
}

// Props are the properties attached to a node.
type Props struct {
	Ask       *Ask
	Forget    bool // a true question's flag is taken away
	Clear     bool // the path's waiting nodes are dropped
	Hidden    bool // the chat isn't shown
	Inactive  bool
	Keep      bool // a rewind leaves its branch in the loop
	Timed     bool // taken if no answer comes in time
	Partners  []int
	Group     bool // it is a group chat
	Typo      float64
	Pause     float64
	MediaName string // what a passed level shows
}

// Ask is a condition on an answer or a branch.
type Ask struct {
	Op   int
	Flag string
}

// EventKind is what an event does.
type EventKind uint8

const (
	EventOther EventKind = iota
	EventStatus
	EventMedia
	EventTyping
	EventGeneric
	EventStory
	EventNewContact
	EventNewGroup
	EventAdd
	EventRemove
	EventLeave
	EventGroupName
	EventSystem
	EventRelation
)

// Event is one thing an Events node does.
type Event struct {
	Kind EventKind
	Who  int
	Arg  string
	Them []int
	Path int
	N    float64
}

// Contact is what a Callback asks of the program: the class of the
// component it wakes, and what it is told as it starts.
type Contact struct {
	Class  string
	Ref    string // the component, for what else calls it
	Start  []Call
	Accept []Call
	// Answer is what the player must type, "" for anything; Term says it
	// is a term of the text table.
	Input  bool
	Answer string
	Term   bool
	// Proof and Compare are a proof's question, Value what it asks of.
	Proof, Compare int
	Value          string
	// Closes is whether the end of a proof about a set of chats closes the
	// set, if it is open still.
	Closes bool
}

// Call is one saved call of a UnityEvent.
type Call struct {
	Class, Method, Text string
	Ref                 string // the component called
	Int                 int
	Bool                bool
	Who                 int     // the character the component is of, -1 for none
	Whom, Pack          int     // the character and the media package the call gives, -1 for none
	On                  Contact // the data the call gives
}

// Person is a character.
type Person struct {
	Ref   string // its name in the graph
	Name  string // its name's term
	Speed float64
	Icon  Pic
	// Face and Status are the picture and status, a term, of their
	// profile till they change them, and Public whether it is open to all
	// from the start.
	Face   Pic
	Status string
	Public bool
}

// Pic is a sprite of the build: the file its reference is from, and how
// many quarter turns to the left it is shown at.
type Pic struct {
	File  string
	Index int32
	ID    int64
	Turn  int
}

// MediaKind is what a media package holds, as the game numbers them.
type MediaKind int

const (
	MediaNone MediaKind = iota
	MediaPicture
	MediaVideo
	MediaAudio
	MediaStory
	MediaLink
	MediaPictures
	MediaVideos
	MediaAudios
	MediaStories
	MediaLinks
	MediaAll
	MediaMotto
	MediaProfile
)

// Media is a media package: a picture, video, audio or text a character
// sends or a call plays.
type Media struct {
	Ref   string
	Who   int
	Title string // a term
	Kind  MediaKind
	Clip  string // the ClipKey of a sound that a side scene plays by itself
	Head  string // a story's or link's headline, a term
	Text  string // a story's text, a term, or a link's address
	// Files are the package's in each language, "" for all.
	Files map[string]File
	// Parts are the media in this one.
	Parts []int
	// Page are the terms of the words on the page a link opens.
	Page []string
}

// File is a media package's file in one language.
type File struct {
	Pic    Pic    // a picture, or a video's thumbnail
	Video  string // a video's file, as the game names it
	Sound  Pic    // an audio clip
	Packed bool   // the video is in the package itself
	Said   []Said
}

// Said is one line of a video's or call's subtitles.
type Said struct {
	Name, Term string // terms
	At, To     float64
}

// Span is a random time from Min to Max seconds.
type Span struct{ Min, Max float64 }

// Times are the game's writing speeds.
type Times struct {
	Typing, Reading       Span // a length's least and most
	PerTyping, PerReading float64
	Action, Reaction      Span
	Extra                 Span
	Own                   float64 // of a character's own next message
}

// Path is the chat whose flag is name, -1 for none.
func (e *Episode) Path(name string) int {
	for i, n := range e.Nodes {
		if n.Kind == Progress && n.Flag == name {
			return i
		}
	}
	return -1
}
