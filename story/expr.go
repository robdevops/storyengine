package story

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
)

// Vars are a playthrough's variables, by name without the $: each value a
// float64 or a string, as JSON keeps them. A variable not set is 0.
type Vars map[string]any

// Visits are the times each passage has been entered in a playthrough,
// by name, the passage being played included.
type Visits map[string]int

// env is what an expression reads: the playthrough's variables, the
// passage's temporary ones (_name), which last until the next passage, and
// the visits, with the passage visited() alone counts.
type env struct {
	vars, temp Vars
	seen       Visits
	here       string
}

// node is a parsed expression.
type node interface {
	eval(e env) any
}

type (
	lit    struct{ val any }
	varRef struct {
		name string
		temp bool // _name, not $name
	}
	unary struct {
		op string
		x  node
	}
	binary struct {
		op   string
		l, r node
	}
	visited struct{ name string } // visited("name"), or visited(): the passage played
	either  struct{ args []node } // either(a, b, …): one of them, at random
	random  struct{ lo, hi node } // random(a, b): a whole number from a to b, at random
)

func (n random) eval(e env) any {
	lo, hi := math.Round(num(n.lo.eval(e))), math.Round(num(n.hi.eval(e)))
	if hi < lo {
		lo, hi = hi, lo
	}
	if hi-lo > 1e9 {
		return lo
	}
	return lo + float64(rand.IntN(int(hi-lo)+1))
}

func (n lit) eval(env) any { return n.val }

// set reports whether the variable has been set.
func (n varRef) set(e env) bool {
	v := e.vars
	if n.temp {
		v = e.temp
	}
	_, ok := v[n.name]
	return ok
}

func (n varRef) eval(e env) any {
	v := e.vars
	if n.temp {
		v = e.temp
	}
	if x, ok := v[n.name]; ok {
		return x
	}
	return 0.0
}

func (n visited) eval(e env) any {
	if n.name == "" {
		return float64(e.seen[e.here])
	}
	return float64(e.seen[n.name])
}

func (n either) eval(e env) any { return n.args[rand.IntN(len(n.args))].eval(e) }

func (n unary) eval(e env) any {
	x := n.x.eval(e)
	switch n.op {
	case "not":
		return boolVal(!truthy(x))
	case "-":
		return -num(x)
	}
	return x
}

func (n binary) eval(e env) any {
	switch n.op {
	case "and":
		return boolVal(truthy(n.l.eval(e)) && truthy(n.r.eval(e)))
	case "or":
		return boolVal(truthy(n.l.eval(e)) || truthy(n.r.eval(e)))
	}
	l, r := n.l.eval(e), n.r.eval(e)
	switch n.op {
	case "==":
		return boolVal(equal(l, r))
	case "!=":
		return boolVal(!equal(l, r))
	case "<", "<=", ">", ">=":
		c := compare(l, r)
		return boolVal(n.op == "<" && c < 0 || n.op == "<=" && c <= 0 || n.op == ">" && c > 0 || n.op == ">=" && c >= 0)
	case "+":
		if ls, ok := l.(string); ok {
			return ls + Format(r)
		}
		if rs, ok := r.(string); ok {
			return Format(l) + rs
		}
		return num(l) + num(r)
	case "-":
		return num(l) - num(r)
	case "*":
		return num(l) * num(r)
	case "/":
		if d := num(r); d != 0 {
			return num(l) / d
		}
		return 0.0
	case "%":
		if d := num(r); d != 0 {
			return math.Mod(num(l), d)
		}
		return 0.0
	}
	return 0.0
}

// boolVal is a condition's result as a value: 1 or 0.
func boolVal(b bool) any {
	if b {
		return 1.0
	}
	return 0.0
}

// truthy reports whether x counts as true: a number not 0, a string not "".
func truthy(x any) bool {
	switch x := x.(type) {
	case string:
		return x != "" && x != "false"
	case float64:
		return x != 0
	}
	return false
}

// num is x as a number: a string that reads as one, else 0.
func num(x any) float64 {
	switch x := x.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	}
	return 0
}

// equal compares as numbers when both are, else as text.
func equal(a, b any) bool {
	_, as := a.(string)
	_, bs := b.(string)
	if !as && !bs {
		return num(a) == num(b)
	}
	return Format(a) == Format(b)
}

