package harpodeon

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.harpodeon.com/video/The_Great_Train_Robbery/418208565")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.harpodeon.com/catalog")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseFilmJSON(t *testing.T) {
	raw := `{"title":"The Great Train Robbery","director":"Edwin S. Porter","duration":720,"mp4":"https://cdn.harpodeon.com/418208565.mp4"}`
	info, err := ParseFilmJSON(raw, "418208565", "https://www.harpodeon.com/video/The_Great_Train_Robbery/418208565")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Edwin S. Porter" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseFilmJSON(`{}`, "x", "https://www.harpodeon.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
