package dailywire

import (
	"net/url"
	"testing"
)

func TestDailyWireAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.dailywire.com/episode/ep-1234-morning-wire")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Daily Wire")
	}
	html := []byte(`<script id="__NEXT_DATA__">{"props":{"pageProps":{"episode":{"id":"ep-1234","title":"Morning Wire","duration":900,"thumbnail":"https://img.dailywire.com/t.jpg","videoUrl":"https://cdn.dailywire.com/ep1234.m3u8","audioUrl":"https://cdn.dailywire.com/ep1234.mp3"}}}}</script>`)
	info, err := ParseNextDataHTML(html, "ep-1234-morning-wire", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Morning Wire" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
