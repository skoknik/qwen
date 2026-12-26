package adultswim

import (
	"net/url"
	"testing"
)

func TestAdultSwimParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.adultswim.com/videos/rick-and-morty/pilot")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL adultswim.com/videos/<show>/<episode>")
	}
	raw := []byte(`{"data":{"video":{"id":"as777","title":"Pilot","duration":1340.2,"streams":{"hls":"https://as-vod.akamaized.net/as777/master.m3u8"}}}}`)
	info, err := ParseVideoJSON(raw, "pilot", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Pilot" || info.Duration != 1340 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
