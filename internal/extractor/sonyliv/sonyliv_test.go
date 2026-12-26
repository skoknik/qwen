package sonyliv

import (
	"net/url"
	"testing"
)

func TestSonyLIVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.sonyliv.com/shows/shark-tank-india-1700000834")
	if !e.Accept(u) {
		t.Fatal("expected sonyliv URL to be accepted")
	}
	raw := []byte(`{"resultObj":{"src":"https://vod.sonyliv.com/1700000834/master.m3u8","title":"Episode 1","showTitle":"Shark Tank India","duration":2640}}`)
	info, err := ParseVideoJSON(raw, "1700000834", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Episode 1" || info.Series != "Shark Tank India" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
