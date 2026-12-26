package pornhub

import (
	"net/url"
	"testing"
)

func TestPornhubAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.pornhub.com/view_video.php?viewkey=ph651234567890")
	if !e.Accept(u) {
		t.Fatal("expected view_video URL to be accepted")
	}
	raw := []byte(`{"video_title":"Sample Video","video_duration":360,"mediaDefinitions":[{"format":"hls","quality":"1080","videoUrl":"https://cdn.example.com/ph651234567890/master.m3u8"}]}`)
	info, err := ParseFlashvarsJSON(raw, "ph651234567890", u.String())
	if err != nil {
		t.Fatalf("ParseFlashvarsJSON error: %v", err)
	}
	if info.Title != "Sample Video" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
