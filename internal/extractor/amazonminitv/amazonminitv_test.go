package amazonminitv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.amazon.in/minitv/tp/a1b2c3d4-e5f6-7890")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParsePlaybackJSON(t *testing.T) {
	sample := []byte(`{"name":"Episode 1","synopsis":"Season opener","durationInSeconds":1850,"hlsManifestUrl":"https://cdn.amazon.in/master.m3u8","dashManifestUrl":"https://cdn.amazon.in/manifest.mpd"}`)
	info, err := ParsePlaybackJSON(sample, "a1b2c3d4-e5f6-7890", "https://www.amazon.in/minitv/tp/a1b2c3d4-e5f6-7890")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Episode 1" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
