package xinpianchang

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.xinpianchang.com/a11847350")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.xinpianchang.com/discover")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"data":{"title":"Short Film","duration":240,"resource":{"progressive":[{"url":"https://cdn.xinpianchang.com/1080.mp4","height":1080}]}}}`
	info, err := ParseMediaJSON(raw, "11847350", "https://www.xinpianchang.com/a11847350")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Short Film" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://www.xinpianchang.com"); err == nil {
		t.Fatal("expected error for missing progressive formats")
	}
}
