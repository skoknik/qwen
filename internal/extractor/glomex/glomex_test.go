package glomex

import (
	"net/url"
	"testing"
)

func TestGlomexAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://player.glomex.com/integration/1/iframe-player.html?playlistId=v-c8abc12345")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Wetterbericht","description":"Tageswetter","duration":125,"image":"https://img.glomex.cloud/p.jpg","source":{"hls":"https://cdn.glomex.cloud/v-c8abc12345.m3u8"}}`
	info, err := ParseContentJSON(raw, "v-c8abc12345", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Wetterbericht" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
