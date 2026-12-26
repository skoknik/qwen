package nekohacker

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://nekohacker.com/free-dl/kawaii-future")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://nekohacker.com/profile")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseTrackJSON(t *testing.T) {
	raw := `{"title":"Kawaii Future","artist":"Neko Hacker","duration":198,"audio_url":"https://nekohacker.com/dl/kawaii-future.mp3"}`
	info, err := ParseTrackJSON(raw, "kawaii-future", "https://nekohacker.com/free-dl/kawaii-future")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Kawaii Future" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseTrackJSON(`{}`, "x", "https://nekohacker.com"); err == nil {
		t.Fatal("expected error for missing audio")
	}
}
