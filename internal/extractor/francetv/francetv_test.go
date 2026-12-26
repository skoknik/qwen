package francetv

import (
	"net/url"
	"testing"
)

func TestFranceTVParseK7(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.france.tv/france-2/journal-20h00/12345-edition.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL france.tv/...html")
	}
	raw := []byte(`{"video":{"url":"https://cdn.ftven.fr/master.m3u8","format":"hls"},"meta":{"id":"uuid-1234","title":"Journal 20h","duration":2400}}`)
	info, err := ParseK7JSON(raw, "uuid-1234", u.String())
	if err != nil {
		t.Fatalf("ParseK7JSON: %v", err)
	}
	if info.Title != "Journal 20h" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
