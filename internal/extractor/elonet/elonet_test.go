package elonet

import (
	"net/url"
	"testing"
)

func TestElonetAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://elonet.finna.fi/Record/kavi.elonet_elokuva_107867")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := "<meta property=\"og:title\" content=\"Valkoinen peura\"><div data-video-sources=\"[{\"src\":\"https://cdn.elonet.finna.fi/107867/master.m3u8\",\"type\":\"application/x-mpegURL\"}]\"></div>"
	info, err := ParsePageHTML(html, "kavi.elonet_elokuva_107867", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Valkoinen peura" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
