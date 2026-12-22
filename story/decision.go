package story

import (
	"crypto/sha256"
	"maps"
	"strings"
	"time"
)

// PictureDecision is the suspended part of a rendered passage. It contains
// only the state needed to resume after the player's picture decision.
type PictureDecision struct {
	Position  int
	Line      int
	Body      [sha256.Size]byte
	Variable  string
	Temporary Vars
	Stack     []frame
	Links     []Link
	Groups    []int
	Between   []string
	Input     *Input
	Marked    int
	Open      string
	Said      string
	Beat      time.Duration
	Slow      bool
	Fast      bool
	Cut       bool
	Typing    []Span // a <<typing>>'s, for the next line: nil for none, empty for no wait
}

// RenderInteractive stops at a picture decision before executing the
// rest of the passage. Normal Render is used by static tooling.
func (s *Story) RenderInteractive(p *Passage, v Vars, seen Visits, prev string) (Result, error) {
	return s.renderResult(p, v, seen, nil, prev, nil, true, nil)
}

// PreviewInteractive renders with caller-owned scratch state. It reports
// success only if rendering finishes without a random decision.
func (s *Story) PreviewInteractive(p *Passage, v Vars, seen Visits, prev string) (Result, bool) {
	sim := &simulation{}
	r, err := s.renderResult(p, v, seen, nil, prev, sim, true, nil)
	return r, err == nil && !sim.random
}

// ResumePicture continues after the picture, using the chosen answer and
// the saved evaluation state. Earlier game commands are not run again.
func (s *Story) ResumePicture(p *Passage, v Vars, seen Visits, prev string, decision *PictureDecision, accept bool) (Result, error) {
	if p == nil || decision == nil {
		return Result{}, malformed("missing picture decision", "no suspended picture decision")
	}
	temp := maps.Clone(decision.Temporary)
	if temp == nil {
		temp = Vars{}
	}
	temp[decision.Variable] = 0.0
	if accept {
		temp[decision.Variable] = 1.0
	}
	return s.renderResult(p, v, seen, temp, prev, nil, true, decision)
}

func pictureDecisionVariable(arg string) (string, bool) {
	arg = strings.TrimSpace(arg)
	key, ok := strings.CutPrefix(arg, "_")
	if !ok || key == "" {
		return "", false
	}
	for _, ch := range key {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '_') {
			return "", false
		}
	}
	return key, true
}