// compare orders as numbers when both are, else as text.
func compare(a, b any) int {
	_, as := a.(string)
	_, bs := b.(string)
	if !as && !bs {
		x, y := num(a), num(b)
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	return strings.Compare(Format(a), Format(b))
}

// Format is a value as text shows it: a whole number without decimals.
func Format(x any) string {
	switch x := x.(type) {
	case string:
		return x
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return ""
}

// words maps the word operators to the symbols the parser uses. null
// reads as 0, the value of a variable never set.
var words = map[string]string{
	"is": "==", "eq": "==", "isnot": "!=", "neq": "!=", "gt": ">", "gte": ">=", "lt": "<", "lte": "<=",
	"and": "and", "or": "or", "not": "not", "true": "true", "false": "false", "null": "false", "to": "to",
}

// token is one piece of an expression.
type token struct {
	kind string // "num", "str", "var", "temp", "op", "("/")", ",", "visited", "either", "random"
	text string
	num  float64
	bare bool // a "str" that was a word no expression knows, read as its text
}

// tokenize splits an expression. A lone "=" is kept as "=" for the caller
// to read as assignment or, in a condition, equality.
func tokenize(s string) ([]token, error) {
	var out []token
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t':
			i++
		case c == '"' || c == '\'':
			j := strings.IndexByte(s[i+1:], c)
			if j < 0 {
				return nil, fmt.Errorf("a string with no closing quote")
			}
			out = append(out, token{kind: "str", text: s[i+1 : i+1+j]})
			i += j + 2
		case c == '$' || c == '_':
			j := i + 1
			for j < len(s) && isWordByte(s[j]) {
				j++
			}
			if j == i+1 {
				return nil, fmt.Errorf("a %c with no name", c)
			}
			kind := "var"
			if c == '_' {
				kind = "temp" // a temporary variable, as SugarCube's _name
			}
			out = append(out, token{kind: kind, text: s[i+1 : j]})
			i = j
		case c >= '0' && c <= '9' || c == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9':
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.') {
				j++
			}
			f, err := strconv.ParseFloat(s[i:j], 64)
			if err != nil {
				return nil, fmt.Errorf("a bad number %q", s[i:j])
			}
			out = append(out, token{kind: "num", num: f})
			i = j
		case c == '(' || c == ')' || c == ',':
			out = append(out, token{kind: string(c)})
			i++
		case isWordByte(c):
			j := i
			for j < len(s) && isWordByte(s[j]) {
				j++
			}
			w := strings.ToLower(s[i:j])
			if w == "visited" || w == "either" || w == "random" {
				out = append(out, token{kind: w})
				i = j
				continue
			}
			op, ok := words[w]
			if !ok {
				k := j
				for k < len(s) && strings.IndexByte(" \t", s[k]) >= 0 {
					k++
				}
				if strings.HasPrefix(s[k:], "(") {
					return nil, fmt.Errorf("an unknown function %q", s[i:j])
				}
				// A word no expression knows is its own text, as apps
				// reading Twee have it: <<set $place to home>>.
				out = append(out, token{kind: "str", text: s[i:j], bare: true})
				i = j
				continue
			}
			if op == "==" && w == "is" { // "is not" is !=
				k := i + len(w)
				for k < len(s) && (s[k] == ' ' || s[k] == '\t') {
					k++
				}
				if e := k + 3; e <= len(s) && strings.EqualFold(s[k:e], "not") && (e == len(s) || !isWordByte(s[e])) {
					op, j = "!=", e
				}
			}
			switch op {
			case "true":
				out = append(out, token{kind: "num", num: 1})
			case "false":
				out = append(out, token{kind: "num", num: 0})
			default:
				out = append(out, token{kind: "op", text: op})
			}
			i = j
		default:
			for _, op := range []string{"===", "!==", "==", "!=", ">=", "<=", "&&", "||", "+=", "-=", "*=", "/=", "=", "<", ">", "!", "+", "-", "*", "/", "%"} {
				if strings.HasPrefix(s[i:], op) {
					width := len(op)
					switch op {
					case "===":
						op = "=="
					case "!==":
						op = "!="
					case "&&":
						op = "and"
					case "||":
						op = "or"
					case "!":
						op = "not"
					}
					out = append(out, token{kind: "op", text: op})
					i += width
					goto next
				}
			}
			return nil, fmt.Errorf("an unexpected %q", string(c))
		next:
		}
	}
	return out, nil
}

// isWordByte reports whether c can be part of a name or word.
func isWordByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// parser is a precedence-climbing parser over tokens.
type parser struct {
	toks []token
	i    int
	cond bool // in a condition, a lone "=" is equality
}

