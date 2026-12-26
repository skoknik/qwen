package abcotvs

import (
	"net/url"
	"testing"
)

func TestABCOTVSAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://abc7.com/weather-forecast-update/14812345/")
	if !e.Accept(u) {
		t.Fatal("expected ABC7 URL to be accepted")
	}
	raw := []byte(`{"id":14812345,"title":"Weather Forecast Update","length":180,"m3u8":"https://cdn.abcotvs.com/14812345/master.m3u8"}`)
	info, err := ParseContentJSON(raw, "14812345", u.String())
	if err != nil {
		t.Fatalf("ParseContentJSON error: %v", err)
	}
	if info.Title != "Weather Forecast Update" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
