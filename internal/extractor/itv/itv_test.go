package itv

import (
	"net/url"
	"testing"
)

func TestITVParsePage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.itv.com/watch/mr-bates/10a4444")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL itv.com/watch/...")
	}
	html := []byte(`<script id="__NEXT_DATA__">{"props":{"pageProps":{"programmeTitle":"Mr Bates","playlistUrl":"https://cdn.itv.com/10a4444.m3u8"}}}</script>`)
	info, err := ParsePage(html, "10a4444", u.String())
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}
	if info.Title != "Mr Bates" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
