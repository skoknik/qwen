package atresplayer

import (
	"net/url"
	"testing"
)

func TestAtresplayerParseEpisodeJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.atresplayer.com/antena3/noticias/noticias-1/edicion-15-marzo_65f1a2b3c4d5e6f708192a3b/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL atresplayer.com/..._<24hex>/")
	}
	raw := []byte(`{"titulo":"Noticias 1","duracion":2700,"sources":[{"src":"https://cdn.atresplayer.com/65f1a2b3/master.m3u8","type":"application/vnd.apple.mpegurl"}]}`)
	info, err := ParseEpisodeJSON(raw, "65f1a2b3c4d5e6f708192a3b", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON: %v", err)
	}
	if info.Title != "Noticias 1" || info.Duration != 2700 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
