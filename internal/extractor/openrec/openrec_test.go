package openrec

import (
	"net/url"
	"testing"
)

func TestOpenrecParseMovieJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.openrec.tv/live/nqz543210ab")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL openrec.tv/live/<id>")
	}
	raw := []byte(`{"id":"nqz543210ab","title":"Splatoon Cup","onair_status":1,"channel":{"name":"JPPro"},"media":{"url":"https://station.openrec.tv/live/nqz543210ab/playlist.m3u8"}}`)
	info, err := ParseMovieJSON(raw, "nqz543210ab", u.String())
	if err != nil {
		t.Fatalf("ParseMovieJSON: %v", err)
	}
	if info.Title != "Splatoon Cup" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
