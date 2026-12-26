package ustudio

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://embed.ustudio.com/embed/D370/UV1234")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://ustudio.com/blog")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseConfigJSON(t *testing.T) {
	raw := `{"videos":[{"name":"Corporate Training","duration":610,"transcodes":[{"url":"https://cdn.ustudio.com/1080.mp4","format":"mp4","height":1080}]}]}`
	info, err := ParseConfigJSON(raw, "UV1234", "https://embed.ustudio.com/embed/D370/UV1234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Corporate Training" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseConfigJSON(`{}`, "x", "https://embed.ustudio.com"); err == nil {
		t.Fatal("expected error for missing videos")
	}
}
