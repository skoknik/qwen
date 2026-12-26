package presstv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.presstv.ir/Detail/2025/02/14/742815/world-report")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.presstv.ir/Live")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseDetailJSON(t *testing.T) {
	raw := `{"title":"World Report","duration":180,"mp4":"https://cdn.presstv.ir/742815.mp4"}`
	info, err := ParseDetailJSON(raw, "742815", "https://www.presstv.ir/Detail/2025/02/14/742815/world-report")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "World Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseDetailJSON(`{}`, "x", "https://www.presstv.ir"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
