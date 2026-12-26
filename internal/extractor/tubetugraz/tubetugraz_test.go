package tubetugraz

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tube.tugraz.at/paella/ui/watch.html?id=12345678-aaaa-bbbb-cccc-1234567890ab")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://tube.tugraz.at/portal/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEpisodeJSON(t *testing.T) {
	raw := `{"title":"Linear Algebra","presenter":"Prof. Mueller","duration":5100,"tracks":[{"url":"https://tube.tugraz.at/track1.mp4","type":"presenter/delivery"}]}`
	info, err := ParseEpisodeJSON(raw, "12345678", "https://tube.tugraz.at/paella/ui/watch.html?id=12345678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Prof. Mueller" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEpisodeJSON(`{}`, "x", "https://tube.tugraz.at"); err == nil {
		t.Fatal("expected error for empty tracks")
	}
}
