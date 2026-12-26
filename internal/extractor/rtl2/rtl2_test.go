package rtl2

import (
	"net/url"
	"testing"
)

func TestRTL2AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rtl2.de/sendungen/grip-das-motormagazin/video/581920")
	if !e.Accept(u) {
		t.Fatal("expected rtl2 URL to be accepted")
	}
	raw := []byte(`{"id":581920,"title":"GRIP Test","duration":940,"hls_url":"https://vod.rtl2.de/581920/master.m3u8"}`)
	info, err := ParseVideoJSON(raw, "581920", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "GRIP Test" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
