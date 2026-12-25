package ink

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// The ink versions Load accepts.
const (
	MinVersion = 16
	MaxVersion = 21
)

// GlobalDeclName is the root's named-only child that declares the globals.
const GlobalDeclName = "global decl"

// The control commands, by their JSON names (Json.cs:13-35, with the names
// later ink versions added).
var commands = map[string]bool{
	"ev": true, "out": true, "/ev": true, "du": true, "pop": true,
	"~ret": true, "->->": true, "str": true, "/str": true, "nop": true,
	"choiceCnt": true, "turns": true, "turn": true, "readc": true,
	"rnd": true, "srnd": true, "visit": true, "seq": true, "thread": true,
	"done": true, "end": true, "listInt": true, "range": true, "lrnd": true,
	"#": true, "/#": true, "void": true,
}

// The native functions (NativeFunctionCall.cs:240-310, with the names
// later ink versions added).
var natives = map[string]bool{
	"+": true, "-": true, "*": true, "/": true, "%": true, "_": true,
	"==": true, ">": true, "<": true, ">=": true, "<=": true, "!=": true,
	"!": true, "&&": true, "||": true, "MAX": true, "MIN": true,
	"?": true, "!?": true, "^": true,
	"LIST_INVERT": true, "LIST_ALL": true, "LIST_MIN": true, "LIST_MAX": true,
	"LIST_COUNT": true, "LIST_VALUE": true,
	"POW": true, "FLOOR": true, "CEILING": true, "INT": true, "FLOAT": true,
}

// commandNames and nativeNames map each name to one shared copy, so the
// objects do not keep the decoder's strings.
var commandNames, nativeNames = canon(commands), canon(natives)

func canon(m map[string]bool) map[string]string {
	out := make(map[string]string, len(m))
	for k, ok := range m {
		if ok {
			out[k] = k
		}
	}
	return out
}

// Decl is one global declared in "global decl", with its initial value.
type Decl struct {
	Name string
	// Kind is KInt, KFloat, KBool, KText (a string), KDivertTarget or
	// KList.
	Kind  ObjKind
	Int   int     // KInt, KBool
	Float float64 // KFloat
	Str   string  // KText: the string; KDivertTarget: the path
}

// Program is one loaded ink file.
type Program struct {
	Version int
	Root    *Object
	// ListDefs is the number of list definitions in "listDefs".
	ListDefs int

	digest      string
	decls       []Decl
	globals     map[string]bool
	reads       []string
	writes      []string
	choices     bool
	linear      bool
	unsupported map[string]map[string]int // knot name ("" for the root) → kind → count

	hosted bool // Hosted was called

	// rt is what the runtime works out once per program (runtime.go).
	rtOnce sync.Once
	rt     *progInfo

	// reached is reach's answer, worked out once (analyze.go).
	reachOnce sync.Once
	reached   objSet

	// count is the number of objects, numbered 0 to count-1 by link.
	count int
}

// Load reads a compiled ink JSON file. A UTF-8 byte order mark is
// skipped. The file must have an integer inkVersion from MinVersion to
// MaxVersion and a root array; every token must be one the runtime knows
// (Json.cs:127-305). Constructs outside the supported subset load, and are
// counted by Unsupported.
func Load(data []byte) (*Program, error) {
	sum := sha256.Sum256(data)
	body := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	top, err := decodeJSON(body)
	if err != nil {
		return nil, fmt.Errorf("ink: %w", err)
	}
	obj, ok := top.(*jsonObject)
	if !ok {
		return nil, errors.New("ink: the file is not a JSON object")
	}
	p := &Program{digest: hex.EncodeToString(sum[:])}
	v, ok := obj.get("inkVersion")
	if !ok {
		return nil, errors.New("ink: no inkVersion")
	}
	n, ok := v.(json.Number)
	ver, err := strconv.Atoi(string(n))
	if !ok || err != nil {
		return nil, fmt.Errorf("ink: inkVersion %v is not an integer", v)
	}
	if ver < MinVersion || ver > MaxVersion {
		return nil, fmt.Errorf("ink: inkVersion %d is not supported (only %d to %d)", ver, MinVersion, MaxVersion)
	}
	p.Version = ver
	r, ok := obj.get("root")
	arr, isArr := r.([]any)
	if !ok || !isArr {
		return nil, errors.New("ink: no root array")
	}
	if ld, ok := obj.get("listDefs"); ok && ld != nil {
		defs, ok := ld.(*jsonObject)
		if !ok {
			return nil, errors.New("ink: listDefs is not an object")
		}
		p.ListDefs = len(defs.keys)
	}
	root, err := toContainer(arr, "root")
	if err != nil {
		return nil, fmt.Errorf("ink: %w", err)
	}
	var num int32
	link(root, nil, -1, &num)
	p.count = int(num)
	p.Root = root
	if err := p.analyse(); err != nil {
		return nil, fmt.Errorf("ink: %w", err)
	}
	return p, nil
}

