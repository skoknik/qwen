package myspass

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.myspass.de/shows/tvshows/stromberg/Der-Parkplatz--/117/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.myspass.de/shows/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMetaJSON(t *testing.T) {
	raw := `{"title":"Der Parkplatz","format":"Stromberg","duration":1450,"url_flv":"https://cdn.myspass.de/117.mp4"}`
	info, err := ParseMetaJSON(raw, "117", "https://www.myspass.de/shows/tvshows/stromberg/Der-Parkplatz--/117/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Stromberg" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMetaJSON(`{}`, "x", "https://www.myspass.de"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