// precedence of the binary operators; higher binds tighter.
var precedence = map[string]int{
	"or": 1, "and": 2,
	"==": 3, "!=": 3, "=": 3,
	"<": 4, "<=": 4, ">": 4, ">=": 4,
	"+": 5, "-": 5,
	"*": 6, "/": 6, "%": 6,
}

func (p *parser) peek() *token {
	if p.i < len(p.toks) {
		return &p.toks[p.i]
	}
	return nil
}

func (p *parser) expr(min int) (node, error) {
	l, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t == nil || t.kind != "op" {
			return l, nil
		}
		op := t.text
		if op == "=" && !p.cond {
			return l, nil
		}
		prec, ok := precedence[op]
		if !ok || prec < min {
			return l, nil
		}
		p.i++
		r, err := p.expr(prec + 1)
		if err != nil {
			return nil, err
		}
		if op == "=" {
			op = "=="
		}
		l = binary{op: op, l: l, r: r}
	}
}

func (p *parser) primary() (node, error) {
	t := p.peek()
	if t == nil {
		return nil, fmt.Errorf("an expression that ends too soon")
	}
	p.i++
	switch t.kind {
	case "num":
		return lit{t.num}, nil
	case "str":
		return lit{t.text}, nil
	case "var":
		return varRef{name: t.text}, nil
	case "temp":
		return varRef{name: t.text, temp: true}, nil
	case "visited":
		if c := p.peek(); c == nil || c.kind != "(" {
			return nil, fmt.Errorf("visited with no ()")
		}
		p.i++
		var n visited
		if c := p.peek(); c != nil && c.kind == "str" {
			n.name = strings.TrimSpace(c.text)
			p.i++
		}
		if c := p.peek(); c == nil || c.kind != ")" {
			return nil, fmt.Errorf("visited( with no )")
		}
		p.i++
		return n, nil
	case "random":
		if c := p.peek(); c == nil || c.kind != "(" {
			return nil, fmt.Errorf("random with no ()")
		}
		p.i++
		lo, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		if c := p.peek(); c == nil || c.kind != "," {
			return nil, fmt.Errorf("random( with no second number")
		}
		p.i++
		hi, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		if c := p.peek(); c == nil || c.kind != ")" {
			return nil, fmt.Errorf("random( with no )")
		}
		p.i++
		return random{lo: lo, hi: hi}, nil
	case "either":
		if c := p.peek(); c == nil || c.kind != "(" {
			return nil, fmt.Errorf("either with no ()")
		}
		p.i++
		var n either
		for {
			x, err := p.expr(1)
			if err != nil {
				return nil, err
			}
			n.args = append(n.args, x)
			c := p.peek()
			if c != nil && c.kind == "," {
				p.i++
				continue
			}
			if c == nil || c.kind != ")" {
				return nil, fmt.Errorf("either( with no )")
			}
			p.i++
			return n, nil
		}
	case "(":
		n, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		if c := p.peek(); c == nil || c.kind != ")" {
			return nil, fmt.Errorf("a ( with no )")
		}
		p.i++
		return n, nil
	case "op":
		switch t.text {
		case "not": // binds tighter than any binary operator, as in JavaScript
			x, err := p.primary()
			return unary{op: "not", x: x}, err
		case "-":
			x, err := p.primary()
			return unary{op: "-", x: x}, err
		}
	}
	if t.kind == ")" || t.kind == "," {
		return nil, fmt.Errorf("an unexpected %s", t.kind)
	}
	return nil, fmt.Errorf("an unexpected %q", t.text)
}

// Cond is a parsed condition, as <<if>> and <<elseif>> take.
type Cond struct {
	n      node
	vars   []string // the variables it reads
	visits []string // the passages its visited("name") reads
	bare   []string // the words it reads as their text, perhaps typos
}

// ParseCond parses a condition. A lone "=" is equality, as in many stories.
func ParseCond(s string) (Cond, error) {
	toks, err := tokenize(s)
	if err != nil {
		return Cond{}, err
	}
	p := &parser{toks: toks, cond: true}
	n, err := p.expr(1)
	if err != nil {
		return Cond{}, err
	}
	if p.i != len(toks) {
		return Cond{}, moreAfter("the condition", toks, p.i)
	}
	c := Cond{n: n, vars: readVars(toks), bare: bareWords(toks)}
	for i, t := range toks {
		if t.kind == "visited" && i+2 < len(toks) && toks[i+2].kind == "str" {
			c.visits = append(c.visits, strings.TrimSpace(toks[i+2].text))
		}
	}
	return c, nil
}

