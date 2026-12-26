package megaphone

import (
	"net/url"
	"testing"
)

func TestMegaphoneParsePlayerHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://player.megaphone.fm/CAD1234567890")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL player.megaphone.fm/CAD...")
	}
	htmlDoc := `<html><script>var episode = {"uid":"CAD1234567890","title":"Tech Weekly #42","author":"Podcast Network","duration":2145.6,"episodeUrl":"//traffic.megaphone.fm/CAD1234567890.mp3"};</script></html>`
	info, err := ParsePlayerHTML(htmlDoc, "CAD1234567890", u.String())
	if err != nil {
		t.Fatalf("ParsePlayerHTML: %v", err)
	}
	if info.Title != "Tech Weekly #42" || info.Duration != 2145 || len(info.Formats) != 1 || info.Formats[0].URL != "https://traffic.megaphone.fm/CAD1234567890.mp3" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
