package clipchamp

import (
	"net/url"
	"testing"
)

func TestClipchampAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://clipchamp.com/watch/xYz987654")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Clipchamp")
	}
	html := []byte(`<script id="__NEXT_DATA__">{"props":{"pageProps":{"video":{"id":"xYz987654","title":"Product Demo","duration":125.5,"downloadUrl":"https://cdn.clipchamp.com/demo.mp4"}}}}</script>`)
	info, err := ParseNextDataHTML(html, "xYz987654", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Product Demo" || info.Duration != 125.5 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
