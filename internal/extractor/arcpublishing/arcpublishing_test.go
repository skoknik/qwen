package arcpublishing

import (
	"net/url"
	"testing"
)

func TestArcPublishingAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://goldfish.arcpublishing.com/v1/video/11223344-5566-7788-99aa-bbccddeeff00")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Arc Publishing")
	}
	payload := []byte(`{"_id":"11223344-5566-7788-99aa-bbccddeeff00","duration":240000,"headlines":{"basic":"Arc News Report"},"promo_image":{"url":"https://arc.com/p.jpg"},"streams":[{"stream_type":"hls","url":"https://cdn.arcpublishing.com/master.m3u8","width":1920,"height":1080}]}`)
	info, err := ParseVideoJSON(payload, "11223344-5566-7788-99aa-bbccddeeff00", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Arc News Report" || info.Duration != 240 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
