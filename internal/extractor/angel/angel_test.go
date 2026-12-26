package angel

import (
	"net/url"
	"testing"
)

func TestAngelAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.angel.com/watch/tuttle-twins/episode/11111111-2222-3333-4444-555555555555")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"guid":"11111111-2222-3333-4444-555555555555","title":"Episode 1","duration":1380,"posterUrl":"https://cdn.angel.com/p.jpg","streamUrl":"https://cdn.angel.com/ep1.m3u8"}`)
	info, err := ParseEpisodeJSON(raw, "11111111-2222-3333-4444-555555555555", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Episode 1" || info.Duration != 1380 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
