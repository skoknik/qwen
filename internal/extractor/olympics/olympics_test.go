package olympics

import (
	"net/url"
	"testing"
)

func TestOlympicsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://olympics.com/en/video/paris-2024-highlights")
	if !e.Accept(u) {
		t.Fatal("expected olympics video URL to be accepted")
	}
	html := `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"video":{"id":"vid-2024","title":"Paris 2024 Highlights","duration":610,"streamUrl":"https://vod.olympics.com/2024/master.m3u8"}}}}</script>`
	info, err := ParseVideoHTML(html, "paris-2024-highlights", u.String())
	if err != nil {
		t.Fatalf("ParseVideoHTML error: %v", err)
	}
	if info.ID != "vid-2024" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
