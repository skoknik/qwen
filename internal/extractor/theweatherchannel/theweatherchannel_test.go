package theweatherchannel

import (
	"net/url"
	"testing"
)

func TestTheWeatherChannelAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://weather.com/storms/hurricane/video/storm-track-update")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"twc-88","title":"Storm Track Update","duration":142,"thumbnail":"https://s.w-x.co/t.jpg","variants":[{"url":"https://v.w-x.co/88.m3u8","height":1080,"format":"hls"}]}`)
	info, err := ParseVideoJSON(raw, "storm-track-update", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "twc-88" || info.Duration != 142 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
