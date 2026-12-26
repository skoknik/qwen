package bibeltv

import (
	"net/url"
	"testing"
)

func TestBibelTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.bibeltv.de/mediathek/videos/344436-gottesdienst")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"video":{"id":"344436","name":"Gottesdienst","description":"Live service","duration":1800,"posterUrl":"https://cdn.bibeltv.de/p.jpg","urls":[{"url":"https://cdn.bibeltv.de/344436.m3u8","type":"application/x-mpegURL"}]}}}}</script>`
	info, err := ParsePageHTML(html, "344436", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Gottesdienst" || len(info.Formats) != 1 || info.Duration != 1800 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
