package abcnews

import (
	"net/url"
	"testing"
)

func TestABCNewsParseItemFeed(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://abcnews.go.com/US/video/storm-update-112233445")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL abcnews.go.com/.../video/...")
	}
	raw := []byte(`{"channel":{"item":{"title":"Storm Update","duration":210,"media":[{"url":"https://cdn.abcnews.com/112233445.m3u8","height":1080}]}}}`)
	info, err := ParseItemFeed(raw, "112233445", u.String())
	if err != nil {
		t.Fatalf("ParseItemFeed: %v", err)
	}
	if info.Title != "Storm Update" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
