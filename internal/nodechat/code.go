package nodechat

import "strings"

// Code is how the game makes the code it gives at the story's end, which
// tells the studio's next game how this one went: each Fact a 1 or a 0,
// so many of them together a letter.
type Code struct {
	Format  string // the code, with "{0}" for its letters
	Size    int    // how many facts make a letter
	Facts   []Fact
	Letters map[string]string // by their facts: "01101"
}

// Fact is one thing a Code tells.
type Fact struct {
	Kind FactKind
	Ref  string
}

// FactKind is what a Fact asks, as the game numbers it.
type FactKind int

const (
	factCondition FactKind = iota + 1 // whether Ref is remembered
	factNode                          // whether the node Ref, CHAPTER_ID, was played
	factOther                         // what the story doesn't know, or a constant
)

// Bounds of what is read as a Code.
const (
	maxFacts    = 10000
	maxFactSize = 16
)

// code reads how the game makes its code from o, which holds references
// to what is asked and to the letters.
func (r *reader) code(o *object) {
	v, err := r.decode(o)
	if err != nil {
		return
	}
	facts, letters := r.at(o.key.f, field(v, "mainRemembers").PPtr), r.at(o.key.f, field(v, "serialStringMngr").PPtr)
	if facts == nil || letters == nil {
		return
	}
	fv, err := r.decode(facts)
	lv, err2 := r.decode(letters)
	if err != nil || err2 != nil {
		return
	}
	c := &Code{Format: str(v, "serializationFormat"), Size: int(num(lv, "possibilitiesToCover")), Letters: map[string]string{}}
	for _, x := range field(fv, "toRemember").Items {
		if k := FactKind(num(x, "type")); k != 0 {
			c.Facts = append(c.Facts, Fact{Kind: k, Ref: str(x, "reference")})
		}
	}
	for _, x := range field(lv, "possibilityConversionList").Items {
		if k := str(x, "poss"); c.Letters[k] == "" {
			c.Letters[k] = string(rune(num(x, "rep")))
		}
	}
	if n := len(c.Facts); c.Size < 1 || c.Size > maxFactSize || n == 0 || n > maxFacts || n%c.Size != 0 || !strings.Contains(c.Format, "{0}") {
		return // (the game gives none either)
	}
	r.g.Code = c
}

// codeWords go before the code, in each of spotLangs.
var codeWords = []string{"Your code for the next game. Keep it safe:", "Dein Code für das nächste Spiel. Bewahre ihn gut auf:", "Seu código para o próximo jogo. Guarde-o bem:", "Ваш код для следующей игры. Сохраните его:", "Tu código para el próximo juego. Guárdalo bien:", "Il tuo codice per il prossimo gioco. Conservalo bene:", "Ton code pour le prochain jeu. Conserve-le bien :", "다음 게임에서 쓸 코드예요. 잘 보관하세요:", "Twój kod do następnej gry. Zachowaj go:", "次のゲームで使うコードです。大切に保管してください："}

// code is the game's code for what the play remembers, "" if it has none.
// Anything not known here, purchases included, counts as 0.
func (m *machine) code() string {
	c := m.e.g.Code
	if c == nil {
		return ""
	}
	var letters, bits strings.Builder
	for _, f := range c.Facts {
		var yes bool
		switch f.Kind {
		case factCondition:
			_, yes = m.s.get(f.Ref)
		case factNode:
			_, yes = m.s.get("\x02" + f.Ref)
		case factOther:
			yes = strings.Contains(f.Ref, "True") || strings.Contains(f.Ref, "true")
		}
		if yes {
			bits.WriteByte('1')
		} else {
			bits.WriteByte('0')
		}
		if bits.Len() == c.Size {
			letters.WriteString(c.Letters[bits.String()])
			bits.Reset()
		}
	}
	return strings.ReplaceAll(c.Format, "{0}", letters.String())
}

// giveCode posts the game's code at the story's end, if it has one, as
// text to copy.
func (m *machine) giveCode() {
	if c := m.code(); c != "" {
		if !strings.Contains(c, "`") {
			c = "`" + c + "`"
		}
		m.own(m.ours(codeWords) + "\n" + c)
	}
}
