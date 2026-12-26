package msn

import (
	"net/url"
	"testing"
)

func TestMSNAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.msn.com/en-us/video/news/daily-briefing/vi-AA1b2c3d")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для MSN")
	}
	payload := []byte(`{"id":"AA1b2c3d","title":"Daily Briefing","durationSecs":185,"providerName":"MSN News","externalVideoFiles":{"thumbnailUrl":"https://img.msn.com/t.jpg","files":[{"formatCode":"1004","url":"https://cdn.msn.com/AA1b2c3d.m3u8","width":1920,"height":1080}]}}`)
	info, err := ParseDetailJSON(payload, "AA1b2c3d", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Daily Briefing" || info.Duration != 185 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
