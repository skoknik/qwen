package mediasite

import (
	"net/url"
	"testing"
)

func TestMediasiteAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://play.mediasite.com/Mediasite/Play/1234567890abcdef")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Mediasite")
	}
	payload := []byte(`{"d":{"Presentation":{"Title":"Physics Lecture 4","Duration":3600000,"ThumbnailUrl":"https://mediasite.com/t.jpg","Streams":[{"VideoUrls":[{"Location":"https://cdn.mediasite.com/lec4.mp4","MimeType":"video/mp4"}]}]}}}`)
	info, err := ParsePlayerOptionsJSON(payload, "1234567890abcdef", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Physics Lecture 4" || info.Duration != 3600 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
