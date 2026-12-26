package imggaming

import (
	"net/url"
	"testing"
)

func TestIMGGamingAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.imggaming.com/vod/884210")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Championship Match Replay","description":"Full replay","duration":5400,"thumbnailUrl":"https://cdn.imggaming.com/p.jpg","hlsUrl":"https://cdn.imggaming.com/884210.m3u8"}`
	info, err := ParseVODJSON(raw, "884210", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Championship Match Replay" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