// True reports whether the condition holds for v.
func (c Cond) True(v Vars) bool { return truthy(c.n.eval(env{vars: v, temp: Vars{}})) }

// Text is the expression's value for v, as text shows it.
func (c Cond) Text(v Vars) string { return Format(c.n.eval(env{vars: v, temp: Vars{}})) }

// Set is one parsed assignment, as <<set>> takes: $name = expr, $name to
// expr, or $name += -= *= /= expr.
type Set struct {
	Name  string
	Temp  bool // _name: a temporary variable
	op    string
	value node
	vars  []string
	bare  []string // the words it reads as their text, perhaps typos
	fixed string   // how it was read past a typo, as apps reading Twee do; "" for none
}

// ParseSet parses <<set>>'s arguments: one or more assignments, separated
// by ";" or ",".
func ParseSet(s string) ([]Set, error) {
	var out []Set
	for _, part := range splitTop(s) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		toks, err := tokenize(part)
		if err != nil {
			return nil, err
		}
		fixed := ""
		if len(toks) >= 3 && toks[0].bare && toks[1].kind == "op" {
			// name = value, the $ left out: as apps reading Twee have it,
			// the variable $name.
			toks[0] = token{kind: "var", text: toks[0].text}
			fixed = fmt.Sprintf("a variable written without its $, read as $%s", toks[0].text)
		}
		if len(toks) < 3 || toks[0].kind != "var" && toks[0].kind != "temp" || toks[1].kind != "op" {
			return nil, fmt.Errorf("a set that isn't $name = value")
		}
		op := toks[1].text
		switch op {
		case "=", "to", "+=", "-=", "*=", "/=":
		case "==": // a typo apps reading Twee read past: assignment
			op = "="
			if fixed == "" {
				fixed = `"==" read as "="`
			}
		default:
			return nil, fmt.Errorf("a set with %q in place of =", op)
		}
		p := &parser{toks: toks[2:]}
		n, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		if p.i != len(toks)-2 {
			return nil, moreAfter("the value", toks[2:], p.i)
		}
		out = append(out, Set{Name: toks[0].text, Temp: toks[0].kind == "temp", op: op, value: n, vars: readVars(toks[2:]), bare: bareWords(toks[2:]), fixed: fixed})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("an empty set")
	}
	return out, nil
}

// Apply does the assignment in v; a temporary variable's is forgotten.
func (a Set) Apply(v Vars) { a.apply(env{vars: v, temp: Vars{}}) }

func (a Set) apply(e env) {
	x := a.value.eval(e)
	self := varRef{name: a.Name, temp: a.Temp}
	switch a.op {
	case "+=":
		x = binary{op: "+", l: self, r: lit{x}}.eval(e)
	case "-=":
		x = num(self.eval(e)) - num(x)
	case "*=":
		x = num(self.eval(e)) * num(x)
	case "/=":
		x = binary{op: "/", l: self, r: lit{x}}.eval(e)
	}
	if a.Temp {
		e.temp[a.Name] = x
	} else {
		e.vars[a.Name] = x
	}
}

// splitTop splits s at ";" and "," outside quotes and parentheses.
func splitTop(s string) []string {
	var out []string
	depth, start := 0, 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			depth--
		case (c == ';' || c == ',') && depth == 0:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// moreAfter is the error for tokens left over at i, after what: naming
// the word read as text just before, most often the cause, as in
// "def $x".
func moreAfter(what string, toks []token, i int) error {
	if i > 0 && i <= len(toks) && toks[i-1].bare {
		return fmt.Errorf("more after %s: the word %q, read as text, is followed by more", what, toks[i-1].text)
	}
	return fmt.Errorf("more after %s", what)
}

// bareWords is the words toks read as their text; a passage visited()
// names is not one.
func bareWords(toks []token) []string {
	var out []string
	for i, t := range toks {
		if t.bare && (i < 2 || toks[i-2].kind != "visited") {
			out = append(out, t.text)
		}
	}
	return out
}

// readVars is the $variables tokens read; temporary ones are left out.
func readVars(toks []token) []string {
	var out []string
	for _, t := range toks {
		if t.kind == "var" {
			out = append(out, t.text)
		}
	}
	return out
}
