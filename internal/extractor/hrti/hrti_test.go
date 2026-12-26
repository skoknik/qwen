package hrti

import (
	"net/url"
	"testing"
)

func TestHRTiAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://hrti.hrt.hr/video/show/2181385")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Dnevnik HRT","description":"Večernje vijesti","duration":1800,"thumbnail":"https://cdn.hrt.hr/t.jpg","hls_url":"https://cdn.hrt.hr/2181385.m3u8"}`
	info, err := ParseVideoJSON(raw, "2181385", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Dnevnik HRT" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
