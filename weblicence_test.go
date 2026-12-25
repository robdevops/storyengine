package main

import (
	"os"
	"strings"
	"testing"
)

// The web player embeds fonts, so it carries their licence whole.
func TestWebPlayerCarriesFontLicence(t *testing.T) {
	page, err := os.ReadFile("web/player.html")
	if err != nil {
		t.Fatal(err)
	}
	licence, err := os.ReadFile("web/OFL.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), "<script type=\"text/plain\" id=\"ofl\">\n"+string(licence)+"</script>") {
		t.Error("web/player.html does not hold web/OFL.txt word for word")
	}
}
