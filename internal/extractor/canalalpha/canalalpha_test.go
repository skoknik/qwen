package canalalpha

import (
	"net/url"
	"testing"
)

func TestCanalAlphaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.canalalpha.ch/play/le-journal/episode/24520/journal-du-soir")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Journal du soir","shortDesc":"Actualités régionales","duration":1240,"poster":"https://cdn.canalalpha.ch/p.jpg","video":{"manifests":{"hls":"https://cdn.canalalpha.ch/24520.m3u8"},"mp4":[{"url":"https://cdn.canalalpha.ch/24520.mp4","quality":"720p"}]}}`
	info, err := ParseAPIResponse(raw, "24520", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Journal du soir" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
