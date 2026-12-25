package main

import (
	"os"
	"strings"
	"testing"
)

// The web player embeds fonts, and a port of ink's runtime, so it
// carries their licences whole.
func TestWebPlayerCarriesLicences(t *testing.T) {
	page, err := os.ReadFile("web/player.html")
	if err != nil {
		t.Fatal(err)
	}
	for id, file := range map[string]string{"ofl": "web/OFL.txt", "inklicence": "internal/ink/LICENSE"} {
		licence, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(page), "<script type=\"text/plain\" id=\""+id+"\">\n"+string(licence)+"</script>") {
			t.Errorf("web/player.html does not hold %s word for word", file)
		}
	}
}
