package startv

import (
	"net/url"
	"testing"
)

func TestStarTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.startv.com.tr/dizi/yali-capkini/bolumler/1-bolum")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Star TV")
	}
	payload := []byte(`{"data":{"title":"1. Bölüm","duration":7200,"flavors":{"hls":"https://cdn.startv.com.tr/ep1.m3u8"}}}`)
	info, err := ParseVideoJSON(payload, "1-bolum", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "1. Bölüm" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
