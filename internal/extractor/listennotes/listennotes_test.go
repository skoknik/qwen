package listennotes

import (
	"net/url"
	"testing"
)

func TestListenNotesAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.listennotes.com/podcasts/go-time/go-127-deep-dive-AbCd1234EfG/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Listen Notes")
	}
	payload := []byte(`{"uuid":"AbCd1234EfG","title":"Go 1.27 Deep Dive","audio_length":2940,"thumbnail":"https://ln.com/t.jpg","podcast_title":"Go Time","audio":"https://cdn.listennotes.com/ep.mp3"}`)
	info, err := ParseEpisodeJSON(payload, "AbCd1234EfG", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Go 1.27 Deep Dive" || info.Duration != 2940 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
