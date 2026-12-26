package khanacademy

import (
	"net/url"
	"testing"
)

func TestKhanAcademyAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.khanacademy.org/math/calculus-1/cs1-limits/v/introduction-to-limits-hd")
	if !e.Accept(u) {
		t.Fatal("expected khanacademy video URL to be accepted")
	}
	raw := []byte(`{"readable_id":"introduction-to-limits-hd","youtube_id":"riXcZT2ICjA","title":"Introduction to limits","description":"Calculus intro","duration":228,"author_names":["Sal Khan"],"image_url":"https://cdn.kastatic.org/thumb.jpg","download_urls":{"mp4":"https://cdn.kastatic.org/video.mp4","m3u8":"https://cdn.kastatic.org/video.m3u8"}}`)
	info, err := ParseVideoJSON(raw, "introduction-to-limits-hd", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Introduction to limits" || info.Uploader != "Sal Khan" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
