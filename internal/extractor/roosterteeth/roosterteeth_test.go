package roosterteeth

import (
	"net/url"
	"testing"
)

func TestRoosterTeethAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://roosterteeth.com/watch/rwby-volume-9-1")
	if !e.Accept(u) {
		t.Fatal("expected roosterteeth watch URL to be accepted")
	}
	raw := []byte(`{"data":[{"id":5501,"attributes":{"title":"RWBY Vol 9 Ep 1","url":"https://rtv3-video.roosterteeth.com/store/rwby901/index.m3u8"}}]}`)
	info, err := ParseVideosJSON(raw, "rwby-volume-9-1", u.String())
	if err != nil {
		t.Fatalf("ParseVideosJSON error: %v", err)
	}
	if info.Title != "RWBY Vol 9 Ep 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
