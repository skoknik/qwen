package vodplatform

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://embed.vod-platform.net/Embed/r1234567890")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://vod-platform.net/contact")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEmbedJSON(t *testing.T) {
	raw := `{"title":"Broadcast Stream","duration":1800,"stream_url":"https://cdn.vod-platform.net/stream.m3u8"}`
	info, err := ParseEmbedJSON(raw, "r1234567890", "https://embed.vod-platform.net/Embed/r1234567890")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Broadcast Stream" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEmbedJSON(`{}`, "x", "https://vod-platform.net"); err == nil {
		t.Fatal("expected error for missing stream_url")
	}
}
