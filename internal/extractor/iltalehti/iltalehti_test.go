package iltalehti

import (
	"net/url"
	"testing"
)

func TestIltalehtiAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.iltalehti.fi/iltvuutiset/a/12345678-abcd-ef01-2345-6789abcdef01")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"response":{"article_id":"12345678","title":"IL-TV Uutiset","lead":"Summary","duration":98.5,"main_image_url":"https://img.ilcdn.fi/a.jpg","video_stream_url":"https://cdn.ilcdn.fi/12345678.m3u8"}}`)
	info, err := ParseArticleJSON(raw, "12345678", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "IL-TV Uutiset" || info.Duration != 98.5 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
