package chzzk

import (
	"net/url"
	"testing"
)

func TestChzzkParseLiveDetail(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://chzzk.naver.com/live/0123456789abcdef0123456789abcdef")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL chzzk.naver.com/live/...")
	}
	raw := []byte(`{"content":{"liveId":99,"liveTitle":"CHZZK Stream","channel":{"channelName":"Gamer"},"livePlaybackJson":"{\"media\":[{\"mediaId\":\"HLS\",\"protocol\":\"HLS\",\"path\":\"https://livecloud.pstatic.net/master.m3u8\"}]}"}}`)
	info, err := ParseLiveDetail(raw, "0123456789abcdef0123456789abcdef", u.String())
	if err != nil {
		t.Fatalf("ParseLiveDetail: %v", err)
	}
	if info.Title != "CHZZK Stream" || info.Uploader != "Gamer" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
