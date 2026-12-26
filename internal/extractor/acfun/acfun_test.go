package acfun

import (
	"net/url"
	"testing"
)

func TestAcFunParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.acfun.cn/v/ac41234567")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL acfun.cn/v/ac<id>")
	}
	htmlDoc := `<html><script>window.videoInfo = {"title":"Anime PV","durationMillis":125000,"user":{"name":"UpMaster"},"currentVideoInfo":{"ksPlayJson":"{\"adaptationSet\":[{\"representation\":[{\"url\":\"https://tx-safety-video.acfun.cn/41234567.m3u8\",\"width\":1920,\"height\":1080,\"avgBitrate\":3000000}]}]}"}};</script></html>`
	info, err := ParseWebpage(htmlDoc, "41234567", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Anime PV" || info.Duration != 125 || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
