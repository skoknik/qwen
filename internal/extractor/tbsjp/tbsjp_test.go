package tbsjp

import (
	"net/url"
	"testing"
)

func TestTBSJPAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://cu.tbs.co.jp/episode/23613_2044134_1000049010")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"23613_2044134","title":"TBS Drama Ep 1","duration":2760,"thumbnail":"https://cu.tbs.co.jp/t.jpg","hlsUrl":"https://cdn.cu.tbs.co.jp/ep1.m3u8"}`)
	info, err := ParseEpisodeJSON(raw, "23613_2044134", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "TBS Drama Ep 1" || info.Duration != 2760 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
