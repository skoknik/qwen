package washingtonpost

import (
	"net/url"
	"testing"
)

func TestWashingtonPostAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.washingtonpost.com/video/world/2024/05/01/12345678-1234-1234-1234-123456789abc_video.html")
	if !e.Accept(u) {
		t.Fatal("expected Washington Post URL to be accepted")
	}
	raw := []byte(`[{"_id":"12345678-1234-1234-1234-123456789abc","headlines":{"basic":"WaPo Special"},"duration":185000,"streams":[{"url":"https://d2uv.wapo.com/master.m3u8","stream_type":"hls","width":1920,"height":1080}]}]`)
	info, err := ParseVideoJSON(raw, "12345678-1234-1234-1234-123456789abc", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "WaPo Special" || info.Duration != 185 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
