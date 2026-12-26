package bunnycdn

import (
	"net/url"
	"testing"
)

func TestBunnyCDNParseEmbedHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://iframe.mediadelivery.net/embed/12345/abcdef12-3456-7890-abcd-ef1234567890")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL iframe.mediadelivery.net/embed/<lib>/<uuid>")
	}
	htmlDoc := `<html><head><meta property="og:title" content="Course Intro"/></head><body><source src="https://vz-12345.b-cdn.net/abcdef12/playlist.m3u8" type="application/x-mpegURL"><a href="https://vz-12345.b-cdn.net/abcdef12/play_1080p.mp4">MP4</a></body></html>`
	info, err := ParseEmbedHTML(htmlDoc, "abcdef12-3456-7890-abcd-ef1234567890", u.String())
	if err != nil {
		t.Fatalf("ParseEmbedHTML: %v", err)
	}
	if info.Title != "Course Intro" || len(info.Formats) != 2 || info.Formats[0].Protocol != "m3u8" || info.Formats[1].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