// Digest is the hex SHA-256 of the file as given to Load, its byte order
// mark included.
func (p *Program) Digest() string { return p.digest }

// Hosted has p played for a host that acts on each line as it comes: tags
// are left out of its text, not refused, and each Continue stops at its
// line's end, even if no other follows, so that a variable set then is
// seen by all that comes after, the next choices too. It must be called
// before the program is first played.
func (p *Program) Hosted() { p.hosted = true }

// TopTags is the tags the file begins with, before anything else, as
// the runtime's global tags are.
func (p *Program) TopTags() []string {
	at := p.Root
	for len(at.Content) > 0 && at.Content[0].Kind == KContainer {
		at = at.Content[0]
	}
	var out []string
	var tag strings.Builder
	in := false
	for _, o := range at.Content {
		switch {
		case o.Kind == KTag:
			out = append(out, strings.TrimSpace(o.Text))
		case o.Kind == KCmd && o.Text == "#":
			in = true
		case o.Kind == KCmd && o.Text == "/#":
			out, in = append(out, strings.TrimSpace(tag.String())), false
			tag.Reset()
		case in && o.Kind == KText:
			tag.WriteString(o.Text)
		case !in && (o.Kind == KNewline || o.Kind == KText && strings.TrimSpace(o.Text) == ""):
		default:
			return out
		}
	}
	return out
}

// Knots lists the root's named-only children, in file order, without the
// global declarations.
func (p *Program) Knots() []*Object {
	var out []*Object
	for _, c := range p.Root.NamedOnly {
		if c.Name != GlobalDeclName {
			out = append(out, c)
		}
	}
	return out
}

// Knot returns the knot called name, or nil.
func (p *Program) Knot(name string) *Object {
	if name == GlobalDeclName {
		return nil
	}
	if c := p.Root.Named[name]; c != nil && c.Index < 0 {
		return c
	}
	return nil
}

// At resolves an absolute path from the root.
func (p *Program) At(path string) (*Object, error) {
	return ResolvePath(p.Root, strings.TrimPrefix(path, "."))
}

// GlobalDecl returns the declared globals in declaration order.
func (p *Program) GlobalDecl() []Decl { return append([]Decl(nil), p.decls...) }

// IsGlobal reports whether name is a declared global.
func (p *Program) IsGlobal(name string) bool { return p.globals[name] }

// Reads lists, sorted, the globals some "VAR?" or variable divert reads.
func (p *Program) Reads() []string { return append([]string(nil), p.reads...) }

// Writes lists, sorted, the globals assigned outside their declaration: by
// "VAR=", or by "temp=" with "re" when the name is a global.
func (p *Program) Writes() []string { return append([]string(nil), p.writes...) }

// HasChoices reports whether the file has any choice point.
func (p *Program) HasChoices() bool { return p.choices }

// IsLinear reports whether the file holds only text, newlines and "done"
// or "end" commands, in any containers: a prologue with no logic.
func (p *Program) IsLinear() bool { return p.linear }

// The kinds Unsupported reports.
const (
	UnsupFunction        = "function"
	UnsupTunnel          = "tunnel"
	UnsupThread          = "thread"
	UnsupExternal        = "external"
	UnsupList            = "list"
	UnsupRandom          = "random"
	UnsupSequenceShuffle = "sequence-shuffle"
	UnsupTurns           = "turns"
	UnsupReadCount       = "readcount"
	UnsupChoiceCount     = "choicecount"
	UnsupTag             = "tag"
	UnsupFloat           = "float"
)

