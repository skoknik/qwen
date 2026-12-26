package boxcast

import (
	"net/url"
	"testing"
)

func TestBoxCastAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://boxcast.tv/view-broadcast/sunday-live-abc123")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для BoxCast")
	}
	payload := []byte(`{"id":"sunday-live-abc123","name":"Sunday Broadcast","channel_name":"City Hall","preview":"https://cdn.boxcast.com/p.jpg","playlist":"https://play.boxcast.com/live.m3u8"}`)
	info, err := ParseViewJSON(payload, "sunday-live-abc123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Sunday Broadcast" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
