package ink

import "strings"

// This file is the output stream of StoryState.cs:427-634: how text,
// newlines and glue are added, and the scans that decide where lines end.

// outKind is the kind of one output stream item.
type outKind uint8

const (
	outText  outKind = iota // a string value: text
	outGlue                 // a glue: glue is its program object
	outBegin                // the "str" command, which starts string evaluation
	outValue                // another value pushed outside evaluation; prints nothing
)

// outItem is one item of the output stream.
type outItem struct {
	kind outKind
	text string
	glue *Object
	val  Value
}

func (it outItem) isNewline() bool { return it.kind == outText && it.text == "\n" }

// isNonWhitespace is StringValue.isNonWhitespace: not a lone newline and
// not only spaces and tabs (so the empty string is whitespace).
func (it outItem) isNonWhitespace() bool {
	if it.kind != outText || it.text == "\n" {
		return false
	}
	return strings.Trim(it.text, " \t") != ""
}

func (it outItem) isRightGlue() bool { return it.kind == outGlue && it.glue.Glue == GlueRight }

// currentText joins the text items (StoryState.cs:120-140).
func (c *core) currentText() string {
	if c.textOK {
		return c.text
	}
	n, items, last := 0, 0, ""
	for _, it := range c.out {
		if it.kind == outText {
			n += len(it.text)
			items++
			last = it.text
		}
	}
	if items <= 1 {
		// One text item, or none, is the text itself: no copy.
		c.text, c.textOK = last, true
		return c.text
	}
	var sb strings.Builder
	sb.Grow(n)
	for _, it := range c.out {
		if it.kind == outText {
			sb.WriteString(it.text)
		}
	}
	c.text, c.textOK = sb.String(), true
	return c.text
}

func (c *core) dirty() { c.textOK = false }

// currentGlueIndex is the index of the last glue after the last control
// command, or -1.
func (c *core) currentGlueIndex() int {
	for i := len(c.out) - 1; i >= 0; i-- {
		switch c.out[i].kind {
		case outGlue:
			return i
		case outBegin:
			return -1
		}
	}
	return -1
}

// endsInNewline is outputStreamEndsInNewline: scanning back to the last
// control command, a newline comes before any non-whitespace text.
func (c *core) endsInNewline() bool {
	for i := len(c.out) - 1; i >= 0; i-- {
		it := c.out[i]
		if it.kind == outBegin {
			break
		}
		if it.kind == outText {
			if it.isNewline() {
				return true
			}
			if it.isNonWhitespace() {
				break
			}
		}
	}
	return false
}

// containsContent is outputStreamContainsContent: any text at all.
func (c *core) containsContent() bool {
	for _, it := range c.out {
		if it.kind == outText {
			return true
		}
	}
	return false
}

// inStringEvaluation reports whether a "str" is open in the output.
func (c *core) inStringEvaluation() bool {
	for i := len(c.out) - 1; i >= 0; i-- {
		if c.out[i].kind == outBegin {
			return true
		}
	}
	return false
}

// openStrings is how many "str"s are open in the output.
func (c *core) openStrings() int {
	n := 0
	for _, it := range c.out {
		if it.kind == outBegin {
			n++
		}
	}
	return n
}

// pushText is PushToOutputStream for a string value.
func (c *core) pushText(s string) {
	if c.tag > 0 && c.tag == 1+c.openStrings() {
		return
	}
	if parts := splitHeadTailWhitespace(s); parts != nil {
		for _, p := range parts {
			c.pushIndividual(outItem{kind: outText, text: p})
		}
		return
	}
	c.pushIndividual(outItem{kind: outText, text: s})
}

