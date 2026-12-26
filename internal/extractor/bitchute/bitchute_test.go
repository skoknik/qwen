package bitchute

import (
	"net/url"
	"testing"
)

func TestBitChuteParseMedia(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.bitchute.com/video/AbCdEf123456/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL bitchute.com/video/...")
	}
	raw := []byte(`{"video_id":"AbCdEf123456","video_name":"Demo Video","media_url":"https://seed.bitchute.com/video.mp4"}`)
	info, err := ParseMediaJSON(raw, "AbCdEf123456", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON: %v", err)
	}
	if info.Title != "Demo Video" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp4" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
