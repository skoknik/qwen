package taptap

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.taptap.cn/app/231977")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.taptap.io/top/download")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"data":{"title":"Gameplay Trailer","duration":125,"play_url":"https://video.taptap.cn/231977.mp4"}}`
	info, err := ParseVideoJSON(raw, "231977", "https://www.taptap.cn/app/231977")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Gameplay Trailer" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.taptap.cn"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
