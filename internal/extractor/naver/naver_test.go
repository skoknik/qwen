package naver

import (
	"net/url"
	"testing"
)

func TestNaverParsePlayJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://tv.naver.com/v/41234567")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL tv.naver.com/v/41234567")
	}
	raw := []byte(`{"meta":{"subject":"Seoul Music Stage","user":{"name":"KBS"},"cover":{"source":"https://img.naver.net/cover.jpg"}},"videos":{"list":[{"id":"v1","source":"https://vod.pstatic.net/41234567_1080p.mp4","duration":245.5,"encodingOption":{"name":"1080P","width":1920,"height":1080}}]}}`)
	info, err := ParsePlayJSON(raw, "41234567", u.String())
	if err != nil {
		t.Fatalf("ParsePlayJSON: %v", err)
	}
	if info.Title != "Seoul Music Stage" || info.Duration != 245 || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
