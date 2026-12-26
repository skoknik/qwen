package iqiyi

import (
	"net/url"
	"testing"
)

func TestIQiyiParseEpisodeJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.iqiyi.com/v_19rrabc123.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL iqiyi.com/v_...")
	}
	raw := []byte(`{"code":"A00000","data":{"tvId":"19rrabc123","name":"Episode 5","len":2700,"albumName":"Dragon Saga","streams":[{"m3u8":"https://cache.m.iqiyi.com/19rrabc123.m3u8","height":1080,"bid":600}]}}`)
	info, err := ParseEpisodeJSON(raw, "19rrabc123", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON: %v", err)
	}
	if info.Title != "Episode 5" || info.Series != "Dragon Saga" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
