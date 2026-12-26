package googledrive

import (
	"net/url"
	"testing"
)

func TestGoogleDriveParseVideoInfo(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://drive.google.com/file/d/1AbCdEfGhIjKlMnOpQr/view")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL drive.google.com/file/d/...")
	}

	raw := "title=Demo+Lecture.mp4&length_seconds=600&fmt_stream_map=22%7Chttps%3A%2F%2Fr1.googlevideo.com%2Fv.mp4"
	info, err := ParseVideoInfo(raw, "1AbCdEfGhIjKlMnOpQr")
	if err != nil {
		t.Fatalf("ParseVideoInfo: %v", err)
	}
	if info.Title != "Demo Lecture.mp4" || len(info.Formats) != 2 || info.Formats[1].Height != 720 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
