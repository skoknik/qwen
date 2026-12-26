package cultureunplugged

import (
	"net/url"
	"testing"
)

func TestCultureUnpluggedAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.cultureunplugged.com/documentary/watch-online/play/53662/the-river")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"The River","synopsis":"Documentary","producer":"CU Films","duration":2400,"largeThumb":"https://cdn.cultureunplugged.com/t.jpg","url":"https://cdn.cultureunplugged.com/53662.mp4"}`
	info, err := ParseMovieJSON(raw, "53662", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "The River" || info.Uploader != "CU Films" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
