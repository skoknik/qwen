package toutv

import (
	"net/url"
	"testing"
)

func TestTouTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://ici.tou.tv/infoman/s25e01")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"toutv-2501","title":"Infoman S25E01","duration":1320,"imageUrl":"https://images.radio-canada.ca/i.jpg","streamUrl":"https://rcav.akamaized.net/2501.m3u8"}`)
	info, err := ParseEpisodeJSON(raw, "infoman/s25e01", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "toutv-2501" || info.Duration != 1320 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
