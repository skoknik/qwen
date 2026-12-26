package newsy

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.newsy.com/stories/global-markets-report/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseLDJSON(t *testing.T) {
	sample := []byte(`{"name":"Global Markets","description":"Evening report","contentUrl":"https://cdn.newsy.com/report.mp4"}`)
	info, err := ParseLDJSON(sample, "global-markets-report", "https://www.newsy.com/stories/global-markets-report/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Global Markets" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
