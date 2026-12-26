package arnes

import (
	"net/url"
	"testing"
)

func TestArnesAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://video.arnes.si/watch/a1234567890")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"data":{"title":"Predavanje UL","description":"Akademski posnetek","duration":3120,"thumbnailUrl":"https://video.arnes.si/t.jpg","media":[{"url":"https://video.arnes.si/media/a1234567890_720.mp4","width":1280,"height":720}]}}`
	info, err := ParseAssetJSON(raw, "a1234567890", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Predavanje UL" || len(info.Formats) != 1 || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