// Unsupported counts, by kind, the constructs in the whole file that the
// compiler and the oracle do not support. A list definition counts as one
// "list" each.
func (p *Program) Unsupported() map[string]int {
	out := map[string]int{}
	for _, m := range p.unsupported {
		for k, n := range m {
			out[k] += n
		}
	}
	if p.ListDefs > 0 {
		out[UnsupList] += p.ListDefs
	}
	return out
}

// UnsupportedIn counts the unsupported constructs inside one knot, or
// directly in the root (outside every knot) for "".
func (p *Program) UnsupportedIn(knot string) map[string]int {
	out := map[string]int{}
	for k, n := range p.unsupported[knot] {
		out[k] = n
	}
	return out
}

// unsupportedKind names the unsupported construct o is, or "".
func unsupportedKind(o *Object) string {
	switch o.Kind {
	case KDivert:
		switch o.Call {
		case CallFunction:
			return UnsupFunction
		case CallTunnel:
			return UnsupTunnel
		case CallExternal:
			return UnsupExternal
		}
	case KVarPointer:
		// Only by-reference function arguments make these.
		return UnsupFunction
	case KFloat:
		return UnsupFloat
	case KList:
		return UnsupList
	case KTag:
		return UnsupTag
	case KCmd:
		switch o.Text {
		case "~ret":
			return UnsupFunction
		case "->->":
			return UnsupTunnel
		case "thread":
			return UnsupThread
		case "rnd", "srnd":
			return UnsupRandom
		case "seq":
			return UnsupSequenceShuffle
		case "turns", "turn":
			return UnsupTurns
		case "readc":
			return UnsupReadCount
		case "choiceCnt":
			return UnsupChoiceCount
		case "listInt", "range", "lrnd":
			return UnsupList
		case "#", "/#":
			return UnsupTag
		}
	case KNative:
		switch o.Text {
		case "?", "!?", "^", "LIST_INVERT", "LIST_ALL", "LIST_MIN", "LIST_MAX", "LIST_COUNT", "LIST_VALUE":
			return UnsupList
		case "POW", "FLOOR", "CEILING", "INT", "FLOAT":
			return UnsupFloat
		}
	}
	return ""
}

