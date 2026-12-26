package markiza

import (
	"net/url"
	"testing"
)

func TestMarkizaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://videoarchiv.markiza.sk/video/televizne-noviny/90421-hlavne-spravy")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"details":{"name":"Televízne noviny","description":"Správy dňa","duration":1800,"image":"https://img.markiza.sk/p.jpg"},"playlist":[{"sources":[{"src":"https://cdn.markiza.sk/90421.m3u8","type":"application/x-mpegURL"}]}]}`
	info, err := ParsePlayerJSON(raw, "90421", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Televízne noviny" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
