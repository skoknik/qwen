package on24

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://event.on24.com/wcc/r/4123456/ABCDEF123?eventid=4123456")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseEventJSON(t *testing.T) {
	sample := []byte(`{"eventid":"4123456","description":"Cloud Webinar","duration":3600,"hlsUrl":"https://cdn.on24.com/master.m3u8","mediaUrl":"https://cdn.on24.com/720.mp4"}`)
	info, err := ParseEventJSON(sample, "4123456", "https://event.on24.com/wcc/r/4123456?eventid=4123456")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Cloud Webinar" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
