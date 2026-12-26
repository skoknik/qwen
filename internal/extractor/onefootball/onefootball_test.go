package onefootball

import (
	"net/url"
	"testing"
)

func TestOneFootballAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://onefootball.com/en/video/top-goals-weekend-401234")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для OneFootball")
	}
	html := []byte(`<script id="__NEXT_DATA__">{"props":{"pageProps":{"video":{"id":"401234","title":"Top Goals","duration":240,"streamUrl":"https://cdn.onefootball.com/goals.m3u8"}}}}</script>`)
	info, err := ParseNextDataHTML(html, "401234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Top Goals" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
