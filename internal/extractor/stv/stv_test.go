package stv

import (
	"net/url"
	"testing"
)

func TestSTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.stv.tv/episode/4abc/scottish-news")
	if !e.Accept(u) {
		t.Fatal("expected STV URL to be accepted")
	}
	raw := []byte(`{"results":{"guid":"4abc","title":"STV News at Six","duration":1800,"programmeName":"STV News","streamUrl":"https://cdn.stv.tv/4abc/master.m3u8"}}`)
	info, err := ParseEpisodeJSON(raw, "4abc", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON error: %v", err)
	}
	if info.Title != "STV News at Six" || info.Series != "STV News" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
