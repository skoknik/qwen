package appleconnect

import (
	"net/url"
	"testing"
)

func TestAppleConnectAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://itunes.apple.com/us/post/idsa.4ab5b67c-1234-5678-90ab-cdef12345678")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script id="shoebox-ember-data-store" type="fastboot/shoebox">{"title":"Backstage Clip","artistName":"Indie Band","posterUrl":"https://is1-ssl.mzstatic.com/p.jpg","streamUrl":"https://mvod.itunes.apple.com/clip.m4v"}</script>`
	info, err := ParsePageHTML(html, "idsa.4ab5b67c-1234-5678-90ab-cdef12345678", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Backstage Clip" || info.Uploader != "Indie Band" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
