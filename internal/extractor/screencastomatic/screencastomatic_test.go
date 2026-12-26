package screencastomatic

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://screenpal.com/watch/c2l6qevR8Z")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://screenpal.com/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseWatchJSON(t *testing.T) {
	raw := `{"title":"Demo Walkthrough","duration":305,"mp4":"https://cdn.screenpal.com/c2l6qevR8Z.mp4"}`
	info, err := ParseWatchJSON(raw, "c2l6qevR8Z", "https://screenpal.com/watch/c2l6qevR8Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Demo Walkthrough" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseWatchJSON(`{}`, "x", "https://screenpal.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
