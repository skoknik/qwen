package eurosport

import (
	"net/url"
	"testing"
)

func TestEurosportParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.eurosport.com/cycling/tour-de-france/2025/stage-12-finish_vid2145678/video.shtml")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL eurosport.com/..._vid<id>/video.shtml")
	}
	raw := []byte(`{"title":"Stage 12 Finish","duration":245,"hlsUrl":"https://vod.eurosport.com/2145678/master.m3u8"}`)
	info, err := ParseVideoJSON(raw, "2145678", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Stage 12 Finish" || info.Duration != 245 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
