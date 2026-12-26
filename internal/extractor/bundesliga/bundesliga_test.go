package bundesliga

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.bundesliga.com/en/bundesliga/videos/matchday-12-top-goals")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"id":"bl-12","title":"Top Goals MD 12","description":"Best strikes","duration":210,"streamUrl":"https://cdn.bundesliga.com/master.m3u8"}`)
	info, err := ParseVideoJSON(sample, "matchday-12-top-goals", "https://www.bundesliga.com/en/bundesliga/videos/matchday-12-top-goals")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Top Goals MD 12" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
