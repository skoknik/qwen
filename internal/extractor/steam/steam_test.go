package steam

import (
	"net/url"
	"testing"
)

func TestSteamParseAppDetails(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://store.steampowered.com/app/620/Portal_2/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL store.steampowered.com/app/...")
	}
	raw := []byte(`{"620":{"success":true,"data":{"name":"Portal 2","movies":[{"id":256658,"name":"Launch Trailer","mp4":{"max":"https://cdn.akamai.steamstatic.com/620_max.mp4"},"hls_h264":"https://cdn.akamai.steamstatic.com/620.m3u8"}]}}}`)
	info, err := ParseAppDetails(raw, "620", u.String())
	if err != nil {
		t.Fatalf("ParseAppDetails: %v", err)
	}
	if info.Title != "Launch Trailer" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
