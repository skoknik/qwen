package aenetworks

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.history.com/shows/ancient-aliens/season-19/episode-1")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseFeedJSON(t *testing.T) {
	sample := []byte(`{"id":"ae-1901","title":"History Special","description":"Full episode","duration":2520,"hlsUrl":"https://cdn.aenetworks.com/master.m3u8"}`)
	info, err := ParseFeedJSON(sample, "episode-1", "https://www.history.com/shows/ancient-aliens/season-19/episode-1")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "History Special" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
