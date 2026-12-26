package freesound

import (
	"net/url"
	"testing"
)

func TestFreesoundParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://freesound.org/people/soundsmith/sounds/712345/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL freesound.org/people/<user>/sounds/<id>/")
	}
	htmlDoc := `<html><head><meta property="og:title" content="Rain on Window"/></head><body><div class="bw-player" data-mp3="https://cdn.freesound.org/previews/712/712345-hq.mp3" data-ogg="https://cdn.freesound.org/previews/712/712345-hq.ogg"></div></body></html>`
	info, err := ParseWebpage(htmlDoc, "712345", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Rain on Window" || info.Uploader != "soundsmith" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
