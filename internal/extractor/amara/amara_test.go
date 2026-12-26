package amara

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://amara.org/en/videos/AbCdEf123456/info/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"id":"AbCdEf123456","title":"Open Talk","description":"Subtitled talk","duration":600,"all_urls":["https://cdn.example.org/talk.mp4"],"languages":[{"code":"en","subtitles_uri":"/api/videos/AbCdEf123456/languages/en/subtitles/"}]}`)
	info, err := ParseVideoJSON(sample, "AbCdEf123456", "https://amara.org/en/videos/AbCdEf123456/info/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Open Talk" || len(info.Subtitles) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
