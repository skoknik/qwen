package hollywoodreporter

import (
	"net/url"
	"testing"
)

func TestHollywoodReporterAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.hollywoodreporter.com/video/actors-roundtable-2026/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Hollywood Reporter")
	}
	payload := []byte(`{"playlist":[{"mediaid":"AbCd1234","title":"Actors Roundtable","duration":3120,"image":"https://thr.com/i.jpg","sources":[{"file":"https://cdn.jwplayer.com/manifests/AbCd1234.m3u8","type":"application/vnd.apple.mpegurl"}]}]}`)
	info, err := ParsePlaylistJSON(payload, "AbCd1234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Actors Roundtable" || info.Duration != 3120 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
