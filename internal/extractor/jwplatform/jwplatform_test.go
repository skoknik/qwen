package jwplatform

import (
	"net/url"
	"testing"
)

func TestJWPlatformParseFeed(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://cdn.jwplayer.com/players/AbCd1234-xyz.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL cdn.jwplayer.com")
	}
	raw := []byte(`{"playlist":[{"mediaid":"AbCd1234","title":"JW Clip","duration":45,"sources":[{"file":"https://cdn.jwplayer.com/videos/AbCd1234.mp4","type":"video/mp4","width":1280,"height":720,"label":"720p"}]}]}`)
	info, err := ParseFeed(raw, "AbCd1234", u.String())
	if err != nil {
		t.Fatalf("ParseFeed: %v", err)
	}
	if info.Title != "JW Clip" || info.Formats[0].Height != 720 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
