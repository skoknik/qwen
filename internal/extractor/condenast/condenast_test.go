package condenast

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.wired.com/video/watch/tech-support-astronomy")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true для Wired Video")
	}
}

func TestParseEmbedJSON(t *testing.T) {
	sample := []byte(`{"video":{"id":"65ab1234cd567890ef123456","title":"Astronomer Answers Questions","description":"Tech Support","duration":912,"poster_frame":"https://dwgyu36up6iuz.cloudfront.net/p.jpg","sources":[{"type":"application/x-mpegURL","src":"https://dwgyu36up6iuz.cloudfront.net/master.m3u8"},{"type":"video/mp4","src":"https://dwgyu36up6iuz.cloudfront.net/720.mp4"}]}}`)
	info, err := ParseEmbedJSON(sample, "tech-support-astronomy", "https://www.wired.com/video/watch/tech-support-astronomy")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Astronomer Answers Questions" || len(info.Formats) != 2 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
