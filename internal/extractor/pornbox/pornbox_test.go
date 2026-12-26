package pornbox

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://pornbox.com/application/watch-page/12345")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://pornbox.com/studios")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseContentJSON(t *testing.T) {
	raw := `{"scene_name":"Sample Scene","runtime":600,"studio":"DemoStudio","medias":[{"url":"https://cdn.example.invalid/1080.mp4","height":1080}]}`
	info, err := ParseContentJSON(raw, "12345", "https://pornbox.com/application/watch-page/12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Scene" || info.Duration != 600 || info.AgeLimit != 18 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseContentJSON(`{}`, "x", "https://pornbox.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
