package gettr

import (
	"net/url"
	"testing"
)

func TestGettrAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://gettr.com/post/p1abc2def3")
	if !e.Accept(u) {
		t.Fatal("expected gettr post URL to be accepted")
	}
	raw := []byte(`{"result":{"data":{"_id":"p1abc2def3","txt":"Live clip","uid":"channel1","vid":"group1/video.m3u8","vid_dur":45.5,"vid_wid":1280,"vid_hgt":720}}}`)
	info, err := ParsePostJSON(raw, "p1abc2def3", u.String())
	if err != nil {
		t.Fatalf("ParsePostJSON error: %v", err)
	}
	if info.Title != "Live clip" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
