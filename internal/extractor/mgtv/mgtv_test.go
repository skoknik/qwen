package mgtv

import (
	"net/url"
	"testing"
)

func TestMGTVParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.mgtv.com/b/336727/18765432.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL mgtv.com/b/<cid>/<vid>.html")
	}
	raw := []byte(`{"code":200,"data":{"info":{"title":"Variety Show Ep 3","duration":"3200","series":"Mango Gala"},"stream_domain":["https://disp.titan.mgtv.com"],"stream":[{"name":"1080P","url":"/vod.m3u8?vid=18765432"}]}}`)
	info, err := ParseVideoJSON(raw, "18765432", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Variety Show Ep 3" || info.Duration != 3200 || len(info.Formats) != 1 || info.Formats[0].URL != "https://disp.titan.mgtv.com/vod.m3u8?vid=18765432" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
