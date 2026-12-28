package story

import (
	"encoding/json"
	"maps"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
)

// Counts contains no story text, identifiers or individual paths.
type Counts struct {
	Runs         int `json:"runs"`
	Reached      int `json:"reached"`
	Listed       int `json:"listed"`
	Errors       int `json:"errors"`
	Stuck        int `json:"stuck"`
	NeverOffered int `json:"never_offered"`
	// Engine is, for an engine story, each of its Engine's counters
	// (RunResult.Counts) over the runs, by name; zero for a story of
	// passages, whose JSON then has no such field.
	Engine EngineCounts `json:"engine,omitzero"`
}

// EngineCount is one engine counter over a playthrough's runs: its sum,
// and the least and most one run had, a run without it having 0.
type EngineCount struct {
	Sum int `json:"sum"`
	Min int `json:"min"`
	Max int `json:"max"`
}

// EngineCounts are engine counters by name. They are kept as their JSON,
// with names in order, so that Counts stay comparable with ==; the zero
// EngineCounts has none.
type EngineCounts struct{ text string }

// MakeEngineCounts is EngineCounts of m; zero if m is empty.
func MakeEngineCounts(m map[string]EngineCount) EngineCounts {
	if len(m) == 0 {
		return EngineCounts{}
	}
	b, _ := json.Marshal(m) // a map's keys are written in order
	return EngineCounts{text: string(b)}
}

// Map is the counters by name; nil for none.
func (c EngineCounts) Map() map[string]EngineCount {
	if c.text == "" {
		return nil
	}
	var m map[string]EngineCount
	_ = json.Unmarshal([]byte(c.text), &m) // written by MakeEngineCounts
	return m
}

// IsZero reports whether c has no counters.
func (c EngineCounts) IsZero() bool { return c.text == "" }

// MarshalJSON writes c as an object of counters by name.
func (c EngineCounts) MarshalJSON() ([]byte, error) {
	if c.text == "" {
		return []byte("{}"), nil
	}
	return []byte(c.text), nil
}

// UnmarshalJSON reads an object of counters by name.
func (c *EngineCounts) UnmarshalJSON(b []byte) error {
	var m map[string]EngineCount
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	*c = MakeEngineCounts(m)
	return nil
}

// Identify each link by where it is written: the passage, which may be
// one others show with <<display>>, and its place among that passage's
// own links and macros. Two buttons can lead to the same place, or one
// can have random targets. A passage shown from many is counted once.
// A passage whose pieces can't be traced to where they are written
// counts them by its own pieces, as played: such sites are marked
// played, so they never share a key with ones counted where written.
type choiceSite struct {
	passage     string
	piece, link int
	played      bool
}
type simulation struct {
	rng     *rand.Rand
	random  bool
	unseen  map[choiceSite]bool
	origins siteOrigins
	chat    *chatShow // a story in the chat format's
}

// siteOrigins is, by passage, where each piece of it as played, with
// the passages it shows, was written; made as asked for.
type siteOrigins map[string][]choiceSite

// The marks around a passage expandMarked shows: control characters no
// story has, so they never meet its text.
const (
	shownStart = "\x0e" // then the passage's name, then shownName
	shownName  = "\x0f"
	shownEnd   = shownStart + shownName
)

// shownMark finds those marks in a piece's text.
var shownMark = regexp.MustCompile(shownStart + "([^" + shownName + "]*)" + shownName)

// expandMarked is expand, with each passage shown marked around.
func (s *Story) expandMarked(body string, depth int) string {
	if !strings.Contains(body, "display") {
		return body
	}
	return displayMacro.ReplaceAllStringFunc(body, func(m string) string {
		p := s.Passages[displayName(displayMacro.FindStringSubmatch(m)[1])]
		if p == nil || depth >= maxDisplay {
			return ""
		}
		return shownStart + p.Name + shownName + s.expandMarked(p.Body, depth+1) + shownEnd
	})
}

// site is the choice site of link j of piece i of passage p as played.
func (o siteOrigins) site(s *Story, p *Passage, i, j int) choiceSite {
	at, ok := o[p.Name]
	if !ok {
		at = s.originsOf(p)
		if o != nil {
			o[p.Name] = at
		}
	}
	if i < len(at) && at[i].passage != "" {
		return choiceSite{passage: at[i].passage, piece: at[i].piece, link: j}
	}
	return choiceSite{passage: p.Name, piece: i, link: j, played: true}
}

