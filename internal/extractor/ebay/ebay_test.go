package ebay

import (
	"net/url"
	"testing"
)

func TestEbayAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.ebay.com/itm/314512345678")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Vintage Camera"><meta property="og:image" content="https://i.ebayimg.com/p.jpg"><script>{"playlistMap":{"HLS":"https://video.ebaycdn.net/314512345678/master.m3u8"}}</script>`
	info, err := ParsePageHTML(html, "314512345678", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Vintage Camera" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