// analyse works out the program-level facts once, after linking.
func (p *Program) analyse() error {
	p.globals = map[string]bool{}
	if gd := p.Root.Named[GlobalDeclName]; gd != nil && gd.Index < 0 {
		decls, err := parseDecls(gd)
		if err != nil {
			return err
		}
		p.decls = decls
		for _, d := range decls {
			p.globals[d.Name] = true
		}
	}
	reads, writes := map[string]bool{}, map[string]bool{}
	p.linear = true
	p.unsupported = map[string]map[string]int{}
	p.Root.Walk(func(o *Object) bool {
		inDecl := o.Knot() != nil && o.Knot().Name == GlobalDeclName
		switch o.Kind {
		case KContainer, KText, KNewline:
		case KCmd:
			if o.Text != "done" && o.Text != "end" {
				p.linear = false
			}
		default:
			p.linear = false
		}
		switch o.Kind {
		case KChoice:
			p.choices = true
		case KVarRef:
			if p.globals[o.Text] {
				reads[o.Text] = true
			}
		case KDivert:
			// A divert to a variable reads the variable's value.
			if o.Var && p.globals[o.Text] {
				reads[o.Text] = true
			}
		case KAssign:
			if !inDecl && p.globals[o.Text] && (o.Global || !o.NewDecl) {
				writes[o.Text] = true
			}
		}
		if k := unsupportedKind(o); k != "" {
			knot := ""
			if kn := o.Knot(); kn != nil {
				knot = kn.Name
			}
			m := p.unsupported[knot]
			if m == nil {
				m = map[string]int{}
				p.unsupported[knot] = m
			}
			m[k]++
		}
		return true
	})
	p.reads, p.writes = sortedKeys(reads), sortedKeys(writes)
	return nil
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// parseDecls reads "global decl": "ev", then each initial value followed
// by its "VAR=", then "/ev" and "end". A string value is "str", "^text"
// (none for the empty string), "/str".
func parseDecls(gd *Object) ([]Decl, error) {
	var out []Decl
	c := gd.Content
	i := 0
	bad := func(why string) error {
		return fmt.Errorf("%s at %q: %s", GlobalDeclName, gd.Path()+"."+strconv.Itoa(i), why)
	}
	if len(c) == 0 || c[0].Kind != KCmd || c[0].Text != "ev" {
		return nil, bad("does not start with ev")
	}
	i = 1
	for i < len(c) {
		o := c[i]
		if o.Kind == KCmd && o.Text == "/ev" {
			i++
			break
		}
		var d Decl
		switch {
		case o.Kind == KInt || o.Kind == KBool:
			d = Decl{Kind: o.Kind, Int: o.Int}
			i++
		case o.Kind == KFloat:
			d = Decl{Kind: KFloat, Float: o.Float}
			i++
		case o.Kind == KDivertTarget:
			d = Decl{Kind: KDivertTarget, Str: o.Target}
			i++
		case o.Kind == KList:
			d = Decl{Kind: KList}
			i++
		case o.Kind == KCmd && o.Text == "str":
			i++
			var sb strings.Builder
			for i < len(c) && c[i].Kind == KText {
				sb.WriteString(c[i].Text)
				i++
			}
			if i >= len(c) || c[i].Kind != KCmd || c[i].Text != "/str" {
				return nil, bad("a string value has no /str")
			}
			i++
			d = Decl{Kind: KText, Str: sb.String()}
		default:
			return nil, bad("unexpected " + o.Kind.String())
		}
		if i >= len(c) || c[i].Kind != KAssign || !c[i].Global {
			return nil, bad("a value is not followed by VAR=")
		}
		d.Name = c[i].Text
		out = append(out, d)
		i++
	}
	for ; i < len(c); i++ {
		if o := c[i]; o.Kind != KCmd || (o.Text != "end" && o.Text != "done") {
			return nil, bad("unexpected " + o.Kind.String() + " after /ev")
		}
	}
	return out, nil
}

// link sets every object's parent, index and number, numbering from *n
// in Walk's order, and the path of containers and choice points; Path
// works out the others' from their parent's.
func link(o, parent *Object, index int, n *int32) {
	o.Parent, o.Index = parent, index
	o.num = *n
	*n++
	switch {
	case o.Kind != KContainer && o.Kind != KChoice:
	case parent == nil:
		o.path = ""
	case parent.Parent == nil:
		o.path = o.pathPart()
	default:
		o.path = parent.path + "." + o.pathPart()
	}
	for i, c := range o.Content {
		link(c, o, i, n)
	}
	for _, c := range o.NamedOnly {
		link(c, o, -1, n)
	}
}

// toContainer builds a container from a JSON array: every element but the
// last is content; the last is null or the meta object, holding "#f" (the
// count flags), "#n" (the name) and the named-only children (Json.cs:
// 527-556).
func toContainer(arr []any, where string) (*Object, error) {
	c := &Object{Kind: KContainer, body: &body{}}
	if len(arr) == 0 {
		return nil, fmt.Errorf("container at %s is empty, with no final null or meta", where)
	}
	if len(arr) > 1 {
		c.Content = make([]*Object, 0, len(arr)-1)
	}
	for i, tok := range arr[:len(arr)-1] {
		o, err := toObject(tok, where+"/"+strconv.Itoa(i))
		if err != nil {
			return nil, err
		}
		if o == nil {
			return nil, fmt.Errorf("null content at %s/%d", where, i)
		}
		if o.body == nil {
			o.body = noBody
		}
		c.Content = append(c.Content, o)
		if o.Kind == KContainer && o.Name != "" {
			c.name(o.Name, o)
		}
	}
	switch meta := arr[len(arr)-1].(type) {
	case nil:
	case *jsonObject:
		for i, k := range meta.keys {
			v := meta.vals[i]
			switch k {
			case "#f":
				n, err := jsonInt(v)
				if err != nil {
					return nil, fmt.Errorf("#f at %s: %w", where, err)
				}
				c.Flags = n
			case "#n":
				s, ok := v.(string)
				if !ok {
					return nil, fmt.Errorf("#n at %s is not a string", where)
				}
				c.Name = s
			default:
				sub, ok := v.([]any)
				if !ok {
					return nil, fmt.Errorf("named-only child %q at %s is not a container", k, where)
				}
				child, err := toContainer(sub, where+"/"+k)
				if err != nil {
					return nil, err
				}
				child.Name = k
				c.NamedOnly = append(c.NamedOnly, child)
				c.name(k, child)
			}
		}
	default:
		return nil, fmt.Errorf("the last element of the container at %s is neither null nor an object", where)
	}
	return c, nil
}

// name adds child to c.Named under name, making the map at the first
// name: most containers have none.
func (c *Object) name(name string, child *Object) {
	if c.Named == nil {
		c.Named = map[string]*Object{}
	}
	c.Named[name] = child
}

// toObject converts one JSON token (Json.cs:127-305).
func toObject(tok any, where string) (*Object, error) {
	switch v := tok.(type) {
	case nil:
		return nil, nil
	case json.Number:
		s := string(v)
		if strings.ContainsAny(s, ".eE") {
			f, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return nil, fmt.Errorf("bad number %s at %s", s, where)
			}
			return &Object{Kind: KFloat, Float: f}, nil
		}
		n, err := strconv.ParseInt(s, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("integer %s at %s is out of range", s, where)
		}
		return &Object{Kind: KInt, Int: int(n)}, nil
	case bool:
		b := 0
		if v {
			b = 1
		}
		return &Object{Kind: KBool, Int: b}, nil
	case string:
		return stringToken(v, where)
	case []any:
		return toContainer(v, where)
	case *jsonObject:
		return objectToken(v, where)
	}
	return nil, fmt.Errorf("unexpected token at %s", where)
}

