package amcnetworks

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.amc.com/videos/season-preview--1056789")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseContentJSON(t *testing.T) {
	sample := []byte(`{"data":{"id":"1056789","title":"Season Preview","description":"Official sneak peek","duration":140,"streamUrl":"https://cdn.amcn.com/master.m3u8"}}`)
	info, err := ParseContentJSON(sample, "season-preview--1056789", "https://www.amc.com/videos/season-preview--1056789")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Season Preview" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
