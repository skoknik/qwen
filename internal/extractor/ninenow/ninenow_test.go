package ninenow

import (
	"net/url"
	"testing"
)

func TestNineNowAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.9now.com.au/60-minutes/2024/episode-1")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для 9Now")
	}
	payload := []byte(`{"episode":{"id":"ep-1","name":"Episode 1","duration":2700000,"video":{"streamUrl":"https://cdn.9now.com.au/ep1.m3u8"}}}`)
	info, err := ParseEpisodeJSON(payload, "episode-1", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Episode 1" || info.Duration != 2700 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
