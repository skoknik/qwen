package litv

import (
	"net/url"
	"testing"
)

func TestLiTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.litv.tv/vod/drama/content.do?content_id=VOD00123456")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Taiwanese Drama Ep 1","description":"HD VOD","duration":2800,"fullpath":"https://cdn.litv.tv/VOD00123456/master.m3u8"}`
	info, err := ParseStreamJSON(raw, "VOD00123456", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Taiwanese Drama Ep 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
