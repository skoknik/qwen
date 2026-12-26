package teamtreehouse

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://teamtreehouse.com/library/go-language-overview")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseLessonJSON(t *testing.T) {
	sample := []byte(`{"title":"Go Overview","description":"Intro to Go","duration":360,"sources":[{"src":"https://cdn.teamtreehouse.com/go-hd.mp4","label":"1080p","height":1080}],"tracks":[{"srclang":"en","src":"https://cdn.teamtreehouse.com/en.vtt"}]}`)
	info, err := ParseLessonJSON(sample, "go-language-overview", "https://teamtreehouse.com/library/go-language-overview")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Go Overview" || len(info.Formats) != 1 || len(info.Subtitles) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
