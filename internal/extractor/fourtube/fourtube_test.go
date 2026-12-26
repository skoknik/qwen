package fourtube

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.4tube.com/videos/209733/sample-clip")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.4tube.com/channels")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseTokenMapJSON(t *testing.T) {
	raw := `{"720":{"token":"https://cdn.example.invalid/720.mp4"},"1080":{"token":"https://cdn.example.invalid/1080.mp4"}}`
	info, err := ParseTokenMapJSON(raw, "209733", "https://www.4tube.com/videos/209733/sample-clip")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseTokenMapJSON(`{}`, "x", "https://www.4tube.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
