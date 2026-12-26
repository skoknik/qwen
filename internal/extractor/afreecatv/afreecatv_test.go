package afreecatv

import (
	"net/url"
	"testing"
)

func TestAfreecaTVParseVOD(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://vod.sooplive.co.kr/player/11223344")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL vod.sooplive.co.kr/player/...")
	}
	raw := []byte(`{"data":{"title":"Live Replay","bj_nick":"StreamerKR","total_file_duration":3600000,"files":[{"file":"https://vod-cdn.sooplive.co.kr/11223344.m3u8"}]}}`)
	info, err := ParseVODJSON(raw, "11223344", u.String())
	if err != nil {
		t.Fatalf("ParseVODJSON: %v", err)
	}
	if info.Uploader != "StreamerKR" || info.Duration != 3600 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
