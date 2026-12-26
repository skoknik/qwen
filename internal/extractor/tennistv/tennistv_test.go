package tennistv

import (
	"net/url"
	"testing"
)

func TestTennisTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tennistv.com/videos/hot-shot-2024")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Tennis TV")
	}
	payload := []byte(`{"id":"hot-shot-2024","title":"ATP Hot Shot","duration":78,"hlsUrl":"https://cdn.tennistv.com/hotshot.m3u8"}`)
	info, err := ParseVideoJSON(payload, "hot-shot-2024", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "ATP Hot Shot" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
