package skeb

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://skeb.jp/@artist_demo/works/12")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://skeb.jp/terms")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseWorkJSON(t *testing.T) {
	raw := `{"body":"Voice Commission","previews":[{"url":"https://cdn.example.invalid/work12.mp3","information":{"duration":45.5,"extension":"mp3","is_audio":true}}]}`
	info, err := ParseWorkJSON(raw, "12", "artist_demo", "https://skeb.jp/@artist_demo/works/12")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Voice Commission" || info.Duration != 45.5 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseWorkJSON(`{}`, "x", "u", "https://skeb.jp"); err == nil {
		t.Fatal("expected error for missing media")
	}
}
