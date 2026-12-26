package usatoday

import (
	"net/url"
	"testing"
)

func TestUSATodayAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.usatoday.com/videos/news/nation/2024/05/12/73456789007/")
	if !e.Accept(u) {
		t.Fatal("expected USA Today URL to be accepted")
	}
	raw := []byte(`{"id":"73456789007","title":"Nation Briefing","duration":115,"hlsUrl":"https://cdn.gannett.com/73456789007/master.m3u8"}`)
	info, err := ParseVideoJSON(raw, "73456789007", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Nation Briefing" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
