package nfhsnetwork

import (
	"net/url"
	"testing"
)

func TestNFHSNetworkAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.nfhsnetwork.com/events/uhsaa/gam29e3a81f22")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"State Basketball Semifinal","description":"Varsity game","thumbnail_url":"https://cdn.nfhsnetwork.com/p.jpg","publishers":[{"broadcasts":[{"video_url":"https://cdn.nfhsnetwork.com/gam29e3a81f22.m3u8"}]}]}`
	info, err := ParseEventJSON(raw, "gam29e3a81f22", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "State Basketball Semifinal" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
