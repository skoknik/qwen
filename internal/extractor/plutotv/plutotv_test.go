package plutotv

import (
	"net/url"
	"testing"
)

func TestPlutoTVParseVODJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://pluto.tv/en/on-demand/movies/5f1a2b3c4d5e6f708192a3b4/details")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL pluto.tv/.../movies/<24hex>")
	}
	raw := []byte(`{"items":[{"_id":"5f1a2b3c4d5e6f708192a3b4","name":"Space Voyage","duration":6120000,"stitched":{"path":"/stitch/hls/episode/5f1a2b3c4d5e6f708192a3b4/master.m3u8"}}]}`)
	info, err := ParseVODJSON(raw, "5f1a2b3c4d5e6f708192a3b4", u.String())
	if err != nil {
		t.Fatalf("ParseVODJSON: %v", err)
	}
	if info.Title != "Space Voyage" || info.Duration != 6120 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
