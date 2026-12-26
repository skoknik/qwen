package genius

import (
	"net/url"
	"testing"
)

func TestGeniusAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://genius.com/videos/verified-artist-breakdown")
	if !e.Accept(u) {
		t.Fatal("expected genius video URL to be accepted")
	}
	html := `<script>window.__PRELOADED_STATE__ = {"video":{"id":9012,"title":"Verified Breakdown","provider_id":"AbCd1234","author":"Genius"}};</script>`
	info, err := ParseVideoHTML(html, "verified-artist-breakdown", u.String())
	if err != nil {
		t.Fatalf("ParseVideoHTML error: %v", err)
	}
	if info.ID != "9012" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
