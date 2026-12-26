package showroomlive

import (
	"net/url"
	"testing"
)

func TestShowroomLiveAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.showroom-live.com/r/music_room_01")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для SHOWROOM Live")
	}
	payload := []byte(`{"room_name":"Music Room 01","streaming_url_list":[{"label":"original","type":"hls","url":"https://hls.showroom-live.com/live.m3u8","quality":1000}]}`)
	info, err := ParseStreamingJSON(payload, "music_room_01", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Music Room 01" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
