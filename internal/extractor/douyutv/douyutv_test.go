package douyutv

import (
	"net/url"
	"testing"
)

func TestDouyuParseRoomJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.douyu.com/99999")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL douyu.com/99999")
	}
	raw := []byte(`{"error":0,"data":{"room_id":"99999","room_name":"Live Arena","owner_name":"StreamerA","room_status":"1","hls_url":"https://hls.douyucdn.cn/live/99999.m3u8"}}`)
	info, err := ParseRoomJSON(raw, "99999", u.String())
	if err != nil {
		t.Fatalf("ParseRoomJSON: %v", err)
	}
	if info.Title != "Live Arena" || !info.IsLive || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
