package golem

import (
	"net/url"
	"testing"
)

func TestGolemAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.golem.de/games/29123/benchmark-test.html")
	if !e.Accept(u) {
		t.Fatal("expected Golem URL to be accepted")
	}
	raw := []byte(`<video><title>GPU Benchmark Test</title><playtime>310</playtime><high><url>https://video.golem.de/files/29123_high.mp4</url><width>1920</width><height>1080</height></high></video>`)
	info, err := ParseVideoXML(raw, "29123", u.String())
	if err != nil {
		t.Fatalf("ParseVideoXML error: %v", err)
	}
	if info.Title != "GPU Benchmark Test" || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
