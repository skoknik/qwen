package abematv

import (
	"net/url"
	"testing"
)

func TestAbemaTVParseProgram(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://abema.tv/video/episode/19-174_s1_p1")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL abema.tv/video/episode/...")
	}
	raw := []byte(`{"id":"19-174_s1_p1","episode":{"title":"Episode 1"},"info":{"duration":1440},"playback":{"hls":"https://vod-abematv.akamaized.net/master.m3u8"}}`)
	info, err := ParseProgramJSON(raw, "19-174_s1_p1", u.String())
	if err != nil {
		t.Fatalf("ParseProgramJSON: %v", err)
	}
	if info.Title != "Episode 1" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
