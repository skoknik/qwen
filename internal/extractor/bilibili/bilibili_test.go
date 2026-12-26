package bilibili

import (
	"net/url"
	"testing"
)

func TestBilibiliParsers(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.bilibili.com/video/BV1xx411c7mD")
	if !ext.Accept(u) {
		t.Fatal("должен принимать BV URL Bilibili")
	}

	viewJSON := []byte(`{"code":0,"data":{"bvid":"BV1xx411c7mD","cid":12345,"title":"Bili Test","duration":90,"owner":{"name":"Up"},"stat":{"view":1000,"like":50}}}`)
	info, cid, err := ParseView(viewJSON, "BV1xx411c7mD")
	if err != nil || cid != 12345 || info.Title != "Bili Test" {
		t.Fatalf("ParseView: err=%v cid=%d info=%+v", err, cid, info)
	}

	playJSON := []byte(`{"code":0,"data":{"dash":{"video":[{"id":80,"baseUrl":"https://cdn.bili/v.m4s","bandwidth":2500000,"width":1920,"height":1080,"codecs":"avc1"}],"audio":[{"id":30280,"baseUrl":"https://cdn.bili/a.m4s","bandwidth":192000,"codecs":"mp4a"}]}}}`)
	if err := ParsePlayURL(playJSON, info, nil); err != nil {
		t.Fatalf("ParsePlayURL: %v", err)
	}
	if len(info.Formats) != 2 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданные форматы: %+v", info.Formats)
	}
}
