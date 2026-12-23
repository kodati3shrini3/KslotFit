// Tests for the large tombaCat view
package main

// Standard library only
import (
	"image/png" // png reads the picture size
	"os"        // os reads the files
	"strings"   // strings looks for the markup
	"testing"   // testing runs the tests
)

// The page opens and closes the picture without a new script, and the picture is served
func TestTombaCatEnlarge(t *testing.T) {
	// Read the page
	page, err := os.ReadFile("index.html")
	// A missing page fails the test
	if err != nil {
		t.Fatal(err)
	}
	// Opening, closing and the large picture must all be there
	for _, want := range []string{`class="tombazoom" popovertarget="tombabig"`, `popovertargetaction="hide"`, `<div id="tombabig" popover>`, `src="/assets/tombacat-large.png"`, `id="tombacat" src="/assets/tombacat.jpg"`} {
		// One part is missing
		if !strings.Contains(string(page), want) {
			t.Fatalf("index.html lacks %s", want)
		}
	}
	// The server must hand out the file
	if !assetNames["tombacat-large.png"] {
		t.Fatal("the large picture is not served")
	}
	// Open the picture
	f, err := os.Open("assets/tombacat-large.png")
	// A missing picture fails the test
	if err != nil {
		t.Fatal(err)
	}
	// Close it at the end
	defer f.Close()
	// Read only its size
	c, err := png.DecodeConfig(f)
	// It must be the trimmed size
	if err != nil || c.Width != 949 || c.Height != 919 {
		t.Fatalf("wrong large picture: %v %dx%d", err, c.Width, c.Height)
	}
}
