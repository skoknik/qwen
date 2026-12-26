package drtalks

import (
	"net/url"
	"testing"
)

func TestDrTalksAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://drtalks.com/videos/sleep-science-basics")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"video":{"title":"Sleep Science Basics","description":"Medical talk","duration":1800,"thumbnail":"https://cdn.drtalks.com/p.jpg","playbackUrl":"https://cdn.drtalks.com/sleep.m3u8"}}}}</script>`
	info, err := ParsePageHTML(html, "sleep-science-basics", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sleep Science Basics" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
