package kika

import (
	"net/url"
	"testing"
)

func TestKikaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.kika.de/videos/logo-nachrichten-100")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"logo-100","title":"logo! Nachrichten","duration":600,"previewImageUrl":"https://www.kika.de/img.jpg","assets":[{"url":"https://cdn.kika.de/100.mp4","frameHeight":720}]}`)
	info, err := ParseAssetsJSON(raw, "logo-nachrichten-100", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "logo-100" || info.Duration != 600 || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
