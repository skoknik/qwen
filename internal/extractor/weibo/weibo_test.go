package weibo

import (
	"net/url"
	"testing"
)

func TestWeiboParseStatusJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://weibo.com/1234567890/ObcDefGhi")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL weibo.com/uid/mblogid")
	}
	raw := []byte(`{"idstr":"50123456789","text_raw":"Shanghai night walk","user":{"screen_name":"CityVlogger"},"page_info":{"page_title":"Night Walk","media_info":{"duration":95.2,"playback_list":[{"play_info":{"url":"https://f.video.weibocdn.com/50123456789.mp4","width":1920,"height":1080,"bitrate":2500000}}]}}}`)
	info, err := ParseStatusJSON(raw, "ObcDefGhi", u.String())
	if err != nil {
		t.Fatalf("ParseStatusJSON: %v", err)
	}
	if info.Title != "Night Walk" || info.Uploader != "CityVlogger" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
