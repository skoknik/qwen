package fc2

import (
	"net/url"
	"testing"
)

func TestFC2ParsePlaylistJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://video.fc2.com/content/20250315AbCdEfGh")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL video.fc2.com/content/<id>")
	}
	raw := []byte(`{"status":0,"title":"Tokyo Walk","playlist":{"hq":"https://cdn.video.fc2.com/hls/hq.m3u8","nq":"https://cdn.video.fc2.com/hls/nq.m3u8"}}`)
	info, err := ParsePlaylistJSON(raw, "20250315AbCdEfGh", u.String())
	if err != nil {
		t.Fatalf("ParsePlaylistJSON: %v", err)
	}
	if info.Title != "Tokyo Walk" || len(info.Formats) != 2 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