// originsOf is, for each piece of p as played, the passage it is
// written in and its place among that passage's own links and macros;
// nil, for each piece to stand for itself, if the marks change how the
// body splits.
func (s *Story) originsOf(p *Passage) []choiceSite {
	plain := splitShared(s.expand(p.Body, 0))
	marked := splitShared(s.expandMarked(p.Body, 0))
	type frame struct {
		passage string
		n       int
	}
	stack := []frame{{passage: p.Name}}
	var placed []choiceSite // each link or macro of marked, in order
	for _, pc := range marked {
		if pc.kind == "text" || pc.kind == "verbatim" {
			for _, m := range shownMark.FindAllStringSubmatch(pc.text, -1) {
				if m[1] == "" {
					stack = stack[:max(len(stack)-1, 1)]
				} else {
					stack = append(stack, frame{passage: m[1]})
				}
			}
			continue
		}
		top := &stack[len(stack)-1]
		placed = append(placed, choiceSite{passage: top.passage, piece: top.n})
		top.n++
	}
	out := make([]choiceSite, len(plain))
	k := 0
	for i, pc := range plain {
		if pc.kind == "text" || pc.kind == "verbatim" {
			continue
		}
		if k >= len(placed) {
			return nil
		}
		out[i] = placed[k]
		k++
	}
	if k != len(placed) {
		return nil
	}
	return out
}

// counting reports whether sim counts the choices offered: a
// playthrough's does, a preview's doesn't.
func (sim *simulation) counting() bool {
	return sim != nil && sim.unseen != nil
}

func (sim *simulation) offered(sites []choiceSite, n int) {
	if sim.counting() {
		for _, site := range sites[:n] {
			delete(sim.unseen, site)
		}
	}
}

// Inventory potential buttons before taking any branches. Exclude
// delays, automatic links, typed inputs and display-only passages.
func (s *Story) choiceSites(origins siteOrigins, reach map[string]bool) map[choiceSite]bool {
	sites := map[choiceSite]bool{}
	for name := range reach {
		p := s.Passages[name]
		if _, end := s.Ending(name); end || p == nil || p == s.Init {
			continue
		}
		// Links in alternate arms of the same if cannot be offered together.
		type arm struct{ start, branch int }
		type candidate struct {
			site   choiceSite
			path   []arm
			worded bool // of a chat story: a button even when alone
		}
		var path []arm
		var plain []candidate
		automatic := false
		var between strings.Builder
		for i, pc := range s.played(p.Body) {
			switch pc.kind {
			case "text", "verbatim":
				between.WriteString(pc.text)
			case "macro":
				op, rest := macroName(pc.text)
				switch op {
				case "if":
					path = append(path, arm{i, i})
				case "else", "elseif":
					if len(path) > 0 {
						path[len(path)-1].branch = i
					}
				case "endif":
					if len(path) > 0 {
						path = path[:len(path)-1]
					}
				case "textinput":
					if in, ok := parseInput(rest); ok && !s.NeverAsk[in.Var] && len(path) == 0 {
						automatic = true
					}
				case "choice":
					if len(path) == 0 {
						automatic = true
					}
					for j, m := range macroOrLink.FindAllStringSubmatch(rest, -1) {
						if m[2] != "" {
							sites[origins.site(s, p, i, j)] = true
						}
					}
				}
			case "link":
				site := origins.site(s, p, i, 0)
				l := parseLink(pc.text)
				if _, delay, _ := delayLink(l.Text); delay {
					if len(path) == 0 {
						automatic = true
					}
					continue
				}
				gap := between.String()
				if s.Joined && (!strings.Contains(gap, "|") || strings.Trim(gap, " \t|") != "") {
					plain = nil
				}
				plain = append(plain, candidate{site, slices.Clone(path), s.chat && l.Text != "" && l.Text != l.Target})
				between.Reset()
				if s.Joined && len(plain) > 1 {
					sites[plain[len(plain)-2].site] = true
					sites[site] = true
				}
			}
		}
		if s.Joined || automatic {
			continue
		}
		for i, a := range plain {
			if a.worded {
				sites[a.site] = true
			}
			for _, b := range plain[:i] {
				if !slices.ContainsFunc(a.path, func(x arm) bool {
					return slices.ContainsFunc(b.path, func(y arm) bool { return x.start == y.start && x.branch != y.branch })
				}) {
					sites[a.site], sites[b.site] = true, true
				}
			}
		}
	}
	return sites
}

// Playthrough runs games in order, each with its own random stream. As
// in a chat, each game starts with the kept variables as the one before
// left them, so endings that need an earlier playthrough can be reached;
// a run can therefore change what later runs are offered.
func (s *Story) Playthrough(seed uint64, runs, limit int) Counts {
	return s.PlaythroughEach(seed, runs, limit, nil)
}

