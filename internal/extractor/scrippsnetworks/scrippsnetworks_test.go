package scrippsnetworks

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.foodnetwork.com/videos/classic-pasta-sauce-0254891")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.foodnetwork.com/recipes")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Classic Pasta Sauce","duration":320,"hls":"https://cdn.foodnetwork.com/0254891.m3u8"}`
	info, err := ParseVideoJSON(raw, "0254891", "https://www.foodnetwork.com/videos/classic-pasta-sauce-0254891")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Classic Pasta Sauce" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.foodnetwork.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
