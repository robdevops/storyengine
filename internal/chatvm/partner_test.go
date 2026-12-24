package chatvm_test

import (
	"testing"

	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
)

// TestPartner: the partner's name is the constant that both the code
// that sets up a line and the chapters load, the one the window's
// coroutines load where there are two; none if that doesn't say, or the
// code has no such constant.
func TestPartner(t *testing.T) {
	for v, want := range []string{"", chatvmtest.PartnerName, chatvmtest.PartnerName, ""} {
		if got := chatvmtest.Build(t, chatvmtest.Options{Partner: v}).G.Partner; got != want {
			t.Errorf("game %d: partner %q, want %q", v, got, want)
		}
	}
}
