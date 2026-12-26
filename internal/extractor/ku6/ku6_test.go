package ku6

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ku6.com/video/detail?id=abc123XYZ")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.ku6.com/index")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"data":{"title":"Street Dance","duration":180,"playUrl":"https://rbv01.ku6.com/abc123XYZ.mp4"}}`
	info, err := ParseVideoJSON(raw, "abc123XYZ", "https://www.ku6.com/video/detail?id=abc123XYZ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Street Dance" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.ku6.com"); err == nil {
		t.Fatal("expected error for missing playUrl")
	}
}
