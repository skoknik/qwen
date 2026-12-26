package podbayfm

import (
	"net/url"
	"testing"
)

func TestPodbayFMAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://podbay.fm/p/darknet-diaries/e/1712345600")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"episode":{"id":"pb-140","title":"Ep 140","duration":3100,"image":"https://podbay.fm/i.jpg","mediaURL":"https://traffic.megaphone.fm/ep140.mp3"}}`)
	info, err := ParseEpisodeJSON(raw, "1712345600", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "pb-140" || info.Duration != 3100 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