// PlaythroughEach is Playthrough, calling ran, if it isn't nil, with how
// many runs are done after each: for a progress bar.
func (s *Story) PlaythroughEach(seed uint64, runs, limit int, ran func(done int)) Counts {
	if s.Engine != nil {
		return enginePlaythrough(s.Engine, seed, runs, limit, ran)
	}
	c := Counts{Runs: runs}
	ends := map[string]bool{}
	w := s.walk() // once, for both the endings and the choices
	for _, name := range s.endingsIn(w) {
		ends[name] = false
	}
	c.Listed = len(ends)
	origins := siteOrigins{}
	sim := simulation{unseen: s.choiceSites(origins, w.linked), origins: origins}
	kept := Vars{}
	for i := range runs {
		sim.rng = rand.New(rand.NewPCG(seed, uint64(i)))
		end, failed := sim.run(s, limit, kept)
		switch {
		case failed:
			c.Errors++
		case end == "":
			c.Stuck++
		default:
			if seen, listed := ends[end]; listed && !seen {
				ends[end] = true
				c.Reached++
			}
		}
		if ran != nil {
			ran(i + 1)
		}
	}
	c.NeverOffered = len(sim.unseen)
	return c
}

// run plays one game from the start. kept holds the variables the story
// keeps across playthroughs: they are set after StoryInit, as a chat sets
// them, and kept is updated after each passage, a variable left unset
// being dropped from it.
func (sim *simulation) run(s *Story, limit int, kept Vars) (end string, failed bool) {
	vars, visits := Vars{}, Visits{}
	if s.Init != nil {
		if _, err := s.renderAfter(s.Init, vars, visits, nil, "", sim); err != nil {
			return "", true
		}
	}
	for _, k := range s.Kept {
		if x, ok := kept[k]; ok {
			vars[k] = x
		}
	}
	name, prev := s.Start, ""
	for range limit {
		p := s.Passages[name]
		if p == nil {
			return "", true
		}
		visits[name]++
		r, err := s.renderAfter(p, vars, visits, nil, prev, sim)
		if err != nil {
			return "", true
		}
		for _, k := range s.Kept {
			if x, ok := vars[k]; ok {
				kept[k] = x
			} else {
				delete(kept, k)
			}
		}
		next := r.Next
		switch {
		case r.End:
			return name, false
		case r.Input != nil:
			vars[r.Input.Var] = "Alice"
			next = r.Input.Target
		case len(r.Choices) > 0:
			next = r.Choices[sim.rng.IntN(len(r.Choices))].Target
		}
		if !s.Continues(name, next) {
			prev = s.Origin(name)
		}
		name = next
	}
	return "", false
}

// enginePlaythrough is Playthrough for an engine story: each run is
// e.Run with its own random stream, as a story of passages' is, starting
// with the kept variables as the run before left them.
func enginePlaythrough(e Engine, seed uint64, runs, limit int, ran func(done int)) Counts {
	c := Counts{Runs: runs}
	ends := map[string]bool{}
	for _, id := range e.Endings() {
		ends[id] = false
	}
	c.Listed = len(e.Endings())
	unseen := map[string]bool{}
	for _, site := range e.Sites() {
		unseen[site] = true
	}
	kept := Vars{}
	var counts []map[string]int
	for i := range runs {
		r := e.Run(rand.New(rand.NewPCG(seed, uint64(i))), limit, maps.Clone(kept))
		if r.Kept != nil {
			kept = maps.Clone(r.Kept)
		}
		for _, site := range r.Offered {
			delete(unseen, site)
		}
		counts = append(counts, r.Counts)
		switch {
		case r.Err != nil:
			c.Errors++
		case r.Stuck || r.End == "":
			c.Stuck++
		default:
			if seen, listed := ends[r.End]; listed && !seen {
				ends[r.End] = true
				c.Reached++
			}
		}
		if ran != nil {
			ran(i + 1)
		}
	}
	c.NeverOffered = len(unseen)
	total := map[string]EngineCount{}
	for _, run := range counts {
		for k := range run {
			total[k] = EngineCount{}
		}
	}
	for k := range total {
		var n EngineCount
		for i, run := range counts {
			v := run[k]
			n.Sum += v
			if i == 0 || v < n.Min {
				n.Min = v
			}
			if i == 0 || v > n.Max {
				n.Max = v
			}
		}
		total[k] = n
	}
	c.Engine = MakeEngineCounts(total)
	return c
}