func stringToken(s, where string) (*Object, error) {
	if s == "" {
		return nil, fmt.Errorf("empty string token at %s", where)
	}
	if s[0] == '^' {
		return &Object{Kind: KText, Text: s[1:]}, nil
	}
	if s == "\n" {
		return &Object{Kind: KNewline, Text: "\n"}, nil
	}
	switch s {
	case "<>":
		return &Object{Kind: KGlue, Glue: GlueBi}, nil
	case "G<":
		return &Object{Kind: KGlue, Glue: GlueLeft}, nil
	case "G>":
		return &Object{Kind: KGlue, Glue: GlueRight}, nil
	}
	if name, ok := commandNames[s]; ok {
		return &Object{Kind: KCmd, Text: name}, nil
	}
	if s == "L^" {
		s = "^"
	}
	if name, ok := nativeNames[s]; ok {
		return &Object{Kind: KNative, Text: name}, nil
	}
	return nil, fmt.Errorf("unknown token %q at %s", s, where)
}

func objectToken(m *jsonObject, where string) (*Object, error) {
	str := func(key string) (string, error) {
		v, _ := m.get(key)
		switch s := v.(type) {
		case string:
			return s, nil
		case json.Number:
			return string(s), nil
		}
		return "", fmt.Errorf("%q at %s is not a string", key, where)
	}
	if m.has("^->") {
		s, err := str("^->")
		return &Object{Kind: KDivertTarget, Target: s}, err
	}
	if m.has("^var") {
		s, err := str("^var")
		if err != nil {
			return nil, err
		}
		o := &Object{Kind: KVarPointer, Text: s, Int: -1}
		if ci, ok := m.get("ci"); ok {
			if o.Int, err = jsonInt(ci); err != nil {
				return nil, fmt.Errorf("ci at %s: %w", where, err)
			}
		}
		return o, nil
	}
	for ck, key := range callKeys {
		if !m.has(key) {
			continue
		}
		s, err := str(key)
		if err != nil {
			return nil, err
		}
		o := &Object{Kind: KDivert, Cond: m.has("c"), Call: CallKind(ck)}
		if m.has("var") {
			o.Var, o.Text = true, s
		} else {
			o.Target = s
		}
		if o.Call == CallExternal {
			if ex, ok := m.get("exArgs"); ok {
				n, err := jsonInt(ex)
				if err != nil {
					return nil, fmt.Errorf("exArgs at %s: %w", where, err)
				}
				o.ExArgs = int32(n) // jsonInt takes only 32-bit numbers
			}
		}
		return o, nil
	}
	if m.has("*") {
		s, err := str("*")
		if err != nil {
			return nil, err
		}
		o := &Object{Kind: KChoice, Target: s, Flags: ChoiceOnceOnly, body: &body{}}
		if f, ok := m.get("flg"); ok {
			if o.Flags, err = jsonInt(f); err != nil {
				return nil, fmt.Errorf("flg at %s: %w", where, err)
			}
		}
		return o, nil
	}
	if m.has("VAR?") {
		s, err := str("VAR?")
		return &Object{Kind: KVarRef, Text: s}, err
	}
	if m.has("CNT?") {
		s, err := str("CNT?")
		return &Object{Kind: KCountRef, Target: s}, err
	}
	for _, key := range []string{"VAR=", "temp="} {
		if !m.has(key) {
			continue
		}
		s, err := str(key)
		return &Object{Kind: KAssign, Text: s, Global: key == "VAR=", NewDecl: !m.has("re")}, err
	}
	if m.has("#") {
		s, err := str("#")
		return &Object{Kind: KTag, Text: s}, err
	}
	if m.has("list") {
		return &Object{Kind: KList}, nil
	}
	return nil, fmt.Errorf("unknown object token at %s (keys %s)", where, strings.Join(m.keys, ", "))
}

