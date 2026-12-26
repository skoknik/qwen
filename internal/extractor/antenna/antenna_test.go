package antenna

import (
	"net/url"
	"testing"
)

func TestAntennaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.antenna.gr/watch/1543210/ant1-news")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"title":"ANT1 News","thumb":"https://www.antenna.gr/t.jpg","duration":2400,"url":"https://cdn.antenna.gr/1543210.m3u8"}`)
	info, err := ParsePlayerJSON(raw, "1543210", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "ANT1 News" || info.Duration != 2400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
