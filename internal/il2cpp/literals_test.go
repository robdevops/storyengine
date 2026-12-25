package il2cpp_test

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/il2cpp"
	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
)

// TestLiterals: the strings in the code are read, and one placed outside
// the file's strings is passed over.
func TestLiterals(t *testing.T) {
	b := il2cpptest.WithLiterals((&il2cpptest.Meta{}).Bytes(), "one", "", "zwei ü", "three")
	binary.LittleEndian.PutUint32(b[il2cpptest.HeaderSize+3*8:], 1<<30)
	m, err := il2cpp.ReadMetadata(b)
	if err != nil {
		t.Fatal(err)
	}
	if got := slices.Collect(m.Literals()); !slices.Equal(got, []string{"one", "", "zwei ü"}) {
		t.Errorf("literals %q", got)
	}
}
