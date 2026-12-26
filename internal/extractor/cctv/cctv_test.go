package cctv

import (
	"net/url"
	"testing"
)

func TestCCTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tv.cctv.com/2024/05/12/VIDEabc123456789.shtml")
	if !e.Accept(u) {
		t.Fatal("expected CCTV URL to be accepted")
	}
	raw := []byte(`{"title":"CCTV News Report","hls_url":"https://hls.cntv.myalicdn.com/asp/hls/main/0303000a/3/default/guid/main.m3u8","video":{"chapters":[{"url":"https://cdn.cntv.cn/ch0.mp4"}]}}`)
	info, err := ParseVideoInfoJSON(raw, "0123456789abcdef0123456789abcdef", u.String())
	if err != nil {
		t.Fatalf("ParseVideoInfoJSON error: %v", err)
	}
	if info.Title != "CCTV News Report" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
