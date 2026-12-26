package duoplay

import (
	"net/url"
	"testing"
)

func TestDuoplayAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://duoplay.ee/4312/reporter")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Reporter","synopsis":"Õhtused uudised","duration":2400,"image":"https://cdn.duoplay.ee/p.jpg","manifestUrl":"https://cdn.duoplay.ee/4312.m3u8"}`
	info, err := ParseEpisodeJSON(raw, "4312", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Reporter" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
