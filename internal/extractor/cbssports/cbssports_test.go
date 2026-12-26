package cbssports

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.cbssports.com/nfl/video/week-10-recap/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"id":"cbs-10","title":"Week 10 Recap","description":"NFL highlights","duration":245,"hlsUrl":"https://cdn.cbssports.com/master.m3u8"}`)
	info, err := ParseVideoJSON(sample, "week-10-recap", "https://www.cbssports.com/nfl/video/week-10-recap/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Week 10 Recap" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
