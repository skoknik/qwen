package qingting

import (
	"net/url"
	"testing"
)

func TestQingtingAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.qingting.fm/channels/123456/programs/7890123")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Qingting FM")
	}
	payload := []byte(`{"data":{"id":7890123,"title":"History Episode 1","duration":1800,"cover":"https://pic.qtfm.cn/c.jpg","audio_url":"https://audio.qtfm.cn/7890123.m4a"}}`)
	info, err := ParseProgramJSON(payload, "7890123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "History Episode 1" || info.Duration != 1800 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
