package heise

import (
	"net/url"
	"testing"
)

func TestHeiseAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.heise.de/video/artikel/ct-uplink-512-9712345.html")
	if !e.Accept(u) {
		t.Fatal("expected heise URL to be accepted")
	}
	raw := []byte(`{"title":"c't uplink 512","duration":3600,"formats":{"mp4":{"1080p":{"url":"https://media.heise.de/512_1080.mp4","width":1920,"height":1080}}}}`)
	info, err := ParseFeedJSON(raw, "9712345", u.String())
	if err != nil {
		t.Fatalf("ParseFeedJSON error: %v", err)
	}
	if info.Title != "c't uplink 512" || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
