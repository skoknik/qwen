package spreaker

import (
	"net/url"
	"testing"
)

func TestSpreakerParseEpisodeJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.spreaker.com/episode/morning-brief--58123456")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL spreaker.com/episode/...")
	}
	raw := []byte(`{"response":{"episode":{"episode_id":58123456,"title":"Morning Brief","duration":900000,"playback_url":"https://api.spreaker.com/v2/episodes/58123456/play.mp3","author":{"fullname":"News Desk"}}}}`)
	info, err := ParseEpisodeJSON(raw, "58123456", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON: %v", err)
	}
	if info.Title != "Morning Brief" || info.Duration != 900 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
