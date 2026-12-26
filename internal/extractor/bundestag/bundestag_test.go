package bundestag

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.bundestag.de/mediathek?videoid=7564321")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseMediaXML(t *testing.T) {
	sample := []byte(`<media><title>Plenarsitzung</title><hlsUrl>https://webtv.bundestag.de/master.m3u8</hlsUrl><streams><stream><quality>720p</quality><url>https://webtv.bundestag.de/720.mp4</url></stream></streams></media>`)
	info, err := ParseMediaXML(sample, "7564321", "https://www.bundestag.de/mediathek?videoid=7564321")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Plenarsitzung" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