func jsonInt(v any) (int, error) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, fmt.Errorf("%v is not an integer", v)
	}
	i, err := strconv.ParseInt(string(n), 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s is not a 32-bit integer", n)
	}
	return int(i), nil
}

// jsonObject is a JSON object with its keys in file order. A repeated key
// keeps its first place and its last value.
type jsonObject struct {
	keys []string
	vals []any
	idx  map[string]int // key → place, made once there are mapKeys keys
}

// mapKeys is the number of keys from which an object keeps a map of
// them; smaller ones, nearly all, are searched in order.
const mapKeys = 8

// find is the place of key k, or -1.
func (o *jsonObject) find(k string) int {
	if o.idx != nil {
		if i, ok := o.idx[k]; ok {
			return i
		}
		return -1
	}
	for i, key := range o.keys {
		if key == k {
			return i
		}
	}
	return -1
}

func (o *jsonObject) get(k string) (any, bool) {
	if i := o.find(k); i >= 0 {
		return o.vals[i], true
	}
	return nil, false
}

func (o *jsonObject) has(k string) bool {
	_, ok := o.get(k)
	return ok
}

func (o *jsonObject) set(k string, v any) {
	if i := o.find(k); i >= 0 {
		o.vals[i] = v
		return
	}
	if o.idx == nil && len(o.keys)+1 >= mapKeys {
		o.idx = make(map[string]int, mapKeys*2)
		for i, key := range o.keys {
			o.idx[key] = i
		}
	}
	if o.idx != nil {
		o.idx[k] = len(o.keys)
	}
	o.keys, o.vals = append(o.keys, k), append(o.vals, v)
}

// decodeJSON decodes one JSON value, keeping object key order: objects
// become *jsonObject, arrays []any, numbers json.Number.
func decodeJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := decodeValue(dec, 0)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("text after the JSON value")
	}
	return v, nil
}

// maxDepth bounds nesting, so a hostile file cannot exhaust the stack.
const maxDepth = 1000

func decodeValue(dec *json.Decoder, depth int) (any, error) {
	if depth > maxDepth {
		return nil, errors.New("JSON nested too deeply")
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '[':
			arr := []any{}
			for dec.More() {
				v, err := decodeValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return arr, nil
		case '{':
			obj := &jsonObject{}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, ok := kt.(string)
				if !ok {
					return nil, errors.New("object key is not a string")
				}
				v, err := decodeValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				obj.set(k, v)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return obj, nil
		}
		return nil, fmt.Errorf("unexpected %v", t)
	default:
		return tok, nil
	}
}
