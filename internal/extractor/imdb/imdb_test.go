package imdb

import (
	"net/url"
	"testing"
)

func TestIMDbParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.imdb.com/video/vi123456789/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL imdb.com/video/vi...")
	}
	body := `<script id="__NEXT_DATA__">{"props":{"pageProps":{"videoPlaybackData":{"video":{"id":"vi123456789","name":{"value":"Official Trailer"},"runtime":{"value":145},"playbackURLs":[{"displayName":{"value":"1080p"},"url":"https://imdb-video.media-imdb.com/t.mp4","videoMimeType":"MP4"}]}}}}}</script>`
	info, err := ParseHTML(body, "vi123456789", u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Title != "Official Trailer" || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
