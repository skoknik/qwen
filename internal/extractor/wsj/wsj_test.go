package wsj

import (
	"net/url"
	"testing"
)

func TestWSJAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.wsj.com/video/market-brief/11111111-2222-3333-4444-555555555555.html")
	if !e.Accept(u) {
		t.Fatal("expected WSJ video URL to be accepted")
	}
	raw := []byte(`{"items":[{"guid":"11111111-2222-3333-4444-555555555555","name":"Market Brief","duration":290,"hls":"https://video-api.wsj.com/hls/master.m3u8","videoMP4List":[{"url":"https://video-api.wsj.com/720.mp4","width":1280,"height":720,"bitrate":2500}]}]}`)
	info, err := ParseVideoJSON(raw, "11111111-2222-3333-4444-555555555555", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Market Brief" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
