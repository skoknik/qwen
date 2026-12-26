package mirrativ

import (
	"net/url"
	"testing"
)

func TestMirrativAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.mirrativ.com/live/xYz123_abc")
	if !e.Accept(u) {
		t.Fatal("expected Mirrativ URL to be accepted")
	}
	raw := []byte(`{"live_id":"xYz123_abc","title":"Evening Game Stream","is_live":1,"streaming_url_hls":"https://cdn.mirrativ.com/live/xYz123_abc.m3u8","owner":{"name":"Kenji"}}`)
	info, err := ParseLiveJSON(raw, "xYz123_abc", u.String())
	if err != nil {
		t.Fatalf("ParseLiveJSON error: %v", err)
	}
	if info.Title != "Evening Game Stream" || !info.IsLive || info.Uploader != "Kenji" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
