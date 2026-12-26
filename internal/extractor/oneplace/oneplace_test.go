package oneplace

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.oneplace.com/ministries/daily-hope/listen/morning-message-904512.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.oneplace.com/ministries/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseBroadcastJSON(t *testing.T) {
	raw := `{"title":"Morning Message","duration":1680,"audio_url":"https://cdn.oneplace.com/904512.mp3"}`
	info, err := ParseBroadcastJSON(raw, "904512", "https://www.oneplace.com/ministries/daily-hope/listen/morning-message-904512.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Morning Message" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseBroadcastJSON(`{}`, "x", "https://www.oneplace.com"); err == nil {
		t.Fatal("expected error for missing audio_url")
	}
}
