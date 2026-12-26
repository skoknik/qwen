package zoom

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://us02web.zoom.us/rec/share/AbC123_xyz.456")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseRecordingJSON(t *testing.T) {
	sample := []byte(`{"result":{"meet":{"topic":"Architecture Review"},"recording":{"duration":2700},"viewMp4Withshare":"https://ssrweb.zoom.us/shared.mp4","viewMp4Url":"https://ssrweb.zoom.us/speaker.mp4","transcriptUrl":"https://ssrweb.zoom.us/cc.vtt"}}`)
	info, err := ParseRecordingJSON(sample, "AbC123_xyz.456", "https://us02web.zoom.us/rec/share/AbC123_xyz.456")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Architecture Review" || len(info.Formats) != 2 || len(info.Subtitles) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
