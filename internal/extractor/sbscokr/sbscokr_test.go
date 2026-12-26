package sbscokr

import (
	"net/url"
	"testing"
)

func TestSBSCoKRAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://programs.sbs.co.kr/enter/runningman/clip/V2000012345")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"vod":{"info":{"contentid":"V2000012345","title":"Running Man Clip","duration":185,"thumbimg":"https://img.sbs.co.kr/t.jpg"},"source":{"mediasource":{"mediaurl":"https://cdn.sbs.co.kr/V2000012345.m3u8"}}}}`)
	info, err := ParseVodJSON(raw, "V2000012345", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Running Man Clip" || info.Duration != 185 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
