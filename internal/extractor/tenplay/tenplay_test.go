package tenplay

import (
	"net/url"
	"testing"
)

func TestTenPlayParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://10play.com.au/masterchef/episodes/season-16/episode-1/tpv240422abcde")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL 10play.com.au/.../tpv...")
	}
	raw := []byte(`{"altId":"tpv240422abcde","title":"Episode 1","subtitle":"MasterChef","duration":3900,"hlsUrl":"https://cdn.10play.com.au/tpv240422abcde/master.m3u8"}`)
	info, err := ParseVideoJSON(raw, "tpv240422abcde", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Episode 1" || info.Series != "MasterChef" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
