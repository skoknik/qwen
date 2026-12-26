package nytimes

import (
	"net/url"
	"testing"
)

func TestNYTimesParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.nytimes.com/video/world/100000009123456/global-climate-report.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nytimes.com/video/...")
	}
	raw := []byte(`{"headline":"Global Climate Report","summary":"Field report","duration":185000,"byline":"NYT Video","images":[{"url":"images/2025/thumb.jpg"}],"renditions":[{"url":"https://vp.nyt.com/video/100000009123456.m3u8","type":"hls","width":1920,"height":1080,"bitrate":3200000}]}`)
	info, err := ParseVideoJSON(raw, "100000009123456", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Global Climate Report" || info.Duration != 185 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