// splitHeadTailWhitespace is TrySplittingHeadTailWhitespace
// (StoryState.cs:446-524), with the shipped runtime's bug kept: its tail
// scan is a copy of the head scan, so both scan from the start.
func splitHeadTailWhitespace(v string) []string {
	scan := func() (first, last int) {
		first, last = -1, -1
		for i := 0; i < len(v); i++ {
			switch v[i] {
			case '\n':
				if first == -1 {
					first = i
				}
				last = i
				continue
			case '\t', ' ':
				continue
			}
			break
		}
		return
	}
	num, num2 := scan()
	num3, num4 := scan()
	if num == -1 && num3 == -1 {
		return nil
	}
	var out []string
	n5, n6 := 0, len(v)
	if num != -1 {
		if num > 0 {
			out = append(out, v[:num])
		}
		out = append(out, "\n")
		n5 = num2 + 1
	}
	if num3 != -1 {
		n6 = num4
	}
	if n6 > n5 {
		out = append(out, v[n5:n6])
	}
	if num3 != -1 && num4 > num2 {
		out = append(out, "\n")
		if num3 < len(v)-1 {
			out = append(out, v[num3+1:])
		}
	}
	return out
}

// pushIndividual is PushToOutputStreamIndividual (StoryState.cs:526-568).
func (c *core) pushIndividual(it outItem) {
	add := true
	switch it.kind {
	case outGlue:
		var match *Object
		if it.glue.Glue == GlueLeft {
			match = c.matchRightGlue(it.glue)
		}
		if it.glue.Glue == GlueLeft || it.glue.Glue == GlueBi {
			c.trimNewlines(match)
		}
		add = it.glue.Glue == GlueBi || it.glue.Glue == GlueRight
	case outText:
		if c.currentGlueIndex() != -1 {
			if it.isNewline() {
				c.trimFromExistingGlue()
				add = false
			} else if it.isNonWhitespace() {
				c.removeExistingGlue()
			}
		} else if it.isNewline() && (c.endsInNewline() || !c.containsContent()) {
			add = false
		}
	}
	if add {
		c.out = append(c.out, it)
	}
	c.dirty()
}

// matchRightGlue finds, back to the last control command, the right glue
// in the same container as the left glue g.
func (c *core) matchRightGlue(g *Object) *Object {
	for i := len(c.out) - 1; i >= 0; i-- {
		it := c.out[i]
		if it.isRightGlue() && it.glue.Parent == g.Parent {
			return it.glue
		}
		if it.kind == outBegin {
			break
		}
	}
	return nil
}

// trimNewlines is TrimNewlinesFromOutputStream (StoryState.cs:570-634):
// it removes the text from the earliest trailing newline on, and, given
// the matching right glue, every right glue from it on.
func (c *core) trimNewlines(right *Object) {
	num, num2 := -1, -1
	seen := false
	for i := len(c.out) - 1; i >= 0; i-- {
		it := c.out[i]
		if it.kind == outBegin || it.isNonWhitespace() {
			seen = true
			if right == nil {
				break
			}
			continue
		}
		if right != nil && it.kind == outGlue && it.glue == right {
			num2 = i
			break
		}
		if it.isNewline() && !seen {
			num = i
		}
	}
	if num >= 0 {
		c.out = removeFrom(c.out, num, func(it outItem) bool { return it.kind == outText })
	}
	if right != nil && num2 > -1 {
		c.out = removeFrom(c.out, num2, outItem.isRightGlue)
	}
	c.dirty()
}

// trimFromExistingGlue removes the whitespace and newlines after the
// current glue.
func (c *core) trimFromExistingGlue() {
	c.out = removeFrom(c.out, c.currentGlueIndex(), func(it outItem) bool {
		return it.kind == outText && !it.isNonWhitespace()
	})
	c.dirty()
}

// removeExistingGlue removes every glue back to the last control command.
func (c *core) removeExistingGlue() {
	for i := len(c.out) - 1; i >= 0; i-- {
		if c.out[i].kind == outGlue {
			c.out = append(c.out[:i], c.out[i+1:]...)
		} else if c.out[i].kind == outBegin {
			break
		}
	}
	c.dirty()
}

// removeFrom drops the items from index from on that drop reports.
func removeFrom(out []outItem, from int, drop func(outItem) bool) []outItem {
	keep := out[:from]
	for _, it := range out[from:] {
		if !drop(it) {
			keep = append(keep, it)
		}
	}
	return keep
}
