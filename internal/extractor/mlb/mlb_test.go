package mlb

import (
	"net/url"
	"testing"
)

func TestMLBParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.mlb.com/video/ohtani-walk-off-homer")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL mlb.com/video/...")
	}
	raw := []byte(`{"id":"mlb9988","title":"Walk-off Home Run","feeds":[{"playbacks":[{"name":"hlsCloud","url":"https://mlb-cuts-diamond.mlb.com/FORGE/master.m3u8"},{"name":"mp4Avc","url":"https://mlb-cuts-diamond.mlb.com/FORGE/clip.mp4"}]}]}`)
	info, err := ParseVideoJSON(raw, "ohtani-walk-off-homer", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Walk-off Home Run" || len(info.Formats) != 2 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
