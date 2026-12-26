package peloton

import (
	"net/url"
	"testing"
)

func TestPelotonAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://members.onepeloton.com/classes/cycling/0123456789abcdef0123456789abcdef")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Peloton")
	}
	payload := []byte(`{"ride":{"id":"0123456789abcdef0123456789abcdef","title":"30 min Climb Ride","duration":1800,"instructor":{"name":"Alex"},"vod_stream_url":"https://vod.onepeloton.com/ride.m3u8"}}`)
	info, err := ParseRideJSON(payload, "0123456789abcdef0123456789abcdef", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "30 min Climb Ride" || info.Uploader != "Alex" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
