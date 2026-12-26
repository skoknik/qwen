package ntvde

import (
	"net/url"
	"testing"
)

func TestNTVDEAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.n-tv.de/mediathek/videos/wirtschaft/bericht-article24912345.html")
	if !e.Accept(u) {
		t.Fatal("expected n-tv.de URL to be accepted")
	}
	raw := []byte(`{"headline":"Wirtschaftsbericht","duration":185,"videoM3u8":"https://video.n-tv.de/24912345/master.m3u8","videoMp4":"https://video.n-tv.de/24912345.mp4"}`)
	info, err := ParsePlayerJSON(raw, "24912345", u.String())
	if err != nil {
		t.Fatalf("ParsePlayerJSON error: %v", err)
	}
	if info.Title != "Wirtschaftsbericht" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
