package thestar

import (
	"net/url"
	"testing"
)

func TestTheStarAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.thestar.com/news/gta/2026/transit-update.html")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Toronto Star")
	}
	payload := []byte(`{"id":"6312345678001","name":"Transit Update","duration":180000,"poster":"https://thestar.com/p.jpg","sources":[{"src":"https://cdn.thestar.com/6312345678001.m3u8","type":"application/x-mpegURL"}]}`)
	info, err := ParsePlaybackJSON(payload, "6312345678001", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Transit Update" || info.Duration != 180 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
