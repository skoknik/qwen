package flickr

import (
	"net/url"
	"testing"
)

func TestFlickrAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.flickr.com/photos/nasa/53123456789/")
	if !e.Accept(u) {
		t.Fatal("expected flickr photo URL to be accepted")
	}
	raw := []byte(`{"streams":{"stream":[{"type":"720p","_content":"https://live.staticflickr.com/video/53123456789/720p.mp4"},{"type":"1080p","_content":"https://live.staticflickr.com/video/53123456789/1080p.mp4"}]}}`)
	info, err := ParseStreamJSON(raw, "53123456789", "nasa", u.String())
	if err != nil {
		t.Fatalf("ParseStreamJSON error: %v", err)
	}
	if info.Uploader != "nasa" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
