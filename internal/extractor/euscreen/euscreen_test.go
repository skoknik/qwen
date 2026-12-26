package euscreen

import (
	"net/url"
	"testing"
)

func TestEUscreenAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.euscreen.eu/item.html?id=EUS_51112233445566778899AABBCCDDEEFF")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"European Heritage 1965","summary":"Archive reel","provider":"INA","screenshot":"https://cdn.euscreen.eu/t.jpg","videoUrl":"https://cdn.euscreen.eu/clip.mp4"}`
	info, err := ParseItemJSON(raw, "EUS_51112233445566778899AABBCCDDEEFF", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "European Heritage 1965" || info.Uploader != "INA" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
