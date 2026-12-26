package picarto

import (
	"net/url"
	"testing"
)

func TestPicartoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://picarto.tv/ArtStudioLive")
	if !e.Accept(u) {
		t.Fatal("expected Picarto URL to be accepted")
	}
	raw := []byte(`{"channel":{"name":"ArtStudioLive","title":"Character Concept Painting","online":true},"streamUrl":"https://edge1.picarto.tv/hls/ArtStudioLive/index.m3u8"}`)
	info, err := ParseChannelJSON(raw, "ArtStudioLive", u.String())
	if err != nil {
		t.Fatalf("ParseChannelJSON error: %v", err)
	}
	if info.Title != "Character Concept Painting" || !info.IsLive {
		t.Fatalf("unexpected info: %+v", info)
	}
}
