package foxnews

import (
	"net/url"
	"testing"
)

func TestFoxNewsParseFeed(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.foxnews.com/video/6345678901112")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL foxnews.com/video/...")
	}
	raw := []byte(`{"channel":{"item":{"title":"Breaking Report","media-group":{"media-content":[{"url":"https://cdn.foxnews.com/6345678901112.m3u8","duration":300,"height":720}]}}}}`)
	info, err := ParseFeedJSON(raw, "6345678901112", u.String())
	if err != nil {
		t.Fatalf("ParseFeedJSON: %v", err)
	}
	if info.Title != "Breaking Report" || info.Duration != 300 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
