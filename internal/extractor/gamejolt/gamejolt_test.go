package gamejolt

import (
	"net/url"
	"testing"
)

func TestGameJoltAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://gamejolt.com/p/indie-devlog-clip-xyz123")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"payload":{"post":{"leadStr":"Indie Devlog Clip","user":{"display_name":"PixelDev"},"videos":[{"poster_url":"https://m.gjcdn.net/p.jpg","manifests":[{"url":"https://m.gjcdn.net/xyz123.m3u8","type":"hls"}]}]}}}`
	info, err := ParsePostJSON(raw, "indie-devlog-clip-xyz123", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Indie Devlog Clip" || info.Uploader != "PixelDev" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
