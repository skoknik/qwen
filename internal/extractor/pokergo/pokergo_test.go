package pokergo

import (
	"net/url"
	"testing"
)

func TestPokerGOAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.pokergo.com/videos/wsop-main-event-final-table")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"data":{"title":"WSOP Main Event Final Table","description":"Championship coverage","duration":7200,"thumbnail":"https://cdn.pokergo.com/p.jpg","hls_url":"https://cdn.pokergo.com/wsop.m3u8"}}`
	info, err := ParseVideoJSON(raw, "wsop-main-event-final-table", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "WSOP Main Event Final Table" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
