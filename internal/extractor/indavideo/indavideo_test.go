package indavideo

import (
	"net/url"
	"testing"
)

func TestIndavideoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://indavideo.hu/video/budapest_timelapse")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Indavideo")
	}
	payload := []byte(`{"data":{"id":"iv-123","title":"Budapest Timelapse","length":180,"user_name":"bence","thumbnails":["https://inda.hu/t.jpg"],"video_files":{"720":"https://cdn.indavideo.hu/720.mp4"}}}`)
	info, err := ParseVideoDataJSON(payload, "iv-123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Budapest Timelapse" || info.Duration != 180 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
