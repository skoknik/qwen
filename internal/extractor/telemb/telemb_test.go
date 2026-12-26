package telemb

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.telemb.be/article/mons-festival-reportage")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.telemb.be/emissions")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseArticleJSON(t *testing.T) {
	raw := `{"id":"tmb44","title":"Mons Festival","duration":240,"hls":"https://cdn.telemb.be/tmb44.m3u8"}`
	info, err := ParseArticleJSON(raw, "mons-festival-reportage", "https://www.telemb.be/article/mons-festival-reportage")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "tmb44" || info.Title != "Mons Festival" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseArticleJSON(`{}`, "x", "https://www.telemb.be"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
