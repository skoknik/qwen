package lsm

import (
	"net/url"
	"testing"
)

func TestLSMAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://replay.lsm.lv/lv/ieraksts/ltv/312456/panorama")
	if !e.Accept(u) {
		t.Fatal("expected LSM replay URL to be accepted")
	}
	raw := []byte(`{"id":312456,"title":"Panorāma","description":"Ziņas","duration":1980,"poster":"https://replay.lsm.lv/p/312456.jpg","source":{"hls":"https://vod.lsm.lv/312456/index.m3u8"}}`)
	info, err := ParseEpisodeJSON(raw, "312456", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON error: %v", err)
	}
	if info.Title != "Panorāma" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
