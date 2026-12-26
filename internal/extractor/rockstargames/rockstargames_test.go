package rockstargames

import (
	"net/url"
	"testing"
)

func TestRockstarGamesAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rockstargames.com/videos/12345")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Rockstar Games")
	}
	payload := []byte(`{"video":{"id":12345,"title":"Official Trailer 1","screencap":"https://media.rockstargames.com/s.jpg","files_processed":[{"src":"https://videos.rockstargames.com/12345_1080p.mp4","resolution":"1080p"}]}}`)
	info, err := ParseVideoJSON(payload, "12345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Official Trailer 1" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
