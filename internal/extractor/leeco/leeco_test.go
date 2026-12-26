package leeco

import (
	"net/url"
	"testing"
)

func TestLeEcoAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.le.com/ptv/vplay/22005890.html")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"msgs":{"playurl":{"title":"LeEco Episode","duration":2600,"pic":"https://i1.letvimg.com/p.jpg","domain":["https://cdn.le.com"],"dispatch":{"1080p":["/play/22005890.m3u8"]}}}}`
	info, err := ParsePlayJSON(raw, "22005890", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "LeEco Episode" || len(info.Formats) != 1 || info.Formats[0].URL != "https://cdn.le.com/play/22005890.m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
